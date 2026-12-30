package tray

import (
	"errors"
	"net/url"
	"os"
	"strings"
	"time"
)

const portal = "org.freedesktop.portal."

// Folder lets the person pick a folder in their desktop's own window, by the way that programs in a box ask for it. It is empty when they
// picked none. https://flatpak.github.io/xdg-desktop-portal/docs/doc-org.freedesktop.portal.FileChooser.html
func Folder(title string) (string, error) {
	said := make(chan *message, 9)
	b, err := meet(func(m *message) {
		if m.kind == isSignal && m.face == portal+"Request" && m.member == "Response" {
			said <- m
		}
	})
	if err != nil {
		return "", err
	}
	defer b.c.Close()
	if _, err := b.call(theBus, "/org/freedesktop/DBus", theBus, "AddMatch", "s", "type='signal',interface='"+portal+"Request',member='Response'"); err != nil {
		return "", err
	}
	home, _ := os.UserHomeDir() // Else it may begin with what was used last, which is empty.
	got, err := b.call(portal+"Desktop", "/org/freedesktop/portal/desktop", portal+"FileChooser", "OpenFile", "ssa{sv}", "", title,
		[]any{[2]any{"directory", variant{"b", true}}, [2]any{"modal", variant{"b", false}},
			[2]any{"current_folder", variant{"ay", append([]byte(home), 0)}}})
	if err != nil || len(got) != 1 {
		return "", errors.Join(err, errors.New("no window for a folder"))
	}
	for late := time.After(30 * time.Minute); ; {
		select {
		case m := <-said:
			if m.path != got[0] {
				continue
			}
			return chosen(m)
		case <-b.over:
			return "", errors.New("the bus is gone")
		case <-late:
			return "", nil
		}
	}
}

// chosen reads what the person did: 0 and the folder's address, or another number when they closed the window. GTK's has 2 for its Escape key.
func chosen(m *message) (string, error) {
	if m.signature != "ua{sv}" {
		return "", errors.New("the desktop gave something else")
	}
	if m.body[0] != uint32(0) {
		return "", nil
	}
	for _, e := range m.body[1].([]any) {
		e := e.([]any)
		v := e[1].(variant)
		if e[0] != "uris" || v.sig != "as" || len(v.is.([]any)) != 1 {
			continue
		}
		u, err := url.Parse(v.is.([]any)[0].(string))
		if err != nil || u.Scheme != "file" || !strings.HasPrefix(u.Path, "/") {
			return "", errors.New("this is no folder of this computer")
		}
		return u.Path, nil
	}
	return "", errors.New("the desktop gave no folder")
}
