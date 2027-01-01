// Package web is the door for programs on this computer, and the person's own page. Both answer this computer alone.
package web

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/limulidae/AnyOwl/internal/boot"
	"github.com/limulidae/AnyOwl/internal/desk"
	"github.com/limulidae/AnyOwl/internal/keep"
	"github.com/limulidae/AnyOwl/internal/line"
	"github.com/limulidae/AnyOwl/internal/phone"
	"github.com/limulidae/AnyOwl/internal/update"
)

//go:embed page
var files embed.FS

const (
	pageKey    = "X-Page-Key"
	usualDaily = 300
	mostDaily  = 100_000
	linkWaits  = 15 * time.Minute
	linksMost  = 8
)

// Link is an app that waits for the person's yes.
type Link struct {
	About   string     `json:"about"`
	Account string     `json:"account,omitempty"`
	App     string     `json:"app"`
	At      time.Time  `json:"at"`
	Check   string     `json:"check,omitempty"` // Shown by the app and on the page: the same in both, or it is another app that asks.
	ID      string     `json:"id"`
	Kind    string     `json:"kind"`
	More    string     `json:"more,omitempty"` // The app that is linked already and asks for more.
	Needs   line.Needs `json:"needs"`
	Same    string     `json:"same,omitempty"` // A program of the same name that is linked already.
	Site    string     `json:"site,omitempty"`

	answer string // "", "yes" or "no"
	asks   int    // How often the program asks at this moment whether there is an answer.
	asked  time.Time
	done   chan struct{}
	token  string
	wait   *line.Waiting
	phone  *phone.Waiting
}

type Server struct {
	quit     func()
	shown    time.Time // When it last opened the page by itself.
	showed   bool      // Whether that worked.
	d        *desk.Desk
	k        *keep.Keeper
	l        *line.Lines
	phones   *phone.Phones // Nil where none can come.
	mu       sync.Mutex
	seen     time.Time // When the page last asked for something.
	links    map[string]*Link
	port     int
	tickets  map[string]ticket
	setups   setups
	installs installs
	samples  samples
	heard    map[string]time.Time // When each program on this computer last asked for something. Under mu.
	choosing sync.Mutex           // One window for choosing a folder is enough.
	Leave    func(all bool)       // Removes AnyOwl from this computer, with all it remembers or without.
	Newer    update.Adapters
	Program  update.Program
	new      map[string][]string // What this version brought, in each language.
	newest   string              // Whether this is the newest AnyOwl: "latest", "unknown", or "" when it was not asked. Under mu.
	renews   renewer
	Again    func() // Ends this AnyOwl, and goes on as the one that took its place.
	Proof    string // By this a program knows that it is this daemon that answers, and not something else on its port.
}

// ticket lets one browser in, once.
type ticket struct {
	until      time.Time
	site, code string // What the person came for, when a site's button started the program.
}

func New(k *keep.Keeper, d *desk.Desk, l *line.Lines, port int, end func()) *Server {
	return &Server{quit: end, d: d, k: k, l: l, links: map[string]*Link{}, heard: map[string]time.Time{}, port: port, tickets: map[string]ticket{}}
}

// New takes what this version brought: pack/new.json.
func (s *Server) New(b []byte) {
	var v struct{ List map[string][]string }
	_ = json.Unmarshal(b, &v)
	s.new = v.List
}

