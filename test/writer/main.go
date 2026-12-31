//go:build windows

// A stand-in for an AI's program on Windows, for test/rights.ps1. It answers like Claude Code, and writes where such programs keep their
// things: into AppData and into the person's part of the registry. What it starts itself writes there too.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

func main() {
	what := strings.Trim(strings.Join(os.Args[1:], "-"), "-")
	if what == "" || len(what) > 40 {
		what = "talk"
	}
	for _, at := range []string{"APPDATA", "LOCALAPPDATA"} {
		dir := filepath.Join(os.Getenv(at), "AnyOwl-Writer")
		_ = os.MkdirAll(dir, 0o700)
		_ = os.WriteFile(filepath.Join(dir, what), nil, 0o600)
	}
	key, _ := syscall.UTF16PtrFromString(`Software\AnyOwl-Writer`)
	name, _ := syscall.UTF16PtrFromString(what)
	one := uint32(1)
	_, _, _ = syscall.NewLazyDLL("advapi32.dll").NewProc("RegSetKeyValueW").Call(uintptr(syscall.HKEY_CURRENT_USER), uintptr(unsafe.Pointer(key)), uintptr(unsafe.Pointer(name)), syscall.REG_DWORD, uintptr(unsafe.Pointer(&one)), 4)
	if !strings.HasPrefix(what, "child") {
		_ = exec.Command(os.Args[0], "child", what).Run()
	}
	fmt.Println("2.1.358 (Claude Code)")
}
