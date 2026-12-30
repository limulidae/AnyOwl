package apps

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

// foreign writes down where a file came from, as every browser does. Windows then looks at the program before it opens it.
func foreign(file, from string) error {
	return os.WriteFile(file+":Zone.Identifier", []byte("[ZoneTransfer]\r\nZoneId=3\r\nHostUrl="+from+"\r\n"), 0o600)
}

// unpack puts the program where it stays. Moving it keeps what Windows knows of it.
func unpack(file, to, _ string) (string, error) {
	name := filepath.Base(file)
	if !strings.HasSuffix(strings.ToLower(name), ".exe") {
		return "", fail(BadList, nil)
	}
	if b := make([]byte, 2); !starts(file, b) || string(b) != "MZ" {
		return "", fail(BadList, nil)
	}
	if err := os.Rename(file, filepath.Join(to, name)); err != nil {
		return "", fail(Disk, err)
	}
	return name, nil
}

func starts(file string, b []byte) bool {
	f, err := os.Open(file)
	if err != nil {
		return false
	}
	defer f.Close()
	n, _ := f.Read(b)
	return n == len(b)
}

// open is a double click. The desktop does it, because the question whether to run a program from the internet would come up behind all
// other windows if a program asked for it that has no window itself.
func open(at string) error {
	explorer := filepath.Join(os.Getenv("SystemRoot"), "explorer.exe")
	c := exec.Command(explorer)
	c.SysProcAttr = &syscall.SysProcAttr{CmdLine: `explorer.exe "` + at + `"`}
	if err := c.Start(); err != nil {
		return err
	}
	return c.Process.Release()
}
