package desk

import (
	"context"
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/limulidae/AnyOwl/internal/ai"
	"github.com/limulidae/AnyOwl/internal/keep"
)

// Shelf holds the AIs: their adapters, how each is spoken to, and what is known of them on this computer.
type Shelf struct {
	k        *keep.Keeper
	drivers  map[string]ai.Driver
	finder   ai.Finder
	mu       sync.Mutex
	plans    map[string]measured
	asking   map[string]chan struct{} // AIs that are being asked how much of the plan is used.
	accounts map[string]accounted
	newest   map[string]newest
	specs    map[string][]ai.Spec
	states   map[string]ai.State
	looking  map[string]*looking
	changed  func()
}

// looking is somebody finding out how an AI is. The page shows it, unless it is the quiet look that goes on while the page is open.
type looking struct {
	done  chan struct{}
	quiet bool
}

// accounted is who an AI last said is signed in.
type accounted struct {
	ai.Told
	asking bool
	at     time.Time
}

// newest is what was last said about the newest version of an AI's program.
type newest struct {
	asking  bool
	at      time.Time
	version string // Empty when nobody could say.
}

// Newer is what is known of a newer version of an AI's program.
type Newer struct {
	State   string `json:"state"` // "latest", "newer", "unknown", or "" when it was not asked.
	Version string `json:"version,omitempty"`
}

// measured is what an AI said of the person's plan: a plan may have a limit for some hours and one for the week.
type measured struct {
	ai.Told
	at    time.Time // When it said something.
	asked time.Time
}

func NewShelf(k *keep.Keeper, specs map[string][]ai.Spec, changed func()) *Shelf {
	f := ai.Finder{Apart: filepath.Join(k.Dir, "apart"), Paths: k.Paths}
	return &Shelf{
		finder:   f,
		changed:  changed,
		drivers:  map[string]ai.Driver{"anthropic": ai.Anthropic(), "cli": &ai.CLI{Finder: f}, "openai": ai.OpenAI()},
		k:        k,
		looking:  map[string]*looking{},
		asking:   map[string]chan struct{}{},
		accounts: map[string]accounted{},
		newest:   map[string]newest{},
		plans:    map[string]measured{},
		specs:    specs,
		states:   map[string]ai.State{},
	}
}

// ways orders AIs that the person has not ordered: what they already pay for, what is free on their computer, what each question costs.
var ways = map[string]int{"subscription": 0, "local": 1, "key": 2}

// IDs lists every AI there is an adapter for, in the order they are taken.
func (s *Shelf) IDs() []string {
	order := s.k.Settings().Order
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []string
	for id := range s.specs {
		out = append(out, id)
	}
	place := func(id string) int {
		if i := slices.Index(order, id); i >= 0 {
			return i
		}
		n := len(order) + 2*ways[s.specs[id][0].Way]
		if s.specs[id][0].Direct { // After those of its kind that may answer everywhere.
			n++
		}
		return n
	}
	sort.Slice(out, func(i, j int) bool {
		if a, b := place(out[i]), place(out[j]); a != b {
			return a < b
		}
		return out[i] < out[j]
	})
	return out
}

// Specs gives an AI's adapters, the newest first.
func (s *Shelf) Specs(id string) []ai.Spec {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.specs[id]
}

// Replace puts other adapters in place of those there are, when they were updated.
func (s *Shelf) Replace(specs map[string][]ai.Spec) {
	s.mu.Lock()
	s.specs, s.states = specs, map[string]ai.State{}
	s.mu.Unlock()
	s.changed()
}

func (s *Shelf) set(id string) ai.Set {
	a := s.k.AI(id)
	return ai.Set{Address: a.Address, Env: a.Env, Extra: a.Extra, Here: a.Here, Key: s.k.Key(id), Model: a.Model, Path: a.Path}
}

// Account is who is signed in to an AI, and with which plan, as far as the AI says so. It is for the person's own page alone.
func (s *Shelf) Account(id string) ai.Account {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.states[id].SignedIn {
		return ai.Account{}
	}
	return s.accounts[id].Account.Or(s.plans[id].Account)
}

