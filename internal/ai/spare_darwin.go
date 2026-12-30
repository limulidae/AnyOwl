package ai

import (
	"context"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func says(name string, args ...string) string {
	ctx, end := context.WithTimeout(context.Background(), 2*time.Second)
	defer end()
	b, _ := exec.CommandContext(ctx, name, args...).Output()
	return strings.TrimSpace(string(b))
}

// battery tells whether the computer runs on its battery.
func battery() bool { return strings.Contains(says("/usr/bin/pmset", "-g", "ps"), "Battery Power") }

// memory is how many bytes of it are free, or could be at once. A Mac says how many hundredths are.
func memory() uint64 {
	all, err := strconv.ParseUint(says("/usr/sbin/sysctl", "-n", "hw.memsize"), 10, 64)
	free, err2 := syscall.SysctlUint32("kern.memorystatus_level")
	if err != nil || err2 != nil {
		return 0
	}
	return all / 100 * uint64(free)
}
