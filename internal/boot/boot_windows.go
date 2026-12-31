//go:build windows

package boot

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"unsafe"

	"github.com/limulidae/AnyOwl/internal/keep"
)

var (
	kernel        = syscall.NewLazyDLL("kernel32.dll")
	attachConsole = kernel.NewProc("AttachConsole")
	shellExecute  = syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW")
	advapi        = syscall.NewLazyDLL("advapi32.dll")
	regSetValue   = advapi.NewProc("RegSetKeyValueW")
	regDelValue   = advapi.NewProc("RegDeleteKeyValueW")
	regDelTree    = advapi.NewProc("RegDeleteTreeW")
	sendMessage   = syscall.NewLazyDLL("user32.dll").NewProc("SendMessageTimeoutW")
)

const (
	noWindow   = 0x08000000
	newGroup   = 0x00000200
	runKey     = `Software\Microsoft\Windows\CurrentVersion\Run`
	breakaway  = 0x01000000
	showNormal = 1
)

// Lock lets one copy run in a folder: the file is opened so that nobody else may.
func Lock(dir string) (func(), bool) {
	p, err := syscall.UTF16PtrFromString(filepath.Join(dir, "lock"))
	if err != nil {
		return nil, false
	}
	h, err := syscall.CreateFile(p, syscall.GENERIC_READ|syscall.GENERIC_WRITE, 0, nil, syscall.OPEN_ALWAYS, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return nil, false
	}
	return func() { _ = syscall.CloseHandle(h) }, true
}

func HasScreen() bool { return os.Getenv("SSH_CONNECTION") == "" }

func wide(s string) uintptr {
	p, _ := syscall.UTF16PtrFromString(s)
	return uintptr(unsafe.Pointer(p))
}

func open(address string) error {
	if !HasScreen() {
		return errors.New("no screen")
	}
	if r, _, _ := shellExecute.Call(0, wide("open"), wide(address), 0, 0, showNormal); r <= 32 {
		return errors.New("no browser")
	}
	return nil
}

// Terminal runs a command in a window the person sees.
func Terminal(command string, path []string) error {
	if !HasScreen() {
		return errors.New("no screen")
	}
	shell := filepath.Join(os.Getenv("SYSTEMROOT"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	say := "$env:Path = '" + strings.ReplaceAll(strings.Join(path, ";"), "'", "''") + ";' + $env:Path; Write-Host ''; Write-Host ('> ' + '" + strings.ReplaceAll(command, "'", "''") + "'); Write-Host ''; " + command
	c := exec.Command(shell, "-NoExit", "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", say)
	c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x00000010} // A console of its own.
	if err := c.Start(); err != nil {
		return err
	}
	go func() { _ = c.Wait() }()
	return nil
}

// Detach starts the daemon so that it stays when the terminal is closed.
func Detach(self string, args ...string) error {
	var err error
	// Some terminals keep all they start in a job of their own; it leaves that where it may.
	for _, flags := range []uint32{noWindow | newGroup | breakaway, noWindow | newGroup} {
		c := exec.Command(self, args...)
		c.Dir = filepath.Dir(self)
		c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: flags, HideWindow: true}
		if err = c.Start(); err == nil {
			return nil
		}
	}
	return err
}

// quiet is this same program without a console, beside it: what starts by itself must not flash a black window. Only the name tells the
// two apart, as Settle makes the one from the other.
func quiet(self string) string {
	if strings.EqualFold(filepath.Base(self), keep.Name+"w.exe") {
		return self
	}
	q := strings.TrimSuffix(self, ".exe") + "w.exe"
	if _, err := os.Stat(q); err == nil {
		return q
	}
	return self
}

