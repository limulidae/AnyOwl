package web

import (
	"context"
	"encoding/json"
	"io/fs"
	"os"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/limulidae/AnyOwl/internal/ai"
	"github.com/limulidae/AnyOwl/internal/boot"
	"github.com/limulidae/AnyOwl/internal/keep"
	"github.com/limulidae/AnyOwl/internal/tray"
)

// What the owl beside the clock shows, and what a press there does. How it gets there is for package tray.

// quietly is how long one look stays at least: something that changes all the time says nothing.
const quietly = time.Second

// Owl shows the owl until ctx is over.
func (s *Server) Owl(ctx context.Context) {
	// What opens no browser shows nothing either, unless it is there to be looked at (test/tray.mjs).
	if os.Getenv("ANYOWL_NO_BROWSER") != "" && os.Getenv("ANYOWL_OWL") == "" || runtime.GOOS != "linux" && !boot.HasScreen() {
		return
	}
	views := make(chan tray.View)
	go func() {
		say, asked := wordsFor(boot.Languages()), time.Now()
		for {
			_, more := s.d.Rev()
			if time.Since(asked) > 10*time.Minute { // The person can change the language of the computer.
				say, asked = wordsFor(boot.Languages()), time.Now()
			}
			select {
			case views <- s.owl(say):
			case <-ctx.Done():
				return
			}
			select {
			case <-time.After(quietly):
			case <-ctx.Done():
				return
			}
			select {
			case <-more:
			case <-time.After(time.Minute): // Some things pass without a word: a limit, an app that waited too long.
			case <-ctx.Done():
				return
			}
		}
	}()
	tray.Icon = boot.Icon()
	tray.Run(ctx, s.k.Dir, views, s.pressed)
}

// openPrefix begins what a line of the owl's menu is called that opens an app.
const openPrefix = "app "

func (s *Server) pressed(what string) {
	if id, ok := strings.CutPrefix(what, openPrefix); ok {
		if s.store().Start(id) != nil {
			s.show("") // The page says what is wrong with it.
		}
		return
	}
	switch what {
	case tray.Open:
		s.mu.Lock()
		at := s.address()
		s.mu.Unlock()
		_ = boot.Open(at)
	case "pause", "resume":
		n := s.k.Settings()
		n.Paused = what == "pause"
		if s.k.Set(n) == nil && n.Paused {
			s.d.StopApp("")
		}
		s.d.Changed()
	case tray.Quit:
		s.quit()
	}
}

// says gives the page's words in one language, with English for what is missing, and puts in what belongs there.
type says func(key string, put ...string) string

func wordsFor(wishes []string) says {
	read := func(code string) map[string]string {
		var w struct{ Page map[string]string }
		b, _ := fs.ReadFile(files, "page/words/"+code+".json")
		_ = json.Unmarshal(b, &w)
		return w.Page
	}
	en, own := read("en"), read(reads(wishes))
	return func(key string, put ...string) string {
		text := own[key]
		if text == "" {
			text = en[key]
		}
		for i := 0; i+1 < len(put); i += 2 {
			text = strings.ReplaceAll(text, "{"+put[i]+"}", put[i+1])
		}
		return text
	}
}

// reads is the first language of the person's that the page has: the very one, or another kind of it. The page does the same (app.js).
func reads(wishes []string) string {
	entries, _ := fs.ReadDir(files, "page/words")
	first := func(code string) string { a, _, _ := strings.Cut(strings.ToLower(code), "-"); return a }
	for _, w := range wishes {
		for _, same := range []func(code string) bool{func(code string) bool { return strings.EqualFold(code, w) }, func(code string) bool { return first(code) == first(w) }} {
			for _, e := range entries {
				if code := strings.TrimSuffix(e.Name(), ".json"); same(code) {
					return code
				}
			}
		}
	}
	return "en"
}

// owl is what there is to see now.
func (s *Server) owl(say says) tray.View {
	set := s.k.Settings()
	if set.NoOwl {
		return tray.View{}
	}
	look, state := s.mood(say)
	pause := tray.Item{ID: "pause", Text: say("pause_all")}
	if set.Paused {
		pause = tray.Item{ID: "resume", Text: say("go_on")}
	}
	items := []tray.Item{{ID: tray.Open, Text: state}, {ID: tray.Open, Text: edition(say)}, {}, {ID: tray.Open, Main: true, Text: say("home.wake")}, pause}
	if r := s.renewal(); r != nil && r.Step == "" {
		items = append(items, tray.Item{ID: tray.Open, Text: say("tray.update", "version", r.Version)})
	}
	if installed, _ := s.opened(); len(installed) > 0 {
		var each []tray.Item
		for _, a := range installed {
			each = append(each, tray.Item{ID: openPrefix + a.ID, Text: a.Name})
		}
		items = append(items, tray.Item{Text: say("tray.apps"), Sub: each})
	}
	quit := []tray.Item{{Text: say("tray.quit_apps")}, {Text: say("tray.quit_back_" + runtime.GOOS)}}
	if boot.Installed() {
		quit = append(quit, tray.Item{Text: say("tray.quit_starts")})
	}
	quit = append(quit, tray.Item{}, tray.Item{ID: tray.Quit, Text: say("tray.quit_now")})
	tip := state
	if !strings.Contains(tip, keep.Title) {
		tip = keep.Title + ": " + tip
	}
	return tray.View{Look: look, Tip: tip, Items: append(items, tray.Item{}, tray.Item{Text: say("tray.quit"), Sub: quit})}
}

