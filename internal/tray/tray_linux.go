package tray

import (
	"context"
	"encoding/binary"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"
)

// A Linux desktop shows what a program offers on the bus: https://specifications.freedesktop.org/status-notifier-item/. KDE, Ubuntu's GNOME
// and most others have such a place. The menu goes by com.canonical.dbusmenu, which all of them take.
const (
	itemFace   = "org.kde.StatusNotifierItem"
	itemPath   = "/StatusNotifierItem"
	menuFace   = "com.canonical.dbusmenu"
	menuPath   = "/MenuBar"
	watcher    = "org.kde.StatusNotifierWatcher"
	properties = "org.freedesktop.DBus.Properties"
	theBus     = "org.freedesktop.DBus"
)

type item struct {
	bus     *bus
	mu      sync.Mutex
	view    View
	rev     uint32
	name    string
	press   func(string)
	pressed time.Time
	comes   chan bool // Whether there is a watcher now.
}

// Run shows the owl until ctx is over. On a desktop without a place for it, and on a server, it only waits for one.
func Run(ctx context.Context, _ string, views <-chan View, press func(string)) {
	l := follow(ctx, views)
	wait := func(d time.Duration) bool {
		select {
		case <-time.After(d):
			return true
		case <-ctx.Done():
			return false
		}
	}
	for {
		for l.get().Look == "" { // The person does not want it.
			select {
			case <-l.new:
			case <-ctx.Done():
				return
			}
		}
		one := &item{press: press, view: l.get(), rev: 1, name: fmt.Sprintf("%s-%d-1", itemFace, os.Getpid()), comes: make(chan bool, 8)}
		again := 30 * time.Second // There is no desktop, or not yet.
		if err := one.meet(); err == nil {
			one.stay(ctx, l)
			_ = one.bus.c.Close()
			if again = 2 * time.Second; l.get().Look == "" {
				again = 0
			}
		}
		if !wait(again) {
			return
		}
	}
}

func (i *item) meet() (err error) {
	if i.bus, err = meet(i.hear); err != nil {
		return err
	}
	ask := func(member, sig string, body ...any) ([]any, error) {
		return i.bus.call(theBus, "/org/freedesktop/DBus", theBus, member, sig, body...)
	}
	if _, err = ask("AddMatch", "s", "type='signal',sender='"+theBus+"',member='NameOwnerChanged',arg0='"+watcher+"'"); err == nil {
		_, err = ask("RequestName", "su", i.name, uint32(4))
	}
	if err != nil {
		_ = i.bus.c.Close()
		return err
	}
	if got, err := ask("NameHasOwner", "s", watcher); err == nil && len(got) == 1 && got[0] == true {
		i.comes <- true
	}
	return nil
}

// stay shows the owl for as long as the desktop is there and the person wants it.
func (i *item) stay(ctx context.Context, l *latest) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-i.bus.over:
			place.Store(false)
			return
		case is := <-i.comes:
			if is {
				_, err := i.bus.call(watcher, "/StatusNotifierWatcher", watcher, "RegisterStatusNotifierItem", "s", i.name)
				is = err == nil
			}
			place.Store(is)
		case <-l.new:
			v := l.get()
			if v.Look == "" {
				return
			}
			i.mu.Lock()
			was := i.view
			i.view = v
			i.rev++
			rev := i.rev
			i.mu.Unlock()
			if was.Look != v.Look {
				i.bus.signal(itemPath, itemFace, "NewIcon", "")
			}
			if was.Tip != v.Tip {
				i.bus.signal(itemPath, itemFace, "NewToolTip", "")
			}
			i.bus.signal(menuPath, menuFace, "LayoutUpdated", "ui", rev, int32(0))
		}
	}
}

// pixels is the owl in the sizes that bars have. It has an edge, since nobody says how light the bar is.
func pixels(look Look) []any {
	out := []any{}
	for _, n := range []int{16, 22, 24, 32, 44, 48, 64} {
		p := Picture(look, Light, n)
		b := make([]byte, 0, n*n*4)
		for k := 0; k < len(p.Pix); k += 4 {
			b = binary.BigEndian.AppendUint32(b, uint32(p.Pix[k+3])<<24|uint32(p.Pix[k])<<16|uint32(p.Pix[k+1])<<8|uint32(p.Pix[k+2]))
		}
		out = append(out, []any{int32(n), int32(n), b})
	}
	return out
}

func (i *item) about(face string) [][2]any {
	i.mu.Lock()
	v := i.view
	i.mu.Unlock()
	if face == menuFace {
		return [][2]any{{"Version", variant{"u", uint32(3)}}, {"Status", variant{"s", "normal"}}, {"TextDirection", variant{"s", "ltr"}}, {"IconThemePath", variant{"as", []any{}}}}
	}
	return [][2]any{
		{"Category", variant{"s", "ApplicationStatus"}}, {"Id", variant{"s", "anyowl"}}, {"Title", variant{"s", "AnyOwl"}}, {"Status", variant{"s", "Active"}},
		{"WindowId", variant{"i", int32(0)}}, {"IconName", variant{"s", ""}}, {"IconPixmap", variant{"a(iiay)", pixels(v.Look)}},
		{"OverlayIconName", variant{"s", ""}}, {"OverlayIconPixmap", variant{"a(iiay)", []any{}}},
		{"AttentionIconName", variant{"s", ""}}, {"AttentionIconPixmap", variant{"a(iiay)", []any{}}}, {"AttentionMovieName", variant{"s", ""}},
		{"ToolTip", variant{"(sa(iiay)ss)", []any{"", []any{}, v.Tip, ""}}}, {"IconThemePath", variant{"s", ""}},
		{"ItemIsMenu", variant{"b", false}}, {"Menu", variant{"o", menuPath}},
	}
}

