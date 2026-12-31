package apps

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"unsafe"

	"github.com/limulidae/AnyOwl/internal/boot"
)

// foreign writes down where a file came from, as every browser does. Windows then looks at the program before it opens it.
func foreign(file, from string) error {
	return os.WriteFile(file+":Zone.Identifier", []byte("[ZoneTransfer]\r\nZoneId=3\r\nHostUrl="+from+"\r\n"), 0o600)
}

// unpack puts the program where it stays. Moving it keeps what Windows knows of it.
func unpack(file, to, _ string) (string, error) {
	name := filepath.Base(file)
	if !strings.HasSuffix(strings.ToLower(name), ".exe") {
		return "", fail(BadList, nil)
	}
	if b := make([]byte, 2); !starts(file, b) || string(b) != "MZ" {
		return "", fail(BadList, nil)
	}
	if err := os.Rename(file, filepath.Join(to, name)); err != nil {
		return "", fail(Disk, err)
	}
	return name, nil
}

func starts(file string, b []byte) bool {
	f, err := os.Open(file)
	if err != nil {
		return false
	}
	defer f.Close()
	n, _ := f.Read(b)
	return n == len(b)
}

func (a Installed) program(folder string) string { return filepath.Join(folder, a.Open) }

// is tells whether what runs is this app.
func (a Installed) is(folder, at string) bool {
	return strings.EqualFold(at, filepath.Join(folder, a.Open))
}

var (
	kernel     = syscall.NewLazyDLL("kernel32.dll")
	imageOf    = kernel.NewProc("QueryFullProcessImageNameW")
	ole        = syscall.NewLazyDLL("ole32.dll")
	initialize = ole.NewProc("CoInitializeEx")
	done       = ole.NewProc("CoUninitialize")
	create     = ole.NewProc("CoCreateInstance")
)

// programs are the files that run and are called as one of the apps is.
func programs(all []Installed) []string {
	list, err := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil
	}
	defer syscall.CloseHandle(list)
	var out []string
	e := syscall.ProcessEntry32{}
	e.Size = uint32(unsafe.Sizeof(e))
	for err = syscall.Process32First(list, &e); err == nil; err = syscall.Process32Next(list, &e) {
		name := syscall.UTF16ToString(e.ExeFile[:])
		if !slices.ContainsFunc(all, func(a Installed) bool { return strings.EqualFold(filepath.Base(a.Open), name) }) {
			continue
		}
		const limited = 0x1000 // PROCESS_QUERY_LIMITED_INFORMATION
		p, err := syscall.OpenProcess(limited, false, e.ProcessID)
		if err != nil {
			continue
		}
		b := make([]uint16, 32<<10)
		n := uint32(len(b))
		if ok, _, _ := imageOf.Call(uintptr(p), 0, uintptr(unsafe.Pointer(&b[0])), uintptr(unsafe.Pointer(&n))); ok != 0 {
			out = append(out, syscall.UTF16ToString(b[:n]))
		}
		_ = syscall.CloseHandle(p)
	}
	return out
}

// enter makes a shortcut in the Start menu, as an installer does.
func enter(a Installed, folder string) (string, error) {
	menu := filepath.Join(os.Getenv("APPDATA"), `Microsoft\Windows\Start Menu\Programs`)
	if _, err := os.Stat(menu); err != nil {
		return "", err
	}
	at := free(menu, a.file(), ".lnk")
	if at == "" {
		return "", os.ErrExist
	}
	if boot.Way() != boot.ByStore {
		return at, shortcut(at, a.program(folder), a.About)
	}
	// What AnyOwl from the Microsoft Store puts there itself, only its package sees. What it starts is outside of the package.
	made := filepath.Join(filepath.Dir(folder), ".menu.lnk")
	defer os.Remove(made)
	if err := shortcut(made, a.program(folder), a.About); err != nil {
		return "", err
	}
	quote := func(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }
	return at, boot.Quiet("[IO.File]::Move(" + quote(made) + ", " + quote(at) + ")").Run()
}

func leave(a Installed, _ string) { _ = os.Remove(a.Menu) }

// object is something of Windows whose functions are in a table.
type object struct{ table *[21]uintptr }

func (o *object) call(n int, args ...uintptr) error {
	if r, _, _ := syscall.SyscallN(o.table[n], append([]uintptr{uintptr(unsafe.Pointer(o))}, args...)...); int32(r) < 0 {
		return syscall.Errno(uint32(r))
	}
	return nil
}

// shortcut has Windows itself write the .lnk.
func shortcut(at, program, about string) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if r, _, _ := initialize.Call(0, 2); int32(r) >= 0 {
		defer done.Call()
	}
	rest := [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}
	link, linkW, file := syscall.GUID{Data1: 0x21401, Data4: rest}, syscall.GUID{Data1: 0x214F9, Data4: rest}, syscall.GUID{Data1: 0x10B, Data4: rest}
	var l, f *object
	if r, _, _ := create.Call(uintptr(unsafe.Pointer(&link)), 0, 1, uintptr(unsafe.Pointer(&linkW)), uintptr(unsafe.Pointer(&l))); int32(r) < 0 {
		return syscall.Errno(uint32(r))
	}
	const release, query, setAbout, setFolder, setPath, save = 2, 0, 7, 9, 20, 6
	defer l.call(release)
	if err := l.call(query, uintptr(unsafe.Pointer(&file)), uintptr(unsafe.Pointer(&f))); err != nil {
		return err
	}
	defer f.call(release)
	var err error
	var kept []*uint16
	defer func() { runtime.KeepAlive(kept) }()
	text := func(s string) uintptr {
		p, e := syscall.UTF16PtrFromString(s)
		err, kept = errors.Join(err, e), append(kept, p)
		return uintptr(unsafe.Pointer(p))
	}
	for n, s := range map[int]string{setPath: program, setFolder: filepath.Dir(program), setAbout: about} {
		err = errors.Join(err, l.call(n, text(s)))
	}
	if err != nil {
		return err
	}
	return f.call(save, text(at), 1)
}

// open is a double click. The desktop does it, because the question whether to run a program from the internet would come up behind all
// other windows if a program asked for it that has no window itself.
func open(at string) error {
	explorer := filepath.Join(os.Getenv("SystemRoot"), "explorer.exe")
	c := exec.Command(explorer)
	c.SysProcAttr = &syscall.SysProcAttr{CmdLine: `explorer.exe "` + at + `"`}
	if err := c.Start(); err != nil {
		return err
	}
	return c.Process.Release()
}