// edition is the version as a person reads it: also one that was built from the code, or made to be tried out. The page does the same.
func edition(say says) string {
	v := keep.Version
	if m := fromCode.FindStringSubmatch(v); m != nil {
		return say("settings.code", "when", m[1]+" "+m[2]+":"+m[3], "commit", m[4])
	}
	if next, rest, ok := strings.Cut(v, "-try-"); ok {
		_, commit, _ := strings.Cut(rest, "-")
		return say("settings.try", "version", next, "commit", commit)
	}
	return keep.Title + " " + v
}

var fromCode = regexp.MustCompile(`^code-([\d-]{10})-(\d\d)(\d\d)-(.+)$`)

// mood is how things are, by what matters most to the person now.
func (s *Server) mood(say says) (tray.Look, string) {
	apps := s.k.Apps()
	name := func(id string) string {
		if i := slices.IndexFunc(apps, func(a keep.App) bool { return a.ID == id }); i >= 0 {
			return apps[i].Name
		}
		return ""
	}
	s.mu.Lock()
	var link *Link
	for _, l := range s.links {
		if l.answer == "" && time.Since(l.At) < linkWaits && !l.left(2*time.Minute) && (link == nil || l.At.Before(link.At)) {
			one := *l
			link = &one
		}
	}
	s.mu.Unlock()
	wishes, going := s.d.Wishes(), s.d.Going()
	switch renew := s.renewal(); {
	case link != nil && link.More != "":
		return tray.Needs, say("link.more_title", "app", link.App)
	case link != nil:
		return tray.Needs, say("link.title", "app", link.App)
	case len(wishes) > 0:
		return tray.Needs, say("tray.wish", "app", name(wishes[0].App))
	case renew != nil && renew.Step != "":
		return tray.Newer, say("newer.now", "version", renew.Version)
	case renew != nil && renew.Code != "":
		return tray.Needs, say("newer.not", "version", renew.Version)
	case s.k.Settings().Paused:
		return tray.Paused, say("home.paused")
	case len(going) > 0:
		who := "AnyOwl"
		if going[0].AI != "" {
			who = s.d.Shelf.Name(going[0].AI)
		}
		words := "home.asked"
		if going[0].Writing {
			words = "home.answers"
		}
		return tray.Asking, say(words, "ai", who, "app", name(going[0].App))
	default:
		if look, words := s.lacks(say, apps); words != "" {
			return look, words
		}
		if renew != nil {
			return tray.Newer, say("newer.title", "version", renew.Version)
		}
	}
	return tray.Here, say("tray.here")
}

// lacks says what is wrong with an AI that should answer: the first of them, and those that an app was given to.
func (s *Server) lacks(say says, apps []keep.App) (tray.Look, string) {
	answers := false
	for _, id := range s.d.Shelf.IDs() {
		st, set := s.d.Shelf.State(id), s.k.AI(id)
		if set.Off || !st.Found || !s.d.Shelf.Looked(id) {
			continue
		}
		wanted := !answers || slices.ContainsFunc(apps, func(a keep.App) bool { return a.AI == id })
		if s.d.Shelf.Ready(id) {
			if used, known := s.d.Shelf.Used(id, set.Model); wanted && known && used >= 100 && !answers {
				return tray.Full, say("tray.limit", "name", s.d.Shelf.Name(id))
			}
			answers = true
			continue
		}
		specs := s.d.Shelf.Specs(id)
		if !wanted || len(specs) == 0 || specs[0].Way == "key" && s.k.Key(id) == "" {
			continue
		}
		what := "signin"
		if st.Trouble != nil {
			switch what = "look"; st.Trouble.Code {
			case ai.NewProgram:
				what = "wait"
			case ai.OldProgram:
				what = "update"
			}
			if st.Trouble.Code == ai.SignedOut && specs[0].Way == "key" {
				what = "key"
			}
		} else if specs[0].Way == "local" {
			what = "model"
		}
		return tray.Needs, say("need."+what, "name", s.d.Shelf.Name(id))
	}
	return tray.Here, ""
}
