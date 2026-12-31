//go:build !windows

package boot

import "testing"

func TestCellar(t *testing.T) {
	for _, c := range []struct {
		self string
		at   string
		is   bool
	}{
		{"/home/linuxbrew/.linuxbrew/Cellar/anyowl/0.1.1/bin/anyowl", "/home/linuxbrew/.linuxbrew", true},
		{"/home/sam/.linuxbrew/Cellar/anyowl/0.2.0/bin/anyowl", "/home/sam/.linuxbrew", true},
		{"/opt/brew/Cellar/anyowl/0.2.0/bin/anyowl", "/opt/brew", true},
		{"/usr/bin/anyowl", "", false},
		{"/home/sam/.local/bin/anyowl", "", false},
		{"/home/linuxbrew/.linuxbrew/Cellar/other/1.0/bin/other", "", false},
		{"/home/linuxbrew/.linuxbrew/Cellar/anyowl/0.1.1/bin/other", "", false},
		{"/home/linuxbrew/.linuxbrew/Cellar/anyowl/bin/anyowl", "", false},
		{"/home/linuxbrew/.linuxbrew/Cellar/anyowl/0.1.1/lib/anyowl", "", false},
		{"/home/linuxbrew/.linuxbrew/opt/anyowl/bin/anyowl", "", false},
	} {
		at, is := cellar(c.self)
		if at != c.at || is != c.is {
			t.Errorf("cellar(%q) = %q, %v; want %q, %v", c.self, at, is, c.at, c.is)
		}
	}
}

func TestStays(t *testing.T) {
	if got, want := stays("/home/linuxbrew/.linuxbrew/Cellar/anyowl/0.1.1/bin/anyowl"), "/home/linuxbrew/.linuxbrew/opt/anyowl/bin/anyowl"; got != want {
		t.Errorf("stays = %q, want %q", got, want)
	}
	if got, want := stays("/usr/bin/anyowl"), "/usr/bin/anyowl"; got != want {
		t.Errorf("stays = %q, want %q", got, want)
	}
	if got, want := stays("/home/sam/.local/bin/anyowl"), "/home/sam/.local/bin/anyowl"; got != want {
		t.Errorf("stays = %q, want %q", got, want)
	}
}
