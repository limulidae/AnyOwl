package apps

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestRepo(t *testing.T) {
	for in, want := range map[string]string{
		"https://github.com/garden/tea": "garden/tea", "github.com/garden/tea/": "garden/tea", " http://www.GitHub.com/garden/tea.git ": "garden/tea",
		"https://github.com/garden/tea/releases/tag/v1?x=1#y": "garden/tea", "https://github.com/garden/tea.js": "garden/tea.js",
		"garden/tea": "", "https://github.com/garden": "", "https://github.com": "", "": "", "https://github.com.example.com/garden/tea": "", "https://example.com/github.com/garden/tea": "",
		"https://github.com/../tea": "", "https://github.com/garden/..": "", "file:///github.com/garden/tea": "",
	} {
		if got, err := repo(in); got != want || (err == nil) != (want != "") {
			t.Errorf("%q: %q, %v", in, got, err)
		}
	}
}

func TestFits(t *testing.T) {
	files := map[string]string{"windows": "w", "windows-arm64": "wa", "mac": "m", "linux-x64": "l"}
	for at, want := range map[[2]string]string{{"windows", "amd64"}: "w", {"windows", "arm64"}: "wa", {"darwin", "arm64"}: "m", {"linux", "amd64"}: "l", {"linux", "arm64"}: "", {"linux", "386"}: "", {"plan9", "amd64"}: ""} {
		if got := fits(files, at[0], at[1]); got != want {
			t.Errorf("%v: %q", at, got)
		}
	}
	if fits(map[string]string{"windows-x64": "x"}, "windows", "arm64") != "x" {
		t.Error("a PC with an ARM processor can run it")
	}
}

type entry struct {
	name string
	mode int64
	kind byte
}

func packed(entries ...entry) []byte {
	var b bytes.Buffer
	z := gzip.NewWriter(&b)
	w := tar.NewWriter(z)
	for _, e := range entries {
		if e.kind == 0 {
			e.kind = tar.TypeReg
		}
		text := "#!/bin/sh\n"
		if e.kind != tar.TypeReg {
			text = ""
		}
		_ = w.WriteHeader(&tar.Header{Name: e.name, Mode: e.mode, Size: int64(len(text)), Typeflag: e.kind, Linkname: "/etc/passwd"})
		_, _ = w.Write([]byte(text))
	}
	_, _ = w.Close(), z.Close()
	return b.Bytes()
}

// app is a file that this system can use.
func app(t *testing.T, say string) (string, []byte) {
	switch runtime.GOOS {
	case "windows":
		return "Tea.exe", []byte("MZ" + say)
	case "darwin":
		at := filepath.Join(t.TempDir(), "Tea.app", "Contents", "MacOS")
		_ = os.MkdirAll(at, 0o755)
		_ = os.WriteFile(filepath.Join(at, "tea"), []byte(say), 0o755)
		zip := filepath.Join(t.TempDir(), "Tea.zip")
		if b, err := exec.Command("/usr/bin/ditto", "-c", "-k", "--keepParent", filepath.Dir(filepath.Dir(at)), zip).CombinedOutput(); err != nil {
			t.Fatal(string(b))
		}
		b, _ := os.ReadFile(zip)
		return "Tea.zip", b
	}
	return "Tea.tar.gz", packed(entry{name: "tea/", mode: 0o755, kind: tar.TypeDir}, entry{name: "tea/LICENSE-" + say, mode: 0o644}, entry{name: "tea/tea", mode: 0o755})
}

// hub is a GitHub with one repository.
type hub struct{ says map[string]string }

