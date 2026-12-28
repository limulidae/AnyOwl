//go:build !windows

package boot

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/limulidae/AnyOwl/internal/keep"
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
	return os.Getenv("DISPLAY") != "" || os.Getenv("WAYLAND_DISPLAY") != ""
}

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
	return start("xdg-open", address)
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
	for _, t := range [][]string{{"x-terminal-emulator", "-e"}, {"gnome-terminal", "--"}, {"konsole", "-e"}, {"xfce4-terminal", "-x"}, {"xterm", "-e"}} {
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
	return "", errors.New("no program for it was found")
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
	return exec.Command("systemctl", "--user", "show-environment").Run() == nil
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
	if !hasSystemd() {
		if err := Detach(self, "run"); err != nil {
			return "", err
		}
		return "is running, but this system has no systemd for users. After a restart of the computer, run `" + keep.Name + "` again", nil
	}
	text := "[Unit]\nDescription=" + keep.Title + ": lets apps use your own AI, as far as you allow\nAfter=network-online.target\nStartLimitIntervalSec=300\nStartLimitBurst=5\n\n[Service]\nExecStart=\"" + strings.ReplaceAll(self, `"`, `\"`) + "\" run\nRestart=on-failure\nRestartSec=5\n\n[Install]\nWantedBy=default.target\n"
	if err := os.MkdirAll(filepath.Dir(unit()), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(unit(), []byte(text), 0o644); err != nil {
		return "", err
	}
	if err := errors.Join(run("systemctl", "--user", "daemon-reload"), run("systemctl", "--user", "enable", keep.Name), run("systemctl", "--user", "restart", keep.Name)); err != nil {
		return "", err
	}
	note := "is running, and starts when you sign in (" + unit() + ")"
	if !HasScreen() {
		note += "\nOn a server, it stops when you sign out. To prevent this, run once: loginctl enable-linger"
	}
	return note, nil
}

func desktop() string {
	h, _ := os.UserHomeDir()
	if x := os.Getenv("XDG_DATA_HOME"); x != "" {
		return filepath.Join(x, "applications", keep.Name+".desktop")
	}
	return filepath.Join(h, ".local", "share", "applications", keep.Name+".desktop")
}

const services = "/System/Library/Frameworks/CoreServices.framework/Frameworks/LaunchServices.framework/Support/lsregister"

// applet is where the application is on a Mac: where the others are, if this person may put one there.
func applet() string {
	h, _ := os.UserHomeDir()
	mine, all := filepath.Join(h, "Applications", keep.Title+".app"), filepath.Join("/Applications", keep.Title+".app")
	if _, err := os.Stat(mine); err == nil || syscall.Access("/Applications", 2) != nil {
		return mine
	}
	return all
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
		exe := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "`", "\\`", "$", `\$`, "%", "%%").Replace(self)
		// Without quotes where they are not needed: xdg-open, where there is no desktop to do it, takes them for a part of the name.
		quoted := exe
		if strings.ContainsAny(exe, " \t\"'\\><~|&;$*?#()`") {
			quoted = `"` + exe + `"`
		}
		text := "[Desktop Entry]\nType=Application\nName=" + keep.Title + "\nComment=Lets apps use your own AI, as far as you allow\nExec=" + quoted + " link %u\nIcon=" + keep.Name + "\nTerminal=false\nCategories=Utility;\nMimeType=x-scheme-handler/" + keep.Name + ";\n"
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
	// On a Mac only an application is given addresses. This is the smallest there is: three lines of AppleScript, made here by the
	// system's own tool.
	at := applet()
	_ = os.RemoveAll(at)
	if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil {
		return err
	}
	script := `property owl : "` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(self) + `"
on run
	do shell script quoted form of owl & " open >/dev/null 2>&1"
end run
on open location address
	do shell script quoted form of owl & " link " & quoted form of address & " >/dev/null 2>&1"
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
		run(services, "-f", at),
	)
}

func unregister() {
	if runtime.GOOS == "darwin" {
		if _, err := os.Stat(applet()); err == nil {
			_ = run(services, "-u", applet())
			_ = os.RemoveAll(applet())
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
	if _, err := os.Stat(unit()); err == nil {
		how := []string{"--user", "disable", "--now", keep.Name}
		if itself {
			how = []string{"--user", "disable", keep.Name}
		}
		_ = run("systemctl", how...)
		_ = os.Remove(unit())
		_ = run("systemctl", "--user", "daemon-reload")
	}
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
