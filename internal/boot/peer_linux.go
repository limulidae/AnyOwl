package boot

import (
	"encoding/hex"
	"os"
	"strconv"
	"strings"
)

// Mine tells whether a connection to this program comes from the same person's programs. On Linux everyone on a computer reaches
// 127.0.0.1 and reads the arguments of everyone's programs, so the page and the asking to be linked look at who calls.
func Mine(from, to int) bool {
	uid, seen := os.Getuid(), false
	for _, f := range []string{"/proc/net/tcp", "/proc/net/tcp6"} {
		b, err := os.ReadFile(f)
		if err != nil {
			if f == "/proc/net/tcp" {
				return true // This system does not say.
			}
			continue
		}
		for _, l := range strings.Split(string(b), "\n") {
			c := strings.Fields(l)
			if len(c) < 8 || hexPort(c[1]) != from || hexPort(c[2]) != to {
				continue
			}
			who, _ := strconv.Atoi(c[7])
			if who != uid && who != 0 {
				return false
			}
			seen = true
		}
	}
	return seen
}

func hexPort(at string) int {
	_, p, _ := strings.Cut(at, ":")
	b, err := hex.DecodeString(p)
	if err != nil || len(b) != 2 {
		return -1
	}
	return int(b[0])<<8 | int(b[1])
}
