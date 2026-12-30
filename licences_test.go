package main

import (
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

var anew = flag.Bool("update", false, "write THIRD-PARTY.txt anew")

// Whoever wrote the parts that AnyOwl is built with wants their name and their terms to go along with it.
func TestEveryLicenceGoesAlong(t *testing.T) {
	dirs := map[string]string{}
	for _, system := range []string{"windows", "darwin", "linux"} {
		c := exec.Command("go", "list", "-deps", "-f", "{{with .Module}}{{if not .Main}}{{.Path}}\t{{.Dir}}{{end}}{{end}}", ".")
		c.Env = append(os.Environ(), "GOOS="+system, "CGO_ENABLED=0", "GOFLAGS=")
		b, err := c.Output()
		if err != nil {
			t.Skip("go list does not work here: ", err)
		}
		for l := range strings.Lines(string(b)) {
			if name, dir, ok := strings.Cut(strings.TrimSpace(l), "\t"); ok {
				dirs[name] = dir
			}
		}
	}
	names, same := []string{}, map[string][]string{} // Many share the same words.
	for name, dir := range dirs {
		found, _ := filepath.Glob(filepath.Join(dir, "LICENSE*"))
		if len(found) == 0 {
			t.Fatal(name, "has no licence")
		}
		text := ""
		for _, f := range found {
			if info, err := os.Stat(f); err == nil && !info.IsDir() {
				b, _ := os.ReadFile(f)
				text += strings.TrimSpace(strings.ReplaceAll(string(b), "\r", "")) + "\n"
			}
		}
		same[text] = append(same[text], name)
	}
	for _, who := range same {
		slices.Sort(who)
	}
	for text := range same {
		names = append(names, text)
	}
	slices.SortFunc(names, func(a, b string) int { return strings.Compare(same[a][0], same[b][0]) })
	out := "AnyOwl is under the Apache License 2.0, in LICENSE. These parts of others are built into it, unchanged.\n"
	for _, text := range names {
		out += "\n" + strings.Repeat("-", 80) + "\n" + strings.Join(same[text], "\n") + "\n\n" + text
	}
	if *anew {
		if err := os.WriteFile("THIRD-PARTY.txt", []byte(out), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	if strings.ReplaceAll(licences, "\r", "") != out {
		t.Error("THIRD-PARTY.txt is not what AnyOwl is built with: go test . -run Licence -update")
	}
}