func (s *Server) Handler() http.Handler {
	m := http.NewServeMux()
	// What anyone here may know: that it is this, and which version.
	m.HandleFunc("GET /v1", func(w http.ResponseWriter, r *http.Request) {
		out := map[string]any{"name": keep.Name, "version": keep.Version, "protocol": keep.Protocol}
		if n := r.URL.Query().Get("prove"); n != "" && len(n) <= 200 && s.Proof != "" {
			out["proof"] = Prove(s.Proof, n)
		}
		give(w, 200, out)
	})
	m.HandleFunc("POST /v1/connect", s.connect)
	m.HandleFunc("GET /v1/connect/{id}", s.connected)
	m.HandleFunc("GET /v1/status", s.app(s.status))
	m.HandleFunc("POST /v1/ask", s.app(s.ask))
	m.HandleFunc("GET /v1/ask/{id}", s.app(s.asked))
	m.HandleFunc("POST /v1/soon", s.app(func(w http.ResponseWriter, r *http.Request, a keep.App) {
		var q desk.Question
		if err := read(w, r, bodyMost, &q); err != nil {
			refuse(w, r, desk.BadRequest, err.Error())
			return
		}
		s.d.Soon(a, q)
		w.WriteHeader(http.StatusNoContent)
	}))
	m.HandleFunc("DELETE /v1/ask/{id}", s.app(func(w http.ResponseWriter, r *http.Request, a keep.App) {
		give(w, 200, map[string]any{"stopped": s.d.Stop(a.ID, r.PathValue("id"))})
	}))
	m.HandleFunc("POST /v1/stop", s.app(func(w http.ResponseWriter, _ *http.Request, a keep.App) {
		give(w, 200, map[string]any{"stopped": s.d.StopApp(a.ID)})
	}))
	m.HandleFunc("DELETE /v1/conversations/{id}", s.app(func(w http.ResponseWriter, r *http.Request, a keep.App) {
		if s.k.DropTalk(a.ID, r.PathValue("id")) != nil {
			refuse(w, r, desk.Unknown, "")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	m.HandleFunc("DELETE /v1/connection", s.app(func(w http.ResponseWriter, _ *http.Request, a keep.App) {
		_ = s.cut(a.ID)
		w.WriteHeader(http.StatusNoContent)
	}))
	m.HandleFunc("POST /openai/v1/chat/completions", s.app(s.chat))
	m.HandleFunc("GET /openai/v1/models", s.app(s.models))
	for _, how := range []string{"GET", "POST"} {
		m.HandleFunc(how+" /openai/", s.app(func(w http.ResponseWriter, _ *http.Request, _ keep.App) {
			give(w, 404, openaiSays("not_found", "This address has only /openai/v1/chat/completions and /openai/v1/models."))
		}))
	}
	s.page(m)
	return s.guard(m)
}

// guard lets in only what was meant for this address: a page of some site that had its name point here is not.
func (s *Server) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cache-Control", "no-store")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; form-action 'none'; base-uri 'none'; frame-ancestors 'none'")
		if !ownHost(r.Host) {
			http.Error(w, "this address works only on the same computer", http.StatusForbidden)
			return
		}
		if p := r.URL.Path; (strings.HasPrefix(p, "/ui/") || strings.HasPrefix(p, "/command/") || strings.HasPrefix(p, "/v1/connect")) && !mine(r) {
			http.Error(w, "this is only for the person who runs AnyOwl", http.StatusForbidden)
			return
		}
		origin := r.Header.Get("Origin")
		door := strings.HasPrefix(r.URL.Path, "/v1") || strings.HasPrefix(r.URL.Path, "/openai/")
		switch {
		case door && (origin != "" || r.Header.Get("Sec-Fetch-Site") != "" && r.Header.Get("Sec-Fetch-Site") != "none"):
			// Programs do not say where they come from; web pages do. A site links the other way round.
			refuse(w, r, desk.NotAllowed, "web pages cannot ask here; a website needs its own WebSocket address")
			return
		case !door && r.Method != "GET" && r.Method != "HEAD" && origin != "" && origin != "http://"+r.Host:
			http.Error(w, "requests from other sites are not allowed", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// mine looks at who is at the other end, where the system can tell.
func mine(r *http.Request) bool {
	here, ok := r.Context().Value(http.LocalAddrContextKey).(*net.TCPAddr)
	from, err := net.ResolveTCPAddr("tcp", r.RemoteAddr)
	return ok && err == nil && boot.Mine(from.Port, here.Port)
}

// Prove answers a program that wants to know who it is talking to before it gives its token.
func Prove(secret, n string) string {
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(n))
	return hex.EncodeToString(h.Sum(nil))
}

func ownHost(host string) bool {
	h, _, err := net.SplitHostPort(host)
	if err != nil {
		h = strings.Trim(host, "[]")
	}
	return h == "127.0.0.1" || h == "localhost" || h == "::1" || h == keep.Name+".localhost"
}

func give(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	e := json.NewEncoder(w)
	e.SetEscapeHTML(false)
	_ = e.Encode(v)
}

func refuse(w http.ResponseWriter, r *http.Request, code, said string) {
	give(w, desk.Mean(code).Status, desk.Say(code, said))
}

// read takes a JSON body. A word it does not know is an error: a right that was misspelled must not pass for one that was not asked for.
func read(w http.ResponseWriter, r *http.Request, most int64, v any) error {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, most))
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		var big *http.MaxBytesError
		if errors.As(err, &big) {
			return errLong
		}
		return errors.New(strings.TrimPrefix(err.Error(), "json: "))
	}
	return nil
}

const bodyMost = 32 << 20

var errLong = errors.New("the question is longer than 32 MB")

func (s *Server) app(f func(http.ResponseWriter, *http.Request, keep.App)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		a, ok := s.who(r)
		if !ok {
			if strings.HasPrefix(r.URL.Path, "/openai/") {
				openaiError(w, desk.Say(desk.NotLinked, ""))
			} else {
				refuse(w, r, desk.NotLinked, "")
			}
			return
		}
		s.mu.Lock()
		s.heard[a.ID] = time.Now()
		s.mu.Unlock()
		f(w, r, a)
	}
}

