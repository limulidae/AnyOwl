// Package boot is what differs between systems outside of running AIs: starting with the computer, opening the browser, one copy at a
// time. All of it is the person's own; nothing needs an administrator.
package boot

import (
	"errors"
	"net"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/limulidae/AnyOwl/internal/keep"
)

// Open shows an address in the person's browser.
func Open(address string) error {
	if !strings.HasPrefix(address, "http://127.0.0.1:") {
		return errors.New("only the AnyOwl page can be opened")
	}
	if os.Getenv("ANYOWL_NO_BROWSER") != "" {
		return errors.New("opening a browser is turned off")
	}
	return open(address)
}

// Afar tells whether the person works on this computer from another one, over SSH. A browser that opens here is not in front of them.
var Afar = func() func() bool {
	is := os.Getenv("SSH_CONNECTION") != "" && os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == ""
	return func() bool { return is }
}()

// Here is how SSH gets to this computer. Behind a router, or in a cloud, it does not know its own address.
func Here() (who, note string) {
	who = "you@this-computer"
	if u, err := user.Current(); err == nil {
		who = u.Username[strings.LastIndex(u.Username, `\\`)+1:] + "@this-computer"
	}
	if f := strings.Fields(os.Getenv("SSH_CONNECTION")); len(f) == 4 {
		if at := net.ParseIP(f[2]); at != nil && at.IsGlobalUnicast() && !at.IsPrivate() {
			return strings.Replace(who, "this-computer", f[2], 1), ""
		}
	}
	return who, "\n   In place of this-computer, write the address with which you connect to it."
}

func start(name string, args ...string) error {
	c := exec.Command(name, args...)
	if err := c.Start(); err != nil {
		return err
	}
	go func() { _ = c.Wait() }()
	return nil
}

// Self is where this program is, through links.
func Self() (string, error) {
	p, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(p)
}

// Managed tells whether the system's package manager put this program here. Then only that may remove or replace it.
func Managed() bool { return managed }

// Manager is the program by which it did: apt, dnf or zypper.
func Manager() string {
	if !managed {
		return ""
	}
	if _, err := os.Stat("/var/lib/dpkg/info/" + keep.Name + ".list"); err == nil {
		return "apt"
	}
	if _, err := exec.LookPath("zypper"); err == nil {
		if _, err := exec.LookPath("dnf"); err != nil {
			return "zypper"
		}
	}
	return "dnf"
}

const byAPT = "/usr/bin/" + keep.Name // Or by one of the others.

// It is asked once, because a program that was replaced no longer finds itself.
var managed = func() bool {
	self, err := Self()
	return err == nil && runtime.GOOS == "linux" && self == byAPT
}()

// alone tells whether install.sh put this program here, on Linux.
var alone = func() bool {
	self, err := Self()
	return err == nil && runtime.GOOS == "linux" && self == byLine()
}()

// byLine is where install.sh puts it.
func byLine() string {
	h, _ := os.UserHomeDir()
	if real, err := filepath.EvalSymlinks(h); err == nil {
		h = real
	}
	return filepath.Join(h, ".local", "bin", keep.Name)
}

// Newer tells whether the package manager has put another version here since this one started. It also has done so when it brought AnyOwl to a
// person who had it from install.sh: the one that gets its updates with the system is the one to go on with.
var Newer = func() func() bool {
	was, err := os.Stat(byAPT)
	return func() bool {
		is, e := os.Stat(byAPT)
		return e == nil && (alone || managed && err == nil && !os.SameFile(was, is))
	}
}()
