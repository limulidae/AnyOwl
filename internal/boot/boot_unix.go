//go:build !windows

package boot

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/limulidae/AnyOwl/internal/keep"
	"github.com/limulidae/AnyOwl/internal/tray"
)

// Lock lets one copy run in a folder. The system lets go of it when the program ends, however it ends.
func Lock(dir string) (func(), bool) {
	f, err := os.OpenFile(filepath.Join(dir, "lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, false
	}
	if syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != nil {
		f.Close()
		return nil, false
	}
	return func() { f.Close() }, true
}

// HasScreen tells whether a window can be opened here.
func HasScreen() bool {
	if runtime.GOOS == "darwin" {
		return os.Getenv("SSH_CONNECTION") == ""
	}
	session()
	return os.Getenv("DISPLAY") != "" || os.Getenv("WAYLAND_DISPLAY") != ""
}

// session finds the person's desktop. At sign-in systemd starts AnyOwl before the desktop is there, so it asks systemd again each time.
var session = func() func() {
	alone := os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == ""
	var mu sync.Mutex
	var asked time.Time
	return func() {
		mu.Lock()
		defer mu.Unlock()
		if !alone || runtime.GOOS != "linux" || time.Since(asked) < 5*time.Second {
			return
		}
		asked = time.Now()
		out, err := exec.Command("systemctl", "--user", "show-environment").Output()
		if err != nil {
			return
		}
		now := map[string]string{"DISPLAY": "", "WAYLAND_DISPLAY": "", "XAUTHORITY": "", "XDG_CURRENT_DESKTOP": "", "XDG_SESSION_TYPE": ""}
		for _, l := range strings.Split(string(out), "\n") {
			k, v, _ := strings.Cut(l, "=")
			if _, ok := now[k]; ok && !strings.HasPrefix(v, "$") { // What begins so is written for a shell, and none of these ever has to be.
				now[k] = v
			}
		}
		for k, v := range now {
			if v == "" {
				_ = os.Unsetenv(k)
			} else {
				_ = os.Setenv(k, v)
			}
		}
	}
}()

func open(address string) error {
	if !HasScreen() {
		return errors.New("no screen")
	}
	if runtime.GOOS == "darwin" {
		// Said to the system by way of a pipe: anyone on this computer can read what a program is started with.
		// It is all in the pipe before osascript starts, since this process may end right after.
		r, w, err := os.Pipe()
		if err != nil {
			return err
		}
		defer r.Close()
		_, err = w.WriteString(`open location "` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(address) + `"`)
		w.Close()
		if err != nil {
			return err
		}
		c := exec.Command("/usr/bin/osascript", "-")
		c.Stdin = r
		if err := c.Start(); err != nil {
			return err
		}
		go func() { _ = c.Wait() }()
		return nil
	}
	c := exec.Command("xdg-open", address)
	if err := c.Start(); err != nil {
		return err
	}
	// Without a browser it soon says so. With one it may stay for as long as the browser is open.
	over := make(chan error, 1)
	go func() { over <- c.Wait() }()
	select {
	case err := <-over:
		return err
	case <-time.After(3 * time.Second):
		return nil
	}
}

// Terminal runs a command in a window the person sees.
func Terminal(command string, path []string) error {
	if !HasScreen() {
		return errors.New("no screen")
	}
	f, err := os.CreateTemp("", keep.Name+"-*.command")
	if err != nil {
		return err
	}
	script := fmt.Sprintf("#!/bin/bash\nrm -f \"$0\"\nexport PATH=%s\necho\necho '$ '%s\necho\n%s\necho\nread -n 1 -s -r -p 'Done. Press any key to close.'\n", quote(strings.Join(path, ":")), quote(command), command)
	if _, err = f.WriteString(script); err == nil {
		err = f.Chmod(0o700)
	}
	f.Close()
	if err != nil {
		return err
	}
	if runtime.GOOS == "darwin" {
		return start("/usr/bin/open", "-a", "Terminal", f.Name())
	}
	for _, t := range [][]string{{"x-terminal-emulator", "-e"}, {"xdg-terminal-exec"}, {"ptyxis", "--new-window", "--"}, {"gnome-terminal", "--"}, {"kgx", "--"}, {"konsole", "-e"},
		{"xfce4-terminal", "-x"}, {"mate-terminal", "-x"}, {"lxterminal", "-e"}, {"qterminal", "-e"}, {"ghostty", "-e"}, {"alacritty", "-e"}, {"kitty"}, {"foot"}, {"xterm", "-e"}} {
		if p, err := exec.LookPath(t[0]); err == nil {
			return start(p, append(t[1:], "bash", f.Name())...)
		}
	}
	_ = os.Remove(f.Name())
	return errors.New("no terminal program was found")
}

// ChooseFolder lets the person pick a folder in the system's own window. It is empty when they picked none.
func ChooseFolder() (string, error) {
	if !HasScreen() {
		return "", errors.New("no screen")
	}
	ways := [][]string{{"zenity", "--file-selection", "--directory"}, {"kdialog", "--getexistingdirectory"}}
	if runtime.GOOS == "darwin" {
		ways = [][]string{{"/usr/bin/osascript", "-e", "activate", "-e", "POSIX path of (choose folder)"}}
	}
	for _, w := range ways {
		if p, err := exec.LookPath(w[0]); err == nil {
			out, err := exec.Command(p, w[1:]...).Output()
			if e := (*exec.ExitError)(nil); errors.As(err, &e) {
				return "", nil
			}
			return strings.TrimRight(string(out), "\n"), err
		}
	}
	return tray.Folder(keep.Title)
}

func quote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// Detach starts the daemon so that it stays when the terminal is closed.
func Detach(self string, args ...string) error {
	c := exec.Command(self, args...)
	c.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	c.Dir = "/"
	return c.Start()
}

const label = "dev." + keep.Name

func agent() string {
	h, _ := os.UserHomeDir()
	return filepath.Join(h, "Library", "LaunchAgents", label+".plist")
}

func unit() string {
	h, _ := os.UserHomeDir()
	if x := os.Getenv("XDG_CONFIG_HOME"); x != "" {
		return filepath.Join(x, "systemd", "user", keep.Name+".service")
	}
	return filepath.Join(h, ".config", "systemd", "user", keep.Name+".service")
}

func run(name string, args ...string) error {
	out, err := exec.Command(name, args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s %s: %w: %s", name, strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return nil
}

func hasSystemd() bool {
	// After "su" the way to it is not named, or it is still that of the person before.
	if at, is := fmt.Sprintf("/run/user/%d", os.Getuid()), os.Getenv("XDG_RUNTIME_DIR"); is == "" || strings.HasPrefix(is, "/run/user/") && is != at {
		if _, err := os.Stat(filepath.Join(at, "bus")); err == nil {
			_ = os.Setenv("XDG_RUNTIME_DIR", at)
			_ = os.Setenv("DBUS_SESSION_BUS_ADDRESS", "unix:path="+filepath.Join(at, "bus"))
		}
	}
	return exec.Command("systemctl", "--user", "show-environment").Run() == nil
}

// autostart is for a desktop on a Linux without systemd.
func autostart() string {
	return filepath.Join(filepath.Dir(filepath.Dir(filepath.Dir(unit()))), "autostart", keep.Name+".desktop")
}

// atSignIn writes down that this program starts when the person signs in to Linux. It starts nothing now.
func atSignIn(self string) error {
	at, text := unit(), "[Unit]\nDescription="+keep.Title+": lets apps use your own AI, as far as you allow\nAfter=network-online.target\nConditionFileIsExecutable="+strings.ReplaceAll(self, "%", "%%")+"\nStartLimitIntervalSec=300\nStartLimitBurst=5\n\n[Service]\nExecStart=\""+strings.NewReplacer(`\`, `\\`, `"`, `\"`, "%", "%%", "$", "$$").Replace(self)+"\" run\nRestart=on-failure\nRestartSec=5\n\n[Install]\nWantedBy=default.target\n"
	if _, err := os.Stat("/run/systemd/system"); err != nil {
		at, text = autostart(), entry(self, "run")+"NoDisplay=true\n"
	}
	if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(at, []byte(text), 0o644); err != nil || at != unit() {
		return err
	}
	// This is what "systemctl enable" does, and it is done also where nobody is signed in who could be asked.
	link := filepath.Join(filepath.Dir(at), "default.target.wants", filepath.Base(at))
	if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
		return err
	}
	_ = os.Remove(link)
	return os.Symlink(at, link)
}

// entry is AnyOwl in the list of programs of a Linux desktop. When the program is gone, the desktop leaves it out.
func entry(self, args string) string {
	exe := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "`", "\\`", "$", `\$`, "%", "%%").Replace(self)
	// Without quotes where they are not needed: xdg-open, where there is no desktop to do it, takes them for a part of the name.
	if strings.ContainsAny(exe, " \t\"'\\><~|&;$*?#()`") {
		exe = `"` + exe + `"`
	}
	return "[Desktop Entry]\nType=Application\nName=" + keep.Title + "\nComment=Lets apps use your own AI, as far as you allow\nExec=" + exe + " " + args + "\nTryExec=" + strings.ReplaceAll(self, `\`, `\\`) + "\nIcon=" + keep.Name + "\nTerminal=false\nCategories=Utility;\n"
}

// Install has the daemon start when the person signs in, and starts it. It gives a line on what it did.
func Install(self string) (string, error) {
	if runtime.GOOS == "darwin" {
		esc := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(self)
		plist := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>Label</key><string>` + label + `</string>
<key>ProgramArguments</key><array><string>` + esc + `</string><string>run</string></array>
<key>RunAtLoad</key><true/>
<key>KeepAlive</key><dict><key>SuccessfulExit</key><false/></dict>
<key>ThrottleInterval</key><integer>30</integer>
<key>ProcessType</key><string>Interactive</string>
<key>AssociatedBundleIdentifiers</key><array><string>` + label + `</string></array>
</dict></plist>
`
		if err := os.MkdirAll(filepath.Dir(agent()), 0o755); err != nil {
			return "", err
		}
		if err := os.WriteFile(agent(), []byte(plist), 0o644); err != nil {
			return "", err
		}
		me := fmt.Sprintf("gui/%d", os.Getuid())
		_ = run("/bin/launchctl", "bootout", me+"/"+label)
		var err error
		// What was there before takes a moment to go.
		for range 20 {
			if err = run("/bin/launchctl", "bootstrap", me, agent()); err == nil {
				return "is running, and starts when you sign in (" + agent() + ")", nil
			}
			time.Sleep(250 * time.Millisecond)
		}
		if e := Detach(self, "run"); e != nil {
			return "", e
		}
		return "is running. It will start by itself the next time you sign in to the desktop", nil
	}
	if err := atSignIn(stays(self)); err != nil {
		return "", err
	}
	forgetOther()
	stays := false
	if _, err := os.Stat("/run/systemd/system"); err == nil && (Afar() || !HasScreen()) {
		// It comes first: for a person who is not signed in, or whose way of signing in does not tell systemd, this is what starts their part of it.
		if stays = linger(); stays {
			for range 30 {
				if hasSystemd() {
					break
				}
				time.Sleep(100 * time.Millisecond)
			}
		}
	}
	if !hasSystemd() {
		if err := Detach(self, "run"); err != nil {
			return "", err
		}
		if _, err := os.Stat("/run/systemd/system"); err == nil {
			return "is running, and starts when you sign in", nil
		}
		if HasScreen() {
			return "is running, and starts when you sign in to the desktop", nil
		}
		return "is running, but this system has no systemd. After a restart of the computer, run: " + self + " start", nil
	}
	if err := errors.Join(run("systemctl", "--user", "daemon-reload"), run("systemctl", "--user", "restart", keep.Name)); err != nil {
		return "", err
	}
	if HasScreen() && !Afar() {
		return "is running, and starts when you sign in", nil
	}
	if stays {
		return "is running. It goes on when you sign out, and starts with this computer", nil
	}
	return "is running, and starts when you sign in\nIt stops when you sign out. To prevent this, type once: sudo loginctl enable-linger " + strconv.Itoa(os.Getuid()), nil
}

// lingers is there when AnyOwl asked systemd to keep this person's programs running, and nobody had asked before.
func lingers() string {
	home, _ := keep.Home()
	return filepath.Join(home, "lingers")
}

// linger has systemd keep this person's programs running when nobody is signed in. On a computer without a screen that is what they came for.
func linger() bool {
	is := func() bool {
		out, _ := exec.Command("loginctl", "show-user", strconv.Itoa(os.Getuid()), "--property=Linger").Output()
		return strings.TrimSpace(string(out)) == "Linger=yes"
	}
	if is() {
		return true
	}
	if exec.Command("loginctl", "--no-ask-password", "enable-linger", strconv.Itoa(os.Getuid())).Run() != nil || !is() {
		return false
	}
	_ = keep.WriteFile(lingers(), nil)
	return true
}

// unlinger takes that back, unless something else of this person has come to start by itself.
func unlinger() {
	if os.Remove(lingers()) != nil {
		return
	}
	if others, err := filepath.Glob(filepath.Join(filepath.Dir(unit()), "*.wants", "*")); err == nil && len(others) == 0 {
		_ = run("loginctl", "--no-ask-password", "disable-linger", strconv.Itoa(os.Getuid()))
	}
}

func desktop() string {
	h, _ := os.UserHomeDir()
	if x := os.Getenv("XDG_DATA_HOME"); x != "" {
		return filepath.Join(x, "applications", keep.Name+".desktop")
	}
	return filepath.Join(h, ".local", "share", "applications", keep.Name+".desktop")
}

const services = "/System/Library/Frameworks/CoreServices.framework/Frameworks/LaunchServices.framework/Support/lsregister"

// applet is where the application is on a Mac: where it was put, or where the person has moved it since. A new one goes where the others are,
// if this person may put one there and nobody else on this Mac has.
func applet() string {
	h, _ := os.UserHomeDir()
	home, _ := keep.Home()
	note := filepath.Join(home, "installed") // Written by Placed.
	was, err := os.ReadFile(note)
	if at := string(was); at != "" && own(at) {
		return at
	}
	mine, at := filepath.Join(h, "Applications", keep.Title+".app"), filepath.Join("/Applications", keep.Title+".app")
	if exists(mine) || syscall.Access("/Applications", 2) != nil || !own(at) && exists(at) {
		at = mine
	}
	if exists(at) || err != nil {
		return at
	}
	out, _ := exec.Command("/usr/bin/mdfind", "kMDItemCFBundleIdentifier == '"+label+"'").Output()
	for _, p := range strings.Split(string(out), "\n") {
		if (strings.HasPrefix(p, "/Applications/") || strings.HasPrefix(p, h+"/")) && !strings.Contains(p, "/.Trash/") && !strings.Contains(p, ".app/") && own(p) {
			_ = keep.WriteFile(note, []byte(p))
			return p
		}
	}
	return at
}

// Placed is where Register put the application of a Mac. It is written down, since Spotlight needs a while to find it.
func Placed() string { return placed }

var placed string

func exists(at string) bool {
	_, err := os.Stat(at)
	return err == nil
}

func own(at string) bool {
	i, err := os.Stat(at)
	return err == nil && i.Sys().(*syscall.Stat_t).Uid == uint32(os.Getuid())
}

// ForgetBrew has Homebrew take AnyOwl off its list, after the person removed it on its page or put it into the Bin. Otherwise Homebrew would say
// later that it is installed, and install nothing.
func ForgetBrew() {
	if brew, formula := brewed(); brew != "" {
		kind := "--cask"
		if formula {
			kind = "--formula"
		}
		ctx, end := context.WithTimeout(context.Background(), 2*time.Minute)
		defer end()
		c := exec.CommandContext(ctx, brew, "uninstall", kind, "--force", keep.Name)
		c.Env = append(os.Environ(), "HOMEBREW_NO_AUTO_UPDATE=1")
		_ = c.Run()
	}
}

// StillBrewed is what is left to do in a terminal, where Homebrew itself may be what removes AnyOwl just now.
func StillBrewed() string {
	brew, formula := brewed()
	if brew == "" || os.Getenv("ANYOWL_BY") == "homebrew" {
		return ""
	}
	if formula {
		return "Homebrew still has it on its list. To take it off, run: brew uninstall --formula " + keep.Name
	}
	return "Homebrew still has it on its list. To take it off, run: brew uninstall " + keep.Name
}

// picture is where a Linux desktop looks for the icon.
func picture() string {
	return filepath.Join(filepath.Dir(filepath.Dir(desktop())), "icons", "hicolor", "256x256", "apps", keep.Name+".png")
}

// Register has the system open AnyOwl for addresses that begin with "AnyOwl:", as the button of a website has.
func Register(self string) error {
	if runtime.GOOS != "darwin" {
		if _, err := exec.LookPath("xdg-mime"); err != nil {
			return nil // No desktop here.
		}
		text := entry(stays(self), "link %u") + "MimeType=x-scheme-handler/" + keep.Name + ";\n"
		if err := os.MkdirAll(filepath.Dir(desktop()), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(desktop(), []byte(text), 0o644); err != nil {
			return err
		}
		_ = os.MkdirAll(filepath.Dir(picture()), 0o755)
		_ = os.WriteFile(picture(), owl, 0o644)
		return run("xdg-mime", "default", filepath.Base(desktop()), "x-scheme-handler/"+keep.Name)
	}
	at := applet()
	placed = at
	_ = os.RemoveAll(at)
	if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil {
		return err
	}
	// The one that came along is signed by whoever signed this program, so that the system knows that they belong together. It asks nothing when
	// it is opened: the person was asked about the download already.
	if made := os.Getenv(madeApp); made != "" && self == byLine() && run("/usr/bin/ditto", made, at) == nil {
		_ = run("/usr/bin/xattr", "-d", "-r", "com.apple.quarantine", at)
		return run(services, "-f", at)
	}
	_ = os.RemoveAll(at)
	return errors.Join(MakeApp(at, self), run(services, "-f", at))
}

// madeApp says where the application lies that came along with this program: see install.sh, Settle and pack/mac/make.sh.
const madeApp = "ANYOWL_APP"

// MakeApp makes the application for a Mac that opens the page. Only an application is given the addresses that begin with "AnyOwl:". This is the
// smallest there is: some lines of AppleScript, put together by the system's own tool. Without a program it is one for everybody: each
// person has their own in the same place.
func MakeApp(at, self string) error {
	program := quote(self)
	if self == "" || self == byLine() {
		program = `"$HOME/.local/bin/` + keep.Name + `"`
	}
	script := `on send_owl(whatfor)
	set owl to "` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(program) + `"
	set found_it to do shell script "if [ -x " & owl & " ]; then echo yes; fi"
	if found_it is "yes" then
		do shell script owl & " " & whatfor & " >/dev/null 2>&1"
	else
		activate
		display dialog "` + keep.Title + ` is not installed for your account on this Mac. You find it at github.com/limulidae/AnyOwl" with title "` + keep.Title + `" buttons {"OK"} default button 1
	end if
end send_owl
on run
	send_owl("open")
end run
on open location address
	send_owl("link " & quoted form of address)
end open location
`
	plist := filepath.Join(at, "Contents", "Info.plist")
	if err := run("/usr/bin/osacompile", "-o", at, "-e", script); err != nil {
		return err
	}
	// Newer systems put their own icon in twice.
	_ = os.Remove(filepath.Join(at, "Contents", "Resources", "Assets.car"))
	_ = run("/usr/bin/plutil", "-remove", "CFBundleIconName", plist)
	return errors.Join(
		os.WriteFile(filepath.Join(at, "Contents", "Resources", "applet.icns"), owl, 0o644),
		run("/usr/bin/plutil", "-replace", "CFBundleIdentifier", "-string", label, plist),
		run("/usr/bin/plutil", "-replace", "LSUIElement", "-bool", "true", plist),
		run("/usr/bin/plutil", "-replace", "CFBundleURLTypes", "-json", `[{"CFBundleURLName":"`+keep.Title+`","CFBundleURLSchemes":["`+keep.Name+`"]}]`, plist),
		run("/usr/bin/codesign", "--force", "--sign", "-", at),
	)
}

func unregister() {
	if runtime.GOOS == "darwin" {
		if at := applet(); exists(at) {
			_ = run(services, "-u", at)
			_ = os.RemoveAll(at)
		}
		return
	}
	_ = os.Remove(desktop())
	_ = os.Remove(picture())
	forgetButton()
}

// forgetButton takes the line out that xdg-mime wrote for us, and leaves all others as they are.
func forgetButton() {
	at := os.Getenv("XDG_CONFIG_HOME")
	if at == "" {
		h, _ := os.UserHomeDir()
		at = filepath.Join(h, ".config")
	}
	at = filepath.Join(at, "mimeapps.list")
	b, err := os.ReadFile(at)
	if err != nil {
		return
	}
	lines := strings.Split(string(b), "\n")
	left := slices.DeleteFunc(slices.Clone(lines), func(l string) bool { return strings.HasPrefix(l, "x-scheme-handler/"+keep.Name+"=") })
	if len(left) < len(lines) {
		_ = os.WriteFile(at, []byte(strings.Join(left, "\n")), 0o644)
	}
}

// Uninstall takes out what Install and Register put in, and stops the daemon, unless it is the daemon itself that asks.
func Uninstall(itself bool) {
	unregister()
	if runtime.GOOS == "darwin" {
		if !itself {
			_ = run("/bin/launchctl", "bootout", fmt.Sprintf("gui/%d/%s", os.Getuid(), label))
		}
		_ = os.Remove(agent())
		return
	}
	_ = os.Remove(autostart())
	if _, err := os.Stat(unit()); err == nil {
		how := []string{"--user", "disable", "--now", keep.Name}
		if itself {
			how = []string{"--user", "disable", keep.Name}
		}
		_ = run("systemctl", how...)
		_ = os.Remove(filepath.Join(filepath.Dir(unit()), "default.target.wants", filepath.Base(unit())))
		_ = os.Remove(unit())
		_ = run("systemctl", "--user", "daemon-reload")
	}
	unlinger()
}

// Installed tells whether it starts by itself.
func Installed() bool {
	at := unit()
	if runtime.GOOS == "darwin" {
		at = agent()
	}
	_, err := os.Stat(at)
	return err == nil
}

// End asks a process to stop.
func End(pid int) error { return syscall.Kill(pid, syscall.SIGTERM) }

// RemoveSelf deletes the program.
func RemoveSelf(self string) error { return os.Remove(self) }

// Console is for Windows, where a program without a window has no way to speak to the terminal it was started from.
func Console() {}

// Shell is a command line as the person would type it, in a group of its own, so that all it starts can be ended together.
func Shell(line string) *exec.Cmd {
	c := exec.Command("sh", "-c", line)
	c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	return c
}

// Quiet runs what nobody has to see: a program with its arguments, or one line for the shell.
func Quiet(command ...string) *exec.Cmd {
	if len(command) == 1 {
		command = []string{"bash", "-c", "set -o pipefail; " + command[0]}
	}
	c := exec.Command(command[0], command[1:]...)
	c.SysProcAttr = &syscall.SysProcAttr{Setsid: true} // Without a terminal it cannot wait for a password there.
	return c
}

// Interrupt does what Ctrl+C does to all that a Shell started.
func Interrupt(c *exec.Cmd) { _ = syscall.Kill(-c.Process.Pid, syscall.SIGINT) }
