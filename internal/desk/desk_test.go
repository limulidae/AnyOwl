package desk

import (
	"cmp"
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/limulidae/AnyOwl/adapters"
	"github.com/limulidae/AnyOwl/internal/ai"
	"github.com/limulidae/AnyOwl/internal/keep"
	"github.com/limulidae/AnyOwl/internal/standin"
)

func TestShareOfThePlan(t *testing.T) {
	k, err := keep.Open(filepath.Join(t.TempDir(), "keep"))
	if err != nil {
		t.Fatal(err)
	}
	defer k.Close()
	model := httptest.NewServer(&standin.Server{})
	defer model.Close()
	all, _ := ai.Load(adapters.Files)
	d := New(k, map[string][]ai.Spec{"ollama": all["ollama"]})
	defer d.Halt()
	_ = k.SetAI("ollama", keep.AI{Address: model.URL + "/v1"})
	a, _, err := k.Add(keep.App{Kind: keep.Local, Name: "Notes", Rights: keep.Rights{Most: 10, Share: 50}})
	if err != nil {
		t.Fatal(err)
	}
	ask := func() Event {
		t.Helper()
		r, bad := d.Ask(a, Question{Text: "x"})
		if bad != nil {
			t.Fatal(bad)
		}
		e, _ := r.Wait(context.Background())
		return e
	}
	if e := ask(); e.Code != ShareDark {
		t.Fatal("nothing is known of the plan, and it was asked", e)
	}
	d.Shelf.noteTold("ollama", ai.Told{Plans: []ai.Plan{{Kind: "five_hour", Used: 0.2, Resets: time.Now().Add(time.Hour)}, {Kind: "seven_day", Used: 0.4, Resets: time.Now().Add(time.Hour)}}})
	if e := ask(); e.Type != "done" {
		t.Error(e)
	}
	d.Shelf.noteTold("ollama", ai.Told{}) // It says nothing for once: what it said before still holds.
	if e := ask(); e.Type != "done" {
		t.Error(e)
	}
	d.Shelf.noteTold("ollama", ai.Told{Plans: []ai.Plan{{Kind: "five_hour", Used: 0.2, Resets: time.Now().Add(time.Hour)}, {Kind: "seven_day", Used: 0.5, Resets: time.Now().Add(time.Hour)}}})
	if e := ask(); e.Code != ShareUsed {
		t.Error(e)
	}
	d.Shelf.noteTold("ollama", ai.Told{Plans: []ai.Plan{{Kind: "seven_day", Used: 0.5, Resets: time.Now().Add(-time.Second)}}})
	if e := ask(); e.Type != "done" {
		t.Error("the week began anew, and it is still refused", e)
	}
	d.Shelf.noteTold("ollama", ai.Told{Plans: []ai.Plan{{Kind: "seven_day", Used: 0.1}, {Kind: "seven_day", Model: "Opus", Used: 0.9}}})
	for model, want := range map[string]float64{"claude-opus-5-6": 90, "claude-haiku-5-5": 10} {
		if used, known := d.Shelf.Used("ollama", model); used != want || !known {
			t.Errorf("with %q %v is used, not %v", model, used, want)
		}
	}
}

// What an AI answered is written down by the names of its fields alone, and one that gave nothing is told as such.
func TestAnswers(t *testing.T) {
	k, err := keep.Open(filepath.Join(t.TempDir(), "keep"))
	if err != nil {
		t.Fatal(err)
	}
	all, _ := ai.Load(adapters.Files)
	d := New(k, map[string][]ai.Spec{"openrouter": all["openrouter"], "groq": all["groq"]})
	defer d.Halt()
	s := d.Shelf
	s.states["openrouter"], s.states["groq"] = ai.State{SignedIn: true}, ai.State{SignedIn: true}
	if s.Silent("openrouter") {
		t.Error("it was not asked yet")
	}
	s.noteFields("openrouter", "usage", ai.Told{Fields: []string{"data.owner"}})
	s.noteTold("openrouter", ai.Told{})
	if !s.Silent("openrouter") || s.Silent("groq") {
		t.Error("silent is only one that was asked and gave nothing")
	}
	b, _ := os.ReadFile(filepath.Join(k.Dir, "answers.json"))
	if !strings.Contains(string(b), `"data.owner"`) || !strings.Contains(string(b), `"shown": false`) {
		t.Error(string(b))
	}
	s.noteTold("openrouter", ai.Told{Money: []ai.Money{{Kind: "balance", Amount: 7}}})
	if s.Silent("openrouter") || len(s.Money("openrouter")) != 1 {
		t.Error(s.Money("openrouter"))
	}
	s.states["openrouter"] = ai.State{}
	if len(s.Money("openrouter")) != 0 {
		t.Error("the key is gone, and its balance is still told")
	}
}

