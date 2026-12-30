package tray

import (
	"bytes"
	"context"
	"os/exec"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestMessages(t *testing.T) {
	m := &message{kind: isCall, serial: 7, path: "/a", face: "a.b", member: "Do", to: "x.y", signature: "su(iiay)a{sv}av", body: []any{"owl", uint32(3), []any{int32(1), int32(-2), []byte{1, 2, 3}},
		[]any{[]any{"yes", variant{"b", true}}, []any{"list", variant{"as", []any{"a", "bc"}}}}, []any{variant{"(ia{sv}av)", []any{int32(5), []any{}, []any{}}}}}}
	b, err := m.bytes()
	if err != nil {
		t.Fatal(err)
	}
	got, err := readMessage(bytes.NewReader(b))
	if err != nil || !reflect.DeepEqual(got, m) {
		t.Fatalf("%v\n%+v\n%+v", err, got, m)
	}
	for n := range b { // Cut anywhere, it is wrong and nothing worse.
		if _, err := readMessage(bytes.NewReader(b[:n])); err == nil {
			t.Error("cut at", n)
		}
	}
}

func FuzzMessages(f *testing.F) {
	b, _ := (&message{kind: isCall, serial: 1, path: "/a", member: "Do", signature: "sa{sv}", body: []any{"a", []any{[]any{"b", variant{"i", int32(1)}}}}}).bytes()
	f.Add(b)
	f.Fuzz(func(_ *testing.T, b []byte) { _, _ = readMessage(bytes.NewReader(b)) })
}

// bar plays the bar of a desktop on a bus of its own: it takes owls in, and asks what there is to see.
type bar struct {
	*bus
	came chan string
}

func desktop(t *testing.T) string {
	c := exec.Command("dbus-daemon", "--session", "--nofork", "--print-address")
	out, _ := c.StdoutPipe()
	if err := c.Start(); err != nil {
		t.Skip("no D-Bus here: ", err)
	}
	t.Cleanup(func() { _ = c.Process.Kill(); _ = c.Wait() })
	b := make([]byte, 500)
	n, _ := out.Read(b)
	return strings.TrimSpace(string(b[:n]))
}

func newBar(t *testing.T) *bar {
	b := &bar{came: make(chan string, 9)}
	ready := make(chan struct{})
	var err error
	b.bus, err = meet(func(m *message) {
		<-ready
		if m.kind == isCall && m.member == "RegisterStatusNotifierItem" {
			b.answer(m, "")
			b.came <- m.body[0].(string)
		}
	})
	close(ready)
	if err == nil {
		_, err = b.call(theBus, "/org/freedesktop/DBus", theBus, "RequestName", "su", watcher, uint32(4))
	}
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func (b *bar) comes(t *testing.T) string {
	t.Helper()
	select {
	case who := <-b.came:
		return who
	case <-time.After(5 * time.Second):
		t.Fatal("no owl came")
	}
	return ""
}

func TestDesktop(t *testing.T) {
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", desktop(t))
	ctx, end := context.WithCancel(context.Background())
	views, pressed, over := make(chan View), make(chan string, 9), make(chan struct{})
	go func() { Run(ctx, "", views, func(s string) { pressed <- s }); close(over) }()
	view := View{Look: Here, Tip: "It runs", Items: []Item{{ID: "open", Text: "Open_it"}, {}, {Text: "Quit", Sub: []Item{{Text: "Then nothing runs"}, {ID: "quit", Text: "Quit now"}}}}}
	views <- view
	time.Sleep(300 * time.Millisecond)
	if Place() {
		t.Error("there is no bar yet")
	}
	b := newBar(t) // As when the desktop begins after AnyOwl.
	who := b.comes(t)
	ask := func(path, face, member, sig string, body ...any) []any {
		t.Helper()
		got, err := b.call(who, path, face, member, sig, body...)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	all := map[string]any{}
	for _, p := range ask(itemPath, properties, "GetAll", "s", itemFace)[0].([]any) {
		all[p.([]any)[0].(string)] = p.([]any)[1].(variant).is
	}
	if icons := all["IconPixmap"].([]any); len(icons) != 7 || len(icons[0].([]any)[2].([]byte)) != 16*16*4 || all["Menu"] != menuPath {
		t.Errorf("%v", all)
	}
	if tip := ask(itemPath, properties, "Get", "ss", itemFace, "ToolTip")[0].(variant).is.([]any); tip[2] != "It runs" {
		t.Error(tip)
	}
	menu := ask(menuPath, menuFace, "GetLayout", "iias", int32(0), int32(-1), []any{})[1].([]any)[2].([]any)
	quit := menu[2].(variant).is.([]any)
	if len(menu) != 3 || quit[0] != int32(3) || len(quit[2].([]any)) != 2 {
		t.Errorf("%v", menu)
	}
	if sub := ask(menuPath, menuFace, "GetLayout", "iias", int32(3), int32(-1), []any{})[1].([]any); len(sub[2].([]any)) != 2 {
		t.Errorf("%v", sub)
	}
	ask(menuPath, menuFace, "Event", "isvu", int32(4), "clicked", variant{"i", int32(0)}, uint32(0)) // It only says something.
	ask(menuPath, menuFace, "Event", "isvu", int32(5), "clicked", variant{"i", int32(0)}, uint32(0))
	ask(itemPath, itemFace, "Activate", "ii", int32(1), int32(1))
	for _, want := range []string{"quit", "open"} {
		select {
		case got := <-pressed:
			if got != want {
				t.Error(got, want)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("nothing was pressed")
		}
	}
	// The desktop begins anew, and the owl comes back.
	_ = b.c.Close()
	time.Sleep(300 * time.Millisecond)
	if Place() {
		t.Error("the bar is gone")
	}
	b = newBar(t)
	who = b.comes(t)
	time.Sleep(100 * time.Millisecond)
	if !Place() {
		t.Error("there is a bar")
	}
	has := func() bool {
		got, err := b.call(theBus, "/org/freedesktop/DBus", theBus, "NameHasOwner", "s", who)
		return err == nil && got[0] == true
	}
	if !has() {
		t.Error("the owl is not there")
	}
	views <- View{} // Switched off, and on again.
	time.Sleep(300 * time.Millisecond)
	if has() || !Place() {
		t.Error("the owl stays, or its place is forgotten")
	}
	views <- view
	b.comes(t)
	end()
	select {
	case <-over:
	case <-time.After(3 * time.Second):
		t.Error("it does not end")
	}
	time.Sleep(100 * time.Millisecond)
	if has() {
		t.Error("the owl stays when AnyOwl ends")
	}
}
