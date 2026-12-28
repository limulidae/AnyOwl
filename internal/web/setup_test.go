package web

import (
	"bufio"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/limulidae/AnyOwl/internal/ai"
)

// What came of a button is told by how the AI is afterwards. A command that says it went well proves nothing.
func TestBecome(t *testing.T) {
	old, now, gone := ai.State{Found: true, Version: "1.0"}, ai.State{Found: true, Version: "2.0"}, ai.State{}
	mute := ai.State{Found: true, Version: "", Trouble: &ai.Trouble{Code: ai.Down}}
	in := ai.State{Found: true, Version: "1.0", SignedIn: true}
	failed := errors.New("exit status 1")
	for _, c := range []struct {
		what, said string
		err        error
		was, is    ai.State
		want       string
	}{
		{"install", "Installed!", nil, gone, now, ""},
		{"install", "Installed!", nil, gone, gone, setupFailed},
		{"install", "EACCES: permission denied, mkdir", failed, gone, gone, setupAdmin},
		{"update", "Updated", nil, old, now, ""},
		{"update", "Up to date", nil, old, old, setupSame},
		{"update", "No available upgrade found.", failed, old, old, setupSame},
		{"update", "npm error code EACCES", failed, old, old, setupAdmin},
		{"update", "no network", failed, old, old, setupFailed},
		{"update", "Updated", nil, old, gone, setupBroken},
		{"update", "Updated", nil, old, mute, setupBroken},
		{"signin", "", nil, old, in, ""},
		{"signin", "", failed, old, old, setupFailed},
	} {
		if got := become(c.what, c.said, c.err, c.was, c.is); got != c.want {
			t.Errorf("%s, %q: %q, not %q", c.what, c.said, got, c.want)
		}
	}
}

func TestEitherEnd(t *testing.T) {
	s := bufio.NewScanner(strings.NewReader("one\r two\r\nthree\nfour"))
	s.Split(eitherEnd)
	var got []string
	for s.Scan() {
		if s.Text() != "" {
			got = append(got, strings.TrimSpace(paint.ReplaceAllString(s.Text(), "")))
		}
	}
	if !slices.Equal(got, []string{"one", "two", "three", "four"}) {
		t.Error(got)
	}
	if got := paint.ReplaceAllString("\x1b[1;32m✔\x1b[0m \x1b]8;;https://a.example\x07link\x1b]8;;\x07", ""); got != "✔ link" {
		t.Errorf("%q", got)
	}
}