func (s *Server) who(r *http.Request) (keep.App, bool) {
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || token == "" {
		return keep.App{}, false
	}
	return s.k.ByToken(strings.TrimSpace(token))
}

// Linking

func (s *Server) connect(w http.ResponseWriter, r *http.Request) {
	var in struct {
		About string     `json:"about"`
		App   string     `json:"app"`
		Needs line.Needs `json:"needs"`
	}
	if err := read(w, r, 64<<10, &in); err != nil {
		refuse(w, r, desk.BadRequest, err.Error())
		return
	}
	in.App, in.About = line.Line(in.App, 60), line.Line(in.About, 200)
	if in.App == "" {
		refuse(w, r, desk.BadRequest, "app is empty")
		return
	}
	odd := in.Needs.Commands != "" && !slices.Contains(keep.Commands, in.Needs.Commands) || len(in.Needs.CommandsFor) > 50
	for _, way := range in.Needs.CommandsFor {
		odd = odd || !slices.Contains(keep.Commands, way)
	}
	if odd || in.Needs.Daily < 0 || len(in.Needs.Folders) > 50 || len(in.Needs.AIs) > 50 {
		refuse(w, r, desk.BadRequest, "needs: commands, and each one in commandsFor, must be no, ask, ask_or_box, box or yes; daily must be a number; at most 50 folders")
		return
	}
	k := &Link{About: in.About, App: in.App, Check: keep.Code(4), Kind: keep.Local, Needs: in.Needs}
	if a, ok := s.who(r); ok {
		// It asks for more than it has. What it has goes on meanwhile.
		k.App, k.More = a.Name, a.ID
	}
	if !s.addLink(k) {
		refuse(w, r, desk.Busy, "other apps are already waiting for permission to connect")
		return
	}
	give(w, http.StatusAccepted, map[string]any{"status": "waiting", "id": k.ID, "check": k.Check, "opened": s.show(""), "open": fmt.Sprintf("http://127.0.0.1:%d/", s.port)})
}

// show opens the page in the person's own browser and lets that browser in; false where there is no screen. Whoever may ask for it
// gets nothing by it but that the person looks.
func (s *Server) show(more string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if time.Since(s.shown) > 5*time.Second {
		s.shown = time.Now()
		s.showed = boot.Open(s.address()+more) == nil
	}
	return s.showed
}

// address opens the page once, in any browser. It is asked for while s.mu is held.
func (s *Server) address() string {
	return fmt.Sprintf("http://127.0.0.1:%d/#ticket=%s", s.port, s.ticket("", ""))
}

// left tells whether the program that asked has gone away. One that waits asks again and again; between two steps of somebody trying
// it by hand there may be a while.
func (k *Link) left(within time.Duration) bool {
	if k.phone != nil {
		return k.answer == "" && k.phone.Away() > within
	}
	return k.Kind == keep.Local && k.answer == "" && k.asks == 0 && time.Since(k.asked) > within
}

func (s *Server) addLink(k *Link) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	waiting := 0
	for id, o := range s.links {
		if time.Since(o.At) > linkWaits || o.left(2*time.Minute) || o.left(time.Second) && o.App == k.App && o.More == k.More {
			s.end(o, "no")
			delete(s.links, id)
		} else if o.answer == "" && o.Kind == k.Kind {
			waiting++ // Programs that ask cannot keep the person from linking a site.
		}
	}
	if waiting >= linksMost {
		return false
	}
	k.ID, k.At, k.asked, k.done = "l_"+keep.Random(9), time.Now(), time.Now(), make(chan struct{})
	s.links[k.ID] = k
	s.d.Changed()
	return true
}

func (s *Server) end(k *Link, answer string) {
	if k.answer != "" {
		return
	}
	k.answer = answer
	close(k.done)
	if answer == "no" && k.wait != nil {
		go k.wait.No()
	}
	if answer == "no" && k.phone != nil {
		go k.phone.No()
	}
}

