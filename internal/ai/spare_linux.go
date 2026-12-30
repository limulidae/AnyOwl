package ai

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// battery tells whether the computer runs on its battery.
func battery() bool {
	all, _ := filepath.Glob("/sys/class/power_supply/*/status")
	for _, f := range all {
		of, _ := os.ReadFile(filepath.Join(filepath.Dir(f), "scope"))
		if b, err := os.ReadFile(f); err == nil && strings.TrimSpace(string(b)) == "Discharging" && strings.TrimSpace(string(of)) != "Device" { // Not that of a mouse.
			return true
		}
	}
	return false
}

// memory is how many bytes of it are free, or could be at once.
func memory() uint64 {
	b, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0
	}
	for _, l := range strings.Split(string(b), "\n") {
		if f := strings.Fields(l); len(f) > 1 && f[0] == "MemAvailable:" {
			n, _ := strconv.ParseUint(f[1], 10, 64)
			return n << 10
		}
	}
	return 0
}
