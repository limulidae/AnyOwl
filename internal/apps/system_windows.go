package apps

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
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

var execute = syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW")

// open is a double click: Windows asks what it has to ask.
func open(at string) error {
	w := func(s string) uintptr { p, _ := syscall.UTF16PtrFromString(s); return uintptr(unsafe.Pointer(p)) }
	// It answers above 32 when it went well. 5 is also the answer when the person said No to Windows.
	if r, _, err := execute.Call(0, w("open"), w(at), 0, w(filepath.Dir(at)), 1); r <= 32 && r != 5 {
		return err
	}
	return nil
}