func (i *item) hear(m *message) {
	text := func(n int) string {
		if n < len(m.body) {
			s, _ := m.body[n].(string)
			return s
		}
		return ""
	}
	if m.kind == isSignal {
		if m.from == theBus && m.member == "NameOwnerChanged" && text(0) == watcher {
			i.comes <- text(2) != ""
		}
		return
	}
	if m.kind != isCall {
		return
	}
	if m.face == menuFace && len(m.body) == 0 {
		i.bus.refuse(m)
		return
	}
	switch m.face + "." + m.member {
	case properties + ".GetAll":
		all := []any{}
		for _, p := range i.about(text(0)) {
			all = append(all, p)
		}
		i.bus.answer(m, "a{sv}", all)
		return
	case properties + ".Get":
		for _, p := range i.about(text(0)) {
			if p[0] == text(1) {
				i.bus.answer(m, "v", p[1])
				return
			}
		}
	case itemFace + ".Activate", itemFace + ".SecondaryActivate":
		i.bus.answer(m, "")
		if time.Since(i.pressed) > time.Second { // A double press is one.
			i.pressed = time.Now()
			go i.press(Open)
		}
		return
	case itemFace + ".ContextMenu", itemFace + ".Scroll":
		i.bus.answer(m, "")
		return
	case menuFace + ".GetLayout":
		parent, _ := m.body[0].(int32)
		i.mu.Lock()
		rev, items := i.rev, i.view.Items
		i.mu.Unlock()
		i.bus.answer(m, "u(ia{sv}av)", rev, layout(items, parent))
		return
	case menuFace + ".GetGroupProperties":
		want, _ := m.body[0].([]any)
		i.mu.Lock()
		all := flat(i.view.Items)
		i.mu.Unlock()
		out := []any{}
		for n, one := range all {
			for _, w := range want {
				if w == int32(n+1) {
					out = append(out, []any{int32(n + 1), described(one)})
				}
			}
		}
		i.bus.answer(m, "a(ia{sv})", out)
		return
	case menuFace + ".GetProperty":
		i.mu.Lock()
		all := flat(i.view.Items)
		i.mu.Unlock()
		if n, _ := m.body[0].(int32); n > 0 && int(n) <= len(all) {
			for _, p := range described(all[n-1]) {
				if p.([2]any)[0] == text(1) {
					i.bus.answer(m, "v", p.([2]any)[1])
					return
				}
			}
		}
	case menuFace + ".Event":
		i.bus.answer(m, "")
		i.event(m.body)
		return
	case menuFace + ".EventGroup":
		all, _ := m.body[0].([]any)
		i.bus.answer(m, "ai", []any{})
		for _, e := range all {
			e, _ := e.([]any)
			i.event(e)
		}
		return
	case menuFace + ".AboutToShow":
		i.bus.answer(m, "b", false)
		return
	case menuFace + ".AboutToShowGroup":
		i.bus.answer(m, "aiai", []any{}, []any{})
		return
	case "org.freedesktop.DBus.Peer.Ping":
		i.bus.answer(m, "")
		return
	case "org.freedesktop.DBus.Introspectable.Introspect":
		i.bus.answer(m, "s", `<!DOCTYPE node PUBLIC "-//freedesktop//DTD D-BUS Object Introspection 1.0//EN" "http://www.freedesktop.org/standards/dbus/1.0/introspect.dtd"><node/>`)
		return
	}
	i.bus.refuse(m)
}

func (i *item) event(e []any) {
	if len(e) < 2 || e[1] != "clicked" {
		return
	}
	n, _ := e[0].(int32)
	i.mu.Lock()
	all := flat(i.view.Items)
	i.mu.Unlock()
	if n > 0 && int(n) <= len(all) && all[n-1].ID != "" {
		go i.press(all[n-1].ID)
	}
}

// described is an item as the menu takes it.
func described(i Item) []any {
	switch {
	case i.Text == "":
		return []any{[2]any{"type", variant{"s", "separator"}}}
	case i.Sub != nil:
		return []any{[2]any{"label", variant{"s", strings.ReplaceAll(i.Text, "_", "__")}}, [2]any{"children-display", variant{"s", "submenu"}}}
	}
	return []any{[2]any{"label", variant{"s", strings.ReplaceAll(i.Text, "_", "__")}}} // Words that do nothing are not gray: they are there to be read.
}

// layout is the menu, or the part of it under one of its items.
func layout(items []Item, parent int32) []any {
	n := int32(0)
	var found []any
	var under func(items []Item) []any
	under = func(items []Item) []any {
		out := []any{}
		for _, one := range items {
			n++
			me := n
			it := []any{me, described(one), under(one.Sub)}
			if me == parent {
				found = it
			}
			out = append(out, variant{"(ia{sv}av)", it})
		}
		return out
	}
	all := under(items)
	if found != nil {
		return found
	}
	return []any{int32(0), []any{[2]any{"children-display", variant{"s", "submenu"}}}, all}
}

// Child is for a Mac.
func Child() error { return nil }