// Money is what an AI said of balances and of what was spent. It is for the person's own page alone.
func (s *Shelf) Money(id string) []ai.Money {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.states[id].SignedIn {
		return []ai.Money{}
	}
	out := []ai.Money{}
	if m := s.plans[id]; time.Since(m.at) < planKnown {
		out = append(out, m.Money...)
	}
	return append(out, s.accounts[id].Money...)
}

// Silent tells whether an AI was asked how much of the plan is used, and gave nothing that the page could show.
func (s *Shelf) Silent(id string) bool {
	usage := len(s.spec(id).Usage) > 0
	s.mu.Lock()
	defer s.mu.Unlock()
	m := s.plans[id]
	return usage && !m.asked.IsZero() && len(m.Plans) == 0 && len(m.Money) == 0 && s.asking[id] == nil
}

// noteFields writes down which fields an AI answered with, by their names alone and never with a value, so that an answer that differs
// from those that AnyOwl knows can be seen.
func (s *Shelf) noteFields(id, what string, told ai.Told) {
	s.mu.Lock()
	defer s.mu.Unlock()
	at := filepath.Join(s.k.Dir, "answers.json")
	all := map[string]any{}
	if b, err := os.ReadFile(at); err == nil {
		_ = json.Unmarshal(b, &all)
	}
	st := s.states[id]
	all[id+" "+what] = map[string]any{"at": time.Now().UTC().Format(time.RFC3339), "fields": told.Fields, "shown": !told.Nothing(), "version": st.Version}
	if b, err := json.MarshalIndent(all, "", "  "); err == nil {
		_ = keep.WriteFile(at, append(b, '\n'))
	}
}

// AskAccount asks an AI that, if it was not asked in the last hour, or a few minutes ago when it said nothing.
func (s *Shelf) AskAccount(ctx context.Context, id string, now bool) {
	specs, st := s.Specs(id), s.State(id)
	if len(specs) == 0 || !st.SignedIn {
		return
	}
	c, ok := s.drivers[specs[0].Speaks].(ai.Teller)
	if !ok || len(s.spec(id).Account) == 0 {
		return
	}
	s.mu.Lock()
	a := s.accounts[id]
	if a.asking || !now && time.Since(a.at) < planKnown && !(a.Nothing() && time.Since(a.at) > planShown) {
		s.mu.Unlock()
		return
	}
	a.asking = true
	s.accounts[id] = a
	s.mu.Unlock()
	said := c.Tell(ctx, specs, s.set(id), func(spec ai.Spec) []ai.Tell { return spec.Account })
	s.noteFields(id, "account", said)
	s.mu.Lock()
	s.accounts[id] = accounted{Told: said, at: time.Now()}
	s.mu.Unlock()
	if !reflect.DeepEqual(said, a.Told) {
		s.changed()
	}
}

// Newer tells whether there is a newer version of an AI's program, as far as is known. It asks nobody.
func (s *Shelf) Newer(id string) Newer {
	st := s.State(id)
	s.mu.Lock()
	defer s.mu.Unlock()
	n, ok := s.newest[id]
	switch {
	case !ok || n.at.IsZero() || !st.Found || st.Version == "":
		return Newer{}
	case n.version == "":
		return Newer{State: "unknown"}
	case ai.Later(n.version, st.Version):
		return Newer{State: "newer", Version: n.version}
	}
	return Newer{State: "latest"}
}

const (
	newestFresh = 24 * time.Hour   // The page looks once a day by itself, unless the person switched that off.
	newestAgain = 10 * time.Minute // After nobody could say, as without a connection.
)

