package desk

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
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
	d.Shelf.notePlans("ollama", []ai.Plan{{Kind: "five_hour", Used: 0.2, Resets: time.Now().Add(time.Hour)}, {Kind: "seven_day", Used: 0.4, Resets: time.Now().Add(time.Hour)}})
	if e := ask(); e.Type != "done" {
		t.Error(e)
	}
	d.Shelf.notePlans("ollama", nil) // It says nothing for once: what it said before still holds.
	if e := ask(); e.Type != "done" {
		t.Error(e)
	}
	d.Shelf.notePlans("ollama", []ai.Plan{{Kind: "five_hour", Used: 0.2, Resets: time.Now().Add(time.Hour)}, {Kind: "seven_day", Used: 0.5, Resets: time.Now().Add(time.Hour)}})
	if e := ask(); e.Code != ShareUsed {
		t.Error(e)
	}
	d.Shelf.notePlans("ollama", []ai.Plan{{Kind: "seven_day", Used: 0.5, Resets: time.Now().Add(-time.Second)}})
	if e := ask(); e.Type != "done" {
		t.Error("the week began anew, and it is still refused", e)
	}
	d.Shelf.notePlans("ollama", []ai.Plan{{Kind: "seven_day", Used: 0.1}, {Kind: "seven_day", Model: "Opus", Used: 0.9}})
	for model, want := range map[string]float64{"claude-opus-5-6": 90, "claude-haiku-5-5": 10} {
		if used, known := d.Shelf.Used("ollama", model); used != want || !known {
			t.Errorf("with %q %v is used, not %v", model, used, want)
		}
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
