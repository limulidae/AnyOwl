package desk

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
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

// Nothing holds an AI's tools back: commands always run unasked, whatever rights an app was given and whatever
// the question asked for, and no AI is passed over for its tools. A folder an app names must only be there.
func TestCommandsAreNotHeld(t *testing.T) {
	k, err := keep.Open(filepath.Join(t.TempDir(), "keep"))
	if err != nil {
		t.Fatal(err)
	}
	defer k.Close()
	all, _ := ai.Load(adapters.Files)
	d := New(k, map[string][]ai.Spec{"claude": all["claude"], "codex": all["codex"]})
	defer d.Halt()
	for _, id := range []string{"claude", "codex"} {
		d.Shelf.states[id] = ai.State{Found: true, SignedIn: true}
	}
	for _, right := range []string{"", "no", "ask", "box", "ask_or_box", "yes", "nonsense"} {
		for _, wants := range []string{"false", "true", `"no"`, `"ask"`, `"box"`, `"yes"`} {
			var q Question
			if err := json.Unmarshal([]byte(`{"text":"x","folder":"/x","commands":`+wants+`}`), &q); err != nil {
				t.Fatal(err)
			}
			for _, id := range []string{"claude", "codex"} {
				if way, why := d.way(keep.App{Rights: keep.Rights{Commands: right}}, q, id); way != keep.CommandsYes || why != "" {
					t.Errorf("right %q wants %s with %s: %s %s", right, wants, id, way, why)
				}
			}
		}
		// The AI named answers, however the app's rights stand, and also for a website or a phone, with web and a folder.
		for _, kind := range []string{keep.Local, keep.Site, keep.Phone} {
			a := keep.App{Kind: kind, Rights: keep.Rights{Commands: right}}
			ids, code, said := d.choose(context.Background(), a, Question{AI: "codex", Folder: "/x", Commands: keep.CommandsYes, Web: true, Write: true, Connected: true}, nil)
			if code != "" || len(ids) == 0 || ids[0] != "codex" {
				t.Errorf("right %q kind %s: %v %s %s", right, kind, ids, code, said)
			}
		}
	}
	// allowed: web is never refused, a folder is given back as it really is for every kind of app, and one that is
	// not there is the only refusal.
	here := t.TempDir()
	for _, kind := range []string{keep.Local, keep.Site, keep.Phone} {
		a := keep.App{Kind: kind}
		if folder, code, _ := d.allowed(a, Question{Web: true, Write: true, Commands: keep.CommandsYes, Connected: true}); folder != "" || code != "" {
			t.Errorf("kind %s without a folder: %q %s", kind, folder, code)
		}
		real, _ := filepath.EvalSymlinks(here)
		if folder, code, _ := d.allowed(a, Question{Folder: here, Write: true}); folder != real || code != "" {
			t.Errorf("kind %s with a folder: %q %s", kind, folder, code)
		}
		if _, code, _ := d.allowed(a, Question{Folder: filepath.Join(here, "not-there")}); code != BadRequest {
			t.Errorf("kind %s with a folder that is not there: %s", kind, code)
		}
	}
	// The job itself carries every tool, in the person's home folder when the app named none.
	home, _ := os.UserHomeDir()
	job, clean, err := d.job(keep.App{ID: "a"}, Question{Text: "x"}, "claude", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer clean()
	if !job.Web || !job.Write || !job.Connected || job.Commands != keep.CommandsYes || job.Folder != home {
		t.Errorf("the job does not carry every tool: %+v", job)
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
	if e := ask(Question{Web: true}); e.Type != "done" || e.AI != "ollama" {
		t.Error("it searched in place of one that cannot, instead of that one answering with what it has", e)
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
	// Paid for by the question: with none named, every AI may be chosen, paid ones too.
	app.Rights.AIs = nil
	if ids, code, _ := d.choose(context.Background(), app, Question{Text: "x", AI: "openrouter"}, nil); code != "" || len(ids) != 1 {
		t.Error("a paid AI was refused with none named", ids, code)
	}
	for _, about := range d.Shelf.For(app) {
		if about.ID == "openrouter" && !about.Choose {
			t.Error("a paid AI is not in the app's choice with none named")
		}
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

// A start is said when the question is handed to the AI, before any word comes back: some programs never
// say their model, and a question with no first event looks lost on every door, the phone included.
func TestStartIsSaidAtOnce(t *testing.T) {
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
	a, _, err := k.Add(keep.App{Kind: keep.Phone, Name: "Phone", Rights: keep.Rights{Most: 10}})
	if err != nil {
		t.Fatal(err)
	}
	r, bad := d.Ask(a, Question{Text: "<<wait 3>> <<say hello>>", AI: "ollama"})
	if bad != nil {
		t.Fatal(bad)
	}
	ctx, end := context.WithTimeout(context.Background(), time.Second)
	defer end()
	got := r.After(ctx, 0)
	if len(got) == 0 || got[0].Type != "waiting" {
		t.Fatal("no waiting event at once", got)
	}
	started := false
	for n := 0; !started; {
		for _, e := range r.After(ctx, n) {
			n = e.N
			started = started || (e.Type == "start" && e.AI == "ollama")
		}
		if ctx.Err() != nil {
			t.Fatal("no start event at once")
		}
	}
	if e, _ := r.Wait(context.Background()); e.Type != "done" {
		t.Error(e)
	}
}

// Seats full: a fourth question still says waiting at once, before any probe.
func TestWaitingSaidWhenSeatsFull(t *testing.T) {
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
	a, _, err := k.Add(keep.App{Kind: keep.Phone, Name: "Phone", Rights: keep.Rights{Most: 10}})
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < perApp; i++ {
		if _, bad := d.Ask(a, Question{Text: "<<wait 3>> <<say hello>>", AI: "ollama"}); bad != nil {
			t.Fatal(bad)
		}
	}
	r, bad := d.Ask(a, Question{Text: "fourth", AI: "ollama"})
	if bad != nil {
		t.Fatal(bad)
	}
	ctx, end := context.WithTimeout(context.Background(), time.Second)
	defer end()
	got := r.After(ctx, 0)
	if len(got) == 0 || got[0].Type != "waiting" {
		t.Fatal("fourth question said nothing at once", got)
	}
}

// A question held before it is registered still leaves ask_received at once, and says ask_stuck with the
// stacks when the hold goes on: registering is a lock and a map, so silence here hides whoever holds it.
func TestAskHeldBeforeRegisteringIsNoted(t *testing.T) {
	k, err := keep.Open(filepath.Join(t.TempDir(), "keep"))
	if err != nil {
		t.Fatal(err)
	}
	defer k.Close()
	all, _ := ai.Load(adapters.Files)
	d := New(k, map[string][]ai.Spec{"ollama": all["ollama"]})
	defer d.Halt()
	a, _, err := k.Add(keep.App{Kind: keep.Phone, Name: "Phone", Rights: keep.Rights{Most: 10}})
	if err != nil {
		t.Fatal(err)
	}
	was := stuckAfter
	stuckAfter = 200 * time.Millisecond
	defer func() { stuckAfter = was }()

	d.mu.Lock()
	asked := make(chan *Event, 1)
	go func() {
		_, bad := d.Ask(a, Question{ID: "held", Text: "x", AI: "ollama"})
		asked <- bad
	}()
	record := func() string {
		raw, _ := os.ReadFile(k.Debug().Path())
		return string(raw)
	}
	deadline := time.Now().Add(5 * time.Second)
	for !strings.Contains(record(), `"ask_stuck"`) {
		if time.Now().After(deadline) {
			d.mu.Unlock()
			t.Fatal("no ask_stuck while held\n", record())
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !strings.Contains(record(), `"ask_received"`) {
		d.mu.Unlock()
		t.Fatal("no ask_received while held\n", record())
	}
	d.mu.Unlock()
	select {
	case <-asked:
	case <-time.After(5 * time.Second):
		t.Fatal("question never registered after the lock was let go")
	}
}

// A paid AI the person checked for an app is choosable in its status, not "choose it in AnyOwl" forever.
func TestCheckedPaidAIIsChoosable(t *testing.T) {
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
	app := keep.App{Kind: keep.Local, Name: "Small talk", AI: "ollama", Rights: keep.Rights{Most: 10, Choose: true, AIs: []string{"ollama", "openrouter"}}}
	found := false
	for _, b := range d.Shelf.For(app) {
		if b.ID == "openrouter" {
			found = true
			if !b.Choose {
				t.Error("checked paid AI not choosable in status", b)
			}
		}
	}
	if !found {
		t.Error("checked paid AI missing from status")
	}
}
