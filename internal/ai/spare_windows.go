package ai

import "unsafe"

var (
	powerStatus  = kernel.NewProc("GetSystemPowerStatus")
	memoryStatus = kernel.NewProc("GlobalMemoryStatusEx")
)

// battery tells whether the computer runs on its battery.
func battery() bool {
	var s struct {
		line, flag, percent, saver byte
		left, full                 uint32
	}
	ok, _, _ := powerStatus.Call(uintptr(unsafe.Pointer(&s)))
	return ok != 0 && s.line == 0
}

// memory is how many bytes of it are free, or could be at once.
func memory() uint64 {
	var s struct {
		size, load                                                         uint32
		all, free, allPaged, freePaged, allVirtual, freeVirtual, freeExtra uint64
	}
	s.size = uint32(unsafe.Sizeof(s))
	if ok, _, _ := memoryStatus.Call(uintptr(unsafe.Pointer(&s))); ok == 0 {
		return 0
	}
	return s.free
}
