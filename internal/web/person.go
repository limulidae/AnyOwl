package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/limulidae/AnyOwl/internal/ai"
	"github.com/limulidae/AnyOwl/internal/boot"
	"github.com/limulidae/AnyOwl/internal/debuglog"
	"github.com/limulidae/AnyOwl/internal/desk"
	"github.com/limulidae/AnyOwl/internal/keep"
	"github.com/limulidae/AnyOwl/internal/line"
	"github.com/limulidae/AnyOwl/internal/tray"
)

// page is what the person's own page asks for. Every call but the static files and `enter` needs the key that `enter` gave.
func (s *Server) page(m *http.ServeMux) {
	mine := func(f func(http.ResponseWriter, *http.Request)) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" || !s.person(r) {
				give(w, http.StatusUnauthorized, map[string]any{"code": "person"})
				return
			}
			s.mu.Lock()
			s.seen = time.Now()
			s.mu.Unlock()
			f(w, r)
		}
	}
	m.HandleFunc("GET /", s.static)
	m.HandleFunc("POST /ui/enter", s.enter)
	m.HandleFunc("POST /command/ticket", func(w http.ResponseWriter, r *http.Request) {
		if !s.command(r) {
			http.Error(w, "no", http.StatusForbidden)
			return
		}
		var in struct{ Site, Code string }
		_ = read(w, r, 4<<10, &in)
		give(w, 200, map[string]any{"ticket": s.Ticket(in.Site, in.Code)})
	})
	m.HandleFunc("POST /command/knock", func(w http.ResponseWriter, r *http.Request) {
		if !s.command(r) {
			http.Error(w, "no", http.StatusForbidden)
			return
		}
		s.knock(w, r)
	})
	m.HandleFunc("GET /command/status", func(w http.ResponseWriter, r *http.Request) {
		if !s.command(r) {
			http.Error(w, "no", http.StatusForbidden)
			return
		}
		// Just after a start it is still finding out what there is.
		for range 40 {
			if s.d.Shelf.AllLooked() || r.Context().Err() != nil {
				break
			}
			time.Sleep(100 * time.Millisecond)
		}
		give(w, 200, s.everything())
	})
	m.HandleFunc("POST /command/check/{ai}", func(w http.ResponseWriter, r *http.Request) {
		if !s.command(r) {
			http.Error(w, "no", http.StatusForbidden)
			return
		}
		id := r.PathValue("ai")
		if len(s.d.Shelf.Specs(id)) == 0 {
			give(w, 404, map[string]any{"code": "ai_unknown"})
			return
		}
		s.d.Shelf.Look(r.Context(), id)
		st := s.d.Shelf.State(id)
		give(w, 200, map[string]any{"adapter": st.Adapter, "fit": st.Fit, "version": st.Version, "checked": s.d.Check(r.Context(), id)})
	})
	m.HandleFunc("POST /command/stop", func(w http.ResponseWriter, r *http.Request) {
		if !s.command(r) {
			http.Error(w, "no", http.StatusForbidden)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		go s.quit()
	})
	// A browser that is not known came with a site's link. The page is opened for the person instead, in a browser that is let in.
	m.HandleFunc("POST /ui/show", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Site, Code string }
		if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" || read(w, r, 4<<10, &in) != nil {
			give(w, http.StatusForbidden, map[string]any{"code": "person"})
			return
		}
		more := ""
		if in.Site != "" && in.Code != "" {
			more = "&site=" + url.QueryEscape(in.Site) + "&code=" + url.QueryEscape(in.Code)
		}
		if !s.show(more) {
			bad(w, "no_screen")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	m.HandleFunc("GET /ui/state", mine(s.state))
	m.HandleFunc("GET /ui/log", mine(func(w http.ResponseWriter, _ *http.Request) { give(w, 200, s.k.Log(200)) }))
	m.HandleFunc("GET /ui/debug-log", mine(s.debugLog))
	m.HandleFunc("DELETE /ui/log", mine(func(w http.ResponseWriter, _ *http.Request) {
		s.k.ClearLog()
		s.d.Changed()
		w.WriteHeader(http.StatusNoContent)
	}))
	m.HandleFunc("GET /ui/usage", mine(func(w http.ResponseWriter, _ *http.Request) { give(w, 200, s.usage()) }))
	m.HandleFunc("DELETE /ui/usage", mine(func(w http.ResponseWriter, _ *http.Request) {
		s.k.ClearUsage()
		s.d.Changed()
		w.WriteHeader(http.StatusNoContent)
	}))
	m.HandleFunc("POST /ui/knock", mine(s.knock))
	m.HandleFunc("POST /ui/look", mine(func(w http.ResponseWriter, _ *http.Request) {
		go s.d.Shelf.LookAll(context.Background())
		w.WriteHeader(http.StatusNoContent)
	}))
	m.HandleFunc("POST /ui/apps/{id}/again", mine(func(w http.ResponseWriter, r *http.Request) {
		s.l.Again(r.PathValue("id"))
		w.WriteHeader(http.StatusNoContent)
	}))
	m.HandleFunc("POST /ui/links/{id}", mine(s.answerLink))
	m.HandleFunc("POST /ui/apps", mine(s.newKey))
	m.HandleFunc("PATCH /ui/apps/{id}", mine(s.changeApp))
	m.HandleFunc("DELETE /ui/apps/{id}", mine(func(w http.ResponseWriter, r *http.Request) {
		if s.cut(r.PathValue("id")) != nil {
			bad(w, "disk")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	m.HandleFunc("POST /ui/wishes/{id}", mine(func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Yes, All bool }
		if err := read(w, r, 1<<10, &in); err != nil {
			bad(w, "request")
			return
		}
		if !s.d.Answer(r.PathValue("id"), in.Yes, in.All) {
			give(w, 404, map[string]any{"code": "wish_over"})
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	m.HandleFunc("POST /ui/stop", mine(func(w http.ResponseWriter, r *http.Request) {
		var in struct{ App, ID string }
		if err := read(w, r, 1<<10, &in); err != nil {
			bad(w, "request")
			return
		}
		if in.ID != "" {
			s.d.Stop(in.App, in.ID)
		} else {
			s.d.StopApp(in.App)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	m.HandleFunc("PATCH /ui/settings", mine(s.settings))
	m.HandleFunc("POST /ui/search", mine(s.letSearch))
	m.HandleFunc("POST /ui/adapters", mine(func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Back bool }
		if err := read(w, r, 1<<10, &in); err != nil {
			bad(w, "request")
			return
		}
		is := true
		var err error
		if in.Back {
			err = s.Newer.Back()
		} else {
			is, err = s.Newer.Fetch(r.Context())
		}
		owl := false
		if !in.Back {
			owl = s.fetchNews(r.Context())
		}
		if err != nil && !owl {
			give(w, 502, map[string]any{"code": "adapters", "words": err.Error()})
			return
		}
		if is && err == nil {
			s.UseAdapters(context.Background())
		}
		give(w, 200, map[string]any{"new": is, "owl": s.renewal() != nil})
	}))
	s.phonePage(m, mine)
	m.HandleFunc("POST /ui/renew", mine(s.renew))
	m.HandleFunc("POST /ui/install/look", mine(s.lookApp))
	m.HandleFunc("POST /ui/install", mine(s.installApp))
	m.HandleFunc("POST /ui/installed/{id}/open", mine(s.openApp))
	m.HandleFunc("DELETE /ui/installed/{id}", mine(s.removeInstalled))
	m.HandleFunc("POST /ui/samples/retry", mine(s.retrySamples))
	m.HandleFunc("DELETE /ui/samples/{name}", mine(s.dropSample))
	m.HandleFunc("DELETE /ui/browsers", mine(func(w http.ResponseWriter, r *http.Request) {
		// All but the one that asks.
		if keep.WriteFile(filepath.Join(s.k.Dir, "browsers"), []byte(digest(r.Header.Get(pageKey)))) != nil {
			bad(w, "disk")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	m.HandleFunc("PATCH /ui/ai/{id}", mine(s.changeAI))
	m.HandleFunc("POST /ui/ai/{id}/look", mine(func(w http.ResponseWriter, r *http.Request) {
		s.d.Shelf.Look(r.Context(), r.PathValue("id"))
		go s.d.Shelf.AskAccount(context.WithoutCancel(r.Context()), r.PathValue("id"), true)
		s.d.Shelf.AskNewest(r.Context(), r.PathValue("id"), true)
		w.WriteHeader(http.StatusNoContent)
	}))
	m.HandleFunc("POST /ui/leave", mine(func(w http.ResponseWriter, r *http.Request) {
		var in struct{ All bool }
		if read(w, r, 1<<10, &in) != nil {
			return
		}
		w.WriteHeader(http.StatusNoContent)
		go s.Leave(in.All)
	}))
	m.HandleFunc("POST /ui/folder", mine(s.chooseFolder))
	m.HandleFunc("POST /ui/ai/{id}/setup", mine(s.setUp))
	m.HandleFunc("DELETE /ui/ai/{id}/setup", mine(s.setUpEnd))
	m.HandleFunc("POST /ui/ai/{id}/terminal", mine(s.window))
	m.HandleFunc("POST /ui/ai/{id}/try", mine(s.try))
}

// Seen tells whether the person has the page open: it asks for news at least twice a minute.
func (s *Server) Seen() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return time.Since(s.seen) < 30*time.Second
}

// DropSmallTalk takes away the small chat that came with AnyOwl until 0.1.1: its connection, and the file by which it knew it. Another app
// of that name has a secret that is not in the file, and stays.
func (s *Server) DropSmallTalk() {
	file := filepath.Join(s.k.Dir, "demo.json")
	b, _ := os.ReadFile(file)
	var gave map[string]string
	_ = json.Unmarshal(b, &gave)
	for _, a := range s.k.Apps() {
		if a.Kind == keep.Site && strings.HasPrefix(a.Site, "ws://127.0.0.1:") && (gave[digest(a.Secret)] != "" || a.About == "A small chat that comes with AnyOwl. It runs on this computer.") {
			_ = s.cut(a.ID)
		}
	}
	_ = os.Remove(file)
}

// UseAdapters puts those in use that are there now.
func (s *Server) UseAdapters(ctx context.Context) {
	specs, _ := s.Newer.Now()
	s.d.Shelf.Replace(specs)
	go s.d.Shelf.LookAll(ctx)
}

func bad(w http.ResponseWriter, code string) { give(w, 400, map[string]any{"code": code}) }

// AppView is an app as the page shows it.
type AppView struct {
	keep.App
	Last   time.Time   `json:"last"`
	Line   *line.State `json:"line,omitempty"`
	Open   string      `json:"open,omitempty"` // Of a program on this computer: "open", "closed", or nothing where AnyOwl cannot know.
	Sample bool        `json:"sample,omitempty"`
	Today  int         `json:"today"`
	Tokens int64       `json:"tokensToday"`
}

// AIView is an AI as the page shows it.
type AIView struct {
	Address  string     `json:"address,omitempty"`
	Can      ai.Can     `json:"can"`
	Company  string     `json:"company"`
	HasKey   bool       `json:"hasKey"`
	ID       string     `json:"id"`
	Install  string     `json:"install,omitempty"`
	KeyPage  string     `json:"keyPage,omitempty"`
	Model    string     `json:"model"`
	Effort   string     `json:"effort,omitempty"`
	Efforts  []string   `json:"efforts,omitempty"` // The efforts this AI itself offers.
	Place    string     `json:"place,omitempty"`
	Looking  bool       `json:"looking"`
	Looked   bool       `json:"looked"`
	Name     string     `json:"name"`
	Program  string     `json:"program"` // What does it here, where the person knows it by another name.
	Off      bool       `json:"off"`
	Official string     `json:"official"`
	Plans    []ai.Plan  `json:"plans"`
	Money    []ai.Money `json:"money"`
	Silent   bool       `json:"silent,omitempty"` // It was asked how much is used, and did not say.
	Mute     bool       `json:"mute,omitempty"`   // It has no way to say it.
	Whole    string     `json:"whole,omitempty"`  // Where its answers come whole and not word by word: "always" or in a "folder".
	Together bool       `json:"together,omitempty"`
	Measured time.Time  `json:"measured"`
	Tells    Tells      `json:"tells"`
	Ready    bool       `json:"ready"`
	Reads    bool       `json:"reads,omitempty"` // Its sandbox keeps commands from changing things, not from reading them.
	Plan     string     `json:"plan,omitempty"`
	Account  ai.Account `json:"account"`
	Manage   string     `json:"manage,omitempty"`
	Setup    *Setup     `json:"setup,omitempty"` // What was begun on the page to get it ready.
	Asks     []string   `json:"asks,omitempty"`  // What it asks about in a terminal, so that it needs a window.
	SignIn   string     `json:"signIn,omitempty"`
	Newer    desk.Newer `json:"newer"`
	Update   string     `json:"update,omitempty"` // The command, for those who want to see it.
	UpdateBy string     `json:"updateBy,omitempty"`
	Direct   bool       `json:"direct,omitempty"` // It never answers in place of another.
	Search   *Searches  `json:"search,omitempty"` // How it searches the web, where the person has something to do with that.
	Searches bool       `json:"searches"`         // Whether it does now, for an app that may.
	State    ai.State   `json:"state"`
	Terms    ai.Terms   `json:"terms"`
	Way      string     `json:"way"`
}

// Searches is what a search costs beside the answer, and whether the person allowed that; or which other company searches.
type Searches struct {
	About bool    `json:"about,omitempty"`
	Costs float64 `json:"costs,omitempty"` // US dollars for a thousand.
	On    bool    `json:"on"`
	By    string  `json:"by,omitempty"` // Another company that searches.
	URL   string  `json:"url,omitempty"`
}

// Tells is which of its own limits an AI speaks of; one that says nothing cannot be held to a share.
type Tells struct {
	Plan   bool `json:"plan"`
	Tokens bool `json:"tokens"`
}

func (s *Server) everything() map[string]any {
	apps := []AppView{}
	installed, open := s.opened()
	for _, a := range s.k.Apps() {
		v := AppView{App: a, Open: open[a.ID], Today: a.UsedToday(), Tokens: a.TokensToday(),
			Sample: a.Kind == keep.Local && isSample(a.Name) && slices.Contains(s.wantedSamples(), a.Name)}
		v.Last = s.k.Last(a.ID)
		v.Token, v.Secret = "", ""
		if v.Rights.Commands == "" {
			v.Rights.Commands = keep.CommandsNo
		}
		if a.Kind == keep.Site {
			st := s.l.State(a.ID)
			v.Line = &st
		}
		if a.Kind == keep.Phone && s.phones != nil {
			st := s.phones.State(a)
			v.Line = &st
		}
		apps = append(apps, v)
	}
	ais := []AIView{}
	for _, id := range s.d.Shelf.IDs() {
		specs, st, set := s.d.Shelf.Specs(id), s.d.Shelf.State(id), s.k.AI(id)
		if len(specs) == 0 {
			continue
		}
		spec := specs[0]
		for _, one := range specs {
			if one.Since() == st.Adapter {
				spec = one
			}
		}
		v := AIView{Effort: set.Effort, Efforts: spec.Efforts, Address: set.Address, Can: spec.Can, Direct: spec.Direct, Company: spec.Company, HasKey: s.k.Key(id) != "", ID: id, Install: spec.Install[ai.System()], KeyPage: spec.KeyPage, Model: set.Model, Place: spec.Place, Looked: s.d.Shelf.Looked(id), Name: s.d.Shelf.Name(id), Program: spec.Name, Off: set.Off, Official: spec.Official, Ready: s.d.Shelf.Ready(id), State: st, Terms: spec.Terms, Way: spec.Way}
		if v.Address == "" {
			v.Address = spec.Address
		}
		if !spec.Flows(false) || st.Whole != nil {
			v.Whole = "always"
		} else if spec.Can.Folders && !spec.Flows(true) {
			v.Whole = "folder"
		}
		if spec.Program != nil {
			v.Reads = spec.Program.Box[ai.System()].Reads
		}
		v.Searches = s.d.Shelf.Searches(id)
		if q := spec.Search; q != nil {
			v.Search = &Searches{About: q.About, Costs: q.Costs, By: q.Service, On: set.Search, URL: q.URL}
		}
		v.SignIn, _ = s.d.Shelf.SignIn(id)
		v.Asks, v.Plan, v.Setup = spec.Asks, spec.Plan, s.setups.said(id, st)
		v.Account, v.Manage = s.d.Shelf.Account(id), spec.Manage
		if up, by := s.d.Shelf.Updater(id); up != nil {
			v.Update, v.UpdateBy, v.Newer = strings.Join(up, " "), by, s.d.Shelf.Newer(id)
		}
		v.Plans, v.Money, v.Measured, v.Silent = s.d.Shelf.Plans(id), s.d.Shelf.Money(id), s.d.Shelf.Measured(id), s.d.Shelf.Silent(id)
		v.Mute, v.Together = len(spec.Usage) == 0, spec.Together
		_, v.Tells.Tokens = spec.Tells()
		v.Tells.Plan, v.Looking = s.d.Shelf.Tells(id), s.d.Shelf.Looking(id)
		ais = append(ais, v)
	}
	links := []Link{}
	s.mu.Lock()
	for _, l := range s.links {
		l.Same = ""
		if l.More == "" {
			for _, a := range apps {
				if a.Kind == l.Kind && a.Name == l.App && a.Site == l.Site && a.Account == l.Account {
					l.Same = a.ID
				}
			}
		}
		if l.answer == "" && time.Since(l.At) < linkWaits && !l.left(2*time.Minute) {
			links = append(links, *l)
		}
	}
	s.mu.Unlock()
	slices.SortFunc(links, func(a, b Link) int { return a.At.Compare(b.At) })
	_, newer := s.Newer.Now()
	return map[string]any{
		"adapters": newer, "ai": ais, "apps": apps, "day": keep.Today(), "ended": s.d.Answered(), "going": s.d.Going(), "installed": installed, "installing": s.installs.show(), "samples": s.sampleViews(), "store": boot.Way() == boot.ByStore, "links": links, "owl": tray.Place(), "mended": s.k.Mended, "name": keep.Name, "port": s.port, "renew": s.renewal(), "renewed": s.renewed(), "settings": s.k.Settings(),
		"debugLog": map[string]any{"path": s.k.Debug().Path(), "bytes": s.k.Debug().Size()},
		"screen":   boot.HasScreen(), "system": ai.System(), "version": keep.Version, "new": s.new, "newest": s.isNewest(), "managed": boot.Manager(), "phone": s.phoneView(), "wishes": s.d.Wishes(),
	}
}

// TookView is what an app took, as the page shows it.
type TookView struct {
	keep.Took
	Called string `json:"called,omitempty"` // The model, as people call it.
}

// usage is what was counted: numbers, by day, app, AI and model.
func (s *Server) usage() map[string]any {
	since, took, by := s.k.Usage()
	out := make([]TookView, 0, len(took))
	for _, t := range took {
		v := TookView{Took: t}
		if specs := s.d.Shelf.Specs(t.AI); t.Model != "" && len(specs) > 0 {
			v.Called = s.d.Shelf.State(t.AI).CalledBy(specs[0], t.Model)
		}
		out = append(out, v)
	}
	return map[string]any{"by": by, "day": keep.Today(), "days": keep.UsageDays, "since": since, "took": out}
}

// state answers at once when the page is behind, and otherwise when something changes.
func (s *Server) state(w http.ResponseWriter, r *http.Request) {
	seen, _ := strconv.Atoi(r.URL.Query().Get("rev"))
	rev, more := s.d.Rev()
	if seen == rev {
		select {
		case <-more:
			time.Sleep(60 * time.Millisecond) // Changes come in groups.
		case <-time.After(25 * time.Second):
		case <-r.Context().Done():
			return
		}
		rev, _ = s.d.Rev()
	}
	out := s.everything()
	out["rev"] = rev
	give(w, 200, out)
}

func (s *Server) knock(w http.ResponseWriter, r *http.Request) {
	var in struct{ Site, Code string }
	if err := read(w, r, 4<<10, &in); err != nil {
		bad(w, "request")
		return
	}
	id, code := s.arrive(r.Context(), in.Site, in.Code)
	if code != "" {
		bad(w, code)
		return
	}
	give(w, 200, map[string]any{"id": id})
}

// arrive takes a code to a website, and puts what it asks for before the person.
func (s *Server) arrive(ctx context.Context, site, code string) (id, wrong string) {
	wait, err := s.l.Knock(ctx, site, code)
	if err != nil {
		return "", err.Error()
	}
	k := &Link{About: wait.About, Account: wait.Account, App: wait.App, Kind: keep.Site, Needs: wait.Needs, Site: wait.Site, wait: wait}
	k.Check = strings.ToUpper(string([]rune(code + "    ")[:4]))
	if !s.addLink(k) {
		wait.No()
		return "", "links_many"
	}
	return k.ID, ""
}

// rightsFrom holds what the page sends to what there is.
func (s *Server) rightsFrom(in keep.Rights, kind string) (keep.Rights, string) {
	if !slices.Contains(keep.Commands, in.Commands) {
		in.Commands = keep.CommandsNo
	}
	in.Most, in.Share, in.Tokens = max(1, min(mostDaily, in.Most)), max(0, min(100, in.Share)), max(0, in.Tokens)
	if in.Share == 100 {
		in.Share = 0
	}
	folders := []keep.Folder{}
	for _, f := range in.Folders {
		real, err := s.k.CheckFolder(f.Path)
		if err != nil {
			return in, err.Error()
		}
		folders = append(folders, keep.Folder{Path: real, Write: f.Write})
	}
	in.Folders = folders
	for id, way := range in.CommandsFor {
		if len(s.d.Shelf.Specs(id)) == 0 || !slices.Contains(keep.Commands, way) || way == in.Commands {
			delete(in.CommandsFor, id)
		}
	}
	if kind != keep.Local {
		in.Commands, in.CommandsFor = keep.CommandsNo, nil
	}
	if kind != keep.Local {
		in.Folders = nil
	}
	seen := map[string]bool{}
	in.AIs = slices.DeleteFunc(in.AIs, func(id string) bool {
		if seen[id] || len(s.d.Shelf.Specs(id)) == 0 {
			return true
		}
		seen[id] = true
		return false
	})
	if !in.Choose {
		in.AIs = nil
	}
	return in, ""
}

func (s *Server) answerLink(w http.ResponseWriter, r *http.Request) {
	var in struct {
		AI      string      `json:"ai"`
		Model   string      `json:"model"`
		Effort  string      `json:"effort"`
		Replace string      `json:"replace"` // An app of the same name that goes, since this one takes its place.
		Rights  keep.Rights `json:"rights"`
		Yes     bool        `json:"yes"`
	}
	if err := read(w, r, 256<<10, &in); err != nil {
		bad(w, "request")
		return
	}
	s.mu.Lock()
	k := s.links[r.PathValue("id")]
	open := k != nil && k.answer == ""
	if open && !in.Yes {
		s.end(k, "no")
	}
	s.mu.Unlock()
	if !open {
		give(w, 404, map[string]any{"code": "link_over"})
		return
	}
	defer s.d.Changed()
	if !in.Yes {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if in.Model = line.Line(in.Model, 150); len(s.d.Shelf.Specs(in.AI)) == 0 {
		in.AI, in.Model = "", "" // A model belongs to an AI.
	}
	given, wrong := s.rightsFrom(in.Rights, k.Kind)
	if wrong != "" {
		bad(w, wrong)
		return
	}
	token := ""
	switch {
	case k.More != "":
		if s.k.Change(k.More, func(a *keep.App) { a.Rights = given; a.AI, a.Model, a.Effort = in.AI, in.Model, in.Effort }) != nil {
			give(w, 404, map[string]any{"code": "link_over"})
			return
		}
	case k.Kind == keep.Site:
		a, err := s.l.Yes(k.wait, given)
		if err != nil {
			s.mu.Lock()
			s.end(k, "no")
			s.mu.Unlock()
			bad(w, err.Error())
			return
		}
		_ = s.k.Change(a.ID, func(a *keep.App) { a.AI, a.Model, a.Effort = in.AI, in.Model, in.Effort })
		if old, ok := s.k.App(in.Replace); ok && old.Kind == keep.Site && old.Site == a.Site && old.Account == a.Account {
			_ = s.cut(old.ID)
		}
	case k.Kind == keep.Phone:
		a, err := k.phone.Yes(given, in.AI, in.Model)
		if err != nil {
			s.mu.Lock()
			s.end(k, "no")
			s.mu.Unlock()
			bad(w, err.Error())
			return
		}
		if old, ok := s.k.App(in.Replace); ok && old.Kind == keep.Phone && old.Name == a.Name && old.Account == a.Account {
			_ = s.cut(old.ID)
		}
	default:
		a, t, err := s.k.Add(keep.App{About: k.About, AI: in.AI, Effort: in.Effort, Kind: keep.Local, Model: in.Model, Name: k.App, Rights: given})
		if err != nil {
			bad(w, "disk")
			return
		}
		token = t
		if old, ok := s.k.App(in.Replace); ok && old.Kind == keep.Local && old.Name == k.App {
			_ = s.cut(old.ID)
		}
		// A program that went away in the last moment never fetched its token, and cannot come back.
		time.AfterFunc(2*time.Minute, func() {
			s.mu.Lock()
			lost := k.token != ""
			delete(s.links, k.ID)
			s.mu.Unlock()
			if lost {
				_ = s.cut(a.ID)
			}
		})
	}
	s.mu.Lock()
	k.token = token
	s.end(k, "yes")
	if k.Kind != keep.Local {
		delete(s.links, k.ID)
	}
	s.mu.Unlock()
	w.WriteHeader(http.StatusNoContent)
}

// newKey links a program that cannot ask by itself: the person pastes the address and this key into its settings.
func (s *Server) newKey(w http.ResponseWriter, r *http.Request) {
	var in struct{ Name string }
	if err := read(w, r, 4<<10, &in); err != nil {
		bad(w, "request")
		return
	}
	name := line.Line(in.Name, 60)
	if name == "" {
		bad(w, "name")
		return
	}
	a, token, err := s.k.Add(keep.App{Kind: keep.Local, Name: name, Rights: keep.Rights{Commands: keep.CommandsEither, Most: usualDaily, Web: true}})
	if err != nil {
		bad(w, "disk")
		return
	}
	s.d.Changed()
	give(w, 200, map[string]any{"id": a.ID, "token": token})
}

func (s *Server) changeApp(w http.ResponseWriter, r *http.Request) {
	var in struct {
		AI     *string      `json:"ai"`
		Model  *string      `json:"model"`
		Effort *string      `json:"effort"`
		Name   *string      `json:"name"`
		Paused *bool        `json:"paused"`
		Rights *keep.Rights `json:"rights"`
	}
	if err := read(w, r, 256<<10, &in); err != nil {
		bad(w, "request")
		return
	}
	id := r.PathValue("id")
	a, ok := s.k.App(id)
	if !ok {
		give(w, 404, map[string]any{"code": "app_gone"})
		return
	}
	var given keep.Rights
	if in.Rights != nil {
		var wrong string
		if given, wrong = s.rightsFrom(*in.Rights, a.Kind); wrong != "" {
			bad(w, wrong)
			return
		}
	}
	if err := s.k.Change(id, func(a *keep.App) {
		if in.AI != nil {
			a.AI, a.Model = *in.AI, ""
		}
		if in.Model != nil {
			a.Model = *in.Model
		}
		if in.Effort != nil && (*in.Effort == "" || slices.Contains(ai.EffortLevels, *in.Effort)) {
			a.Effort = *in.Effort
		}
		if in.Name != nil && line.Line(*in.Name, 60) != "" {
			a.Name = line.Line(*in.Name, 60)
		}
		if in.Paused != nil {
			a.Paused = *in.Paused
		}
		if in.Rights != nil {
			a.Rights = given
		}
	}); err != nil {
		bad(w, "disk")
		return
	}
	// A right taken back, or a pause, holds for what is under way too.
	if in.Paused != nil && *in.Paused || in.Rights != nil && less(given, a.Rights) {
		s.d.StopApp(id)
	}
	s.d.Changed()
	w.WriteHeader(http.StatusNoContent)
}

// less tells whether the new rights take anything away.
func less(now, was keep.Rights) bool {
	if was.Web && !now.Web || was.Choose && !now.Choose || slices.Index(keep.Commands, now.Commands) < slices.Index(keep.Commands, was.Commands) {
		return true
	}
	for _, f := range was.Folders {
		if !slices.ContainsFunc(now.Folders, func(n keep.Folder) bool { return n.Path == f.Path && (n.Write || !f.Write) }) {
			return true
		}
	}
	return false
}

// letSearch is the person's answer to whether the apps that came before AnyOwl could search with every AI may do so.
func (s *Server) letSearch(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Yes bool `json:"yes"`
	}
	if err := read(w, r, 1<<10, &in); err != nil {
		bad(w, "request")
		return
	}
	n, err := s.k.Settings(), error(nil)
	for _, a := range s.k.Apps() {
		if in.Yes && !a.Rights.Web {
			err = errors.Join(err, s.k.Change(a.ID, func(a *keep.App) { a.Rights.Web = true }))
		}
	}
	if n.WebSeen = true; errors.Join(err, s.k.Set(n)) != nil {
		bad(w, "disk")
		return
	}
	s.d.Changed()
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) settings(w http.ResponseWriter, r *http.Request) {
	var in struct {
		MoveOn  *bool     `json:"moveOn"`
		NoFetch *bool     `json:"noFetch"`
		NoOwl   *bool     `json:"noOwl"`
		NoWords *bool     `json:"noWords"`
		OwlSeen *bool     `json:"owlSeen"`
		Order   *[]string `json:"order"`
		Paused  *bool     `json:"paused"`
	}
	if err := read(w, r, 16<<10, &in); err != nil {
		bad(w, "request")
		return
	}
	n := s.k.Settings()
	if in.MoveOn != nil {
		n.MoveOn = *in.MoveOn
	}
	if in.NoFetch != nil {
		n.NoFetch = *in.NoFetch
	}
	if in.NoOwl != nil {
		n.NoOwl = *in.NoOwl
	}
	if in.OwlSeen != nil {
		n.OwlSeen = *in.OwlSeen
	}
	if in.NoWords != nil {
		n.NoWords = *in.NoWords
	}
	if in.Order != nil {
		n.Order = *in.Order
	}
	if in.Paused != nil {
		n.Paused = *in.Paused
	}
	if s.k.Set(n) != nil {
		bad(w, "disk")
		return
	}
	if n.Paused {
		s.d.StopApp("")
	}
	s.d.Changed()
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) changeAI(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Address  *string   `json:"address"`
		Model    *string   `json:"model"`
		Name     *string   `json:"name"`
		Key      *string   `json:"key"`
		Off      *bool     `json:"off"`
		Path     *string   `json:"path"`
		Search   *bool     `json:"search"`
		Effort   *string   `json:"effort"`
		ToolsOff *[]string `json:"toolsOff"`
	}
	if err := read(w, r, 16<<10, &in); err != nil {
		bad(w, "request")
		return
	}
	id := r.PathValue("id")
	if len(s.d.Shelf.Specs(id)) == 0 {
		give(w, 404, map[string]any{"code": "ai_unknown"})
		return
	}
	set := s.k.AI(id)
	if in.Address != nil {
		set.Address = line.Line(*in.Address, 300)
		if u, err := url.Parse("http://" + set.Address); set.Address != "" && !strings.Contains(set.Address, "://") && err == nil {
			// People write localhost:11434, and mean it.
			set.Address = map[bool]string{false: "https://", true: "http://"}[ai.OwnNetwork(u.Hostname())] + set.Address
		}
	}
	if in.Model != nil {
		set.Model = line.Line(*in.Model, 150)
	}
	if in.Name != nil {
		set.Name = line.Line(*in.Name, 40)
	}
	if in.Off != nil {
		set.Off = *in.Off
	}
	if in.Search != nil {
		set.Search = *in.Search
	}
	if in.Effort != nil && (*in.Effort == "" || slices.Contains(ai.EffortLevels, *in.Effort)) {
		set.Effort = *in.Effort
	}
	if in.ToolsOff != nil {
		set.ToolsOff = slices.DeleteFunc(*in.ToolsOff, func(k string) bool { return !slices.Contains(ai.ToolKinds, k) })
	}
	if in.Path != nil {
		// Only one of those it was found at: the page is no way to have any program run.
		if *in.Path != "" && !slices.ContainsFunc(s.d.Shelf.State(id).Copies, func(c ai.Copy) bool { return c.Path == *in.Path }) {
			bad(w, "request")
			return
		}
		set.Path = *in.Path
	}
	if s.k.SetAI(id, set) != nil {
		bad(w, "disk")
		return
	}
	if in.Key != nil {
		if s.k.SetKey(id, line.Line(*in.Key, 500)) != nil {
			bad(w, "disk")
			return
		}
	}
	s.d.Changing(id, false)
	s.d.Shelf.Look(r.Context(), id)
	w.WriteHeader(http.StatusNoContent)
}

// try asks an AI one small thing, the whole way there and back. It uses a little of the person's allowance, so only the person can start it.
func (s *Server) try(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	began := time.Now()
	e := s.d.Try(r.Context(), id)
	give(w, 200, map[string]any{"code": e.Code, "message": e.Message, "model": e.Model, "ms": time.Since(began).Milliseconds(), "said": e.Said, "text": e.Text})
}

// debugLog gives the debug record as a file to hand to whoever helps: how lines were built, what was said over
// them in kind and size, and how each AI's program was started and ended. No question, no answer and no secret
// is in it. Only the person's own page may have it, like everything under /ui.
func (s *Server) debugLog(w http.ResponseWriter, _ *http.Request) {
	head := "# AnyOwl debug log\n" +
		"# Version: " + keep.Version + " (" + runtime.GOOS + "/" + runtime.GOARCH + ")\n" +
		"# Exported: " + time.Now().Format(time.RFC3339) + "\n" +
		"# File: " + s.k.Debug().Path() + " (kept to " + fmt.Sprint(debuglog.Most>>20) + " MB, " + fmt.Sprint(debuglog.Files) + " files)\n" +
		"# One line of JSON for each thing that happened. Questions and answers are counted, never written.\n" +
		"# Tokens, keys, pairing codes and tickets are hidden. Addresses of this computer and the phone are in it.\n"
	s.k.Debug().Log("debug_export")
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=\"anyowl-debug-"+time.Now().Format("20060102-150405")+".log\"")
	_, _ = w.Write(s.k.Debug().Export(head))
}
