package keep

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func total(took []Took, app string) (t Took) {
	for _, o := range took {
		if o.App == app {
			t.Count, t.In, t.Cached, t.Out, t.Untold = t.Count+o.Count, t.In+o.In, t.Cached+o.Cached, t.Out+o.Out, t.Untold+o.Untold
		}
	}
	return
}

func TestUsageOutlivesTheLogTheAppAndARestart(t *testing.T) {
	dir := t.TempDir()
	k := open(t, dir)
	box, _, _ := k.Add(App{Kind: Site, Name: "Recipe box", Site: "wss://recipes.example/owl", Account: "sam@example.com"})
	day := time.Now().AddDate(0, 0, -20).Format(time.DateOnly)
	k.usage.Since = day
	k.Tally(box, Took{Day: day, AI: "claude", Model: "opus", In: 1000, Cached: 800, Out: 50})
	k.Tally(box, Took{Day: day, AI: "claude", Model: "opus", In: 10, Out: 5})
	k.Tally(box, Took{Day: day, AI: "claude", Model: "haiku", Untold: 1})
	k.ClearLog()
	if err := k.Drop(box.ID); err != nil {
		t.Fatal(err)
	}
	k.Close()
	k = open(t, dir)
	since, took, by := k.Usage()
	if since != day || len(took) != 2 || by[box.ID].Name != "Recipe box" {
		t.Fatal(since, took, by)
	}
	if got := total(took, box.ID); got != (Took{Count: 3, In: 1010, Cached: 800, Out: 55, Untold: 1}) {
		t.Errorf("%+v", got)
	}
	// Connected again it is the same one. Another account at the same site is not.
	other, _, _ := k.Add(App{Kind: Site, Name: "Recipe box", Site: "wss://recipes.example/owl", Account: "kim@example.com"})
	k.Tally(other, Took{Day: Today(), AI: "claude"})
	again, _, _ := k.Add(App{Kind: Site, Name: "Recipe box", Site: "wss://recipes.example/owl", Account: "sam@example.com"})
	k.Tally(again, Took{Day: Today(), AI: "claude", In: 1})
	_, took, by = k.Usage()
	if len(by) != 2 || total(took, again.ID).Count != 4 || total(took, other.ID).Count != 1 {
		t.Error(took, by)
	}
	// What is kept are numbers, and who took them. The account is not among it.
	b, err := os.ReadFile(k.usagePath())
	if err != nil || strings.Contains(string(b), "sam@") || strings.Contains(string(b), "recipes.example") {
		t.Error("the account or the address is written down", err)
	}
	k.ClearUsage()
	if since, took, _ = k.Usage(); since != Today() || len(took) != 0 {
		t.Error("it was not cleared", since, took)
	}
}

func TestUsageStaysSmall(t *testing.T) {
	k := open(t, t.TempDir())
	a, _, _ := k.Add(App{Kind: Local, Name: "Notes"})
	first := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	k.usage.Since = first.Format(time.DateOnly)
	for i := range 90 {
		k.Tally(a, Took{Day: first.AddDate(0, 0, i).Format(time.DateOnly), AI: "claude"})
	}
	if since, took, _ := k.Usage(); len(took) != UsageDays || took[0].Day != "2026-03-31" || since != "2026-03-31" {
		t.Error(since, len(took), took[0])
	}
	// An app may name as many models as it likes.
	k.ClearUsage()
	for i := range 200 {
		k.Tally(a, Took{Day: "2026-06-01", AI: "own", Model: fmt.Sprint("model ", i%100), In: 1})
	}
	if _, took, _ := k.Usage(); len(took) != usageModels+1 || total(took, a.ID).Count != 200 || total(took, a.ID).In != 200 {
		t.Error(len(took), total(took, a.ID))
	}
}

func TestBrokenUsageIsPutAside(t *testing.T) {
	for name, broken := range map[string]string{"empty": "", "zeros": "\x00\x00", "odd": `[]`, "less": `{}`} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "usage.json"), []byte(broken), 0o600); err != nil {
			t.Fatal(err)
		}
		k := open(t, dir)
		k.Tally(App{ID: "a", Name: "Notes"}, Took{Day: Today(), AI: "claude"})
		if _, took, _ := k.Usage(); len(took) != 1 || k.Settings().Paused {
			t.Error(name, took)
		}
		if aside, _ := filepath.Glob(filepath.Join(dir, "usage.broken-*")); len(aside) != 1 {
			t.Error(name, "the broken file is not there to look at")
		}
	}
}
