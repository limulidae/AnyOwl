package web

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/limulidae/AnyOwl/internal/keep"
)

func TestSampleAppsAreLinkedWithTheLeastAndForgottenWhenRemoved(t *testing.T) {
	h := newHouse(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	t.Setenv("APPDATA", filepath.Join(home, "config"))

	h.s.setSamples([]string{"Small talk", "Sum up"})
	if got := h.s.sampleViews(); len(got) != 2 || got[0].Name != "Small talk" || got[1].Name != "Sum up" {
		t.Fatalf("views = %+v, want both samples still coming", got)
	}

	h.s.linkSample("Small talk")
	h.s.linkSample("Small talk") // Again: no second one.
	apps := h.k.Apps()
	if len(apps) != 1 {
		t.Fatalf("apps = %d, want the one sample", len(apps))
	}
	a := apps[0]
	if a.Name != "Small talk" || a.Kind != keep.Local || a.Rights.Commands != keep.CommandsEither || len(a.Rights.Folders) != 0 || a.Rights.Most != sampleDaily || !a.Rights.Web || !a.Rights.Choose {
		t.Fatalf("linked as %+v, want every tool on by default", a)
	}
	file, err := sampleTokenFile("Small talk")
	if err != nil {
		t.Fatal(err)
	}
	token, err := os.ReadFile(file)
	if err != nil || len(token) == 0 {
		t.Fatalf("token file: %v", err)
	}
	if _, ok := h.k.ByToken(string(token)); !ok {
		t.Fatal("the token left for the app does not link it")
	}

	// One linked before it could choose is given the choice.
	_ = h.k.Change(a.ID, func(a *keep.App) { a.Rights.Choose = false })
	h.s.linkSample("Small talk")
	if got, _ := h.k.App(a.ID); !got.Rights.Choose {
		t.Fatal("a sample linked before choosing was not given the choice")
	}

	// One that is installed is no longer still coming.
	dir := filepath.Join(h.k.Dir, "apps", "small-talk-0123456789")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	b := []byte(`{"id":"small-talk-0123456789","name":"Small talk","about":"A small chat with your own AI","repo":"` + sampleRepo + `","tag":"v1","open":"small-talk"}`)
	if err := os.WriteFile(filepath.Join(dir, "app.json"), b, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := h.s.missingSamples(); len(got) != 1 || got[0] != "Sum up" {
		t.Fatalf("missing = %v, want only Sum up", got)
	}

	h.s.forgetSample("Small talk")
	if got := h.s.wantedSamples(); len(got) != 1 || got[0] != "Sum up" {
		t.Fatalf("wanted = %v, want Small talk struck out", got)
	}
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatal("the token of a removed sample stays")
	}
}

// With ANYOWL_NO_SAMPLES, a first start decides that none come and fetches nothing, so a test that starts from nothing
// stays starting from nothing.
func TestNoSamplesWhenToldNoneCome(t *testing.T) {
	h := newHouse(t)
	t.Setenv("ANYOWL_NO_SAMPLES", "1")
	h.s.Samples(context.Background())
	if got := h.s.wantedSamples(); got == nil || len(got) != 0 {
		t.Fatalf("wanted = %v, want none decided", got)
	}
	if got := h.s.sampleViews(); len(got) != 0 {
		t.Fatalf("views = %+v, want none coming", got)
	}
	if got := h.k.Apps(); len(got) != 0 {
		t.Fatalf("apps = %+v, want none linked", got)
	}
}
