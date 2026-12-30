package main

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/limulidae/AnyOwl/adapters"
	"github.com/limulidae/AnyOwl/internal/ai"
)

const file = `{"ai":"xx","name":"X","company":"X","way":"subscription","speaks":"cli","official":"https://x.example","terms":{"says":"x","url":"https://x.example","clear":true,"read":"2026-12-30"},"can":{},"program":{"names":["x"],"version":["-v"],"is":"^x","from":"1.2.0","tested":["1.2.0", "1.2.1"],"check":[{"run":["-h"]}]},"signIn":"x login","signedIn":{"run":["who"]},"args":[{"add":["-p"]}],"input":{"text":"{{text}}"},"read":[{"is":"done"}]}`

func adapter(t *testing.T, change ...string) map[string]one {
	t.Helper()
	raw := []byte(strings.NewReplacer(change...).Replace(file))
	if _, err := ai.Parse(raw); err != nil && !strings.Contains(err.Error(), "program.is is missing") {
		t.Fatal(err)
	}
	o, err := parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return map[string]one{o.path: o}
}

func TestWhatChanged(t *testing.T) {
	was := adapter(t)
	for name, c := range map[string]struct {
		now   map[string]one
		try   string
		worth bool
	}{
		"nothing":                              {adapter(t), "", false},
		"one more version was tested":          {adapter(t, `"1.2.1"]`, `"1.2.1", "1.2.2"]`), "", false},
		"a version with another first number":  {adapter(t, `"1.2.1"]`, `"1.2.1", "2.0.0"]`), "", true},
		"other arguments":                      {adapter(t, `"-p"`, `"-q"`), "1.2.0 1.2.1", true},
		"another look at what it is":           {adapter(t, `"^x"`, `"^y"`), "1.2.0 1.2.1", true},
		"an adapter for versions from here on": {adapter(t, `"from":"1.2.0"`, `"from":"1.2.1"`, `["1.2.0", `, `[`), "1.2.1", true},
	} {
		try, worth := changed(c.now, was)
		got := ""
		if len(try) > 0 {
			got = try[0].Versions
		}
		if got != c.try || worth != c.worth {
			t.Errorf("%s: %q %v", name, got, worth)
		}
	}
}

// AnyOwl 0.1 uses a changed adapter at once only when it names more versions than the one it had.
func TestMoreVersionsThanBefore(t *testing.T) {
	was, now := adapter(t, `"1.2.1"]`, `"1.2.1", "1.2.2", "1.2.2"]`), adapter(t, `"-p"`, `"-q"`)
	b := bundle(now, []map[string]one{was, {}}, nil, 3, time.Now())
	if len(b.Adapters) != 1 || len(b.Newer) != 1 || string(b.Newer[0]) != string(now["xx/v1.2.0.json"].raw) || !strings.Contains(string(b.Adapters[0]), `"tested": ["1.2.0","1.2.1", "1.2.1", "1.2.1", "1.2.1"]`) {
		t.Errorf("%s", b.Adapters)
	}
	// The first AnyOwl knows no "is" for a program, and has its adapter without it. That is no change.
	bare := adapter(t, `"is":"^x",`, "")
	if try, worth := changed(adapter(t), bare); len(try) > 0 || worth {
		t.Error("a word that one of them does not know is a change")
	}
	b = bundle(adapter(t), []map[string]one{bare}, nil, 3, time.Now())
	var got, want any
	if json.Unmarshal(b.Adapters[0], &got) != nil || json.Unmarshal(bare["xx/v1.2.0.json"].raw, &want) != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("%s", b.Adapters[0])
	}
	b = bundle(bare, []map[string]one{bare}, nil, 3, time.Now())
	if len(b.Newer) != 0 || string(b.Adapters[0]) != string(bare["xx/v1.2.0.json"].raw) {
		t.Error("one that holds no such word was changed")
	}
	if b := bundle(now, nil, []string{"xx/v1.2.0.json"}, 3, time.Now()); len(b.Adapters) != 0 || len(b.Newer) != 1 {
		t.Error("one that an AnyOwl which is out cannot read is among the others")
	}
}

// Every AnyOwl 0.1.1 can go on with the newest adapters. This says so where a new word is made, and not only when they are given out.
func TestAnyOwl011KnowsEveryWord(t *testing.T) {
	known := map[string]string{
		"": "ai name company way speaks official terms can program signIn signedIn install asks update plan own connected lists switches env files keys args input read report " +
			"mentions forget gone reply kinds models usage address keyPage place offers most count",
		"program": "names scripts folders version from tested check box",
		"update":  "run winget",
	}
	now, err := read(adapters.Files)
	if err != nil {
		t.Fatal(err)
	}
	// These were made after it, with a word that it may not do without. It does not have them at all.
	later := []string{"antigravity"}
	for p, o := range now {
		if slices.Contains(later, o.spec.AI) {
			continue
		}
		var all map[string]json.RawMessage
		_ = json.Unmarshal(older(o).raw, &all)
		if u := string(all["usage"]); strings.HasPrefix(u, "[") || u == "" && (o.spec.AI == "claude" || o.spec.AI == "codex") {
			t.Errorf("%s: AnyOwl 0.1.1 could not see how much of the plan is used: %s", p, u)
		}
		for in, words := range known {
			m := all
			if in != "" {
				m = nil
				_ = json.Unmarshal(all[in], &m)
			}
			for w := range m {
				if !slices.Contains(strings.Fields(words), w) {
					t.Errorf("%s: AnyOwl 0.1.1 does not know %q. If it may do without it, put it into extra in main.go. If not, use what is there already, or 0.1.1 gets this adapter no more", p, strings.TrimPrefix(in+"."+w, "."))
				}
			}
		}
	}
}
