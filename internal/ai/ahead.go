package ai

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// A program can be opened before there is a question for it: then most of the wait for its first word is over when the question comes. It
// is still one program to a question. Until then it is told nothing, and no AI is asked.

// Ahead says that this is worth it for a program, and what it read when it began: when that is another by the time of the question, the
// program is not used.
type Ahead struct {
	Read []Kept `json:"read"`
}

// Kept is a file of the program's, in the folder that Env names, or else in Usual under the person's. At is a part of it that alone
// counts, for a file in JSON that the program writes to all the time.
type Kept struct {
	Env   string `json:"env"`
	Usual string `json:"usual"`
	File  string `json:"file"`
	At    string `json:"at,omitempty"`
}

const (
	aheadAll  = 2                // How many programs wait at the same time.
	aheadLong = 2 * time.Minute  // And for how long.
	aheadVain = 10               // How many are opened in vain for an app. Then it has to ask something first.
	aheadLook = 15 * time.Second // How often it is looked whether the computer can still spare them.
)

// waiting is a program that has no question yet.
type waiting struct {
	key  string
	r    *run
	at   os.FileInfo // The folder it was opened in. Another may have come in its place.
	time *time.Timer
}

// Ready opens a program for a question that an app is likely to ask soon, in which only the text is missing, and returns at once or when it
// is open. It says no more of it: when it is of no use, nothing is lost. clean is called when the program is gone.
func (c *CLI) Ready(specs []Spec, set Set, job Job, clean func()) {
	all := c.real(specs, set)
	if len(all) == 0 {
		clean()
		return
	}
	h := c.chosen(context.Background(), specs, set, all)
	r := c.new(h, job)
	if h.trouble != nil || h.spec.Ahead == nil || r.able() != nil {
		clean()
		return
	}
	if l := c.lives(h, set, job); l != nil {
		r = l.with(r)
	}
	life, end := context.WithCancel(context.Background())
	r.end = end
	w := &waiting{key: c.same(h, set, job), r: r, at: there(job)}
	c.mu.Lock()
	over := c.over || c.vain[job.App] >= aheadVain || slices.ContainsFunc(c.waits, func(o *waiting) bool { return o.is(w.key, w.at) && o.time.Reset(aheadLong) })
	c.mu.Unlock()
	if over || !spare() {
		end()
		clean()
		return
	}
	w.time = time.AfterFunc(aheadLong, func() { c.shut(func(o *waiting) bool { return o == w }) })
	c.shut(func(o *waiting) bool { return o.r.job.App == job.App }) // The newest of an app is the likeliest one.
	c.mu.Lock()
	var old *waiting
	if len(c.waits) >= aheadAll {
		old, c.waits = c.waits[0], c.waits[1:]
	}
	c.waits = append(c.waits, w)
	if c.vain == nil {
		c.vain = map[string]int{}
	}
	c.vain[job.App]++
	c.mu.Unlock()
	if old != nil {
		old.r.end()
	}
	if r.open(life, set) == nil {
		for look := time.NewTicker(aheadLook); ; {
			select {
			case <-r.got.Gone:
				look.Stop()
			case <-look.C:
				if !spare() {
					c.shut(func(o *waiting) bool { return o == w })
				}
				continue
			}
			break
		}
	}
	c.shut(func(o *waiting) bool { return o == w })
	if r.talk != nil && r.talk.fell != nil && !r.given {
		c.fell(h, r.talk.fell)
	}
	clean()
}

func (w *waiting) is(key string, at os.FileInfo) bool {
	return w.key == key && (w.at == nil && at == nil || w.at != nil && at != nil && os.SameFile(w.at, at))
}

func there(job Job) os.FileInfo {
	if job.Folder == "" {
		return nil
	}
	at, _ := os.Stat(job.Folder)
	return at
}

// shut ends those that wait and that are meant.
func (c *CLI) shut(meant func(*waiting) bool) {
	c.mu.Lock()
	var over []*waiting
	c.waits = slices.DeleteFunc(c.waits, func(w *waiting) bool {
		yes := meant(w)
		if yes {
			over = append(over, w)
		}
		return yes
	})
	c.mu.Unlock()
	for _, w := range over {
		w.time.Stop()
		w.r.end()
	}
}

