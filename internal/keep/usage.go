package keep

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// What was used is kept apart from the log, and for longer: numbers alone, by day, and never a word of what was asked.

const (
	// UsageDays is the longest time the page shows, and as long before it to compare with.
	UsageDays   = 60
	usageModels = 20 // For one app and one AI in a day. An app may name a model as it likes; more than these count as one.
)

// Took is what one app took of one model on one day.
type Took struct {
	Day    string `json:"day"` // As 2026-12-31, by the clock of this computer.
	App    string `json:"app"`
	AI     string `json:"ai"`
	Model  string `json:"model,omitempty"`
	Count  int64  `json:"count"`            // Questions. One that was refused before an AI had it is none.
	In     int64  `json:"in,omitempty"`     // Tokens it read, all of them.
	Cached int64  `json:"cached,omitempty"` // Those among In that the AI had read before and took from its cache. They weigh far less.
	Out    int64  `json:"out,omitempty"`    // Tokens it wrote.
	Untold int64  `json:"untold,omitempty"` // Questions for which the AI did not say how many tokens it took.
}

// Who is an app that has numbers. It stays when the app is removed: whose they were would be lost otherwise.
type Who struct {
	Name string `json:"name"`
	Own  bool   `json:"own,omitempty"` // The small chat that comes with AnyOwl, which has a name in every language.
	Same string `json:"same"`          // The digest of what makes it the same one when it is connected again.
}

type usage struct {
	Since string         `json:"since"` // The first day that was counted.
	Took  []Took         `json:"took"`
	Who   map[string]Who `json:"who"`
}

// Today is the day by the clock of this computer.
func Today() string { return today() }

func who(a App) Who {
	return Who{
		Name: a.Name,
		Own:  a.Name == "Small talk" && strings.HasPrefix(a.Site, "ws://127.0.0.1:"),
		Same: digest(a.Kind + "\x00" + a.Site + "\x00" + a.Account + "\x00" + a.Name),
	}
}

func (k *Keeper) usagePath() string { return filepath.Join(k.Dir, "usage.json") }

// readUsage takes what was counted before. A file that cannot be read is put aside, and counting begins anew: nothing depends on it.
func (k *Keeper) readUsage() {
	k.usage = usage{Since: today(), Took: []Took{}, Who: map[string]Who{}}
	b, err := os.ReadFile(k.usagePath())
	if errors.Is(err, os.ErrNotExist) {
		return
	}
	var u usage
	if err == nil {
		err = json.Unmarshal(b, &u)
	}
	if err == nil && (u.Since == "" || u.Who == nil) {
		err = errors.New("it is not whole")
	}
	if err != nil {
		aside := fmt.Sprintf("usage.broken-%d.json", time.Now().Unix())
		_ = os.Rename(k.usagePath(), filepath.Join(k.Dir, aside))
		fmt.Fprintf(os.Stderr, "%s: usage.json could not be read (%v). The file was saved as %s. Counting begins anew.\n", Name, err, aside)
		return
	}
	k.usage = u
}

func (k *Keeper) saveUsage() {
	if b, err := json.Marshal(k.usage); err == nil {
		_ = WriteFile(k.usagePath(), b) // On a full disk it still counts, for as long as this runs.
	}
}

// Tally adds one question to what its app took.
func (k *Keeper) Tally(a App, t Took) {
	k.mu.Lock()
	defer k.mu.Unlock()
	t.App, t.Count, t.Model = a.ID, 1, Clip(t.Model, 150)
	like := func(model string) int {
		return slices.IndexFunc(k.usage.Took, func(o Took) bool {
			return o.Day == t.Day && o.App == t.App && o.AI == t.AI && o.Model == model
		})
	}
	at := like(t.Model)
	if at < 0 {
		models := 0
		for _, o := range k.usage.Took {
			if o.Day == t.Day && o.App == t.App && o.AI == t.AI {
				models++
			}
		}
		if models >= usageModels {
			t.Model = ""
			at = like("")
		}
	}
	if at < 0 {
		k.usage.Took = append(k.usage.Took, t)
	} else {
		o := &k.usage.Took[at]
		o.Count, o.In, o.Cached, o.Out, o.Untold = o.Count+1, o.In+t.In, o.Cached+t.Cached, o.Out+t.Out, o.Untold+t.Untold
	}
	k.usage.Who[a.ID] = who(a)
	k.trimUsage(t.Day)
	k.saveUsage()
}

// trimUsage lets go of what is older than the page can show.
func (k *Keeper) trimUsage(day string) {
	now, err := time.Parse(time.DateOnly, day)
	if err != nil {
		return
	}
	first := now.AddDate(0, 0, 1-UsageDays).Format(time.DateOnly)
	if k.usage.Since = max(k.usage.Since, first); len(k.usage.Took) == 0 || k.usage.Took[0].Day >= first {
		return // They are in the order of their days, but for one that went on past midnight.
	}
	k.usage.Took = slices.DeleteFunc(k.usage.Took, func(t Took) bool { return t.Day < first })
	left := map[string]Who{}
	for _, t := range k.usage.Took {
		left[t.App] = k.usage.Who[t.App]
	}
	k.usage.Who = left
}

// Usage gives what was counted since when, and by whom. An app that was removed and connected again is one.
func (k *Keeper) Usage() (since string, took []Took, by map[string]Who) {
	k.mu.Lock()
	defer k.mu.Unlock()
	one := map[string]string{} // Which of those that are the same stands for them all: one that is connected, or else the last.
	for _, t := range k.usage.Took {
		one[k.usage.Who[t.App].Same] = t.App
	}
	here := map[string]bool{}
	for _, a := range k.now.Apps {
		here[a.ID] = true
		one[who(*a).Same] = a.ID
	}
	by, took = map[string]Who{}, slices.Clone(k.usage.Took)
	for i := range took {
		w := k.usage.Who[took[i].App]
		if !here[took[i].App] {
			took[i].App = one[w.Same]
		}
		by[took[i].App] = w
	}
	for _, a := range k.now.Apps {
		if _, is := by[a.ID]; is {
			by[a.ID] = who(*a) // It may be called something else by now.
		}
	}
	slices.SortStableFunc(took, func(a, b Took) int { return cmp.Compare(a.Day, b.Day) })
	return k.usage.Since, took, by
}

// ClearUsage begins counting anew. What an app may still ask today does not change by it.
func (k *Keeper) ClearUsage() {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.usage = usage{Since: today(), Took: []Took{}, Who: map[string]Who{}}
	k.saveUsage()
}
