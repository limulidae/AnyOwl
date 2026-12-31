//go:build !windows

package boot

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"

	"github.com/limulidae/AnyOwl/internal/keep"
)

// Packaged is for the Microsoft Store.
func Packaged() bool { return false }

// Downloaded tells whether this is the application that a person downloaded and opened on a Mac, and not yet the program in its place.
func Downloaded() bool {
	self, err := Self()
	return err == nil && runtime.GOOS == "darwin" && strings.Contains(self, ".app/Contents/MacOS/")
}

// Settle puts this program into its place and gives the way to it. A newer one that is there already stays: people open an old download
// again to get to the page.
func Settle(newer func(there, here string) bool) (string, error) {
	self, err := Self()
	if err != nil {
		return "", err
	}
	b, err := os.ReadFile(filepath.Join(filepath.Dir(self), "..", "Helpers", keep.Name)) // See pack/mac/make.sh.
	if err != nil {
		b, err = os.ReadFile(self)
	}
	if err != nil {
		return "", err
	}
	h, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	if made := filepath.Join(filepath.Dir(self), "..", "Helpers", keep.Title+".app"); exists(made) {
		_ = os.Setenv(madeApp, made)
	}
	at := filepath.Join(h, ".local", "bin", keep.Name)
	if there, err := exec.Command(at, "version").Output(); err == nil && newer(strings.TrimPrefix(strings.TrimSpace(string(there)), keep.Name+" "), keep.Version) {
		return at, nil
	}
	if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil {
		return "", err
	}
	beside := filepath.Join(filepath.Dir(at), "."+keep.Name+".new")
	if err := os.WriteFile(beside, b, 0o755); err != nil {
		return "", err
	}
	return at, os.Rename(beside, at)
}

// Tell shows a sentence in a small window: there is no terminal to say it in.
func Tell(words string) {
	if runtime.GOOS == "darwin" {
		_ = exec.Command("/usr/bin/osascript", "-e", "on run words", "-e", "activate", "-e", "display dialog (item 1 of words) with title \""+keep.Title+"\" buttons {\"OK\"} default button 1", "-e", "end run", words).Run()
	}
}

// Ask is for Windows, which has a list of programs that asks here before it removes one.
func Ask(string) (yes, known bool) { return false, true }

// Yields and Alone are for Windows, where AnyOwl can come in more than one way.
func Yields(int) bool { return false }

func Alone() {}

// List is for Windows, whose list of apps names a version.
func List(string) {}

// Languages are those in which this person has the computer, the first one first.
func Languages() []string {
	if runtime.GOOS == "darwin" {
		out, _ := exec.Command("/usr/bin/defaults", "read", "-g", "AppleLanguages").Output()
		return strings.FieldsFunc(string(out), func(r rune) bool { return strings.ContainsRune("() \n\",", r) })
	}
	said := map[string]string{}
	take := func(text string) {
		for _, l := range strings.Split(text, "\n") {
			if k, v, ok := strings.Cut(l, "="); ok && v != "" {
				said[k] = strings.Trim(v, `"'`)
			}
		}
	}
	for _, f := range []string{"/etc/default/locale", "/etc/locale.conf"} {
		b, _ := os.ReadFile(f)
		take(string(b))
	}
	take(strings.Join(os.Environ(), "\n"))
	if out, err := exec.Command("systemctl", "--user", "show-environment").Output(); err == nil {
		take(string(out)) // What this person chose for the desktop, which may have begun after AnyOwl.
	}
	var out []string
	for _, k := range []string{"LANGUAGE", "LC_ALL", "LC_MESSAGES", "LANG"} {
		for _, l := range strings.Split(said[k], ":") {
			if l, _, _ = strings.Cut(l, "."); l != "" && l != "C" && l != "POSIX" {
				out = append(out, strings.ReplaceAll(l, "_", "-"))
			}
		}
	}
	return out
}

// Icon is the owl as this system shows it for a whole program.
func Icon() []byte { return owl }

// ShowApps is for Windows.
func ShowApps() error { return errors.New("only on Windows") }

// Way is how a newer version comes here. It is empty for what somebody built here, or what lies where this person may not write.
func Way() string {
	if managed {
		return ByAPT
	}
	self, err := Self()
	if err != nil {
		return ""
	}
	if runtime.GOOS == "linux" {
		if _, is := cellar(self); is {
			return ByBrew // Homebrew's folder may be written by the person, and still only Homebrew may replace what is in it.
		}
	}
	dir := filepath.Dir(self)
	if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil || syscall.Access(dir, 2) != nil {
		return ""
	}
	if h, err := os.UserHomeDir(); err == nil && self == filepath.Join(h, ".local", "bin", keep.Name) {
		if brew, _ := brewed(); brew != "" {
			return ByBrew
		}
	}
	return ByFile
}