// Install has the daemon start when the person signs in, and starts it.
func Install(self string) (string, error) {
	if Packaged() {
		return "is running, and Windows starts it when you sign in", Detach(quiet(self), "run")
	}
	self = quiet(self)
	if err := write(runKey, keep.Name, `"`+self+`" run`); err != nil {
		return "", err
	}
	if err := Detach(self, "run"); err != nil {
		return "", err
	}
	note := `is running, and starts when you sign in (HKCU\` + runKey + ")"
	// Where it has a folder to itself, the command becomes known to terminals.
	if dir := filepath.Dir(self); strings.EqualFold(filepath.Base(dir), keep.Name) {
		if changed, err := onPath(dir, true); err != nil {
			note += "\nThe command could not be added to your PATH: " + err.Error()
		} else if changed {
			note += "\nThe command " + keep.Name + " works in new terminal windows."
		}
	}
	return note, nil
}

// onPath puts a folder on the person's PATH, or takes it off. What else stands there stays to the letter: %NAMES% too.
func onPath(dir string, want bool) (bool, error) {
	return path(func(all []string) []string {
		rest := slices.DeleteFunc(slices.Clone(all), func(p string) bool { return strings.EqualFold(strings.TrimRight(p, `\`), dir) })
		if len(rest) < len(all) == want {
			return all
		}
		if !want {
			return rest
		}
		for len(rest) > 0 && rest[len(rest)-1] == "" {
			rest = rest[:len(rest)-1]
		}
		return append(rest, dir)
	})
}

// path changes the folders on the person's PATH, and tells whether anything was to change.
func path(change func([]string) []string) (bool, error) {
	var h syscall.Handle
	env, _ := syscall.UTF16PtrFromString("Environment")
	if err := syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, env, 0, syscall.KEY_READ, &h); err != nil {
		return false, err
	}
	defer syscall.RegCloseKey(h)
	name, _ := syscall.UTF16PtrFromString("Path")
	kind, size := uint32(syscall.REG_EXPAND_SZ), uint32(0)
	was := ""
	if err := syscall.RegQueryValueEx(h, name, nil, &kind, nil, &size); err == nil && size > 1 {
		b := make([]uint16, size/2+1)
		if err := syscall.RegQueryValueEx(h, name, nil, &kind, (*byte)(unsafe.Pointer(&b[0])), &size); err != nil {
			return false, err
		}
		was = syscall.UTF16ToString(b)
	} else if err != nil && err != syscall.ERROR_FILE_NOT_FOUND {
		return false, err // Not known is not the same as empty.
	}
	if kind != syscall.REG_SZ && kind != syscall.REG_EXPAND_SZ {
		return false, errors.New("the PATH in the registry has a type that AnyOwl does not know")
	}
	now := strings.Join(change(strings.Split(was, ";")), ";")
	if now == was {
		return false, nil
	}
	if err := writeAs("Environment", "Path", now, kind); err != nil {
		return false, err
	}
	// Tells the desktop, so that new terminals know without a sign-out.
	_, _, _ = sendMessage.Call(0xffff, 0x001a, 0, wide("Environment"), 2, 2000, 0)
	return true, nil
}

// outside has Windows' own program change the person's part of the registry. What AnyOwl from the Microsoft Store writes there itself, or takes
// out, only its package sees. What it starts is outside of the package: see test/rights.ps1.
func outside(do, key string, more ...string) error {
	c := exec.Command(filepath.Join(os.Getenv("SYSTEMROOT"), "System32", "reg.exe"), append([]string{do, `HKCU\` + key}, more...)...)
	c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: noWindow, HideWindow: true}
	return c.Run()
}

// dropValue and dropTree take something out of the person's own part of the registry.
func dropValue(key, name string) {
	if fromStore() {
		_ = outside("delete", key, "/v", name, "/f")
		return
	}
	_, _, _ = regDelValue.Call(uintptr(syscall.HKEY_CURRENT_USER), wide(key), wide(name))
}

func dropTree(key string) {
	if fromStore() {
		_ = outside("delete", key, "/f")
		return
	}
	_, _, _ = regDelTree.Call(uintptr(syscall.HKEY_CURRENT_USER), wide(key))
}

// write puts a text into the person's own part of the registry.
func write(key, name, value string) error { return writeAs(key, name, value, syscall.REG_SZ) }

func writeAs(key, name, value string, kind uint32) error {
	if fromStore() {
		return outside("add", key, "/v", name, "/t", map[uint32]string{syscall.REG_SZ: "REG_SZ", syscall.REG_EXPAND_SZ: "REG_EXPAND_SZ"}[kind], "/d", value, "/f")
	}
	data, err := syscall.UTF16FromString(value)
	if err != nil {
		return err
	}
	if r, _, _ := regSetValue.Call(uintptr(syscall.HKEY_CURRENT_USER), wide(key), wide(name), uintptr(kind), uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)*2)); r != 0 {
		return syscall.Errno(r)
	}
	return nil
}

const linkKey = `Software\Classes\` + keep.Name

// Register has the system open AnyOwl for addresses that begin with "AnyOwl:", as the button of a website has.
func Register(self string) error {
	if Packaged() {
		return nil
	}
	self = quiet(self)
	return errors.Join(
		write(linkKey, "", "URL:"+keep.Name),
		write(linkKey, "URL Protocol", ""),
		write(linkKey+`\DefaultIcon`, "", `"`+self+`",0`),
		write(linkKey+`\shell\open\command`, "", `"`+self+`" link "%1"`),
	)
}

// Uninstall takes out what Install and Register put in.
func Uninstall(bool) {
	if Packaged() {
		return
	}
	unlist()
	dropTree(linkKey)
	dropValue(runKey, keep.Name)
	if self, err := Self(); err == nil {
		_, _ = onPath(filepath.Dir(self), false)
	}
}

func Installed() bool {
	if Packaged() {
		return true
	}
	var h syscall.Handle
	p, _ := syscall.UTF16PtrFromString(runKey)
	if syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, p, 0, syscall.KEY_READ, &h) != nil {
		return false
	}
	defer syscall.RegCloseKey(h)
	n, _ := syscall.UTF16PtrFromString(keep.Name)
	return syscall.RegQueryValueEx(h, n, nil, nil, nil, nil) == nil
}

// End ends a process. The jobs it holds end what it started.
func End(pid int) error {
	p, err := os.FindProcess(pid)
	if err != nil {
		return err
	}
	return p.Kill()
}

// RemoveSelf deletes the program once it has ended: a running one cannot be.
func RemoveSelf(self string) error {
	if product, everyone := msi(); product != "" {
		show := "/qn"
		if everyone {
			show = "/qb-!" // Windows asks for an administrator, which it does not do in silence.
		}
		c := exec.Command(filepath.Join(os.Getenv("SYSTEMROOT"), "System32", "msiexec.exe"), "/x", product, show)
		c.Dir = os.TempDir() // Not the folder that goes.
		return c.Start()
	}
	if Packaged() {
		return ShowApps()
	}
	dir := filepath.Dir(self)
	name := strings.TrimSuffix(strings.TrimSuffix(self, ".exe"), "w")
	files := `"` + name + `.exe" "` + name + `w.exe"`
	if filepath.Base(dir) == keep.Name {
		files += ` "` + filepath.Join(dir, "LICENSE") + `"`
	}
	// The folder goes only when nothing else is in it.
	c := exec.Command(filepath.Join(os.Getenv("SYSTEMROOT"), "System32", "cmd.exe"))
	c.Dir = os.TempDir()
	c.SysProcAttr = &syscall.SysProcAttr{CmdLine: `cmd /c ping -n 3 127.0.0.1 >nul & del /f /q ` + files + ` & rmdir "` + dir + `"`, CreationFlags: noWindow, HideWindow: true}
	return c.Start()
}

// Console lets this program, which has no window, write to the terminal it was started from.
func Console() {
	// Where the output goes to a file or another program it already has a place.
	if h, err := syscall.GetStdHandle(syscall.STD_OUTPUT_HANDLE); err == nil && h != 0 && h != syscall.InvalidHandle {
		if t, err := syscall.GetFileType(h); err == nil && t != syscall.FILE_TYPE_UNKNOWN {
			return
		}
	}
	if r, _, _ := attachConsole.Call(uintptr(^uint32(0))); r == 0 {
		return
	}
	if f, err := os.OpenFile("CONOUT$", os.O_RDWR, 0); err == nil {
		os.Stdout, os.Stderr = f, f
	}
}

// Shell is a command line as the person would type it.
func Shell(line string) *exec.Cmd {
	c := exec.Command(filepath.Join(os.Getenv("SYSTEMROOT"), "System32", "cmd.exe"))
	c.SysProcAttr = &syscall.SysProcAttr{CmdLine: `cmd /s /c "` + line + `"`}
	return c
}

// Quiet runs what nobody has to see: a program with its arguments, or one line for PowerShell.
func Quiet(command ...string) *exec.Cmd {
	if len(command) == 1 {
		shell := filepath.Join(os.Getenv("SYSTEMROOT"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
		command = []string{shell, "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command", "$ProgressPreference='SilentlyContinue'; " + command[0]}
	}
	c := exec.Command(command[0], command[1:]...)
	// The newer PowerShell leaves this to what it starts, and the older one then finds none of its own commands.
	c.Env = slices.DeleteFunc(os.Environ(), func(e string) bool { return strings.HasPrefix(strings.ToUpper(e), "PSMODULEPATH=") })
	c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: noWindow, HideWindow: true}
	return c
}

// ChooseFolder lets the person pick a folder in the system's own window. It is empty when they picked none.
func ChooseFolder() (string, error) {
	// A window of its own that nobody sees holds it in front of the browser.
	out, err := Quiet("[Console]::OutputEncoding = [Text.Encoding]::UTF8; Add-Type -AssemblyName System.Windows.Forms; $front = New-Object System.Windows.Forms.Form -Property @{ TopMost = $true; ShowInTaskbar = $false; Opacity = 0 }; $front.Show(); $front.Activate(); $d = New-Object System.Windows.Forms.FolderBrowserDialog; if ($d.ShowDialog($front) -eq 'OK') { $d.SelectedPath }").Output()
	return strings.TrimSpace(strings.TrimPrefix(string(out), "\ufeff")), err
}

// Interrupt ends all that a Shell started. There is no gentle way here.
func Interrupt(c *exec.Cmd) {
	_ = exec.Command(filepath.Join(os.Getenv("SYSTEMROOT"), "System32", "taskkill.exe"), "/t", "/f", "/pid", strconv.Itoa(c.Process.Pid)).Run()
}