func (s *Server) connected(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	k := s.links[r.PathValue("id")]
	if k != nil {
		k.asks++
	}
	s.mu.Unlock()
	if k != nil {
		defer func() {
			s.mu.Lock()
			k.asks, k.asked = k.asks-1, time.Now()
			s.mu.Unlock()
		}()
	}
	if k == nil || k.Kind != keep.Local {
		refuse(w, r, desk.Unknown, "no request with this id is waiting; connect again")
		return
	}
	if n, _ := strconv.Atoi(r.URL.Query().Get("wait")); n > 0 {
		select {
		case <-k.done:
		case <-time.After(time.Duration(min(n, 50)) * time.Second):
		case <-r.Context().Done():
			return
		}
	}
	out := map[string]any{"status": "waiting"}
	s.mu.Lock()
	if k.answer != "" {
		out["status"] = k.answer
		delete(s.links, k.ID)
	}
	if k.token != "" {
		// Given once. Whoever comes later with the same id gets nothing.
		out["token"] = k.token
		k.token = ""
	}
	s.mu.Unlock()
	give(w, 200, out)
}

// cut disconnects an app at once. An error says that this could not be written down, so that it would not hold after a restart.
func (s *Server) cut(id string) error {
	a, ok := s.k.App(id)
	if !ok {
		return nil
	}
	err := s.k.Drop(id)
	if a.Kind == keep.Site {
		s.l.Close(id)
	}
	if a.Kind == keep.Phone && s.phones != nil {
		s.phones.Close(id)
	}
	s.d.StopApp(id)
	s.d.Changed()
	return err
}

// Asking

func (s *Server) status(w http.ResponseWriter, _ *http.Request, a keep.App) {
	ais := s.d.Shelf.For(a)
	paused := a.Paused || s.k.Settings().Paused
	ready := slices.ContainsFunc(ais, func(b desk.About) bool { return b.Ready }) && !paused
	usual := ""
	for _, b := range ais {
		if b.Usual {
			usual = b.ID
		}
	}
	choose := []string{}
	for _, b := range ais {
		if b.Choose {
			choose = append(choose, b.ID)
		}
	}
	// Noted every time, even when nothing changed: an app that asks again and again and still sees the old list
	// leaves no trace otherwise, and "did it ask, and what was it told" is the whole question.
	s.k.Debug().Log("status", "via", "http", "app", a.ID, "app_name", a.Name, "ais", len(ais), "choose", strings.Join(choose, ","), "ready", ready, "paused", paused, "default", usual)
	give(w, 200, map[string]any{"app": a.Name, "ready": ready, "paused": paused, "left": max(0, a.Rights.Most-a.UsedToday()), "rights": rights(a.Rights), "ai": ais, "default": map[string]any{"ai": usual, "model": a.Model}})
}

func rights(r keep.Rights) map[string]any {
	c := r.Commands
	if c == "" {
		c = keep.CommandsNo
	}
	out := map[string]any{"commands": c, "daily": r.Most, "folders": r.Folders, "web": r.Web}
	if len(r.CommandsFor) > 0 {
		out["commandsFor"] = r.CommandsFor
	}
	if r.Share > 0 {
		out["share"] = r.Share
	}
	if r.Tokens > 0 {
		out["tokens"] = r.Tokens
	}
	out["choose"] = r.Choose
	if len(r.AIs) > 0 {
		out["ais"] = r.AIs
	}
	return out
}

func (s *Server) ask(w http.ResponseWriter, r *http.Request, a keep.App) {
	var in struct {
		desk.Question
		Stream bool `json:"stream"`
	}
	if err := read(w, r, bodyMost, &in); err != nil {
		code := desk.BadRequest
		if errors.Is(err, errLong) {
			code = desk.TooLong
		}
		refuse(w, r, code, err.Error())
		return
	}
	named := in.ID != ""
	run, bad := s.d.Ask(a, in.Question)
	if bad != nil {
		give(w, desk.Mean(bad.Code).Status, bad)
		return
	}
	s.follow(w, r, run, in.Stream, in.Seen)
	if !named && r.Context().Err() != nil {
		s.d.Stop(a.ID, run.Q.ID) // Whoever asked is gone, and gave no name to ask for it again by.
	}
}

func (s *Server) asked(w http.ResponseWriter, r *http.Request, a keep.App) {
	run := s.d.Find(a.ID, r.PathValue("id"))
	if run == nil {
		refuse(w, r, desk.Unknown, "question "+r.PathValue("id"))
		return
	}
	seen, _ := strconv.Atoi(r.URL.Query().Get("seen"))
	s.follow(w, r, run, r.URL.Query().Get("stream") != "", seen)
}

