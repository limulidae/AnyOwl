//go:build !windows

package ai

// pathNow is for Windows: elsewhere what installers add to PATH is in one of the usual folders.
func pathNow() []string { return nil }
