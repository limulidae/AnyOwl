package apps

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// foreign marks a file as every browser does. The Mac then checks the app before it opens it.
func foreign(file, _ string) error {
	return exec.Command("/usr/bin/xattr", "-w", "com.apple.quarantine", fmt.Sprintf("0081;%x;AnyOwl;", time.Now().Unix()), file).Run()
}

// unpack has the Mac itself open the .zip: it hands the mark on to the app.
func unpack(file, to, from string) (string, error) {
	out := filepath.Join(filepath.Dir(file), "out")
	if b, err := exec.Command("/usr/bin/ditto", "-x", "-k", file, out).CombinedOutput(); err != nil {
		return "", fail(BadList, errors.New(string(b)))
	}
	found, _ := filepath.Glob(filepath.Join(out, "*.app"))
	if len(found) == 0 {
		found, _ = filepath.Glob(filepath.Join(out, "*", "*.app"))
	}
	if len(found) != 1 {
		return "", fail(BadList, errors.New("there is not one app in the .zip"))
	}
	if i, err := os.Lstat(found[0]); err != nil || !i.IsDir() {
		return "", fail(BadList, errors.New("the app is not an app"))
	}
	if exec.Command("/usr/bin/xattr", "-p", "com.apple.quarantine", found[0]).Run() != nil {
		if err := foreign(found[0], from); err != nil {
			return "", fail(Disk, err)
		}
	}
	name := filepath.Base(found[0])
	if err := os.Rename(found[0], filepath.Join(to, name)); err != nil {
		return "", fail(Disk, err)
	}
	return name, nil
}

// open is a double click. It waits as long as the Mac's own question is there.
func open(at string) error {
	if b, err := exec.Command("/usr/bin/open", at).CombinedOutput(); err != nil {
		return errors.New(strings.TrimSpace(string(b)))
	}
	return nil
}
