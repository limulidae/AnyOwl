// Package line keeps the lines to the sites the person linked. Each is opened from here, so nothing on this computer waits for the
// network, and a site gets no more over it than answers in words.
package line

import (
	"context"
	"encoding/json"
	"errors"
	"math/rand/v2"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/limulidae/AnyOwl/internal/ai"
	"github.com/limulidae/AnyOwl/internal/desk"
	"github.com/limulidae/AnyOwl/internal/keep"
	"github.com/limulidae/AnyOwl/internal/ws"
)

// Message is everything that is said over a line, in both directions. What an app asks and what it is answered is the same as at
// the local door (desk.Question, desk.Event).
type Message struct {
	Type string `json:"type"`

	Account  string       `json:"account,omitempty"`
	About    string       `json:"about,omitempty"`
	App      string       `json:"app,omitempty"`
	AI       []desk.About `json:"ai,omitempty"`
	Code     string       `json:"code,omitempty"`
	Computer string       `json:"computer,omitempty"`
	ID       string       `json:"id,omitempty"`
	Left     int          `json:"left"`
	Message  string       `json:"message,omitempty"`
	Needs    *Needs       `json:"needs,omitempty"`
	Paused   bool         `json:"paused"`
	Protocol int          `json:"protocol,omitempty"`
	Ready    bool         `json:"ready"`
	Token    string       `json:"token,omitempty"`
	Version  string       `json:"version,omitempty"`
}

// Needs is what an app would like to be allowed. The person decides.
type Needs struct {
	Commands    string            `json:"commands,omitempty"`
	CommandsFor map[string]string `json:"commandsFor,omitempty"`
	Daily       int               `json:"daily,omitempty"`
	Folders     []keep.Folder     `json:"folders,omitempty"`
	Web         bool              `json:"web,omitempty"`
	Choose      bool              `json:"choose,omitempty"` // It would like to choose the AI and model for each question itself.
	AIs         []string          `json:"ais,omitempty"`    // The AIs it would like to choose from.
}

// State is how a line is, for the page.
type State struct {
	On      bool      `json:"on"`
	Next    time.Time `json:"next"` // When it is tried again, while it is down.
	Since   time.Time `json:"since"`
	Trouble string    `json:"trouble,omitempty"`
}

// Waiting is a site that was given its code and waits for the person's yes.
type Waiting struct {
	About   string
	Account string
	App     string
	Needs   Needs
	Site    string
	answer  chan bool
	done    chan error
	conn    *ws.Conn
}

const (
	first   = 1 * time.Second
	slowest = 60 * time.Second
)

// Lines are all of them.
type Lines struct {
	d     *desk.Desk
	k     *keep.Keeper
	mu    sync.Mutex
	state map[string]State
	stop  map[string]context.CancelFunc
	soon  map[string]chan struct{} // Tells a line that waits to try now.
	all   context.Context
}

func New(ctx context.Context, k *keep.Keeper, d *desk.Desk) *Lines {
	return &Lines{all: ctx, d: d, k: k, state: map[string]State{}, stop: map[string]context.CancelFunc{}, soon: map[string]chan struct{}{}}
}

// Door makes the address of a site's door out of what a person or a link gives. Only https is dialled, but for a site under
// development on this very computer.
func Door(site string) (string, error) {
	if !strings.Contains(site, "://") {
		site = "https://" + site
	}
	u, err := url.Parse(site)
	if err != nil || u.Hostname() == "" || u.User != nil || u.Fragment != "" {
		return "", errors.New("site_address")
	}
	own := u.Hostname() == "localhost" || strings.HasSuffix(u.Hostname(), ".localhost")
	if ip := net.ParseIP(u.Hostname()); ip != nil {
		if own = ip.IsLoopback(); !own {
			return "", errors.New("site_address")
		}
	}
	switch u.Scheme {
	case "https", "wss":
		u.Scheme = "wss"
	case "http", "ws":
		if !own {
			return "", errors.New("site_insecure")
		}
		u.Scheme = "ws"
	default:
		return "", errors.New("site_address")
	}
	if !own && !strings.Contains(u.Hostname(), ".") {
		return "", errors.New("site_address")
	}
	if u.Path == "" || u.Path == "/" {
		u.Path = "/owl"
	}
	u.RawQuery = ""
	return u.String(), nil
}