// AskNewest asks who made an AI's program for the newest version of it. By itself only when it is time for that.
func (s *Shelf) AskNewest(ctx context.Context, id string, now bool) {
	specs, st := s.Specs(id), s.State(id)
	if len(specs) == 0 || !st.Found || st.Version == "" {
		return
	}
	c, ok := s.drivers[specs[0].Speaks].(*ai.CLI)
	if !ok {
		return
	}
	s.mu.Lock()
	n := s.newest[id]
	if fresh := time.Since(n.at); n.asking || !now && (s.k.Settings().NoFetch || fresh < newestAgain || fresh < newestFresh && n.version != "") {
		s.mu.Unlock()
		return
	}
	n.asking = true
	s.newest[id] = n
	s.mu.Unlock()
	version, err := c.Newest(ctx, specs, s.set(id), st)
	if err != nil {
		version = ""
	}
	s.mu.Lock()
	s.newest[id] = newest{at: time.Now(), version: version}
	s.mu.Unlock()
	if s.Newer(id).State == "newer" {
		s.look(ctx, id, true) // It may have updated itself since.
	}
	s.changed()
}

// SignIn is the command by which the person signs in to an AI, and whether that is for AnyOwl alone.
func (s *Shelf) SignIn(id string) (string, bool) {
	specs := s.Specs(id)
	if len(specs) == 0 {
		return "", false
	}
	if c, ok := s.drivers[specs[0].Speaks].(*ai.CLI); ok {
		return c.SignIn(specs[0], s.set(id))
	}
	return specs[0].SignIn, false
}

// Updater is the command that brings an AI's program up to date, and who does it.
func (s *Shelf) Updater(id string) ([]string, string) {
	specs := s.Specs(id)
	if len(specs) == 0 {
		return nil, ""
	}
	if c, ok := s.drivers[specs[0].Speaks].(*ai.CLI); ok {
		return c.Updater(specs, s.set(id), s.State(id))
	}
	return nil, ""
}

// Look finds out about one AI now, unless somebody is at it already: then it waits for them.
func (s *Shelf) Look(ctx context.Context, id string) ai.State { return s.look(ctx, id, false) }

func (s *Shelf) look(ctx context.Context, id string, quiet bool) ai.State {
	specs := s.Specs(id)
	if len(specs) == 0 {
		return ai.State{}
	}
	s.mu.Lock()
	if at := s.looking[id]; at != nil {
		s.mu.Unlock()
		<-at.done
		return s.State(id)
	}
	at := &looking{done: make(chan struct{}), quiet: quiet}
	s.looking[id] = at
	was, known := s.states[id]
	s.mu.Unlock()
	if !quiet {
		s.changed()
	}
	st := s.drivers[specs[0].Speaks].Look(ctx, specs, s.set(id))
	if specs[0].Speaks == "cli" && ctx.Err() == nil {
		if st.Found && st.Version != "" {
			s.k.NoteHere(id, st.Path)
		} else if !st.Found {
			s.k.NoteHere(id, "")
		}
	}
	if st.Slow && was.SignedIn && was.Trouble == nil && (st.Path == "" || st.Path == was.Path) {
		was.At, was.Slow = st.At, true // No answer in time is no news: it is as it was.
		st = was
	}
	s.mu.Lock()
	s.states[id] = st
	delete(s.looking, id)
	s.mu.Unlock()
	close(at.done)
	was.At = st.At
	if !quiet || !known || !reflect.DeepEqual(was, st) {
		s.changed()
	}
	if st.SignedIn && (!quiet || !was.SignedIn) {
		go s.Measure(id)
	}
	if st.SignedIn && known && !was.SignedIn {
		go s.AskAccount(context.WithoutCancel(ctx), id, true) // It may be another one now.
	}
	return st
}

// Looking tells whether it is being found out at this moment how an AI is.
func (s *Shelf) Looking(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.looking[id] != nil && !s.looking[id].quiet
}

