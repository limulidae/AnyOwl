// Package tray puts the owl where a system shows what runs in the background: beside the clock on Windows, in the menu bar of a Mac, and in
// the bar of a Linux desktop that has a place for it. Where there is none it does nothing. It knows nothing of AnyOwl: it is told what to
// show, and says what was pressed.
package tray

import (
	"context"
	"reflect"
	"sync"
	"sync/atomic"
)

// View is what there is to see.
type View struct {
	Look  Look   `json:"look"` // Empty: no owl at all.
	Tip   string `json:"tip"`  // What it says when the pointer rests on it.
	Items []Item `json:"items"`
}

// Item is a line of the menu. One without words is a line between two groups.
type Item struct {
	ID   string `json:"id,omitempty"` // What a press on it is called. Without one it only says something.
	Text string `json:"text,omitempty"`
	Main bool   `json:"main,omitempty"` // What a press on the owl itself does too.
	Sub  []Item `json:"sub,omitempty"`
}

// Open is what a press on the owl itself is called.
const Open = "open"

// Quit is what the end of the program is called, where the system asks for it by way of the owl.
const Quit = "quit"

// Icon is the owl as a Mac shows it for a whole program, in a list of them.
var Icon []byte

var place atomic.Bool

// Place tells whether this desktop has a place for the owl, so that it makes sense to speak of it.
func Place() bool { return place.Load() }

// latest keeps the newest view for a system that is not always ready to take one.
type latest struct {
	mu  sync.Mutex
	now View
	new chan struct{}
}

func follow(ctx context.Context, views <-chan View) *latest {
	l := &latest{new: make(chan struct{}, 1)}
	go func() {
		for {
			select {
			case v := <-views:
				l.mu.Lock()
				same := reflect.DeepEqual(v, l.now)
				l.now = v
				l.mu.Unlock()
				if !same {
					select {
					case l.new <- struct{}{}:
					default:
					}
				}
			case <-ctx.Done():
				return
			}
		}
	}()
	return l
}

func (l *latest) get() View {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.now
}

// flat numbers the items of a menu, from 1, with those inside of others after them.
func flat(items []Item) []Item {
	out := []Item{}
	var add func([]Item)
	add = func(items []Item) {
		for _, i := range items {
			out = append(out, i)
			add(i.Sub)
		}
	}
	add(items)
	return out
}
