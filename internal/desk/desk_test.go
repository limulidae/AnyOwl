package desk

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/limulidae/ai-porter/adapters"
	"github.com/limulidae/ai-porter/internal/ai"
	"github.com/limulidae/ai-porter/internal/keep"
	"github.com/limulidae/ai-porter/internal/standin"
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
	if e := ask(); e.Type != "done" {
		t.Fatal("nothing is known of the plan, and it was refused", e)
	}
	d.Shelf.notePlan("ollama", ai.Plan{Kind: "five_hour", Used: 0.2, Resets: time.Now().Add(time.Hour)})
	d.Shelf.notePlan("ollama", ai.Plan{Kind: "seven_day", Used: 0.5, Resets: time.Now().Add(time.Hour)})
	if e := ask(); e.Code != ShareUsed {
		t.Error(e)
	}
	d.Shelf.notePlan("ollama", ai.Plan{Kind: "seven_day", Used: 0.5, Resets: time.Now().Add(-time.Second)})
	if e := ask(); e.Type != "done" {
		t.Error("the week began anew, and it is still refused", e)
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
		if m.Code == "" || m.EN == "" || m.FixEN == "" || m.ZH == "" || m.FixZH == "" || m.Status < 400 || seen[m.Code] {
			t.Errorf("%+v", m)
		}
		seen[m.Code] = true
	}
	b, _ := json.Marshal(Say("nonsense", "", "zh"))
	if string(b) == "" {
		t.Error("an unknown code has no words")
	}
}
