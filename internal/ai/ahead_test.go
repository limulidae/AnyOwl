package ai

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// The tests also run where memory is short.
func init() { spare = func() bool { return true } }

func TestSpare(t *testing.T) {
	if m := memory(); m < 1<<20 || m > 1<<46 {
		t.Errorf("%d bytes of memory are free", m)
	}
	t.Logf("%d MB are free, on battery: %v", memory()>>20, battery())
}

func eachAhead(t *testing.T, f func(*testing.T, *bench)) {
	each(t, func(t *testing.T, b *bench) {
		if b.c.hold(context.Background(), b.specs, b.set, b.c.copies(b.specs, b.set)[0]).spec.Ahead == nil {
			t.Skip("it gains nothing")
		}
		f(t, b)
	})
}

// ready opens a program and gives it the time to get ready.
func (b *bench) ready(job Job) (gone chan struct{}) {
	b.t.Helper()
	gone = make(chan struct{})
	go b.c.Ready(b.specs, b.set, job, func() { close(gone) })
	for i := 0; b.c.Waits() == 0; i++ {
		if i > 500 {
			b.t.Fatal("it is not opened")
		}
		time.Sleep(10 * time.Millisecond)
	}
	b.c.mu.Lock()
	w := b.c.waits[len(b.c.waits)-1]
	b.c.mu.Unlock()
	<-w.r.opened
	time.Sleep(2500 * time.Millisecond)
	return gone
}

func ended(t *testing.T, gone chan struct{}) {
	t.Helper()
	select {
	case <-gone:
	case <-time.After(20 * time.Second):
		t.Error("it is still there")
	}
}

// Opened ahead, a program is told nothing and asks nobody. Then it answers the question it was opened for, as any other would.
func TestOpenedAhead(t *testing.T) {
	eachAhead(t, func(t *testing.T, b *bench) {
		job := b.job
		job.App, job.System, job.Text = "a", "Be short.", "x"
		if _, bad := b.run(job, (&told{}).hooks(true)); bad != nil { // The first start ever makes files that count.
			t.Fatal(bad)
		}
		b.srv.Forget()
		job.Text = ""
		gone := b.ready(job)
		if b.c.Waits() != 1 {
			t.Fatalf("%d wait", b.c.Waits())
		}
		if n := len(b.srv.Asked()); n > 0 {
			t.Fatalf("the model was asked %d times before there was a question", n)
		}
		heard := &told{}
		job.Text = "How are you? <<say Quite well.>>"
		b.leaves = true
		began := time.Now()
		got, bad := b.run(job, heard.hooks(true))
		t.Logf("answered after %v", time.Since(began))
		if bad != nil || got.Text != "Quite well." || got.Used.In == 0 {
			t.Fatalf("%+v %v", got, bad)
		}
		if b.c.Waits() != 0 {
			t.Error("it was not the one that waited")
		}
		if a := b.asked(); len(a) != 1 || !strings.Contains(a[0].Body, "Be short.") {
			t.Errorf("%d requests", len(a))
		}
		ended(t, gone)
	})
}

// What waits for a conversation goes on with it.
func TestOpenedAheadGoesOn(t *testing.T) {
	eachAhead(t, func(t *testing.T, b *bench) {
		job := b.job
		job.App, job.Keep, job.Text = "a", true, "My number is 4711. <<say Noted.>>"
		first, bad := b.run(job, (&told{}).hooks(true))
		if bad != nil {
			t.Fatal(bad)
		}
		job.Resume, job.Before, job.Text = first.Session, first.Counted, ""
		gone := b.ready(job)
		b.srv.Forget()
		job.Text = "Which number? <<say That one.>>"
		got, bad := b.run(job, (&told{}).hooks(true))
		if bad != nil || got.Text != "That one." || b.c.Waits() != 0 {
			t.Fatalf("%+v %v", got, bad)
		}
		if a := b.asked(); len(a) != 1 || !strings.Contains(a[0].Body, "4711") {
			t.Error("it does not know what was said before")
		}
		if got.Used.Out != first.Used.Out {
			t.Errorf("counted twice: %+v, then %+v", first.Used, got.Used)
		}
		ended(t, gone)
		// Another question for the same conversation: what waits ends first, and the conversation is whole.
		job.Resume, job.Before, job.Text = got.Session, got.Counted, ""
		gone = b.ready(job)
		b.srv.Forget()
		job.System, job.Text = "Be loud.", "Which number? <<say Still that.>>"
		got, bad = b.run(job, (&told{}).hooks(true))
		if bad != nil || got.Text != "Still that." || b.c.Waits() != 0 {
			t.Fatalf("%+v %v", got, bad)
		}
		if a := b.asked(); len(a) != 1 || !strings.Contains(a[0].Body, "4711") {
			t.Error("it does not know what was said before")
		}
		ended(t, gone)
	})
}