// Watch looks again and again while the person has the page open, so that what they start, install or end shows there by itself, and
// once a minute while apps are connected, so that these can use an AI that was started after AnyOwl. It
// looks only where that costs nothing: at programs that were not there yet, and at addresses of this computer.
func (s *Shelf) Watch(ctx context.Context, seen func() bool) {
	for last := time.Now(); ; {
		select {
		case <-time.After(4 * time.Second):
		case <-ctx.Done():
			return
		}
		open := seen()
		if !open && (time.Since(last) < time.Minute || len(s.k.Apps()) == 0) {
			continue
		}
		last = time.Now()
		var all sync.WaitGroup
		for _, id := range s.IDs() {
			st, spec := s.State(id), s.spec(id)
			if open && s.Ready(id) && len(spec.Usage) > 0 && s.unmeasured(id) {
				go s.Measure(id)
			}
			if open && spec.Speaks == "cli" && st.Found {
				go s.AskNewest(ctx, id, false)
			}
			if open && s.Ready(id) {
				go s.AskAccount(ctx, id, false)
			}
			gone := false
			if st.Found && spec.Speaks == "cli" {
				_, err := os.Stat(st.Path)
				gone = err != nil
			}
			if s.Looked(id) && (gone || spec.Way == "local" || spec.Speaks == "cli" && !st.Found || st.Slow && time.Since(st.At) > 20*time.Second) {
				all.Add(1)
				go func() { defer all.Done(); s.look(ctx, id, true) }()
			}
		}
		all.Wait()
	}
}

// LookAll finds out about all of them.
func (s *Shelf) LookAll(ctx context.Context) {
	var all sync.WaitGroup
	for _, id := range s.IDs() {
		all.Add(1)
		go func() { defer all.Done(); s.Look(ctx, id) }()
	}
	all.Wait()
}

// State is what was last found out.
func (s *Shelf) State(id string) ai.State {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.states[id]
}

// AllLooked tells whether it was found out already how all of them are.
func (s *Shelf) AllLooked() bool {
	return !slices.ContainsFunc(s.IDs(), func(id string) bool { return !s.Looked(id) })
}

// Looked tells whether it was found out already how this AI is.
func (s *Shelf) Looked(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.states[id]
	return ok
}

// Ready tells whether an AI can be asked, as far as is known.
func (s *Shelf) Ready(id string) bool {
	st := s.State(id)
	return st.Found && st.SignedIn && st.Trouble == nil && !s.k.AI(id).Off
}

const (
	planFresh = 2 * time.Minute  // After this it is asked again before an app with a limit is answered.
	planShown = 10 * time.Minute // After this it is asked again while the person has the page open.
	planKnown = time.Hour        // For so long it is believed when it cannot be asked.
)

// Plans is what an AI last said of the person's plan, without what has started anew since.
func (s *Shelf) Plans(id string) []ai.Plan {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []ai.Plan{}
	if m := s.plans[id]; time.Since(m.at) < planKnown {
		for _, p := range m.Plans {
			if p.Resets.IsZero() || time.Now().Before(p.Resets) {
				out = append(out, p)
			}
		}
	}
	// Short windows first: 5 hours above 1 week above 1 month, within each group of limits.
	rank := func(kind string) int {
		switch kind {
		case "five_hour":
			return 0
		case "day":
			return 1
		case "seven_day":
			return 2
		case "month":
			return 3
		}
		return 4
	}
	group := map[string]int{}
	for _, p := range out {
		if _, ok := group[p.Model+p.Name]; !ok {
			group[p.Model+p.Name] = len(group)
		}
	}
	slices.SortStableFunc(out, func(a, b ai.Plan) int {
		if group[a.Model+a.Name] != group[b.Model+b.Name] {
			return group[a.Model+a.Name] - group[b.Model+b.Name]
		}
		return rank(a.Kind) - rank(b.Kind)
	})
	return out
}

// Measured is when an AI last said how much of the plan is used.
func (s *Shelf) Measured(id string) time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.plans[id].at
}