// End closes all that waits, for good, and waits until no program is there any more.
func (c *CLI) End(most time.Duration) {
	c.mu.Lock()
	c.over = true
	c.mu.Unlock()
	c.Shut("", "")
	c.Rest(most)
}

// Shut ends the programs that wait for a question, all of them or those of an app or an AI.
func (c *CLI) Shut(app, id string) {
	c.shut(func(w *waiting) bool { return (app == "" || w.r.job.App == app) && (id == "" || w.r.h.spec.AI == id) })
}

// spare tells whether the computer can do something that may be in vain: it has power from the wall, and memory to spare.
var spare = func() bool { return !battery() && memory() > aheadRoom }

const aheadRoom = 2 << 30

// Waits tells how many programs wait for a question.
func (c *CLI) Waits() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.waits)
}

// take gives the program that waits for just this question. One that waits for the same conversation and is another in anything ends first.
func (c *CLI) take(ctx context.Context, h *held, set Set, job Job) *run {
	c.mu.Lock()
	delete(c.vain, job.App)
	c.mu.Unlock()
	if c.Waits() == 0 {
		return nil
	}
	key, at := c.same(h, set, job), there(job)
	c.mu.Lock()
	var mine *waiting
	c.waits = slices.DeleteFunc(c.waits, func(w *waiting) bool {
		if mine == nil && w.is(key, at) {
			mine = w
			return true
		}
		return false
	})
	c.mu.Unlock()
	c.shut(func(w *waiting) bool { // What is left of this kind is in a folder that went, or in the same conversation with other settings.
		return w.key == key || job.Resume != "" && w.r.h.spec.AI == h.spec.AI && w.r.job.Resume == job.Resume
	})
	if mine == nil {
		return nil
	}
	mine.time.Stop()
	select {
	case <-mine.r.opened: // It may be on its way: then it is still sooner than another.
	case <-ctx.Done():
	}
	select {
	case <-mine.r.told:
	default:
		if ctx.Err() == nil && mine.r.p != nil {
			return mine.r
		}
	}
	mine.r.end()
	return nil
}

// same names all that a question has in common with the program that was opened for it. Text and pictures are given later.
func (c *CLI) same(h *held, set Set, job Job) string {
	job.Text, job.Before, job.Past, job.Room, job.Scratch, job.ID, job.AI = "", Tokens{}, nil, "", "", "", ""
	env := c.environmentOf(h.spec, set, "")
	var read []string
	for _, k := range h.spec.Ahead.of() {
		read = append(read, k.seen(env))
	}
	slices.Sort(env)
	b, _ := json.Marshal([]any{stamp(h.command), h.spec.sum, set, job, env, read, h.fell})
	return fmt.Sprintf("%x", sha256.Sum256(b))
}

func (a *Ahead) of() []Kept {
	if a == nil {
		return nil
	}
	return a.Read
}

// seen tells one state of a file from another. Where it holds a sign-in, no more is looked at than when it was written, and how long it is.
func (k Kept) seen(env []string) string {
	at := filepath.Join(folderOf(env, k.Env, k.Usual), filepath.FromSlash(k.File))
	i, err := os.Stat(at)
	if err != nil {
		return ""
	}
	if k.At == "" {
		return fmt.Sprintf("%d|%d", i.Size(), i.ModTime().UnixNano())
	}
	f, err := os.Open(at)
	if err != nil {
		return ""
	}
	defer f.Close()
	var v map[string]json.RawMessage
	_ = json.NewDecoder(io.LimitReader(f, 64<<20)).Decode(&v)
	if v[k.At] == nil {
		return "" // It may have been made since, without that in it.
	}
	return fmt.Sprintf("%x", sha256.Sum256(v[k.At]))
}

// folderOf gives the folder that a variable of the program's environment names, or else the usual one under the person's.
func folderOf(env []string, name, usual string) string {
	home, _ := os.UserHomeDir()
	at := ""
	for _, e := range env { // The last one counts.
		switch n, v, _ := strings.Cut(e, "="); {
		case v == "":
		case n == name:
			at = v
		case n == "HOME" || n == "USERPROFILE":
			home = v
		}
	}
	if at != "" {
		return at
	}
	return filepath.Join(home, filepath.FromSlash(usual))
}