// It is used only for the same app, model, account and rights. Unused, nothing of it is left.
func TestOpenedAheadForNothingElse(t *testing.T) {
	eachAhead(t, func(t *testing.T, b *bench) {
		h := b.c.hold(context.Background(), b.specs, b.set, b.c.copies(b.specs, b.set)[0])
		job := b.job
		job.App = "a"
		was := b.c.same(h, b.set, job)
		for what, change := range map[string]func(*Job, *Set){
			"app": func(j *Job, _ *Set) { j.App = "b" }, "model": func(j *Job, _ *Set) { j.Model = "x" }, "effort": func(j *Job, _ *Set) { j.Effort = "high" }, "web": func(j *Job, _ *Set) { j.Web = true },
			"instruction": func(j *Job, _ *Set) { j.System = "x" }, "schema": func(j *Job, _ *Set) { j.Schema = "{}" }, "picture": func(j *Job, _ *Set) { j.Images = []Image{{}} }, "folder": func(j *Job, _ *Set) { j.Folder = b.folder },
			"write": func(j *Job, _ *Set) { j.Write = true }, "commands": func(j *Job, _ *Set) { j.Commands = "yes" }, "kept": func(j *Job, _ *Set) { j.Keep = true }, "conversation": func(j *Job, _ *Set) { j.Resume = "x" }, "setting": func(_ *Job, s *Set) { s.Extra = []string{"-x"} },
		} {
			j, s := job, b.set
			if change(&j, &s); b.c.same(h, s, j) == was {
				t.Errorf("another %s is the same", what)
			}
		}
		// Someone else signs in.
		env := b.c.environmentOf(h.spec, b.set, "")
		for _, k := range h.spec.Ahead.Read {
			at := filepath.Join(folderOf(env, k.Env, k.Usual), filepath.FromSlash(k.File))
			had, err := os.ReadFile(at)
			if words := `{"` + k.At + `":"someone else"}`; k.At == "" {
				b.put(at, words)
			} else {
				b.put(at, words)
			}
			if b.c.same(h, b.set, job) == was {
				t.Errorf("with another %s it is the same", k.File)
			}
			if err == nil {
				b.put(at, string(had))
			} else {
				_ = os.Remove(at)
			}
			was = b.c.same(h, b.set, job)
		}
		gone := b.ready(job)
		b.c.Shut("b", "")
		if b.c.Waits() != 1 {
			t.Error("it ended for another app")
		}
		b.c.Shut("", b.ai)
		if b.c.Waits() != 0 {
			t.Error("it waits on")
		}
		ended(t, gone)
		b.c.Rest(20 * time.Second)
		if b.c.still != 0 {
			t.Error("something is still there")
		}
		if len(b.srv.Asked()) > 0 {
			t.Error("the model was asked")
		}
	})
}

// No more than a few wait, and none for long.
func TestFewWait(t *testing.T) {
	b := newBench(t, "claude")
	all := map[string]chan struct{}{}
	for i, app := range []string{"a", "a2", "a", "b"} {
		job := b.job
		job.App, job.System = app, "Be kind."
		if i == 2 {
			job.System = "Be short."
		}
		gone := make(chan struct{})
		go b.c.Ready(b.specs, b.set, job, func() { close(gone) })
		time.Sleep(700 * time.Millisecond)
		if all[app] != nil {
			ended(t, all[app])
		}
		all[app] = gone
		if n := b.c.Waits(); n > aheadAll {
			t.Errorf("%d wait", n)
		}
		// Announced once more, the one that waits is enough.
		again := make(chan struct{})
		b.c.Ready(b.specs, b.set, job, func() { close(again) })
		ended(t, again)
		select {
		case <-gone:
			t.Error("it is gone")
		default:
		}
	}
	ended(t, all["a2"])
	b.c.Shut("", "")
	ended(t, all["a"])
	ended(t, all["b"])
}

// An app that only ever says that a question comes is no longer heard, until it asks one.
func TestNotForeverInVain(t *testing.T) {
	b := newBench(t, "claude")
	job := b.job
	job.App = "a"
	b.c.vain = map[string]int{"a": aheadVain - 1}
	ended(t, func() chan struct{} { gone := b.ready(job); b.c.Shut("a", ""); return gone }())
	b.c.Ready(b.specs, b.set, job, func() {}) // It returns at once.
	if n := b.c.Waits(); n > 0 {
		t.Errorf("%d wait", n)
	}
	job.Text = "<<say ok>>"
	if _, bad := b.run(job, Hooks{Began: func(string) {}, Said: func(string) {}}); bad != nil {
		t.Fatal(bad)
	}
	job.Text = ""
	gone := b.ready(job)
	b.c.Shut("", "")
	ended(t, gone)
}

// Where the folder went and another came with the same name, a program that is still in the old one is of no use.
func TestOpenedAheadInAFolderThatWent(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no folder goes there while a program is in it")
	}
	b := newBench(t, "claude")
	job := b.job
	job.Folder, job.App = b.folder, "a"
	gone := b.ready(job)
	if err := os.Rename(b.folder, b.folder+"-old"); err != nil {
		t.Fatal(err)
	}
	b.put(filepath.Join(b.folder, "in.txt"), "another-43")
	job.Text = do(step{"Read", map[string]any{"file_path": filepath.Join(b.folder, "in.txt")}})
	got, bad := b.run(job, Hooks{Began: func(string) {}, Said: func(string) {}, Did: func(string, string, bool) {}})
	if bad != nil {
		t.Fatal(bad)
	}
	if !strings.Contains(got.Text, "another-43") {
		t.Errorf("it answered %q", got.Text)
	}
	ended(t, gone)
}
