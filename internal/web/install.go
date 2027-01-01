package web

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/limulidae/AnyOwl/internal/apps"
	"github.com/limulidae/AnyOwl/internal/boot"
	"github.com/limulidae/AnyOwl/internal/keep"
)

// Installing an app from its address on GitHub (package apps). The person sees what the repository offers, says which, and only then
// anything is downloaded.

// installs is what was looked at last, and what is being installed.
type installs struct {
	mu   sync.Mutex
	list apps.List
	now  *Installing
}

// Installing is what the page shows while apps are installed, and what became of it, until the person has seen that.
type Installing struct {
	Apps []*Putting `json:"apps"`
	Over bool       `json:"over"`
	Repo string     `json:"repo"`
}

type Putting struct {
	Code string `json:"code,omitempty"`
	Done int    `json:"done"` // In percent.
	ID   string `json:"id,omitempty"`
	Name string `json:"name"`
}

func (s *Server) store() apps.Store { return apps.Store{Dir: filepath.Join(s.k.Dir, "apps")} }

// Has is an installed app as the page shows it.
type Has struct {
	apps.Installed
	Runs   bool `json:"runs"`
	Sample bool `json:"sample,omitempty"`
}

// What AnyOwl knows of a program on this computer. It says so only of what it sees: an app that it installed runs or does not, and any
// other is open when it was just heard from. Of one that is silent, nothing is known.
const (
	appOpen   = "open"
	appClosed = "closed"
	appHeard  = 5 * time.Second
)

func (s *Server) opened() (installed []Has, local map[string]string) {
	runs, linked := s.store().Running(), s.k.Apps()
	installed, local = []Has{}, map[string]string{}
	for _, a := range s.store().All() {
		installed = append(installed, Has{Installed: a, Runs: runs[a.ID], Sample: a.Repo == sampleRepo && isSample(a.Name)})
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, a := range linked {
		if a.Kind != keep.Local {
			continue
		}
		i := slices.IndexFunc(installed, func(h Has) bool { return h.Name == a.Name })
		switch {
		case time.Since(s.heard[a.ID]) < appHeard || i >= 0 && installed[i].Runs:
			local[a.ID] = appOpen
		case i >= 0:
			local[a.ID] = appClosed
		}
		if i >= 0 && local[a.ID] == appOpen {
			installed[i].Runs = true
		}
	}
	return installed, local
}

// WatchApps tells the page when an app was opened or closed, for as long as somebody looks.
func (s *Server) WatchApps(ctx context.Context) {
	last := ""
	for t := time.NewTicker(2 * time.Second); ; {
		select {
		case <-ctx.Done():
			t.Stop()
			return
		case <-t.C:
		}
		if !s.Seen() {
			continue
		}
		installed, local := s.opened()
		if now := fmt.Sprint(installed, local); now != last {
			last = now
			s.d.Changed()
		}
	}
}

// ClearApps takes the installed apps out of the person's programs. Their files go with AnyOwl's folder.
func ClearApps(home string) { apps.Store{Dir: filepath.Join(home, "apps")}.Clear() }

// TidyApps takes away what was cut off.
func (s *Server) TidyApps() { s.store().Tidy() }

func (l *installs) show() *Installing {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.now == nil {
		return nil
	}
	out := &Installing{Over: l.now.Over, Repo: l.now.Repo}
	for _, p := range l.now.Apps {
		one := *p
		out.Apps = append(out.Apps, &one)
	}
	return out
}

func badApp(w http.ResponseWriter, err error) {
	if t := (*apps.Trouble)(nil); errors.As(err, &t) {
		give(w, 400, map[string]any{"code": "install_" + t.Code, "words": t.Error()})
		return
	}
	bad(w, "request")
}

// lookApp reads what a repository offers.
func (s *Server) lookApp(w http.ResponseWriter, r *http.Request) {
	var in struct{ Address string }
	if err := read(w, r, 4<<10, &in); err != nil {
		bad(w, "request")
		return
	}
	l, err := s.store().Look(r.Context(), in.Address)
	if err != nil {
		badApp(w, err)
		return
	}
	s.installs.mu.Lock()
	s.installs.list = l
	s.installs.mu.Unlock()
	give(w, 200, l)
}

// installApp is the person's press on "Install". What it installs is what they were shown.
func (s *Server) installApp(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Repo, Tag string
		Names     []string
		Seen      bool
	}
	if err := read(w, r, 64<<10, &in); err != nil {
		bad(w, "request")
		return
	}
	s.installs.mu.Lock()
	defer s.installs.mu.Unlock()
	if in.Seen {
		if s.installs.now != nil && s.installs.now.Over {
			s.installs.now = nil
		}
		s.d.Changed()
		w.WriteHeader(http.StatusNoContent)
		return
	}
	l := s.installs.list
	// The Microsoft Store does not allow an app to install programs of others: the person downloads it on the page of the release.
	if l.Repo == "" || l.Repo != in.Repo || l.Tag != in.Tag || boot.Way() == boot.ByStore || s.installs.now != nil && !s.installs.now.Over {
		bad(w, "request")
		return
	}
	now := &Installing{Repo: l.Repo}
	var offers []apps.Offer
	for _, o := range l.Apps {
		if o.File != "" && slices.Contains(in.Names, o.Name) {
			offers = append(offers, o)
			now.Apps = append(now.Apps, &Putting{Name: o.Name})
		}
	}
	if len(offers) == 0 {
		bad(w, "request")
		return
	}
	s.installs.now = now
	go s.putApps(l, offers, now)
	s.d.Changed()
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) putApps(l apps.List, offers []apps.Offer, now *Installing) {
	change := func(f func()) {
		s.installs.mu.Lock()
		f()
		s.installs.mu.Unlock()
		s.d.Changed()
	}
	for i, o := range offers {
		ctx, end := context.WithTimeout(context.Background(), time.Hour)
		a, err := s.store().Install(ctx, l, o, func(p int) { change(func() { now.Apps[i].Done = p }) })
		end()
		change(func() {
			if err == nil {
				now.Apps[i].ID, now.Apps[i].Done = a.ID, 100
				return
			}
			now.Apps[i].Code = "install_" + apps.Offline
			if t := (*apps.Trouble)(nil); errors.As(err, &t) {
				now.Apps[i].Code = "install_" + t.Code
			}
		})
	}
	change(func() { now.Over = true })
}

func (s *Server) openApp(w http.ResponseWriter, r *http.Request) {
	boot.HasScreen() // It finds the desktop, if AnyOwl was started before that.
	if err := s.store().Start(r.PathValue("id")); err != nil {
		if t := (*apps.Trouble)(nil); errors.As(err, &t) {
			badApp(w, err)
			return
		}
		give(w, 400, map[string]any{"code": "install_start", "words": err.Error()})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// removeInstalled takes an app away, and what it was allowed.
func (s *Server) removeInstalled(w http.ResponseWriter, r *http.Request) {
	a, err := s.store().Remove(r.PathValue("id"))
	if err != nil {
		badApp(w, err)
		return
	}
	for _, linked := range s.k.Apps() {
		if linked.Kind == keep.Local && linked.Name == a.Name {
			_ = s.cut(linked.ID)
		}
	}
	if a.Repo == sampleRepo {
		s.forgetSample(a.Name)
	}
	s.d.Changed()
	w.WriteHeader(http.StatusNoContent)
}