// brewed is Homebrew's own program, if it installed AnyOwl, and whether it did so as a formula, as on Linux, rather than as a cask, as on a Mac.
func brewed() (string, bool) {
	switch runtime.GOOS {
	case "darwin":
		for _, at := range []string{"/opt/homebrew", "/usr/local"} {
			if _, err := os.Stat(filepath.Join(at, "Caskroom", keep.Name)); err == nil {
				return filepath.Join(at, "bin", "brew"), false
			}
		}
	case "linux":
		if self, err := Self(); err == nil {
			if at, is := cellar(self); is {
				return filepath.Join(at, "bin", "brew"), true
			}
		}
		for _, at := range brewPlaces() {
			if _, err := os.Stat(filepath.Join(at, "Cellar", keep.Name)); err == nil {
				return filepath.Join(at, "bin", "brew"), true
			}
		}
	}
	return "", false
}

// brewPlaces is where Homebrew usually is on Linux.
func brewPlaces() []string {
	places := []string{"/home/linuxbrew/.linuxbrew"}
	if h, err := os.UserHomeDir(); err == nil {
		places = append(places, filepath.Join(h, ".linuxbrew"))
	}
	return places
}

// cellar is Homebrew's folder, if this program is the one that its formula installed: <folder>/Cellar/anyowl/<version>/bin/anyowl.
func cellar(self string) (string, bool) {
	parts := strings.Split(filepath.ToSlash(self), "/")
	for i := 0; i+4 < len(parts); i++ {
		if parts[i] == "Cellar" && parts[i+1] == keep.Name && parts[i+2] != "" && parts[i+3] == "bin" && parts[i+4] == keep.Name && i+5 == len(parts) {
			return strings.Join(parts[:i], "/"), true
		}
	}
	return "", false
}

// stays is the place of this program that a newer version does not take away. Homebrew removes the folder of the old version, so what starts
// AnyOwl at sign-in names the link that always points at the newest one.
func stays(self string) string {
	if at, is := cellar(self); is {
		return filepath.Join(at, "opt", keep.Name, "bin", keep.Name)
	}
	return self
}

// Renew is how Homebrew installs the newer version, as the person would. It ends this one on its way.
func Renew(string) []string {
	brew, formula := brewed()
	kind := "--cask"
	if formula {
		kind = "--formula"
	}
	return []string{"/usr/bin/env", "PATH=" + filepath.Dir(brew) + ":/usr/bin:/bin:/usr/sbin:/sbin", "HOMEBREW_NO_ENV_HINTS=1", "HOMEBREW_NO_INSTALL_CLEANUP=1", "NONINTERACTIVE=1",
		"/bin/sh", "-c", `"$0" update --quiet; exec "$0" upgrade ` + kind + " " + keep.Name, brew}
}

// Free, Users and Wrote are for Windows.
func Free(string) bool { return true }

func Users(string) []string { return nil }

func Wrote(string) string { return "" }

// Full tells whether something could not be written because the disk is full.
func Full(err error) bool { return errors.Is(err, syscall.ENOSPC) || errors.Is(err, syscall.EDQUOT) }

// Show opens a text in the program that the person reads texts with.
func Show(file string) error {
	if !HasScreen() {
		return errors.New("no screen")
	}
	if runtime.GOOS == "darwin" {
		return exec.Command("/usr/bin/open", "-t", file).Run()
	}
	return start("xdg-open", file)
}

// OpenStore is for Windows.
func OpenStore() error { return errors.New("only on Windows") }

// Beside is a file next to this program, where a newer one is tried before it takes its place.
func Beside() (string, error) {
	self, err := Self()
	return filepath.Join(filepath.Dir(self), "."+keep.Name+".new"), err
}

// replaced is this program's place, once a newer one lies there.
var replaced string

// Replace puts the program that lies beside this one into its place.
func Replace() error {
	self, err := Self()
	if err != nil {
		return err
	}
	from, err := Beside()
	if err == nil {
		err = os.Rename(from, self)
	}
	if err == nil {
		replaced = self
	}
	return err
}

// Next goes on as the newer version that lies here now, if there is one.
func Next() {
	if replaced != "" {
		_ = syscall.Exec(replaced, []string{replaced, "run"}, os.Environ())
	}
	if alone {
		if atSignIn(byAPT) == nil {
			_ = Register(byAPT)
			_ = run("systemctl", "--user", "daemon-reload")
			_ = os.Remove(byLine())
		}
	}
	if managed || alone {
		_ = syscall.Exec(byAPT, []string{byAPT, "run"}, os.Environ())
	}
}

// Starts tells whether this very program is the one that starts at sign-in.
func Starts(self string) bool {
	for _, at := range []string{unit(), autostart()} {
		if b, err := os.ReadFile(at); err == nil {
			return strings.Contains(string(b), self) || strings.Contains(string(b), stays(self))
		}
	}
	return false
}

// forgetOther removes the copy that install.sh put here before the package came. A terminal would go on finding that one first.
func forgetOther() {
	if i, err := os.Lstat(byLine()); managed && err == nil && i.Mode().IsRegular() {
		_ = os.Remove(byLine())
	}
}

// Gone tells whether the person has thrown the application away, as one removes a program on a Mac, or had APT remove it.
func Gone() bool {
	if managed {
		_, err := os.Stat(byAPT)
		return errors.Is(err, os.ErrNotExist)
	}
	if runtime.GOOS != "darwin" || !Installed() {
		return false
	}
	_, err := os.Stat(applet())
	return errors.Is(err, os.ErrNotExist)
}
