package keep

import (
	"os"
	"path/filepath"
	"testing"
)

func open(t *testing.T, dir string) *Keeper {
	t.Helper()
	k, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(k.Close)
	return k
}

// A computer that went off in the middle of writing can leave a file empty, cut short, or full of zeros.
func TestBrokenStateIsPutAsideAndEverythingPauses(t *testing.T) {
	for name, broken := range map[string]string{"empty": "", "cut": `{"apps":[{"id":"a`, "zeros": "\x00\x00\x00\x00", "odd": `[]`} {
		dir := t.TempDir()
		k := open(t, dir)
		if _, _, err := k.Add(App{Kind: Local, Name: "Notes"}); err != nil {
			t.Fatal(err)
		}
		k.Close()
		k = open(t, dir) // This one is good, and a copy is kept.
		k.Close()
		for _, f := range []string{"state.json", ".new-123"} {
			if err := os.WriteFile(filepath.Join(dir, f), []byte(broken), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		k = open(t, dir)
		if len(k.Apps()) != 1 || !k.Settings().Paused || k.Mended == "" {
			t.Error(name, len(k.Apps()), k.Settings().Paused, k.Mended)
		}
		if b, err := os.ReadFile(filepath.Join(dir, k.Mended)); err != nil || string(b) != broken {
			t.Error(name, "the broken file is not there to look at", err)
		}
		if _, err := os.Stat(filepath.Join(dir, ".new-123")); err == nil {
			t.Error(name, "a half-written file was left")
		}
	}
}

func TestKeysAreNotLostWhenTheirFileCannotBeRead(t *testing.T) {
	k := open(t, t.TempDir())
	if err := k.SetKey("one", "1"); err != nil {
		t.Fatal(err)
	}
	if err := k.SetKey("two", "2"); err != nil || k.Key("one") != "1" {
		t.Fatal(err, k.Key("one"))
	}
	// A folder in its place is something that cannot be read on any system.
	if err := os.Rename(k.keysPath(), k.keysPath()+".kept"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(k.keysPath(), 0o700); err != nil {
		t.Fatal(err)
	}
	if k.SetKey("three", "3") == nil {
		t.Error("a key was written although the others could not be read")
	}
}

// An app keeps its colour, and the first ten differ: one that is added takes the place of one that was removed.
func TestShades(t *testing.T) {
	k := open(t, t.TempDir())
	var ids []string
	for range 3 {
		a, _, err := k.Add(App{Kind: Local, Name: "An app"})
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, a.ID)
	}
	if err := k.Drop(ids[0]); err != nil {
		t.Fatal(err)
	}
	a, _, _ := k.Add(App{Kind: Local, Name: "Another"})
	if b, _ := k.App(ids[1]); a.Shade != 1 || b.Shade != 2 {
		t.Errorf("%d and %d", a.Shade, b.Shade)
	}
}

// The sample apps are for a first start. A folder that was here before them gets none, and one that was decided stays decided.
func TestSamplesOnlyAtAFirstStart(t *testing.T) {
	dir := t.TempDir()
	k := open(t, dir)
	if k.Settings().Samples != nil {
		t.Fatal("a fresh folder has decided already")
	}
	n := k.Settings()
	n.Samples = []string{"Small talk"}
	if err := k.Set(n); err != nil {
		t.Fatal(err)
	}
	k.Close()
	k = open(t, dir)
	if got := k.Settings().Samples; len(got) != 1 || got[0] != "Small talk" {
		t.Fatalf("samples = %v, want what was decided", got)
	}
	k.Close()

	old := t.TempDir()
	if err := os.WriteFile(filepath.Join(old, "state.json"), []byte(`{"ais":{},"apps":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	k = open(t, old)
	if got := k.Settings().Samples; got == nil || len(got) != 0 {
		t.Fatalf("samples = %v, want none for one that was here before", got)
	}
}