func dial(ctx context.Context, door string) (*ws.Conn, error) {
	ctx, end := context.WithTimeout(ctx, 30*time.Second)
	defer end()
	return ws.Dial(ctx, door, http.Header{"User-Agent": {keep.Name + "/" + keep.Version}})
}

// Wire is what a line runs over: a WebSocket to a site, or a direct line to a phone.
type Wire interface {
	Send([]byte) error
	Read() ([]byte, error)
	Close(code int, why string)
}

func say(c Wire, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return c.Send(b)
}

func hear(c Wire) (Message, json.RawMessage, error) {
	b, err := c.Read()
	if err != nil {
		return Message{}, nil, err
	}
	// The ai of a status is the list of AIs; the ai of a question is the one AI named. Hearing a question
	// as a status must not fail on that: the question is read again from the raw words by whoever serves it.
	var heard struct {
		Message
		AI json.RawMessage `json:"ai,omitempty"`
	}
	if err := json.Unmarshal(b, &heard); err != nil {
		return Message{}, nil, errOdd
	}
	m := heard.Message
	_ = json.Unmarshal(heard.AI, &m.AI) // A named AI is not a list; that is the question's business, not an error.
	return m, b, nil
}

// Knock takes a one-time code to a site and hears whose account it is for. Nothing is linked yet.
func (l *Lines) Knock(ctx context.Context, site, code string) (*Waiting, error) {
	door, err := Door(site)
	if err != nil {
		return nil, err
	}
	c, err := dial(ctx, door)
	if err != nil {
		var r ws.Refused
		if errors.As(err, &r) {
			l.k.Debug().Log("pairing_site", "stage", "knock", "site", door, "code", "site_no_door")
			return nil, errors.New("site_no_door")
		}
		l.k.Debug().Log("pairing_site", "stage", "knock", "site", door, "code", "site_unreachable", "error", err.Error())
		return nil, errors.New("site_unreachable")
	}
	l.k.Debug().Log("pairing_site", "stage", "knock", "site", door)
	if err := say(c, map[string]any{"type": "hello", "protocol": keep.Protocol, "version": keep.Version, "code": code}); err != nil {
		return nil, errors.New("site_unreachable")
	}
	m, _, err := hear(c)
	switch {
	case err != nil:
		return nil, errors.New("site_odd")
	case m.Type == "refused":
		c.Close(1000, "")
		return nil, errors.New("site_code")
	case m.Type != "who" || m.App == "" || m.Account == "":
		c.Close(1002, "expected who")
		return nil, errors.New("site_odd")
	}
	l.k.Debug().Log("pairing_site", "stage", "waiting", "site", door, "app_name", line(m.App, 60))
	w := &Waiting{About: line(m.About, 200), Account: line(m.Account, 200), App: line(m.App, 60), Site: door, answer: make(chan bool, 1), conn: c, done: make(chan error, 1)}
	if m.Needs != nil {
		// A site may ask for the web and for a number a day. Folders and commands it cannot even ask for.
		w.Needs = Needs{Daily: m.Needs.Daily, Web: m.Needs.Web, Choose: m.Needs.Choose, AIs: m.Needs.AIs}
	}
	return w, nil
}

// line makes a stranger's words fit to be shown: on one line, without what hides or turns text round.
func line(s string, most int) string {
	s = strings.Map(func(r rune) rune {
		switch {
		case r < 32 || r == 127 || r >= 0x200b && r <= 0x200f || r >= 0x202a && r <= 0x202e || r >= 0x2066 && r <= 0x2069 || r == 0xfeff:
			return ' '
		}
		return r
	}, s)
	return keep.Clip(strings.Join(strings.Fields(s), " "), most)
}

// Line is `line` for the other doors.
func Line(s string, most int) string { return line(s, most) }