// follow gives the answer when it is there, or everything on the way to it, a line of JSON to an event.
func (s *Server) follow(w http.ResponseWriter, r *http.Request, run *desk.Run, stream bool, n int) {
	if !stream {
		if e, ok := run.Wait(r.Context()); ok {
			status := 200
			if e.Type == "error" {
				status = desk.Mean(e.Code).Status
			}
			give(w, status, e)
		}
		return
	}
	w.Header().Set("Content-Type", "application/x-ndjson; charset=utf-8")
	out := http.NewResponseController(w)
	_ = out.Flush()
	for {
		got := run.After(r.Context(), n)
		if got == nil {
			return
		}
		var b bytes.Buffer
		e := json.NewEncoder(&b)
		e.SetEscapeHTML(false)
		for _, one := range got {
			_ = e.Encode(one)
			n = one.N
		}
		if _, err := w.Write(b.Bytes()); err != nil {
			return
		}
		_ = out.Flush()
	}
}

// The person's page

// Ticket is good once, for five minutes: `anyowl` opens the page with it, and the page keeps a key from then on.
func (s *Server) Ticket(site, code string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.ticket(site, code)
}

func (s *Server) ticket(site, code string) string {
	for t, one := range s.tickets {
		if time.Now().After(one.until) {
			delete(s.tickets, t)
		}
	}
	t := keep.Random(24)
	s.tickets[t] = ticket{time.Now().Add(5 * time.Minute), site, code}
	return t
}

func digest(s string) string {
	d := sha256.Sum256([]byte(s))
	return hex.EncodeToString(d[:])
}

// The secrets behind the page: one in a file, for the command; one in each browser that was let in, of which only a digest is kept. It is no
// cookie: those go to every port of a computer.

func (s *Server) commandKey() string {
	b, _ := os.ReadFile(filepath.Join(s.k.Dir, "command.key"))
	return strings.TrimSpace(string(b))
}

func (s *Server) browsers() []string {
	b, _ := os.ReadFile(filepath.Join(s.k.Dir, "browsers"))
	return strings.Fields(string(b))
}

func (s *Server) person(r *http.Request) bool {
	d := digest(r.Header.Get(pageKey))
	ok := false
	for _, k := range s.browsers() {
		ok = subtle.ConstantTimeCompare([]byte(k), []byte(d)) == 1 || ok
	}
	return ok
}

func (s *Server) enter(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Ticket string `json:"ticket"`
	}
	if read(w, r, 1<<10, &in) != nil {
		give(w, 400, map[string]any{"code": "ticket"})
		return
	}
	s.mu.Lock()
	one, ok := s.tickets[in.Ticket]
	delete(s.tickets, in.Ticket)
	s.mu.Unlock()
	if !ok || time.Now().After(one.until) {
		give(w, 403, map[string]any{"code": "ticket"})
		return
	}
	value := keep.Random(32)
	all := append(s.browsers(), digest(value))
	if len(all) > 20 {
		all = all[len(all)-20:]
	}
	if err := keep.WriteFile(filepath.Join(s.k.Dir, "browsers"), []byte(strings.Join(all, "\n"))); err != nil {
		give(w, 500, map[string]any{"code": "disk"})
		return
	}
	give(w, 200, map[string]any{"key": value, "site": one.site, "code": one.code})
}

// languages are the files in words/. Another one there is another language on the page.
func languages() []map[string]string {
	out := []map[string]string{}
	all, _ := fs.Glob(files, "page/words/*.json")
	for _, f := range all {
		var w struct{ Language string }
		if b, err := fs.ReadFile(files, f); err == nil && json.Unmarshal(b, &w) == nil {
			out = append(out, map[string]string{"code": strings.TrimSuffix(path.Base(f), ".json"), "name": w.Language})
		}
	}
	return out
}

func (s *Server) static(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/")
	if name == "" || name == "connect" {
		name = "index.html"
	}
	if name == "words" {
		give(w, 200, languages())
		return
	}
	b, err := fs.ReadFile(files, "page/"+name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	kinds := map[string]string{".html": "text/html", ".css": "text/css", ".js": "text/javascript", ".svg": "image/svg+xml", ".json": "application/json"}
	w.Header().Set("Content-Type", kinds[filepath.Ext(name)]+"; charset=utf-8")
	_, _ = io.Copy(w, bytes.NewReader(b))
}

// Key makes the file by which the command proves that it may open the page: whoever can read it is the person.
func Key(k *keep.Keeper) error {
	return keep.WriteFile(filepath.Join(k.Dir, "command.key"), []byte(keep.Random(32)))
}

func (s *Server) command(r *http.Request) bool {
	key := s.commandKey()
	return key != "" && subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Command-Key")), []byte(key)) == 1
}