func (h *hub) release(tag, file string, b []byte, change ...string) {
	name := map[string]string{"windows": "windows", "darwin": "mac", "linux": "linux"}[runtime.GOOS]
	h.says["/api/garden/tea/releases/latest"] = strings.NewReplacer(change...).Replace(fmt.Sprintf(`{"tag_name":%q,"assets":[{"name":"other"},{"name":%q,"size":%d,"digest":"sha256:%x"}]}`, tag, file, len(b), sha256.Sum256(b)))
	h.says["/raw/garden/tea/"+tag+"/anyowl.json"] = strings.NewReplacer(change...).Replace(fmt.Sprintf(`{"apps":[{"name":"Tea timer","about":"Tells you when","files":{%q:%q}},{"name":"Elsewhere","files":{"beos":"x"}}],"later":1}`, name, file))
	h.says["/get/garden/tea/releases/download/"+tag+"/"+file] = string(b)
}

func start(t *testing.T) (*hub, Store) {
	h := &hub{map[string]string{}}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s, ok := h.says[r.URL.Path]; ok {
			fmt.Fprint(w, s)
			return
		}
		http.NotFound(w, r)
	}))
	was := [3]string{apiAt, fileAt, releaseAt}
	apiAt, fileAt, releaseAt = srv.URL+"/api/", srv.URL+"/raw/", srv.URL+"/get/"
	t.Cleanup(func() { srv.Close(); apiAt, fileAt, releaseAt = was[0], was[1], was[2] })
	return h, Store{filepath.Join(t.TempDir(), "apps")}
}

func code(err error) string {
	var t *Trouble
	if errors.As(err, &t) {
		return t.Code
	}
	if err != nil {
		return err.Error()
	}
	return ""
}

func TestInstall(t *testing.T) {
	h, s := start(t)
	ctx := context.Background()
	file, b := app(t, "one")
	h.release("v1", file, b)
	l, err := s.Look(ctx, "https://github.com/garden/tea")
	if err != nil || l.Repo != "garden/tea" || l.Tag != "v1" || len(l.Apps) != 2 || l.Apps[0].File != file || l.Apps[0].Have != "" || l.Apps[1].File != "" {
		t.Fatalf("%+v, %v", l, err)
	}
	if _, err := s.Install(ctx, l, l.Apps[1], func(int) {}); code(err) != BadList {
		t.Error("one without a file for this computer:", err)
	}
	far := 0
	a, err := s.Install(ctx, l, l.Apps[0], func(p int) { far = p })
	if err != nil || far != 100 {
		t.Fatal(a, err, far)
	}
	at := filepath.Join(s.Dir, a.ID, a.Open)
	if i, err := os.Stat(at); err != nil || runtime.GOOS == "linux" && i.Mode().Perm() != 0o700 {
		t.Error(i, err)
	}
	switch runtime.GOOS {
	case "windows":
		if b, _ := os.ReadFile(at + ":Zone.Identifier"); !strings.Contains(string(b), "ZoneId=3") {
			t.Errorf("Windows does not know that it came from the internet: %q", b)
		}
	case "darwin":
		if b, err := exec.Command("/usr/bin/xattr", "-p", "com.apple.quarantine", at).CombinedOutput(); err != nil {
			t.Errorf("the Mac does not know that it came from the internet: %s", b)
		}
	}
	// The next version takes the place of this one.
	file, b = app(t, "two")
	h.release("v2", file, b)
	if l, err = s.Look(ctx, "github.com/garden/tea"); err != nil || l.Apps[0].Have != "v1" {
		t.Fatalf("%+v, %v", l, err)
	}
	if _, err = s.Install(ctx, l, l.Apps[0], func(int) {}); err != nil {
		t.Fatal(err)
	}
	if all := s.All(); len(all) != 1 || all[0].Tag != "v2" || all[0].Name != "Tea timer" || all[0].ID != a.ID {
		t.Errorf("%+v", all)
	}
	if gone, err := s.Remove(a.ID); err != nil || gone.Name != "Tea timer" {
		t.Error(gone, err)
	}
	if left, _ := os.ReadDir(s.Dir); len(left) > 0 {
		t.Error("something is left:", left)
	}
	if _, err := s.Remove("../x"); !errors.Is(err, os.ErrNotExist) {
		t.Error(err)
	}
}

