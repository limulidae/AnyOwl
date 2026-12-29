//go:build windows

package boot

import (
	"encoding/binary"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/limulidae/AnyOwl/internal/keep"
)

// Windowless is set when the program is built without a window of its own: the one that a person opens with a double click.
var Windowless string

var (
	messageBox  = syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW")
	packageName = kernel.NewProc("GetCurrentPackageFullName")
)

const (
	entryKey = `Software\Microsoft\Windows\CurrentVersion\Uninstall\` + keep.Title
	notInOne = 15700 // What Windows says to a program that did not come from a package.
)

// Packaged tells whether AnyOwl came from the Microsoft Store or was installed for the whole computer: then Windows itself starts it,
// knows its addresses and removes it.
func Packaged() bool { return forAll() || fromStore() }

// forAll is the folder where pack/windows/msi puts AnyOwl for everyone on this computer.
func forAll() bool {
	self, err := Self()
	all := os.Getenv("ProgramW6432")
	return err == nil && all != "" && strings.EqualFold(filepath.Dir(self), filepath.Join(all, keep.Title))
}

func fromStore() bool {
	if packageName.Find() != nil {
		return false
	}
	var n uint32
	r, _, _ := packageName.Call(uintptr(unsafe.Pointer(&n)), 0)
	return r != notInOne
}

// fullName is what this very version is called among the packages.
func fullName() string {
	n := uint32(200)
	b := make([]uint16, n)
	if r, _, _ := packageName.Call(uintptr(unsafe.Pointer(&n)), uintptr(unsafe.Pointer(&b[0]))); r != 0 {
		return ""
	}
	return syscall.UTF16ToString(b)
}

func place() string { return filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", keep.Name) }

// Downloaded tells whether this is the file that a person downloaded and opened, and not yet the program in its place.
func Downloaded() bool {
	self, err := Self()
	return err == nil && Windowless != "" && !Packaged() && !strings.EqualFold(filepath.Dir(self), place())
}

// Settle puts this program into its place and gives the way to it. Whatever ran there has to be stopped before.
func Settle() (string, error) {
	self, err := Self()
	if err != nil {
		return "", err
	}
	b, err := os.ReadFile(self)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(place(), 0o700); err != nil {
		return "", err
	}
	at := filepath.Join(place(), keep.Name)
	if err := replace(at+"w.exe", b); err != nil {
		return "", err
	}
	if b, err = withConsole(b); err != nil {
		return "", err
	}
	return at + ".exe", replace(at+".exe", b)
}

// withConsole is the same program for a terminal. The two differ in one number: whether Windows gives it a console.
func withConsole(b []byte) ([]byte, error) {
	const pointer, optional, subsystem, window, console = 0x3c, 24, 68, 2, 3
	le := binary.LittleEndian
	if len(b) > pointer+4 {
		if at := int(le.Uint32(b[pointer:])); at > 0 && at+optional+subsystem+2 < len(b) && string(b[at:at+4]) == "PE\x00\x00" && le.Uint16(b[at+optional+subsystem:]) == window {
			b = append([]byte(nil), b...)
			le.PutUint16(b[at+optional+subsystem:], console)
			return b, nil
		}
	}
	return nil, errors.New("this is not the AnyOwl that was published")
}

// replace writes a program anew. Windows unlocks the old one a moment after it has ended.
func replace(at string, b []byte) error {
	next := at + ".new"
	if err := os.WriteFile(next, b, 0o700); err != nil {
		return err
	}
	var err error
	for range 40 {
		if err = os.Rename(next, at); err == nil {
			return nil
		}
		time.Sleep(250 * time.Millisecond)
	}
	_ = os.Remove(next)
	return err
}

// Tell shows a sentence in a small window: there is no terminal to say it in.
func Tell(words string) { _, _, _ = messageBox.Call(0, wide(words), wide(keep.Title), 0x10040) }

// Ask shows a question and gives the answer: yes, no, or neither.
func Ask(words string) (yes, known bool) {
	r, _, _ := messageBox.Call(0, wide(words), wide(keep.Title), 0x10000|0x100|0x20|0x3) // In front, with "No" chosen.
	return r == 6, r == 6 || r == 7
}

func menu() string {
	return filepath.Join(os.Getenv("APPDATA"), `Microsoft\Windows\Start Menu\Programs`, keep.Title+".url")
}

// list has Windows show AnyOwl among the person's apps, to open it and to remove it.
func list(self string) error {
	number := func(name string, n uint32) error {
		if r, _, _ := regSetValue.Call(uintptr(syscall.HKEY_CURRENT_USER), wide(entryKey), wide(name), syscall.REG_DWORD, uintptr(unsafe.Pointer(&n)), 4); r != 0 {
			return syscall.Errno(r)
		}
		return nil
	}
	size := uint32(26 << 10)
	return errors.Join(
		write(entryKey, "DisplayName", keep.Title),
		write(entryKey, "DisplayVersion", keep.Version),
		write(entryKey, "Publisher", keep.Title),
		write(entryKey, "DisplayIcon", `"`+self+`",0`),
		write(entryKey, "InstallLocation", filepath.Dir(self)),
		write(entryKey, "UninstallString", `"`+self+`" uninstall --ask`),
		write(entryKey, "QuietUninstallString", `"`+self+`" uninstall`),
		number("NoModify", 1), number("NoRepair", 1), number("EstimatedSize", size),
		os.WriteFile(menu(), []byte("[InternetShortcut]\r\nURL="+keep.Name+"://open\r\nIconFile="+self+"\r\nIconIndex=0\r\n"), 0o600),
	)
}

func unlist() {
	_, _, _ = regDelTree.Call(uintptr(syscall.HKEY_CURRENT_USER), wide(entryKey))
	_ = os.Remove(menu())
}

// ShowApps opens the place where Windows removes a program that came from the Store.
func ShowApps() error {
	return exec.Command(filepath.Join(os.Getenv("SYSTEMROOT"), "explorer.exe"), "ms-settings:appsfeatures").Start()
}

// Gone tells whether this version has been removed while it runs. Windows does that only to a package, and leaves the program running.
func Gone() bool {
	name := fullName()
	if !Packaged() || name == "" {
		return false
	}
	var h syscall.Handle
	at, _ := syscall.UTF16PtrFromString(`Software\Classes\Local Settings\Software\Microsoft\Windows\CurrentVersion\AppModel\Repository\Packages\` + name)
	err := syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, at, 0, syscall.KEY_READ, &h)
	if err == nil {
		_ = syscall.RegCloseKey(h)
	}
	return err == syscall.ERROR_FILE_NOT_FOUND
}

// Next starts the version that took the place of this one, if there is one: then it was not removed, but brought up to date.
func Next() {
	at := filepath.Join(os.Getenv("LOCALAPPDATA"), `Microsoft\WindowsApps`, keep.Name+".exe")
	if _, err := os.Lstat(at); err == nil {
		_ = Detach(at, "run")
	}
}
