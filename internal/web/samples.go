package web

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/limulidae/AnyOwl/internal/apps"
	"github.com/limulidae/AnyOwl/internal/boot"
	"github.com/limulidae/AnyOwl/internal/keep"
)

// The sample apps that come with AnyOwl, so that the page is not empty at first and there is something to try at once. They are
// ordinary apps from their own repository, installed the ordinary way and linked with the least they need. The person may pause
// or remove them like any other; one that is removed is not brought back.

const sampleRepo = "limulidae/anyowl-sample-apps"
const sampleDaily = 100

var sampleApps = []struct {
	Name, About string
	Web         bool // What it asks for when it links itself. It is given no folder and no commands.
}{
	{"Small talk", "A small chat with your own AI", true},
	{"Sum up", "Tells you in a few sentences what a text file says", false},
}

func isSample(name string) bool {
	return slices.ContainsFunc(sampleApps, func(a struct {
		Name, About string
		Web         bool
	}) bool {
		return a.Name == name
	})
}

// samples is how far putting them here has come, for the page.
type samples struct {
	mu     sync.Mutex
	going  bool
	failed map[string]string // By name: the code of why it did not work.
	done   map[string]int    // By name: how far the download is, in percent.
}

// Sample is a sample app that is not here yet, as the page shows it.
type Sample struct {
	Name  string `json:"name"`
	About string `json:"about"`
	Code  string `json:"code,omitempty"`
	Done  int    `json:"done"`
	Going bool   `json:"going"`
}

// wantedSamples are the sample apps the person still has, by name.
func (s *Server) wantedSamples() []string { return s.k.Settings().Samples }

func (s *Server) setSamples(names []string) {
	n := s.k.Settings()
	n.Samples = names
	_ = s.k.Set(n)
}

// Samples decides at the first start which sample apps come, and puts the wanted ones here in the background. Nothing waits
// for it: where there is no way to GitHub, the page says so and offers to try again, and the next start tries again too.
// ANYOWL_NO_SAMPLES says that none come, and none are fetched: what a test that starts from nothing sets, so that two apps
// arriving from GitHub in the background do not change what it is looking at halfway through.
func (s *Server) Samples(ctx context.Context) {
	if s.wantedSamples() == nil {
		names := []string{}
		// The Microsoft Store does not allow an app to install programs of others, samples included.
		if boot.Way() != boot.ByStore && os.Getenv("ANYOWL_NO_SAMPLES") == "" {
			for _, a := range sampleApps {
				names = append(names, a.Name)
			}
		}
		s.setSamples(names)
	}
	if os.Getenv("ANYOWL_NO_SAMPLES") != "" {
		return
	}
	for _, name := range s.wantedSamples() {
		for _, a := range s.k.Apps() {
			if a.Kind == keep.Local && a.Name == name {
				s.linkSample(name) // One linked before it could choose is given the choice.
			}
		}
	}
	go func() {
		// GitHub may answer no more questions for a while. Trying again later costs nothing and asks nobody.
		for _, wait := range []time.Duration{0, 20 * time.Second, time.Minute, 3 * time.Minute, 10 * time.Minute} {
			select {
			case <-ctx.Done():
				return
			case <-time.After(wait):
			}
			s.putSamples(ctx)
			if len(s.missingSamples()) == 0 {
				return
			}
		}
	}()
}

func (s *Server) putSamples(ctx context.Context) {
	s.samples.mu.Lock()
	if s.samples.going {
		s.samples.mu.Unlock()
		return
	}
	s.samples.going = true
	s.samples.mu.Unlock()
	defer func() {
		s.samples.mu.Lock()
		s.samples.going = false
		s.samples.mu.Unlock()
		s.d.Changed()
	}()
	missing := s.missingSamples()
	if len(missing) == 0 {
		return
	}
	s.d.Changed()
	look, end := context.WithTimeout(ctx, time.Minute)
	list, err := s.store().Look(look, "https://github.com/"+sampleRepo)
	end()
	if err != nil {
		for _, name := range missing {
			s.sampleFailed(name, err)
		}
		return
	}
	for _, name := range missing {
		if !slices.Contains(s.wantedSamples(), name) {
			continue // Taken away while it was coming.
		}
		i := slices.IndexFunc(list.Apps, func(o apps.Offer) bool { return o.Name == name })
		if i < 0 || list.Apps[i].File == "" {
			s.sampleFailed(name, &apps.Trouble{Code: apps.BadList})
			continue
		}
		put, stop := context.WithTimeout(ctx, time.Hour)
		_, err := s.store().Install(put, list, list.Apps[i], func(p int) {
			s.samples.mu.Lock()
			if s.samples.done == nil {
				s.samples.done = map[string]int{}
			}
			s.samples.done[name] = p
			s.samples.mu.Unlock()
			s.d.Changed()
		})
		stop()
		if err != nil {
			s.sampleFailed(name, err)
			continue
		}
		s.samples.mu.Lock()
		delete(s.samples.failed, name)
		delete(s.samples.done, name)
		s.samples.mu.Unlock()
		s.linkSample(name)
		s.d.Changed()
	}
}