// How commands are run is never more than the person allowed, nor than the app wants for this one question.
func TestCommandsAreHeld(t *testing.T) {
	k, err := keep.Open(filepath.Join(t.TempDir(), "keep"))
	if err != nil {
		t.Fatal(err)
	}
	defer k.Close()
	all, _ := ai.Load(adapters.Files)
	shut, open := all["codex"][0], all["codex"][0]
	p := *shut.Program
	p.Box = map[string]ai.Box{ai.System(): {}}
	shut.AI, shut.Program = "shut", &p
	q := p
	q.Box = map[string]ai.Box{ai.System(): {Reads: true}}
	open.AI, open.Program = "open", &q
	claude := all["claude"][0]
	claude.AI = "asks"
	bare := claude
	bare.AI = "bare" // Asks, and has no sandbox here.
	d := New(k, map[string][]ai.Spec{"asks": {claude}, "bare": {bare}, "shut": {shut}, "open": {open}})
	defer d.Halt()
	for _, id := range []string{"asks", "shut", "open"} {
		d.Shelf.states[id] = ai.State{Box: true}
	}
	for _, c := range []struct{ right, wants, ai, way string }{
		{"no", "", "asks", "no"}, {"no", "", "shut", "no"}, {"no", "", "open", "-"}, {"yes", "", "open", "-"}, {"yes", "", "asks", "no"},
		{"yes", "true", "asks", "yes"}, {"yes", `"yes"`, "shut", "yes"}, {"ask", `"yes"`, "asks", "ask"}, {"ask", "true", "shut", "-"},
		{"yes", `"ask"`, "asks", "ask"}, {"yes", `"ask"`, "shut", "-"}, {"yes", `"box"`, "asks", "box"}, {"yes", `"box"`, "bare", "-"}, {"yes", `"box"`, "open", "box"},
		{"box", `"ask"`, "asks", "ask"}, {"ask", `"box"`, "asks", "ask"}, {"ask", `"box"`, "shut", "-"},
		{"ask_or_box", "true", "asks", "ask"}, {"ask_or_box", "true", "bare", "ask"}, {"ask_or_box", "true", "shut", "box"}, {"yes", `"ask_or_box"`, "shut", "box"},
		{"", "true", "asks", "no"}, {"nonsense", "true", "asks", "no"},
	} {
		var q Question
		if err := json.Unmarshal([]byte(`{"text":"x","folder":"/x","commands":`+cmp.Or(c.wants, "false")+`}`), &q); err != nil {
			t.Fatal(err)
		}
		way, why := d.way(keep.App{Rights: keep.Rights{Commands: c.right}}, q, c.ai)
		if why != "" {
			way = "-"
		}
		if way != c.way {
			t.Errorf("%+v: %s %s", c, way, why)
		}
	}
	// One AI may be allowed more than the app, or less, and none gets the right of another.
	own := keep.App{Rights: keep.Rights{Commands: "ask", CommandsFor: map[string]string{"shut": "yes", "asks": "no", "open": "nonsense"}}}
	for id, want := range map[string]string{"shut": "yes", "asks": "no", "bare": "ask", "open": "-"} {
		way, why := d.way(own, Question{Folder: "/x", Commands: keep.CommandsYes}, id)
		if why != "" {
			way = "-"
		}
		if way != want {
			t.Errorf("%s with rights of its own: %s %s", id, way, why)
		}
	}
	if way, why := d.way(own, Question{Folder: "/x", Commands: keep.CommandsBox}, "shut"); way != "box" || why != "" {
		t.Errorf("a question wants less than the AI may: %s %s", way, why)
	}
	for _, id := range []string{"asks", "bare", "shut"} {
		d.Shelf.states[id] = ai.State{Found: true, SignedIn: true, Box: id != "bare"}
	}
	for _, c := range []struct {
		app, own, ai, code string
	}{{"no", "shut", "asks", NotAllowed}, {"no", "shut", "shut", ""}, {"ask", "shut", "shut", ""}, {"ask", "shut", "bare", ""}, {"ask", "", "shut", ai.Cannot}, {"no", "", "shut", NotAllowed}, {"no", "shut", "", ""}} {
		a := keep.App{Kind: keep.Local, Rights: keep.Rights{Commands: c.app, CommandsFor: map[string]string{c.own: "yes"}}}
		ids, code, said := d.choose(context.Background(), a, Question{AI: c.ai, Folder: "/x", Commands: keep.CommandsYes}, nil)
		if code != c.code || code == "" && c.ai != "" && ids[0] != c.ai || c.ai == "" && !slices.Equal(ids, []string{"shut"}) {
			t.Errorf("%+v: %v %s %s", c, ids, code, said)
		}
	}
	for _, odd := range []string{`"all"`, `1`, `["yes"]`, `"Yes"`} {
		var q Question
		if json.Unmarshal([]byte(`{"text":"x","commands":`+odd+`}`), &q) == nil {
			t.Errorf("%s was taken", odd)
		}
	}
}