func TestNothingIsInstalled(t *testing.T) {
	file, b := app(t, "one")
	for what, one := range map[string]struct {
		code string
		do   func(*hub)
	}{
		"no such repository":    {NoRepo, func(h *hub) { delete(h.says, "/api/garden/tea/releases/latest") }},
		"it offers no app":      {NoList, func(h *hub) { delete(h.says, "/raw/garden/tea/v1/anyowl.json") }},
		"the list is no JSON":   {BadList, func(h *hub) { h.says["/raw/garden/tea/v1/anyowl.json"] = "<html>" }},
		"no app is in the list": {BadList, func(h *hub) { h.says["/raw/garden/tea/v1/anyowl.json"] = `{"apps":[]}` }},
		"two with one name":     {BadList, func(h *hub) { h.says["/raw/garden/tea/v1/anyowl.json"] = `{"apps":[{"name":"A"},{"name":"A "}]}` }},
		"a long name":           {BadList, func(h *hub) { h.release("v1", file, b, "Tea timer", strings.Repeat("x", 41)) }},
		"no checksum":           {BadList, func(h *hub) { h.release("v1", file, b, "sha256:", "md5:") }},
		"a file that is not there": {BadList, func(h *hub) {
			h.says["/raw/garden/tea/v1/anyowl.json"] = strings.Replace(h.says["/raw/garden/tea/v1/anyowl.json"], file, "../"+file, 1)
		}},
		"another file": {Changed, func(h *hub) {
			k := "/get/garden/tea/releases/download/v1/" + file
			h.says[k] = strings.Replace(h.says[k], h.says[k][4:8], "abcd", 1)
		}},
		"a longer file":    {Changed, func(h *hub) { h.says["/get/garden/tea/releases/download/v1/"+file] += "x" }},
		"half of it":       {Offline, func(h *hub) { k := "/get/garden/tea/releases/download/v1/" + file; h.says[k] = h.says[k][:9] }},
		"the file is gone": {NoRepo, func(h *hub) { delete(h.says, "/get/garden/tea/releases/download/v1/"+file) }},
	} {
		h, s := start(t)
		h.release("v1", file, b)
		one.do(h)
		l, err := s.Look(context.Background(), "github.com/garden/tea")
		if err == nil {
			_, err = s.Install(context.Background(), l, l.Apps[0], func(int) {})
		}
		if code(err) != one.code {
			t.Errorf("%s: %v", what, err)
		}
		if left, _ := os.ReadDir(s.Dir); len(left) > 0 {
			t.Errorf("%s: something is left: %v", what, left)
		}
	}
}

// What is packed for Linux stays in its folder, and is one program.
func TestUnpack(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("the system unpacks it here")
	}
	for what, one := range map[string][]entry{
		"up and out":   {{name: "../tea", mode: 0o755}},
		"from the top": {{name: "/tmp/tea", mode: 0o755}},
		"a link":       {{name: "tea", mode: 0o755}, {name: "x", kind: tar.TypeSymlink}},
		"two programs": {{name: "tea", mode: 0o755}, {name: "b", mode: 0o755}},
		"no program":   {{name: "tea", mode: 0o644}},
		"our own note": {{name: "tea", mode: 0o755}, {name: "app.json", mode: 0o644}},
		"twice":        {{name: "tea", mode: 0o755}, {name: "x", mode: 0o644}, {name: "x", mode: 0o644}},
	} {
		h, s := start(t)
		h.release("v1", "Tea.tar.gz", packed(one...))
		l, err := s.Look(context.Background(), "github.com/garden/tea")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.Install(context.Background(), l, l.Apps[0], func(int) {}); err == nil {
			t.Errorf("%s: it was installed", what)
		}
		if left, _ := os.ReadDir(s.Dir); len(left) > 0 {
			t.Errorf("%s: something is left: %v", what, left)
		}
	}
}
