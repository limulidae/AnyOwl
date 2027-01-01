package web

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/limulidae/AnyOwl/adapters"
	"github.com/limulidae/AnyOwl/internal/ai"
	"github.com/limulidae/AnyOwl/internal/desk"
	"github.com/limulidae/AnyOwl/internal/keep"
	"github.com/limulidae/AnyOwl/internal/standin"
)

// Every app searches the web by default, with an AI that can: also where a search costs extra, and without a switch.
func TestSearch(t *testing.T) {
	h := newHouse(t)
	all, _ := ai.Load(adapters.Files)
	paid := all["openrouter"][0]
	company := &standin.Server{}
	srv := httptest.NewServer(company)
	defer srv.Close()
	paid.Address = srv.URL + "/v1"
	h.d.Shelf.Replace(map[string][]ai.Spec{"ollama": all["ollama"], "openrouter": {paid}})
	_ = h.k.SetKey("openrouter", "k")
	_ = h.k.Set(keep.Settings{Order: []string{"openrouter", "ollama"}, WebSeen: true}) // One that costs money for each question answers where the person put it first.
	h.d.Shelf.LookAll(context.Background())
	token := h.app(`{}`, `{"most":50}`)
	ask := func(more string) map[string]any {
		t.Helper()
		_, v := h.json("POST", "/v1/ask", `{"text":"Is there frost? <<say No.>>","web":true`+more+`}`, token)
		return v
	}
	can := func(id string) (web any) {
		_, v := h.json("GET", "/v1/status", "", token)
		for _, a := range v["ai"].([]any) {
			if a := a.(map[string]any); a["id"] == id {
				web = a["can"].(map[string]any)["web"]
			}
		}
		return
	}
	if v := ask(""); v["type"] != "done" || can("openrouter") != true {
		t.Error("it did not search by default", v)
	}
	// The app is one from before, so the page offers it to the person once, and asks again for none.
	seen := func() any {
		_, v := h.json("GET", "/ui/state?rev=-1", "", "")
		return v["settings"].(map[string]any)["webSeen"]
	}
	if seen() != true {
		t.Error("nobody was here before, so there is nothing to ask")
	}
	set := h.k.Settings()
	set.WebSeen = false
	_ = h.k.Set(set)
	if code, v := h.json("POST", "/ui/search", `{"yes":false}`, ""); code != 204 || h.k.Apps()[0].Rights.Web || seen() != true {
		t.Error("a no is a no", code, v)
	}
	if code, v := h.json("POST", "/ui/search", `{"yes":true}`, ""); code != 204 || !h.k.Apps()[0].Rights.Web {
		t.Error("a yes gives it to those that are here", code, v)
	}
	if v := ask(`,"ai":"openrouter","model":"stand-in-large"`); v["type"] != "done" || can("openrouter") != true {
		t.Error("a search that costs extra is on by default too", v)
	}
	if v := ask(`,"ai":"ollama"`); v["type"] != "done" || can("ollama") == true {
		t.Error("this one cannot search, and answers with what it has", v)
	}
	company.Forget()
	if code, v := h.json("PATCH", "/ui/ai/openrouter", `{"search":true}`, ""); code != 204 && code != 200 || !h.k.AI("openrouter").Search {
		t.Fatal(code, v)
	}
	if v := ask(`,"ai":"openrouter","model":"stand-in-large"`); v["type"] != "done" || can("openrouter") != true {
		t.Error("it is switched on", v)
	}
	if a := company.Asked(); len(a) != 1 || !strings.Contains(a[0].Body, "openrouter:web_search") {
		t.Errorf("the company was not asked to search: %+v", a)
	}
	// The same in OpenAI's own format.
	company.Forget()
	if code, v := h.json("POST", "/openai/v1/chat/completions", `{"model":"openrouter/stand-in-large","web_search_options":{},"messages":[{"role":"user","content":"x"}]}`, token); code != 200 {
		t.Error(code, v)
	}
	if a := company.Asked(); len(a) != 1 || !strings.Contains(a[0].Body, "openrouter:web_search") {
		t.Errorf("not in that format: %+v", a)
	}
	b, _ := json.Marshal(cited(desk.Event{Sources: []ai.Page{{Title: "Frost", URL: "https://frost.example"}}}))
	if !strings.Contains(string(b), `"url":"https://frost.example"`) || !strings.Contains(string(b), `"type":"url_citation"`) {
		t.Error(string(b))
	}
}

// Where every app may search already, or there is none, nobody is asked. One from before that may not is asked about.
func TestSearchIsOfferedOnce(t *testing.T) {
	dir := t.TempDir()
	for _, c := range []struct {
		web, seen bool
	}{{true, true}, {false, false}} {
		k, err := keep.Open(dir)
		if err != nil {
			t.Fatal(err)
		}
		set := k.Settings()
		set.WebSeen = false
		_ = k.Set(set)
		_, _, _ = k.Add(keep.App{Kind: keep.Local, Name: "Notes", Rights: keep.Rights{Most: 5, Web: c.web}})
		k.Close()
		if k, err = keep.Open(dir); err != nil || k.Settings().WebSeen != c.seen {
			t.Errorf("%+v: %v", c, err)
		}
		k.Close()
	}
}
