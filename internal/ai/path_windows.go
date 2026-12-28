package ai

import (
	"os"
	"path/filepath"
	"regexp"
	"syscall"
	"unsafe"
)

var percent = regexp.MustCompile(`%([^%]+)%`)

// pathNow is PATH as it stands in the registry: what an installer added there since this process began is not in its environment.
func pathNow() (out []string) {
	for _, at := range []struct {
		root syscall.Handle
		key  string
	}{{syscall.HKEY_LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Control\Session Manager\Environment`}, {syscall.HKEY_CURRENT_USER, "Environment"}} {
		key, _ := syscall.UTF16PtrFromString(at.key)
		name, _ := syscall.UTF16PtrFromString("Path")
		var h syscall.Handle
		if syscall.RegOpenKeyEx(at.root, key, 0, syscall.KEY_READ, &h) != nil {
			continue
		}
		var kind, size uint32
		if syscall.RegQueryValueEx(h, name, nil, &kind, nil, &size) == nil && size > 1 {
			b := make([]uint16, size/2+1)
			if syscall.RegQueryValueEx(h, name, nil, &kind, (*byte)(unsafe.Pointer(&b[0])), &size) == nil {
				all := percent.ReplaceAllStringFunc(syscall.UTF16ToString(b), func(s string) string {
					if v := os.Getenv(s[1 : len(s)-1]); v != "" {
						return v
					}
					return s
				})
				out = append(out, filepath.SplitList(all)...)
			}
		}
		_ = syscall.RegCloseKey(h)
	}
	return out
}
