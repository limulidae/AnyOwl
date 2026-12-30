package apps

import (
	"archive/tar"
	"compress/gzip"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

// foreign has nothing to do here: no Linux keeps such a mark.
func foreign(string, string) error { return nil }

// unpack takes the one program out of a .tar.gz, or takes the file for the program itself.
func unpack(file, to, _ string) (string, error) {
	low := strings.ToLower(file)
	if !strings.HasSuffix(low, ".tar.gz") && !strings.HasSuffix(low, ".tgz") {
		name := filepath.Base(file)
		if err := errors.Join(os.Rename(file, filepath.Join(to, name)), os.Chmod(filepath.Join(to, name), 0o700)); err != nil {
			return "", fail(Disk, err)
		}
		return name, nil
	}
	f, err := os.Open(file)
	if err != nil {
		return "", fail(Disk, err)
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		return "", fail(BadList, err)
	}
	program, left := "", int64(biggest)
	for t := tar.NewReader(z); ; {
		h, err := t.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", fail(BadList, err)
		}
		if h.Typeflag != tar.TypeReg {
			if h.Typeflag == tar.TypeDir {
				continue
			}
			return "", fail(BadList, errors.New("there is more in it than files"))
		}
		name := filepath.FromSlash(h.Name)
		if left -= h.Size; !filepath.IsLocal(name) || left < 0 || filepath.Base(name) == "app.json" {
			return "", fail(BadList, errors.New("it does not stay in its folder, or is too big"))
		}
		mode := os.FileMode(0o600)
		if h.FileInfo().Mode()&0o100 != 0 {
			if mode = 0o700; program != "" {
				return "", fail(BadList, errors.New("there is more than one program in it"))
			}
			program = filepath.Clean(name)
		}
		at := filepath.Join(to, name)
		if err := os.MkdirAll(filepath.Dir(at), 0o700); err != nil {
			return "", fail(Disk, err)
		}
		out, err := os.OpenFile(at, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
		if err != nil {
			return "", fail(Disk, err)
		}
		_, err = io.Copy(out, t)
		if err = errors.Join(err, out.Close()); err != nil {
			return "", fail(Disk, err)
		}
	}
	if program == "" {
		return "", fail(BadList, errors.New("no program is in it"))
	}
	return program, nil
}

// open starts it apart from AnyOwl: it goes on when AnyOwl ends.
func open(at string) error {
	// What a service starts is ended with it. Where AnyOwl is one, systemd starts the app by itself, in the person's session.
	if os.Getenv("INVOCATION_ID") != "" {
		how := []string{"--user", "--collect", "--quiet"}
		for _, k := range []string{"ANYOWL_HOME", "DISPLAY", "WAYLAND_DISPLAY", "XAUTHORITY"} {
			if v := os.Getenv(k); v != "" {
				how = append(how, "--setenv="+k+"="+v)
			}
		}
		if exec.Command("systemd-run", append(how, "--", at)...).Run() == nil {
			return nil
		}
	}
	c := exec.Command(at)
	c.Dir, _ = os.UserHomeDir()
	c.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := c.Start(); err != nil {
		return err
	}
	go func() { _ = c.Wait() }()
	return nil
}