// Say and Hear are for what is said before Serve.
func Say(c Wire, v any) error { return say(c, v) }

func Hear(c Wire) (Message, json.RawMessage, error) { return hear(c) }

// No turns a site away.
func (w *Waiting) No() {
	_ = say(w.conn, map[string]any{"type": "no"})
	w.conn.Close(1000, "the person said no")
}

// Yes links the site: only now is it told which computer this is, and only now does it give what we come back with.
func (l *Lines) Yes(w *Waiting, rights keep.Rights) (keep.App, error) {
	defer w.conn.Close(1000, "")
	computer, _ := os.Hostname()
	if err := say(w.conn, map[string]any{"type": "agree", "computer": computer}); err != nil {
		return keep.App{}, errors.New("site_unreachable")
	}
	m, _, err := hear(w.conn)
	if err != nil || m.Type != "linked" || len(m.Token) < 16 || len(m.Token) > 500 {
		return keep.App{}, errors.New("site_odd")
	}
	rights.Folders, rights.Commands, rights.CommandsFor = nil, keep.CommandsNo, nil
	a, _, err := l.k.Add(keep.App{About: w.About, Account: w.Account, Kind: keep.Site, Name: w.App, Rights: rights, Secret: m.Token, Site: w.Site})
	if err != nil {
		return keep.App{}, err
	}
	l.k.Debug().Log("pairing_site", "stage", "linked", "app", a.ID, "site", w.Site)
	l.Open(a.ID)
	return a, nil
}

// OpenAll opens a line to every site.
func (l *Lines) OpenAll() {
	for _, a := range l.k.Apps() {
		if a.Kind == keep.Site {
			l.Open(a.ID)
		}
	}
}

// Open keeps a line open until it is closed here or cut there.
func (l *Lines) Open(id string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.stop[id] != nil {
		return
	}
	ctx, stop := context.WithCancel(l.all)
	l.stop[id], l.soon[id] = stop, make(chan struct{}, 1)
	go l.keep(ctx, id)
}

// Close hangs up. The site is told that this is for good.
func (l *Lines) Close(id string) {
	l.mu.Lock()
	stop := l.stop[id]
	delete(l.stop, id)
	delete(l.state, id)
	delete(l.soon, id)
	l.mu.Unlock()
	if stop != nil {
		stop()
	}
}

// Again tries a line that is down now, and not only when its turn comes.
func (l *Lines) Again(id string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	select {
	case l.soon[id] <- struct{}{}:
	default:
	}
}

func (l *Lines) State(id string) State {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.state[id]
}

func (l *Lines) set(ctx context.Context, id string, s State) {
	if ctx.Err() != nil {
		return
	}
	l.mu.Lock()
	s.Since = time.Now()
	l.state[id] = s
	l.mu.Unlock()
	l.d.Changed()
}

var (
	errGone = errors.New("site_cut")
	errOdd  = errors.New("site_odd")
)

// Gone tells whether a line ended because the other side ended the connection for good.
func Gone(err error) bool { return errors.Is(err, errGone) }

func (l *Lines) keep(ctx context.Context, id string) {
	l.mu.Lock()
	soon := l.soon[id]
	l.mu.Unlock()
	wait := first
	for ctx.Err() == nil {
		began := time.Now()
		err := l.talk(ctx, id)
		if ctx.Err() != nil {
			return
		}
		if errors.Is(err, errGone) {
			// Cut at the site. It stays on the page until the person has seen it, but nothing is tried any more.
			_ = l.k.Change(id, func(a *keep.App) { a.Secret = "" })
			l.d.StopApp(id)
			l.k.Debug().Log("line_cut", "app", id, "via", keep.Site)
			l.set(ctx, id, State{Trouble: "site_cut"})
			return
		}
		if time.Since(began) > time.Minute {
			wait = first
		}
		// Not all at the same moment when a site comes back.
		pause := time.Duration(float64(wait) * (0.5 + rand.Float64()))
		l.k.Debug().Log("line_down", "app", id, "via", keep.Site, "code", reason(err), "retry_in_ms", pause.Milliseconds(), "stood_ms", time.Since(began).Milliseconds())
		l.set(ctx, id, State{Next: time.Now().Add(pause), Trouble: reason(err)})
		select {
		case <-time.After(pause):
		case <-soon:
			l.set(ctx, id, State{})
		case <-ctx.Done():
		}
		wait = min(slowest, wait*2)
	}
}