// Only the AI that is named, or none: also when it has reached its limit, when the person chose another one, and in a conversation.
func TestOnly(t *testing.T) {
	k, err := keep.Open(filepath.Join(t.TempDir(), "keep"))
	if err != nil {
		t.Fatal(err)
	}
	defer k.Close()
	one, two := &standin.Server{}, &standin.Server{}
	first, second := httptest.NewServer(one), httptest.NewServer(two)
	defer first.Close()
	defer second.Close()
	all, _ := ai.Load(adapters.Files)
	d := New(k, map[string][]ai.Spec{"ollama": all["ollama"], "lmstudio": all["lmstudio"]})
	defer d.Halt()
	_ = k.SetAI("ollama", keep.AI{Address: first.URL + "/v1"})
	_ = k.SetAI("lmstudio", keep.AI{Address: second.URL + "/v1"})
	_ = k.Set(keep.Settings{MoveOn: true, Order: []string{"lmstudio", "ollama"}})
	a, _, err := k.Add(keep.App{Kind: keep.Local, Name: "Notes", Rights: keep.Rights{Most: 50}})
	if err != nil {
		t.Fatal(err)
	}
	ask := func(q Question) Event {
		t.Helper()
		r, bad := d.Ask(a, q)
		if bad != nil {
			return *bad
		}
		e, _ := r.Wait(context.Background())
		return e
	}
	if e := ask(Question{Text: "x", Only: true}); e.Code != BadRequest {
		t.Error("only whom?", e)
	}
	e := ask(Question{Text: "x", AI: "ollama", Only: true, Remember: true})
	if e.Type != "done" || e.AI != "ollama" {
		t.Error(e)
	}
	two.Forget()
	one.Limit = true
	if e := ask(Question{Text: "x", AI: "ollama", Only: true}); e.Code != ai.Limit {
		t.Error("the limit was not told", e)
	}
	if e := ask(Question{Text: "x", AI: "ollama"}); e.Type != "done" || e.AI != "lmstudio" {
		t.Error("a mere wish holds back the next one", e)
	}
	two.Forget()
	one.Limit = false
	if e := ask(Question{Text: "x", AI: "lmstudio", Only: true, After: e.Conversation}); e.Code != BadRequest {
		t.Error(e)
	}
	if err := k.Change(a.ID, func(b *keep.App) { b.AI = "lmstudio" }); err != nil {
		t.Fatal(err)
	}
	if e := ask(Question{Text: "x", AI: "ollama", Only: true}); e.Code != NotAllowed {
		t.Error("another one that the person chose", e)
	}
	if len(two.Asked()) > 0 {
		t.Error("it was sent to another AI")
	}
	// The model holds as the AI does.
	for _, c := range []struct{ ai, model, wants, code string }{
		{"", "", "stand-in-small", ""}, {"ollama", "", "stand-in-small", ""}, {"ollama", "stand-in-small", "stand-in-small", ""},
		{"ollama", "stand-in-large", "stand-in-small", NotAllowed}, {"", "stand-in-large", "stand-in-small", NotAllowed}, {"ollama", "stand-in-large", "", ""},
	} {
		one.Forget()
		if err := k.Change(a.ID, func(b *keep.App) { b.AI, b.Model = c.ai, c.model }); err != nil {
			t.Fatal(err)
		}
		e := ask(Question{Text: "x", AI: "ollama", Model: c.wants, Only: true})
		if e.Code != c.code || c.code != "" && len(one.Asked()) > 0 || c.code == "" && c.wants != "" && e.Model != c.wants {
			t.Errorf("%+v: %+v", c, e)
		}
	}
	_ = k.SetAI("ollama", keep.AI{Address: first.URL + "/v1", Model: "stand-in-large"})
	if err := k.Change(a.ID, func(b *keep.App) { b.Model = "" }); err != nil {
		t.Fatal(err)
	}
	if e := ask(Question{Text: "x", AI: "ollama", Model: "stand-in-small", Only: true}); e.Type != "done" || e.Model != "stand-in-small" {
		t.Error("the usual model of the AI came first", e)
	}
}

