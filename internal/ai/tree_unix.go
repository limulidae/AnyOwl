//go:build !windows

package ai

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
)

type tree struct{}

func (tree) prepare(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} }
func (tree) started(*exec.Cmd)   {}

func (tree) ask(p *os.Process) { _ = p.Signal(syscall.SIGTERM) }

// end kills the group, everything below the program, and everything that carries this job's mark: a command that put itself in
// the background is in none of the first two.
func (tree) end(pid int, mark string) {
	for range 3 {
		found := below(pid)
		found = append(found, marked(mark)...)
		_ = syscall.Kill(-pid, syscall.SIGKILL)
		for _, p := range found {
			_ = syscall.Kill(p, syscall.SIGKILL)
		}
		if len(found) == 0 {
			return
		}
	}
}

func below(root int) []int {
	children := map[int][]int{}
	if runtime.GOOS == "linux" {
		dirs, _ := filepath.Glob("/proc/[0-9]*/stat")
		for _, f := range dirs {
			b, err := os.ReadFile(f)
			if err != nil {
				continue
			}
			// The name in brackets may hold anything; what follows the last one does not.
			i := bytes.LastIndexByte(b, ')')
			fields := strings.Fields(string(b[i+1:]))
			pid, _ := strconv.Atoi(filepath.Base(filepath.Dir(f)))
			if len(fields) > 1 && fields[0] != "Z" {
				parent, _ := strconv.Atoi(fields[1])
				children[parent] = append(children[parent], pid)
			}
		}
	} else if b, err := exec.Command("/bin/ps", "-axo", "pid=,ppid=").Output(); err == nil {
		for _, l := range strings.Split(string(b), "\n") {
			if f := strings.Fields(l); len(f) == 2 {
				pid, _ := strconv.Atoi(f[0])
				parent, _ := strconv.Atoi(f[1])
				children[parent] = append(children[parent], pid)
			}
		}
	}
	var out []int
	for next := []int{root}; len(next) > 0; {
		p := next[0]
		next = append(next[1:], children[p]...)
		out = append(out, children[p]...)
	}
	return out
}

func marked(mark string) []int {
	if mark == "" {
		return nil
	}
	want := marker + "=" + mark
	var out []int
	if runtime.GOOS == "linux" {
		files, _ := filepath.Glob("/proc/[0-9]*/environ")
		for _, f := range files {
			if b, err := os.ReadFile(f); err == nil && bytes.Contains(b, []byte(want)) {
				pid, _ := strconv.Atoi(filepath.Base(filepath.Dir(f)))
				out = append(out, pid)
			}
		}
	} else if b, err := exec.Command("/bin/ps", "-Eww", "-xo", "pid=,command=").Output(); err == nil {
		for _, l := range strings.Split(string(b), "\n") {
			if f := strings.Fields(l); len(f) > 1 && strings.Contains(l, want) {
				pid, _ := strconv.Atoi(f[0])
				out = append(out, pid)
			}
		}
	}
	return out
}
