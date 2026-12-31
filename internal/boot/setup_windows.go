//go:build windows

package boot

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"

	"github.com/limulidae/AnyOwl/internal/keep"
)

var (
	messageBox  = syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW")
	packageName = kernel.NewProc("GetCurrentPackageFullName")
	imageName   = kernel.NewProc("QueryFullProcessImageNameW")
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
	b := make([]uint16, 1000)
	kind, size := uint32(0), uint32(len(b)*2)
	if syscall.RegQueryValueEx(h, n, nil, &kind, (*byte)(unsafe.Pointer(&b[0])), &size) != nil || kind != syscall.REG_SZ {
		return ""
	}
	return syscall.UTF16ToString(b)
}

// Icon is for a Mac. On Windows it is a part of the program.
func Icon() []byte { return nil }

// speaks is for a test, since Windows changes its language only when somebody signs in.
var speaks string

// Languages are those in which this person has Windows, the first one first.
func Languages() []string {
	if speaks != "" {
		return []string{speaks}
	}
	ask := kernel.NewProc("GetUserPreferredUILanguages")
	b := make([]uint16, 1000)
	n, all := uint32(len(b)), uint32(0)
	if r, _, _ := ask.Call(8, uintptr(unsafe.Pointer(&all)), uintptr(unsafe.Pointer(&b[0])), uintptr(unsafe.Pointer(&n))); r == 0 || int(n) > len(b) {
		return nil
	}
	return strings.FieldsFunc(string(utf16.Decode(b[:n])), func(r rune) bool { return r == 0 })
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

// own is where the .msi puts AnyOwl for this person alone.
func own() string {
	if base := os.Getenv("LOCALAPPDATA"); filepath.IsAbs(base) {
		return filepath.Join(base, "Programs", keep.Title)
	}
	return ""
}

// above tells whether this AnyOwl is for everyone on this computer, or from the Microsoft Store. A copy of the person's own gives way to it.
func above() bool {
	product, everyone := msi()
	return own() != "" && (product != "" && everyone || fromStore())
}

// Yields tells whether that process is such a copy of the person's own.
func Yields(pid int) bool {
	if !above() || pid <= 0 {
		return false
	}
	h, err := syscall.OpenProcess(0x1000, false, uint32(pid)) // PROCESS_QUERY_LIMITED_INFORMATION
	if err != nil {
		return false
	}
	defer syscall.CloseHandle(h)
	b := make([]uint16, 1<<15)
	n := uint32(len(b))
	r, _, _ := imageName.Call(uintptr(h), 0, uintptr(unsafe.Pointer(&b[0])), uintptr(unsafe.Pointer(&n)))
	return r != 0 && strings.EqualFold(filepath.Dir(syscall.UTF16ToString(b)), own())
}

// Alone takes out, before this AnyOwl starts, what another way to install left behind for this person. What the person chose stays.
func Alone() {
	if !Packaged() || own() == "" {
		return
	}
	former := forget()
	if !above() {
		// This AnyOwl lies where the former setup, or build.ps1, had put its own. Only the way to it stood on the PATH twice, once without
		// the last stroke.
		_, _ = path(func(all []string) []string {
			if !slices.ContainsFunc(all, func(p string) bool { return strings.EqualFold(p, own()+`\`) }) {
				return all
			}
			return slices.DeleteFunc(all, func(p string) bool { return strings.EqualFold(p, own()) })
		})
		return
	}
	// A copy of the person's own gives way to one that is for everyone, or from the Microsoft Store. Windows does not do it: to Windows they
	// are different programs. Both would start at sign-in, and websites would open the one that is not brought up to date any more.
	product := read(syscall.HKEY_CURRENT_USER, `Software\`+keep.Title, "Product")
	if product == "" && !former {
		if _, err := os.Stat(filepath.Join(own(), keep.Name+"w.exe")); err != nil {
			return
		}
	}
	ctx, end := context.WithTimeout(context.Background(), 2*time.Minute)
	defer end()
	if product != "" {
		c := exec.CommandContext(ctx, filepath.Join(os.Getenv("SYSTEMROOT"), "System32", "msiexec.exe"), "/x", product, "/qn", "/norestart")
		c.Dir = os.TempDir()
		err := c.Run()
		if e := (*exec.ExitError)(nil); err != nil && !(errors.As(err, &e) && (e.ExitCode() == 3010 || e.ExitCode() == 1605)) { // It is gone after a restart, or was gone before.
			return
		}
	} else if program := filepath.Join(own(), keep.Name+"w.exe"); !Free(program) {
		_ = exec.CommandContext(ctx, program, "stop").Run()
		for i := 0; i < 40 && !Free(program); i++ {
			time.Sleep(250 * time.Millisecond)
		}
	}
	// Windows leaves what it takes for a part of both.
	mine := strings.ToLower(own())
	of := func(key, name string) bool {
		return strings.Contains(strings.ToLower(read(syscall.HKEY_CURRENT_USER, key, name)), mine)
	}
	if of(runKey, keep.Name) {
		dropValue(runKey, keep.Name)
	}
	if of(linkKey+`\shell\open\command`, "") {
		for _, k := range []string{`\shell`, `\DefaultIcon`} {
			dropTree(linkKey + k)
		}
	}
	_, _ = onPath(own(), false)
	_ = os.Remove(strings.TrimSuffix(menu(), ".url") + ".lnk")
	for _, f := range []string{keep.Name + ".exe", keep.Name + "w.exe", "LICENSE", ""} {
		_ = os.Remove(filepath.Join(own(), f)) // The folder goes only when nothing else is in it.
	}
	dropValue(`Software\`+keep.Title, "Product")
}

// forget takes AnyOwl's former setup off Windows' list of apps and out of the Start menu, and tells whether it was there. Before the .msi,
// AnyOwl put itself into the folder where the .msi puts it now, and wrote these itself. Left there, Windows shows two of them.
func forget() bool {
	at := read(syscall.HKEY_CURRENT_USER, entryKey, "InstallLocation")
	if at == "" {
		return false
	}
	if _, err := os.Stat(filepath.Join(at, keep.Name+"w.exe")); err == nil && !strings.EqualFold(filepath.Clean(at), own()) {
		return false // Somebody built that one, and it is still there.
	}
	unlist()
	return true
}

// List has Windows' list of installed apps say which version runs. The .msi wrote its own number there, and build.ps1 puts another AnyOwl in
// its place. Windows itself removes and updates by what it wrote down elsewhere.
func List(version string) {
	product, everyone := msi()
	if product == "" || everyone {
		return
	}
	key := `Software\Microsoft\Windows\CurrentVersion\Uninstall\` + product
	if p := strings.Split(version, "-"); len(p) == 6 && p[0] == "code" && len(p[4]) == 4 {
		version = strings.Join(p[1:4], "-") + " " + p[4][:2] + ":" + p[4][2:] + " (code " + p[5] + ")"
	}
	data, err := syscall.UTF16FromString(version)
	if err != nil {
		return
	}
	// Windows keeps the line with the person's own things. For an administrator without the usual limits, it is with those of everyone.
	for _, root := range []syscall.Handle{syscall.HKEY_CURRENT_USER, syscall.HKEY_LOCAL_MACHINE} {
		if was := read(root, key, "DisplayVersion"); was != "" && was != version {
			_, _, _ = regSetValue.Call(uintptr(root), wide(key), wide("DisplayVersion"), syscall.REG_SZ, uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)*2))
		}
	}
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
	command := []string{filepath.Join(os.Getenv("SYSTEMROOT"), "System32", "msiexec.exe"), "/i", file, "/norestart", "/qb-!", "/l*v+", file + ".log"}
	if _, everyone := msi(); everyone {
		command = append(command, "ALLUSERS=1") // Windows asks for an administrator.
	}
	return command
}

// Wrote is what Windows wrote down about installing a file, as Renew has it do.
func Wrote(file string) string {
	b, err := os.ReadFile(file + ".log")
	if err != nil {
		return ""
	}
	u := make([]uint16, len(b)/2)
	for i := range u {
		u[i] = uint16(b[2*i]) | uint16(b[2*i+1])<<8
	}
	return strings.TrimPrefix(string(utf16.Decode(u)), "\ufeff")
}

var (
	restarts   = syscall.NewLazyDLL("rstrtmgr.dll")
	rmStart    = restarts.NewProc("RmStartSession")
	rmRegister = restarts.NewProc("RmRegisterResources")
	rmList     = restarts.NewProc("RmGetList")
	rmEnd      = restarts.NewProc("RmEndSession")
)

// Users are the programs that use a file of AnyOwl, by Windows' own list, and by the names that people know.
func Users(program string) []string {
	type info struct { // RM_PROCESS_INFO
		id                  uint32
		began               syscall.Filetime
		name                [256]uint16
		service             [64]uint16
		kind, state, screen uint32
		again               int32
	}
	var session, all, why uint32
	var key [33]uint16
	if rmStart.Find() != nil {
		return nil
	}
	if r, _, _ := rmStart.Call(uintptr(unsafe.Pointer(&session)), 0, uintptr(unsafe.Pointer(&key[0]))); r != 0 {
		return nil
	}
	defer rmEnd.Call(uintptr(session))
	found, _ := filepath.Glob(filepath.Join(filepath.Dir(program), "*"))
	var files []*uint16
	for _, f := range found {
		p, _ := syscall.UTF16PtrFromString(f)
		files = append(files, p)
	}
	if len(files) == 0 {
		return nil
	}
	if r, _, _ := rmRegister.Call(uintptr(session), uintptr(len(files)), uintptr(unsafe.Pointer(&files[0])), 0, 0, 0, 0); r != 0 {
		return nil
	}
	list := make([]info, 20)
	n := uint32(len(list))
	if r, _, _ := rmList.Call(uintptr(session), uintptr(unsafe.Pointer(&all)), uintptr(unsafe.Pointer(&n)), uintptr(unsafe.Pointer(&list[0])), uintptr(unsafe.Pointer(&why))); r != 0 {
		return nil
	}
	var names []string
	for _, i := range list[:n] {
		if name := syscall.UTF16ToString(i.name[:]); name != "" && !strings.HasPrefix(strings.ToLower(name), keep.Name) && !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	return names
}

// Full tells whether something could not be written because the disk is full.
func Full(err error) bool {
	return errors.Is(err, syscall.Errno(112)) || errors.Is(err, syscall.Errno(39))
}

// Show opens a text in the program that the person reads texts with.
func Show(file string) error {
	if !HasScreen() {
		return errors.New("no screen")
	}
	return exec.Command(filepath.Join(os.Getenv("SYSTEMROOT"), "System32", "notepad.exe"), file).Start()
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

// ForgetBrew and StillBrewed are for a Mac.
func ForgetBrew()         {}
func StillBrewed() string { return "" }

// Placed and MakeApp are for a Mac.
func Placed() string                { return "" }
func MakeApp(at, self string) error { return errors.New("only on a Mac") }

func Settle(func(there, here string) bool) (string, error) { return "", errors.New("only on a Mac") }

// Tell shows a sentence in a small window: there is no terminal to say it in.
func Tell(words string) { _, _, _ = messageBox.Call(0, wide(words), wide(keep.Title), 0x10040) }

// Ask shows a question and gives the answer: yes, no, or neither.
func Ask(words string) (yes, known bool) {
	r, _, _ := messageBox.Call(0, wide(words), wide(keep.Title), 0x10000|0x100|0x20|0x3) // In front, with "No" chosen.
	return r == 6, r == 6 || r == 7
}

// menu is where the former setup put AnyOwl into the Start menu.
func menu() string {
	return filepath.Join(os.Getenv("APPDATA"), `Microsoft\Windows\Start Menu\Programs`, keep.Title+".url")
}

func unlist() {
	dropTree(entryKey)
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

// Next starts the version that took the place of this one, if there is one: then it was not removed, but brought up to date. Windows starts
// nothing of the newer package while the older one runs, so something else waits until this one has ended.
func Next() {
	at := filepath.Join(os.Getenv("LOCALAPPDATA"), `Microsoft\WindowsApps`, keep.Name+".exe")
	if _, err := os.Lstat(at); err == nil {
		c := Quiet("Wait-Process -Id " + strconv.Itoa(os.Getpid()) + " -Timeout 60 -ErrorAction SilentlyContinue; Start-Process -WindowStyle Hidden '" + strings.ReplaceAll(at, "'", "''") + "' run")
		c.Dir = os.Getenv("SYSTEMROOT")
		_ = c.Start()
	}
}

// Starts is for Linux, where a package and install.sh can each bring a copy.
func Starts(string) bool { return true }
