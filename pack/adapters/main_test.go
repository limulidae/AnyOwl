package main

import (
	"strings"
	"testing"
	"time"

	"github.com/limulidae/AnyOwl/internal/ai"
)

const file = `{"ai":"xx","name":"X","company":"X","way":"subscription","speaks":"cli","official":"https://x.example","terms":{"says":"x","url":"https://x.example","clear":true,"read":"2026-12-30"},"can":{},"program":{"names":["x"],"version":["-v"],"is":"x","from":"1.2.0","tested":["1.2.0", "1.2.1"],"check":[{"run":["-h"]}]},"signIn":"x login","signedIn":{"run":["who"]},"args":[{"add":["-p"]}],"input":{"text":"{{text}}"},"read":[{"is":"done"}]}`

func adapter(t *testing.T, change ...string) map[string]one {
	t.Helper()
	raw := []byte(strings.NewReplacer(change...).Replace(file))
	spec, err := ai.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return map[string]one{spec.Path(): {spec.Path(), raw, spec}}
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
	if len(b.Adapters) != 1 || !strings.Contains(string(b.Adapters[0]), `"tested": ["1.2.0", "1.2.1", "1.2.1", "1.2.1", "1.2.1"]`) {
		t.Errorf("%s", b.Adapters)
	}
	if _, err := ai.Parse(b.Adapters[0]); err != nil {
		t.Error(err)
	}
	if b := bundle(adapter(t), []map[string]one{adapter(t)}, nil, 3, time.Now()); string(b.Adapters[0]) != file {
		t.Error("one that did not change was changed")
	}
	if b := bundle(now, nil, []string{"xx/v1.2.0.json"}, 3, time.Now()); len(b.Adapters) != 0 || len(b.Newer) != 1 {
		t.Error("one that an AnyOwl which is out cannot read is among the others")
	}
}
