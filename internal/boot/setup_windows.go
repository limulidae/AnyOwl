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

	"github.com/limulidae/AnyOwl/internal/keep"
)

var (
	messageBox  = syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW")
	packageName = kernel.NewProc("GetCurrentPackageFullName")
)

const (
	entryKey = `Software\Microsoft\Windows\CurrentVersion\Uninstall\` + keep.Title
	notInOne = 15700 // What Windows says to a program that did not come from a package.
)

// Packaged tells whether Windows itself starts AnyOwl, knows its addresses and removes it: it came from the .msi or from the Microsoft Store.
func Packaged() bool {
	product, _ := msi()
	return product != "" || fromStore()
}

// msi is the name by which Windows removes the AnyOwl that pack/windows/msi put here, for this person or for everyone on this computer.
func msi() (product string, everyone bool) {
	self, err := Self()
	if err != nil {
		return "", false
	}
	in := func(base string) bool {
		return filepath.IsAbs(base) && strings.EqualFold(filepath.Dir(self), filepath.Join(base, keep.Title))
	}
	switch {
	case in(filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs")):
		return read(syscall.HKEY_CURRENT_USER, `Software\`+keep.Title, "Product"), false
	case in(os.Getenv("ProgramW6432")):
		return read(syscall.HKEY_LOCAL_MACHINE, `Software\`+keep.Title, "Product"), true
	}
	return "", false
}

// read gives a text from the registry, or nothing.
func read(root syscall.Handle, key, name string) string {
	var h syscall.Handle
	k, _ := syscall.UTF16PtrFromString(key)
	if syscall.RegOpenKeyEx(root, k, 0, syscall.KEY_READ, &h) != nil {
		return ""
	}
	defer syscall.RegCloseKey(h)
	n, _ := syscall.UTF16PtrFromString(name)
	b := make([]uint16, 200)
	kind, size := uint32(0), uint32(len(b)*2)
	if syscall.RegQueryValueEx(h, n, nil, &kind, (*byte)(unsafe.Pointer(&b[0])), &size) != nil || kind != syscall.REG_SZ {
		return ""
	}
	return syscall.UTF16ToString(b)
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

// Way is how a newer version comes here. It is empty for what somebody built here.
func Way() string {
	if product, _ := msi(); product != "" {
		return ByMSI
	}
	if fromStore() {
		return ByStore
	}
	return ""
}

// Renew is how Windows installs a newer version over this one, for whom this one was installed. It shows a small window with how far it is.
func Renew(file string) []string {
	command := []string{filepath.Join(os.Getenv("SYSTEMROOT"), "System32", "msiexec.exe"), "/i", file, "/norestart", "/qb-!"}
	if _, everyone := msi(); everyone {
		command = append(command, "ALLUSERS=1") // Windows asks for an administrator.
	}
	return command
}

// Free tells whether nothing uses a program any more, nor its twin without a console.
func Free(program string) bool {
	name := strings.TrimSuffix(strings.TrimSuffix(program, ".exe"), "w")
	for _, f := range []string{name + ".exe", name + "w.exe"} {
		p, _ := syscall.UTF16PtrFromString(f)
		h, err := syscall.CreateFile(p, syscall.GENERIC_READ|syscall.GENERIC_WRITE, 0, nil, syscall.OPEN_EXISTING, syscall.FILE_ATTRIBUTE_NORMAL, 0)
		if err == nil {
			_ = syscall.CloseHandle(h)
		} else if err != syscall.ERROR_FILE_NOT_FOUND && err != syscall.ERROR_ACCESS_DENIED { // Denied: it is everyone's, and Windows ends it.
			return false
		}
	}
	return true
}

// OpenStore opens the page of AnyOwl in the Microsoft Store.
func OpenStore() error {
	return exec.Command(filepath.Join(os.Getenv("SYSTEMROOT"), "explorer.exe"), "ms-windows-store://pdp/?ProductId=9P47D3XTPWPW").Start()
}

// Beside and Replace are for other systems.
func Beside() (string, error) { return "", errors.New("not on Windows") }

func Replace() error { return errors.New("not on Windows") }

// Downloaded and Settle are for a Mac. On Windows, the .msi puts AnyOwl into its place.
func Downloaded() bool { return false }

func Settle() (string, error) { return "", errors.New("only on a Mac") }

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

// Starts is for Linux, where a package and install.sh can each bring a copy.
func Starts(string) bool { return true }