// missingSamples are the wanted ones that are not installed.
func (s *Server) missingSamples() []string {
	here := map[string]bool{}
	for _, a := range s.store().All() {
		if a.Repo == sampleRepo {
			here[a.Name] = true
		}
	}
	var out []string
	for _, name := range s.wantedSamples() {
		if isSample(name) && !here[name] {
			out = append(out, name)
		}
	}
	return out
}

func (s *Server) sampleFailed(name string, err error) {
	code := "install_" + apps.Offline
	if t := (*apps.Trouble)(nil); errors.As(err, &t) {
		code = "install_" + t.Code
	}
	s.samples.mu.Lock()
	if s.samples.failed == nil {
		s.samples.failed = map[string]string{}
	}
	s.samples.failed[name] = code
	delete(s.samples.done, name)
	s.samples.mu.Unlock()
	s.d.Changed()
}

// sampleViews are the sample apps that are still coming, or could not come, for the page. One that is here is an ordinary card.
func (s *Server) sampleViews() []Sample {
	out := []Sample{}
	if os.Getenv("ANYOWL_NO_SAMPLES") != "" {
		return out
	}
	s.samples.mu.Lock()
	defer s.samples.mu.Unlock()
	for _, name := range s.missingSamples() {
		v := Sample{Name: name, Code: s.samples.failed[name], Done: s.samples.done[name], Going: s.samples.going}
		for _, a := range sampleApps {
			if a.Name == name {
				v.About = a.About
			}
		}
		out = append(out, v)
	}
	return out
}

// linkSample links a sample app before it is first opened, and leaves its token where the app itself keeps it. It may choose
// the AI and model for each question: its page has the choice on it. One that is linked already is given that choice if it
// has not got it yet; one that has a token of its own from before is left as it is.
func (s *Server) linkSample(name string) {
	for _, a := range s.k.Apps() {
		if a.Kind == keep.Local && a.Name == name {
			if !a.Rights.Choose {
				_ = s.k.Change(a.ID, func(a *keep.App) { a.Rights.Choose = true })
			}
			return
		}
	}
	file, err := sampleTokenFile(name)
	if err != nil {
		return
	}
	if _, err := os.Stat(file); err == nil {
		return // It was linked before, by hand. Its token is its own.
	}
	about := ""
	for _, a := range sampleApps {
		if a.Name == name {
			about = a.About
		}
	}
	a, token, err := s.k.Add(keep.App{About: about, Kind: keep.Local, Name: name,
		Rights: keep.Rights{Choose: true, Commands: keep.CommandsEither, Folders: []keep.Folder{}, Most: sampleDaily, Web: true}})
	if err != nil {
		return
	}
	if os.MkdirAll(filepath.Dir(file), 0o700) != nil || keep.WriteFile(file, []byte(token)) != nil {
		_ = s.k.Drop(a.ID) // Without its token it could never ask. When it is opened, it asks as any app does.
	}
}

// sampleTokenFile is where a sample app keeps its token: its own folder among the person's settings.
func sampleTokenFile(name string) (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, name, "anyowl.token"), nil
}

// forgetSample strikes a sample app out of the wanted ones, so that it is not brought back, and takes its token away.
func (s *Server) forgetSample(name string) {
	if !isSample(name) {
		return
	}
	s.setSamples(slices.DeleteFunc(s.wantedSamples(), func(n string) bool { return n == name }))
	if file, err := sampleTokenFile(name); err == nil {
		_ = os.Remove(file)
	}
	s.samples.mu.Lock()
	delete(s.samples.failed, name)
	delete(s.samples.done, name)
	s.samples.mu.Unlock()
}

// retrySamples is the person's press on "Try again" for one that could not come.
func (s *Server) retrySamples(w http.ResponseWriter, r *http.Request) {
	s.samples.mu.Lock()
	s.samples.failed = nil
	s.samples.mu.Unlock()
	go s.putSamples(context.Background())
	s.d.Changed()
	w.WriteHeader(http.StatusNoContent)
}

// dropSample is the person's press on "Remove" for one that is not here yet.
func (s *Server) dropSample(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if !isSample(name) {
		bad(w, "request")
		return
	}
	s.forgetSample(name)
	s.d.Changed()
	w.WriteHeader(http.StatusNoContent)
}
