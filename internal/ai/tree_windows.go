//go:build windows

package ai

import (
	"os"
	"os/exec"
	"strconv"
	"sync"
	"syscall"
	"unsafe"
)

var (
	kernel     = syscall.NewLazyDLL("kernel32.dll")
	createJob  = kernel.NewProc("CreateJobObjectW")
	setJob     = kernel.NewProc("SetInformationJobObject")
	assignJob  = kernel.NewProc("AssignProcessToJobObject")
	endJob     = kernel.NewProc("TerminateJobObject")
	resumeProc = syscall.NewLazyDLL("ntdll.dll").NewProc("NtResumeProcess")
)

const (
	createNoWindow      = 0x08000000
	createSuspended     = 0x00000004
	extendedLimits      = 9
	killOnClose         = 0x2000
	processSetQuota     = 0x0100
	processTerminate    = 0x0001
	processSuspendCarry = 0x0800
)

// tree is a job object: whatever the program starts belongs to it, and goes with it, also when ai-porter itself is ended.
type tree struct {
	job uintptr
	mu  sync.Mutex
}

// gone stands in place of a job that has ended.
const gone = ^uintptr(0)

type limits struct {
	perProcessTime, perJobTime       int64
	flags                            uint32
	minWorkingSet, maxWorkingSet     uintptr
	activeProcesses                  uint32
	affinity                         uintptr
	priority, scheduling             uint32
	io                               [6]uint64
	processMemory, jobMemory         uintptr
	peakProcessMemory, peakJobMemory uintptr
}

func (t *tree) prepare(c *exec.Cmd) {
	// Held still until it is in its job, so that nothing it starts gets away first.
	c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNoWindow | createSuspended, HideWindow: true}
	j, _, _ := createJob.Call(0, 0)
	if j == 0 {
		return
	}
	l := limits{flags: killOnClose}
	if ok, _, _ := setJob.Call(j, extendedLimits, uintptr(unsafe.Pointer(&l)), unsafe.Sizeof(l)); ok != 0 {
		t.job = j
	}
}

func (t *tree) started(c *exec.Cmd) {
	h, err := syscall.OpenProcess(processSetQuota|processTerminate|processSuspendCarry, false, uint32(c.Process.Pid))
	if err != nil {
		return
	}
	defer syscall.CloseHandle(h)
	if t.job != 0 {
		_, _, _ = assignJob.Call(t.job, uintptr(h))
	}
	_, _, _ = resumeProc.Call(uintptr(h))
}

// Windows has no gentle signal; the kind word is said through the program's own input.
func (t *tree) ask(*os.Process) {}

func (t *tree) end(pid int, _ string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.job == gone {
		return
	}
	if t.job != 0 {
		_, _, _ = endJob.Call(t.job, 1)
		_ = syscall.CloseHandle(syscall.Handle(t.job))
		t.job = gone
		return
	}
	k := exec.Command("taskkill", "/PID", strconv.Itoa(pid), "/T", "/F")
	k.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNoWindow, HideWindow: true}
	_ = k.Run()
}