func reason(err error) string {
	var r ws.Refused
	var c ws.Closed
	switch {
	case err == nil:
		return "site_closed"
	case errors.As(err, &r):
		return "site_no_door"
	case errors.As(err, &c):
		return "site_closed"
	}
	return "site_unreachable"
}

// talk is one line from beginning to end.
func (l *Lines) talk(ctx context.Context, id string) error {
	a, ok := l.k.App(id)
	if !ok || a.Secret == "" {
		return errGone
	}
	began := time.Now()
	c, err := dial(ctx, a.Site)
	if err != nil {
		l.k.Debug().Log("line_dial", "app", id, "via", keep.Site, "site", a.Site, "ms", time.Since(began).Milliseconds(), "error", err.Error())
		return err
	}
	l.k.Debug().Log("line_dial", "app", id, "via", keep.Site, "site", a.Site, "ms", time.Since(began).Milliseconds())
	w := Logged(c, l.k.Debug(), id, keep.Site)
	over, end := context.WithCancel(ctx)
	defer end()
	go func() {
		<-over.Done()
		if _, still := l.k.App(id); !still {
			_ = say(w, map[string]any{"type": "bye"})
		}
		c.Close(1000, "")
	}()
	if err := say(w, map[string]any{"type": "hello", "protocol": keep.Protocol, "version": keep.Version, "token": a.Secret}); err != nil {
		return err
	}
	m, _, err := hear(w)
	if err != nil {
		return err
	}
	if m.Type == "refused" {
		return errGone
	}
	if m.Type != "welcome" {
		c.Close(1002, "expected welcome")
		return errors.New("site_odd")
	}
	// Green from here on: the site itself has answered, over the whole way.
	l.k.Debug().Log("line_open", "app", id, "via", keep.Site, "ms", time.Since(began).Milliseconds())
	l.set(ctx, id, State{On: true})
	return l.Serve(over, w, id)
}

// Serve answers what an app asks over a line, until the line ends.
func (l *Lines) Serve(ctx context.Context, c Wire, id string) error {
	via := keep.Site
	if a, ok := l.k.App(id); ok && a.Kind != "" {
		via = a.Kind
	}
	lw, _ := Logged(c, l.k.Debug(), id, via).(*logged)
	lw.app, lw.via = id, via
	l.k.Debug().Log("line_serve", "app", id, "via", via)
	defer func() { l.k.Debug().Log("line_close", lw.summary()...) }()
	c = lw
	over, end := context.WithCancel(ctx)
	defer end()
	go l.tell(over, c, id)
	w := work{on: map[string]*context.CancelFunc{}}
	for {
		m, raw, err := hear(c)
		if errors.Is(err, errOdd) {
			// Not a word of the protocol. The site may be newer, or broken; its other questions go on.
			// Noted, though: a question eaten here in silence looks exactly like one that was never sent.
			l.k.Debug().Log("message_odd", "app", id, "via", via)
			continue
		}
		if err != nil {
			return err
		}
		switch m.Type {
		case "ask":
			// Noted and answered at once, before anything is checked or looked up: a question that waits
			// in silence looks lost, and one that vanishes must leave a line saying where it was last seen.
			l.k.Debug().Log("ask_seen", "app", id, "via", via, "id", m.ID, "bytes", len(raw))
			if m.ID != "" {
				_ = say(c, desk.Event{Type: "waiting", What: "received", ID: m.ID})
			}
			var q desk.Question
			if err := json.Unmarshal(raw, &q); err != nil || q.ID == "" {
				why := "ask needs an id and text"
				if err != nil {
					why = keep.Clip(err.Error(), 300)
				}
				e := desk.Say(desk.BadRequest, why)
				e.ID = m.ID
				_ = say(c, e)
				continue
			}
			now, ok := l.k.App(id)
			if !ok {
				return errGone
			}
			// One that is asked again while it is being answered is answered from where the site says, once.
			it, done, ok := w.begin(over, "ask "+q.ID)
			if !ok {
				e := desk.Say(desk.Busy, "")
				e.ID = q.ID
				_ = say(c, e)
				continue
			}
			go func() { defer done(); l.answer(it, c, now, q) }()
		case "soon":
			var q desk.Question
			if now, ok := l.k.App(id); ok && json.Unmarshal(raw, &q) == nil {
				l.d.Soon(now, q)
			}
		case "stop":
			if _, done, ok := w.begin(over, "stop "+m.ID); ok {
				go func() { defer done(); l.d.Stop(id, m.ID) }()
			}
		case "forget":
			_ = l.k.DropTalk(id, m.ID)
		case "ping":
			_ = say(c, map[string]any{"type": "pong"})
		case "bye":
			return errGone
		}
	}
}

