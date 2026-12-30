package tray

import "testing"

func TestFolder(t *testing.T) {
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", desktop(t))
	if _, err := Folder("AnyOwl"); err == nil {
		t.Fatal("it found a window where there is none")
	}
	answers := make(chan []any, 1)
	ready := make(chan struct{})
	var b *bus
	b, err := meet(func(m *message) {
		<-ready
		if m.kind != isCall {
			return
		}
		if m.member != "OpenFile" || m.body[2].([]any)[0].([]any)[1] != (variant{"b", true}) {
			t.Errorf("it was asked for %s %v", m.member, m.body)
		}
		say := func(path string, body []any) {
			_ = b.send(&message{kind: isSignal, to: m.from, path: path, face: portal + "Request", member: "Response", signature: "ua{sv}", body: body}, nil)
		}
		b.answer(m, "o", "/mine")
		say("/not/mine", []any{uint32(2), []any{}})
		say("/mine", <-answers)
	})
	if err != nil {
		t.Fatal(err)
	}
	close(ready)
	if _, err := b.call(theBus, "/org/freedesktop/DBus", theBus, "RequestName", "su", portal+"Desktop", uint32(0)); err != nil {
		t.Fatal(err)
	}
	uri := func(s string) []any {
		return []any{uint32(0), []any{[]any{"choices", variant{"as", []any{}}}, []any{"uris", variant{"as", []any{s}}}}}
	}
	for _, x := range []struct {
		said  []any
		at    string
		wrong bool
	}{
		{uri("file:///home/sam/my%20work/%E8%B2%93"), "/home/sam/my work/\u8c93", false},
		{[]any{uint32(1), []any{}}, "", false},
		{[]any{uint32(2), []any{}}, "", false},
		{[]any{uint32(0), []any{}}, "", true},
		{uri("smb://server/share"), "", true},
	} {
		answers <- x.said
		if at, err := Folder("AnyOwl"); at != x.at || (err != nil) != x.wrong {
			t.Errorf("%v: %q %v", x.said, at, err)
		}
	}
}
