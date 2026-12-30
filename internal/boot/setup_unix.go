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

// Settle puts this program into its place and gives the way to it.
func Settle() (string, error) {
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
	at := filepath.Join(h, ".local", "bin", keep.Name)
	if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil {
		return "", err
	}
	next := filepath.Join(filepath.Dir(at), "."+keep.Name+".new")
	if err := os.WriteFile(next, b, 0o755); err != nil {
		return "", err
	}
	return at, os.Rename(next, at)
}

// Tell shows a sentence in a small window: there is no terminal to say it in.
func Tell(words string) {
	if runtime.GOOS == "darwin" {
		_ = exec.Command("/usr/bin/osascript", "-e", "on run words", "-e", "activate", "-e", "display dialog (item 1 of words) with title \""+keep.Title+"\" buttons {\"OK\"} default button 1", "-e", "end run", words).Run()
	}
}

// Ask is for Windows, which has a list of programs that asks here before it removes one.
func Ask(string) (yes, known bool) { return false, true }

// ShowApps is for Windows.
func ShowApps() error { return errors.New("only on Windows") }

// Next goes on as the newer version that lies here now. On a Mac there is none.
func Next() {
	if alone {
		if err := errors.Join(atSignIn(byAPT), Register(byAPT)); err != nil {
			return
		}
		_ = run("systemctl", "--user", "daemon-reload")
		_ = os.Remove(byLine())
	}
	if managed || alone {
		_ = syscall.Exec(byAPT, []string{byAPT, "run"}, os.Environ())
	}
}

// Starts tells whether this very program is the one that starts at sign-in.
func Starts(self string) bool {
	for _, at := range []string{unit(), autostart()} {
		if b, err := os.ReadFile(at); err == nil {
			return strings.Contains(string(b), self)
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
