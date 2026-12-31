package boot

import "testing"

func TestManager(t *testing.T) {
	for _, c := range []struct {
		dpkg, aur, pacman, zypper, dnf bool
		want                           string
	}{
		{true, false, false, false, false, "apt"},
		{true, true, true, true, true, "apt"},
		{false, true, false, false, false, "aur"},
		{false, false, true, false, false, "pacman"},
		{false, true, true, true, false, "aur"},
		{false, false, false, true, false, "zypper"},
		{false, false, false, true, true, "dnf"},
		{false, false, false, false, true, "dnf"},
		{false, false, false, false, false, "dnf"},
	} {
		if got := manager(c.dpkg, c.aur, c.pacman, c.zypper, c.dnf); got != c.want {
			t.Errorf("manager(%v, %v, %v, %v, %v) = %q, want %q", c.dpkg, c.aur, c.pacman, c.zypper, c.dnf, got, c.want)
		}
	}
}

func TestRemoveSaid(t *testing.T) {
	for manager, want := range map[string]string{
		"":       "",
		"apt":    "sudo apt remove anyowl",
		"dnf":    "sudo dnf remove anyowl",
		"zypper": "sudo zypper remove anyowl",
		"aur":    "sudo pacman -R anyowl-bin",
		"pacman": "sudo pacman -R anyowl",
	} {
		if got := removeSaid(manager); got != want {
			t.Errorf("removeSaid(%q) = %q, want %q", manager, got, want)
		}
	}
}