// work is what goes on for one site at a time, held to a number: a site that sends the same thing a thousand times is served once.
type work struct {
	mu sync.Mutex
	on map[string]*context.CancelFunc
	n  int
}

const workMost = 100

func (w *work) begin(ctx context.Context, name string) (context.Context, func(), bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.n >= workMost {
		return nil, nil, false
	}
	if before := w.on[name]; before != nil {
		(*before)()
	}
	it, end := context.WithCancel(ctx)
	w.on[name], w.n = &end, w.n+1
	return it, func() {
		end()
		w.mu.Lock()
		defer w.mu.Unlock()
		w.n--
		if w.on[name] == &end {
			delete(w.on, name)
		}
	}, true
}

// foreign takes out of an event what only the person should read: the AI's own words may name their account, their address or their plan.
func foreign(e desk.Event) desk.Event {
	switch {
	case e.Type == "moving", e.Type == "error" && e.Code != desk.BadRequest && e.Code != desk.NotAllowed && e.Code != desk.Unknown && e.Code != ai.Cannot:
		e.Said = ""
	}
	return e
}

// answer sends what happens to a question as it happens. When the line breaks the question goes on; asked again with the same id,
// the site gets what it has not seen.
func (l *Lines) answer(ctx context.Context, c Wire, a keep.App, q desk.Question) {
	r, bad := l.d.Ask(a, q)
	if bad != nil {
		_ = say(c, foreign(*bad))
		return
	}
	n := q.Seen
	for {
		got := r.After(ctx, n)
		if got == nil {
			return
		}
		for _, e := range got {
			if say(c, foreign(e)) != nil {
				return
			}
			n = e.N
		}
	}
}

// tell keeps the site informed of what it can ask for.
func (l *Lines) tell(ctx context.Context, c Wire, id string) {
	last := ""
	for {
		_, more := l.d.Rev()
		a, ok := l.k.App(id)
		if !ok {
			return
		}
		m := Message{Type: "status", AI: l.d.Shelf.For(a), Left: max(0, a.Rights.Most-a.UsedToday()), Paused: a.Paused || l.k.Settings().Paused}
		for _, one := range m.AI {
			m.Ready = m.Ready || one.Ready && !m.Paused
		}
		if b, _ := json.Marshal(m); string(b) != last {
			if c.Send(b) != nil {
				return
			}
			choose := []string{}
			for _, one := range m.AI {
				if one.Choose {
					choose = append(choose, one.ID)
				}
			}
			l.k.Debug().Log("status", "via", a.Kind, "app", a.ID, "app_name", a.Name, "ais", len(m.AI), "choose", strings.Join(choose, ","), "ready", m.Ready, "paused", m.Paused)
			last = string(b)
		}
		select {
		case <-more:
			// Many small changes make one message.
			select {
			case <-time.After(300 * time.Millisecond):
			case <-ctx.Done():
				return
			}
		case <-ctx.Done():
			return
		}
	}
}
