//go:build windows

package boot

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"github.com/limulidae/ai-porter/internal/keep"
)

var (
	kernel        = syscall.NewLazyDLL("kernel32.dll")
	attachConsole = kernel.NewProc("AttachConsole")
	shellExecute  = syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW")
	advapi        = syscall.NewLazyDLL("advapi32.dll")
	regSetValue   = advapi.NewProc("RegSetKeyValueW")
	regDelValue   = advapi.NewProc("RegDeleteKeyValueW")
	regDelTree    = advapi.NewProc("RegDeleteTreeW")
)

const (
	noWindow   = 0x08000000
	detached   = 0x00000008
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
	for _, flags := range []uint32{detached | newGroup | breakaway, detached | newGroup} {
		c := exec.Command(self, args...)
		c.Dir = filepath.Dir(self)
		c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: flags, HideWindow: true}
		if err = c.Start(); err == nil {
			return nil
		}
	}
	return err
}

// Install has the daemon start when the person signs in, and starts it.
func Install(self string) (string, error) {
	if err := write(runKey, keep.Name, `"`+self+`" run`); err != nil {
		return "", err
	}
	if err := Detach(self, "run"); err != nil {
		return "", err
	}
	return `starts when you sign in (HKCU\` + runKey + ")", nil
}

// write puts a text into the person's own part of the registry.
func write(key, name, value string) error {
	data, err := syscall.UTF16FromString(value)
	if err != nil {
		return err
	}
	if r, _, _ := regSetValue.Call(uintptr(syscall.HKEY_CURRENT_USER), wide(key), wide(name), syscall.REG_SZ, uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)*2)); r != 0 {
		return syscall.Errno(r)
	}
	return nil
}

const linkKey = `Software\Classes\` + keep.Name

// Register has the system open ai-porter for addresses that begin with "ai-porter:", as the button of a website has.
func Register(self string) error {
	return errors.Join(
		write(linkKey, "", "URL:"+keep.Name),
		write(linkKey, "URL Protocol", ""),
		write(linkKey+`\DefaultIcon`, "", `"`+self+`",0`),
		write(linkKey+`\shell\open\command`, "", `"`+self+`" link "%1"`),
	)
}

// Uninstall takes out what Install and Register put in.
func Uninstall() {
	_, _, _ = regDelTree.Call(uintptr(syscall.HKEY_CURRENT_USER), wide(linkKey))
	_, _, _ = regDelValue.Call(uintptr(syscall.HKEY_CURRENT_USER), wide(runKey), wide(keep.Name))
}

func Installed() bool {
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
	c := exec.Command(filepath.Join(os.Getenv("SYSTEMROOT"), "System32", "cmd.exe"))
	c.SysProcAttr = &syscall.SysProcAttr{CmdLine: `cmd /c ping -n 3 127.0.0.1 >nul & del /f /q "` + self + `" & rmdir "` + filepath.Dir(self) + `"`, CreationFlags: noWindow, HideWindow: true}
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