// An AI whose company forbids passing it on as a model answers what is asked of it, and stands in for nothing else.
func TestDirect(t *testing.T) {
	k, err := keep.Open(filepath.Join(t.TempDir(), "keep"))
	if err != nil {
		t.Fatal(err)
	}
	defer k.Close()
	one, two := &standin.Server{}, &standin.Server{}
	first, second := httptest.NewServer(one), httptest.NewServer(two)
	defer first.Close()
	defer second.Close()
	all, _ := ai.Load(adapters.Files)
	direct := all["lmstudio"][0]
	direct.Direct, direct.Can.Web = true, true
	d := New(k, map[string][]ai.Spec{"ollama": all["ollama"], "lmstudio": {direct}})
	defer d.Halt()
	_ = k.SetAI("ollama", keep.AI{Address: first.URL + "/v1"})
	_ = k.SetAI("lmstudio", keep.AI{Address: second.URL + "/v1"})
	_ = k.Set(keep.Settings{MoveOn: true})
	a, _, err := k.Add(keep.App{Kind: keep.Local, Name: "Notes", Rights: keep.Rights{Most: 50, Web: true}})
	if err != nil {
		t.Fatal(err)
	}
	ask := func(q Question) Event {
		t.Helper()
		q.Text = "x"
		r, bad := d.Ask(a, q)
		if bad != nil {
			return *bad
		}
		e, _ := r.Wait(context.Background())
		return e
	}
	if ids := d.Shelf.IDs(); ids[0] != "ollama" { // By their names it would be the other way round.
		t.Error("it comes before those that may answer everywhere", ids)
	}
	if e := ask(Question{AI: "lmstudio"}); e.Type != "done" || e.AI != "lmstudio" {
		t.Error("asked for by name", e)
	}
	if e := ask(Question{Web: true}); e.Code != ai.Cannot {
		t.Error("it searched in place of one that cannot", e)
	}
	if e := ask(Question{AI: "lmstudio", Door: true}); e.Code != ai.Cannot {
		t.Error("asked for by name at the address in OpenAI's format", e)
	}
	two.Forget()
	one.Limit = true
	if e := ask(Question{}); e.Code != ai.Limit {
		t.Error("it took the place of another at a limit", e)
	}
	one.Limit = false
	_ = k.Set(keep.Settings{MoveOn: true, Order: []string{"lmstudio", "ollama"}})
	if e := ask(Question{Door: true}); e.Type != "done" || e.AI != "ollama" {
		t.Error("the next one that may did not answer there", e)
	}
	if len(two.Asked()) > 0 {
		t.Error("it was asked all the same")
	}
	if e := ask(Question{Web: true}); e.Type != "done" || e.AI != "lmstudio" {
		t.Error("the person put it first", e)
	}
	two.Limit = true
	if e := ask(Question{}); e.Type != "done" || e.AI != "ollama" {
		t.Error("another one may take its place", e)
	}
}

// Waiting for a place takes nothing from the time that an app gave a question.
func TestTheClockWaits(t *testing.T) {
	r := &Run{At: time.Now().Add(-time.Hour), Began: time.Now().Add(-time.Minute), spent: 30 * time.Second}
	if d := r.took(); d < 29*time.Second || d > 31*time.Second {
		t.Error(d)
	}
}

func TestObject(t *testing.T) {
	for in, want := range map[string]string{
		`{"a":1}`: `{"a":1}`, "```json\n{\"a\":[1]}\n```": `{"a":[1]}`, "Here it is: {\"a\":\"}\"} Good?": `{"a":"}"}`, `[]`: `[]`, `none`: "", `{"a":`: "", "use {} or {\"b\":2}": `{"b":2}`,
	} {
		got, _ := object(in)
		if string(got) != want {
			t.Errorf("%q: %q", in, got)
		}
	}
}

