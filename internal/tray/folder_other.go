//go:build !linux

package tray

import "errors"

// Folder is for Linux.
func Folder(string) (string, error) { return "", errors.New("only on Linux") }
