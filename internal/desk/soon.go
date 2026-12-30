package desk

import (
	"context"
	"time"

	"github.com/limulidae/AnyOwl/internal/ai"
	"github.com/limulidae/AnyOwl/internal/keep"
)

// An AI's program is opened a little before the question, where it is likely that there will be one: when an app says that its person began
// to write, and after an answer in a conversation. It is no question. Nothing is sent, counted or shown, and if it was in vain the program
// is closed again.

// soonApart is the least time between two that an app announces.
const soonApart = time.Second

// Soon hears from an app that it will ask something like this soon. What stands in it as text does not matter.
func (d *Desk) Soon(a keep.App, q Question) {
	d.mu.Lock()
	early := time.Since(d.soon[a.ID]) < soonApart
	if !early {
		d.soon[a.ID] = time.Now()
	}
	d.mu.Unlock()
	if !early {
		go d.ready(a, q)
	}
}

// ready opens the program that would answer such a question. Whatever is in the way of the question is in the way of this too.
func (d *Desk) ready(a keep.App, q Question) {
	q.Text, q.Images = "x", nil
	now, ok := d.k.App(a.ID)
	c := d.cli()
	if c == nil || !ok || now.Paused || d.k.Settings().Paused || q.check() != "" || now.CountToday() >= now.Rights.Most {
		return
	}
	folder, code, _ := d.allowed(now, q)
	if code != "" {
		return
	}
	var talk *keep.Talk
	if q.After != "" {
		t, ok := d.k.Talk(now.ID, q.After)
		if !ok || t.Folder != folder {
			return
		}
		talk = &t
	}
	ids, code, _ := d.choose(context.Background(), now, q, talk)
	d.mu.Lock()
	no := d.halted || len(ids) > 0 && d.setUp[ids[0]]
	d.mu.Unlock()
	if no || code != "" || d.Shelf.spec(ids[0]).Speaks != "cli" || !d.Shelf.Ready(ids[0]) {
		return
	}
	job, clean, err := d.job(now, q, ids[0], folder, talk)
	if err != nil {
		return
	}
	c.Ready(d.Shelf.Specs(ids[0]), d.Shelf.set(ids[0]), job, clean)
}

func (d *Desk) cli() *ai.CLI {
	c, _ := d.Shelf.drivers["cli"].(*ai.CLI)
	return c
}

// shut closes what was opened for a question that has not come: all of it, or that of an app or an AI.
func (d *Desk) shut(app, id string) {
	if c := d.cli(); c != nil {
		c.Shut(app, id)
	}
}

// Changing says that an AI's program or account is about to be another, or that it now is. No program of it is opened ahead meanwhile, and
// the one that was is gone when this returns: Windows changes no file of a program that runs.
func (d *Desk) Changing(id string, so bool) {
	d.mu.Lock()
	d.setUp[id] = so
	d.mu.Unlock()
	d.shut("", id)
	if c := d.cli(); c != nil && so {
		c.Rest(3 * time.Second)
	}
}