func TestErrorsAreWhole(t *testing.T) {
	seen := map[string]bool{}
	for _, m := range Errors {
		if m.Code == "" || m.Message == "" || m.Fix == "" || m.Status < 400 || seen[m.Code] {
			t.Errorf("%+v", m)
		}
		seen[m.Code] = true
	}
	b, _ := json.Marshal(Say("nonsense", ""))
	if string(b) == "" {
		t.Error("an unknown code has no words")
	}
}

// What an app asked for is kept for a while, but a chatty app does not fill the memory.
func TestOldAnswersGo(t *testing.T) {
	d := &Desk{runs: map[string]*Run{}, stops: map[string]time.Time{}}
	put := func(app, id string, ago time.Duration, size int) {
		d.runs[key(app, id)] = &Run{App: keep.App{ID: app}, Q: Question{ID: id}, ended: time.Now().Add(-ago), size: size}
	}
	put("big", "newest", time.Second, keptSize*2)
	put("big", "older", time.Minute, 10)
	put("small", "late", keptFor+time.Second, 10)
	for i := range keptMost + 5 {
		put("many", string(rune('a'+i)), time.Duration(i)*time.Second, 10)
	}
	d.runs[key("big", "running")] = &Run{App: keep.App{ID: "big"}}
	d.sweep()
	if d.Find("big", "newest") == nil || d.Find("big", "running") == nil || d.Find("big", "older") != nil || d.Find("small", "late") != nil || d.Find("many", "a") == nil {
		t.Error("the wrong answers were kept")
	}
	if len(d.runs) != keptMost+2 {
		t.Error(len(d.runs), "are kept")
	}
}

// An app the person let choose picks the AI and model for each question, within what was allowed to it, and nothing else.
func TestAppChooses(t *testing.T) {
	k, err := keep.Open(filepath.Join(t.TempDir(), "keep"))
	if err != nil {
		t.Fatal(err)
	}
	defer k.Close()
	all, _ := ai.Load(adapters.Files)
	d := New(k, map[string][]ai.Spec{"ollama": all["ollama"], "openrouter": all["openrouter"]})
	defer d.Halt()
	for _, id := range []string{"ollama", "openrouter"} {
		d.Shelf.states[id] = ai.State{Found: true, SignedIn: true, Models: []ai.Model{{ID: "m1", Name: "M1"}}}
	}
	app := keep.App{Kind: keep.Local, Name: "Notes", AI: "ollama", Rights: keep.Rights{Most: 10, Choose: true, AIs: []string{"ollama"}}}
	if ids, code, _ := d.choose(context.Background(), app, Question{Text: "x", AI: "ollama", Model: "m1"}, nil); code != "" || len(ids) != 1 || ids[0] != "ollama" {
		t.Error("allowed choice refused", ids, code)
	}
	if got := d.model(app, Question{AI: "ollama", Model: "m1"}, "ollama"); got != "m1" {
		t.Error("chosen model not taken", got)
	}
	if _, code, _ := d.choose(context.Background(), app, Question{Text: "x", AI: "openrouter"}, nil); code != NotAllowed {
		t.Error("an AI not allowed to it was let through", code)
	}
	if _, code, _ := d.choose(context.Background(), app, Question{Text: "x", AI: "ollama", Model: "nope"}, nil); code != ai.Cannot {
		t.Error("a model that is not there was let through", code)
	}
	// Paid for by the question: only when the person allowed it by name.
	app.Rights.AIs = nil
	if _, code, _ := d.choose(context.Background(), app, Question{Text: "x", AI: "openrouter"}, nil); code != NotAllowed {
		t.Error("a paid AI was chosen without being allowed by name", code)
	}
	app.Rights.AIs = []string{"openrouter"}
	if ids, code, _ := d.choose(context.Background(), app, Question{Text: "x", AI: "openrouter", Model: "m1"}, nil); code != "" || len(ids) != 1 {
		t.Error("a paid AI allowed by name was refused", ids, code)
	}
	// Without the right, the person's choice for the app still comes first.
	app.Rights.Choose = false
	if ids, code, _ := d.choose(context.Background(), app, Question{Text: "x", AI: "openrouter"}, nil); code != "" || len(ids) == 0 || ids[0] != "ollama" {
		t.Error("the person's choice did not come first", ids, code)
	}
}
