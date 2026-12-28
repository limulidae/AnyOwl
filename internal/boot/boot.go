// Package boot is what differs between systems outside of running AIs: starting with the computer, opening the browser, one copy at a
// time. All of it is the person's own; nothing needs an administrator.
package boot

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Open shows an address in the person's browser.
func Open(address string) error {
	if !strings.HasPrefix(address, "http://127.0.0.1:") {
		return errors.New("only the AnyOwl page can be opened")
	}
	if os.Getenv("ANYOWL_NO_BROWSER") != "" {
		return errors.New("opening a browser is turned off")
	}
	return open(address)
}

func start(name string, args ...string) error {
	c := exec.Command(name, args...)
	if err := c.Start(); err != nil {
		return err
	}
	go func() { _ = c.Wait() }()
	return nil
}

// Self is where this program is, through links.
func Self() (string, error) {
	p, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(p)
}
