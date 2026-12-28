//go:build !linux

package boot

// Mine is for Linux; elsewhere nobody else can read what a program was started with.
func Mine(int, int) bool { return true }