// Used is how much of the plan is gone, in percent, by the limit that is nearest. A limit of one model counts only for that model, or
// where it is not known which one answers. Not known when the AI did not say.
func (s *Shelf) Used(id, model string) (float64, bool) {
	if model == "" {
		model = s.State(id).Usual
	}
	most := 0.0
	for _, p := range s.Plans(id) {
		if p.Model == "" || model == "" || named(model, p.Model) {
			most = max(most, p.Used*100)
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	m := s.plans[id]
	return most, len(m.Plans) > 0 && time.Since(m.at) < planKnown
}

// named tells whether a model's id goes with a name that is made for people, as claude-opus-5-6 does with Opus.
func named(id, name string) bool {
	return slices.ContainsFunc(strings.FieldsFunc(strings.ToLower(name), func(r rune) bool { return !unicode.IsLetter(r) }), func(w string) bool {
		return len(w) > 2 && strings.Contains(strings.ToLower(id), w)
	})
}

// Tells says whether an app can be held to a part of the plan at this AI: it has a way to say how much is used, and did say it.
func (s *Shelf) Tells(id string) bool {
	spec := s.spec(id)
	s.mu.Lock()
	defer s.mu.Unlock()
	m, asked := s.plans[id]
	plan, _ := spec.Tells()
	return plan && (!asked || len(m.Plans) > 0)
}

// unmeasured tells whether it is a while ago that an AI said how much of the plan is used.
func (s *Shelf) unmeasured(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.asking[id] == nil && time.Since(s.plans[id].asked) > planShown
}

// Measure asks an AI how much of the plan is used, unless it said so just now. It uses nothing up.
func (s *Shelf) Measure(id string) {
	spec := s.spec(id)
	c, ok := s.drivers[spec.Speaks].(ai.Teller)
	if !ok || len(spec.Usage) == 0 {
		return
	}
	s.mu.Lock()
	if time.Since(s.plans[id].asked) < planFresh {
		s.mu.Unlock()
		return
	}
	if at := s.asking[id]; at != nil {
		s.mu.Unlock()
		<-at
		return
	}
	at := make(chan struct{})
	s.asking[id] = at
	s.mu.Unlock()
	said := c.Tell(context.Background(), s.Specs(id), s.set(id), func(spec ai.Spec) []ai.Tell { return spec.Usage })
	s.noteFields(id, "usage", said)
	s.mu.Lock()
	delete(s.asking, id)
	s.mu.Unlock()
	s.noteTold(id, said)
	close(at)
}

func (s *Shelf) noteTold(id string, said ai.Told) {
	now := time.Now()
	s.mu.Lock()
	m := s.plans[id]
	m.asked = now
	// Asked too often it says nothing for a while; what it said before still holds.
	if !said.Nothing() || now.Sub(m.at) > planKnown {
		m.Told, m.at = said, now
	}
	s.plans[id] = m
	s.mu.Unlock()
	s.changed()
}

// noteWhole remembers whether an answer in words could come as it was written.
func (s *Shelf) noteWhole(id string, why *ai.Whole) {
	s.mu.Lock()
	st := s.states[id]
	same := st.Whole == nil && why == nil || st.Whole != nil && why != nil && *st.Whole == *why
	st.Whole = why
	s.states[id] = st
	s.mu.Unlock()
	if !same {
		s.changed()
	}
}

// noteOut remembers that an AI said nobody is signed in, so that the page shows it.
func (s *Shelf) noteOut(id string) {
	s.mu.Lock()
	st := s.states[id]
	st.SignedIn, st.At = false, time.Now()
	s.states[id] = st
	s.mu.Unlock()
	s.changed()
}

// About is an AI as an app sees it: what it can do, never where it is or whose it is.
type About struct {
	Can    ai.Can     `json:"can"`
	ID     string     `json:"id"`
	Models []ai.Model `json:"models"`
	Name   string     `json:"name"`
	Ready  bool       `json:"ready"`
	Way    string     `json:"way"`
	Choose bool       `json:"choose,omitempty"`  // This app may choose this AI for a question.
	Usual  bool       `json:"default,omitempty"` // The one that answers when the app names none.
	Direct bool       `json:"-"`                 // Not at the address in OpenAI's format.
}

// For lists the AIs an app may be answered by, the one it would get first. A program on this computer is told of those that are here and
// not ready too, so that it can say what is missing; a site or a phone has no business knowing.
func (s *Shelf) For(a keep.App) []About {
	out := []About{}
	for _, id := range s.IDs() {
		if a.Rights.Choose {
			// What it may choose from: the AIs allowed to it, and the one chosen for it, which answers when it names none.
			if id != a.AI && len(a.Rights.AIs) > 0 && !slices.Contains(a.Rights.AIs, id) {
				continue
			}
			if id != a.AI && len(a.Rights.AIs) == 0 && s.spec(id).Way == "key" {
				continue
			}
		} else if a.AI != "" && a.AI != id {
			continue
		}
		spec, st := s.spec(id), s.State(id)
		here := st.Found && (spec.Way != "key" || st.SignedIn) || a.AI == id
		if ready := s.Ready(id); !ready && (a.Kind != keep.Local || !here) {
			continue
		}
		can := spec.Can
		can.Stream = spec.Flows(false) && st.Whole == nil
		can.Web = a.Rights.Web && s.Searches(id)
		can.Folders = can.Folders && len(a.Rights.Folders) > 0
		if !can.Folders {
			can.Commands, can.Connected = nil, false
		} else {
			can.Commands = slices.DeleteFunc(slices.Clone(can.Commands), func(c string) bool {
				return c == keep.CommandsBox && !st.Box || c == keep.CommandsNo && spec.NeedsCommands() && !(st.Box && spec.Shuts())
			})
		}
		models := make([]ai.Model, 0, len(st.Models))
		for _, m := range st.Models {
			models = append(models, ai.Model{ID: m.ID, Name: m.Name}) // What else is known of it is for the person.
		}
		choose := a.Rights.Choose && (len(a.Rights.AIs) == 0 && spec.Way != "key" || slices.Contains(a.Rights.AIs, id))
		out = append(out, About{Can: can, ID: id, Models: models, Name: s.told(id), Ready: s.Ready(id), Way: spec.Way, Choose: choose, Direct: spec.Direct})
	}
	usual := slices.IndexFunc(out, func(b About) bool { return b.ID == a.AI })
	if usual < 0 {
		usual = slices.IndexFunc(out, func(b About) bool { return b.Ready })
	}
	if usual >= 0 {
		out[usual].Usual = true
	}
	return out
}

// Searches tells whether an AI can search the web now.
func (s *Shelf) Searches(id string) bool { return s.Ready(id) && s.unsearched(id) == "" }

// unsearched says to an app why an AI does not search, or nothing. Where its company takes money for each search, or another company searches, that waits for the person.
func (s *Shelf) unsearched(id string) string {
	spec, name := s.spec(id), s.told(id)
	switch q := spec.Search; {
	case !spec.Can.Web:
		return name + " cannot search the web here"
	case q != nil && q.Costs > 0 && !s.k.AI(id).Search:
		return name + " costs extra for each search, so the person must switch that on in AnyOwl first"
	case q != nil && q.Service != "" && !s.k.AI(id).Search:
		return name + " searches with " + q.Service + ", so the person must switch that on in AnyOwl first"
	}
	return ""
}

// Name is what the person calls an AI: the product's own name (Grok Build, not Grok; Claude Code, not Claude). A service of
// their own has the name they gave it, or else that of its address.
func (s *Shelf) Name(id string) string {
	if set := s.k.AI(id); s.spec(id).Place != "" {
		if set.Name != "" {
			return set.Name
		}
		if u, err := url.Parse(set.Address); err == nil && u.Host != "" {
			return u.Host
		}
	}
	return s.spec(id).Name
}

// told is what apps hear: the same name, by what the person pays for and not by the program that it goes through, but never where a
// service of their own is.
func (s *Shelf) told(id string) string {
	spec := s.spec(id)
	if spec.Plan != "" {
		return spec.Plan
	}
	return spec.Name
}

func (s *Shelf) spec(id string) ai.Spec {
	specs, st := s.Specs(id), s.State(id)
	for _, one := range specs {
		if one.Since() == st.Adapter {
			return one
		}
	}
	if len(specs) > 0 {
		return specs[0]
	}
	return ai.Spec{}
}

// Folders are where programs are looked for.
func (s *Shelf) Folders() []string { return s.finder.Folders() }
