package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/limulidae/AnyOwl/adapters"
)

func TestLater(t *testing.T) {
	for _, one := range []struct {
		a, b string
		is   bool
	}{{"2.1.358", "2.1.357", true}, {"2.1.358", "2.1.358", false}, {"2.1.9", "2.1.10", false}, {"3.0.0", "2.99.99", true}, {"1.0.130", "1.0.130-18", true},
		{"1.0.130-18", "1.0.130", false}, {"1.0.130-18", "1.0.129", true}, {"1.0.130-18", "1.0.130-9", true}, {"0.181.0-alpha.2", "0.181.0-alpha.10", false}} {
		if Later(one.a, one.b) != one.is {
			t.Errorf("%s after %s: %v", one.a, one.b, !one.is)
		}
	}
}

// Which version is the newest is asked of whoever brought the program, for the kind of versions that the person chose.
func TestNewest(t *testing.T) {
	asked := ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = r.URL.Path
		say := map[string]string{
			"/own/latest": "2.1.360\n", "/own/stable": "2.1.352\n",
			"/npm/@anthropic-ai/claude-code/dist-tags": `{"latest":"2.1.361","stable":"2.1.353"}`,
			"/brew/cask/claude-code@latest.json":       `{"version":"2.1.362"}`,
			"/brew/formula/claude.json":                `{"versions":{"stable":"2.1.363"}}`,
		}[r.URL.Path]
		if say == "" {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, say)
	}))
	defer srv.Close()
	defer func(a, b string) { npmAddress, brewAddress = a, b }(npmAddress, brewAddress)
	npmAddress, brewAddress = srv.URL+"/npm/%s/dist-tags", srv.URL+"/brew/%s/%s.json"
	none := t.TempDir()
	for _, n := range []string{"HOME", "USERPROFILE", "APPDATA", "LOCALAPPDATA", "PATH", "CLAUDE_CONFIG_DIR"} {
		t.Setenv(n, none)
	}
	all, _ := Load(adapters.Files)
	specs := all["claude"]
	specs[0].Update.Newest.From = srv.URL + "/own/{channel}"
	for _, one := range []struct{ where, channel, version, from string }{
		{"bin", "", "2.1.360", "/own/latest"},
		{"bin", "stable", "2.1.352", "/own/stable"},
		{"bin", "a new one", "2.1.360", "/own/latest"},
		{"lib/node_modules/@anthropic-ai/claude-code/bin", "", "2.1.361", "/npm/@anthropic-ai/claude-code/dist-tags"},
		{"lib/node_modules/.pnpm/x/node_modules/@anthropic-ai/claude-code/bin", "stable", "2.1.353", "/npm/@anthropic-ai/claude-code/dist-tags"},
		{"Caskroom/claude-code@latest/2.1.350", "", "2.1.362", "/brew/cask/claude-code@latest.json"},
		{"Cellar/claude/2.1.350/bin", "", "2.1.363", "/brew/formula/claude.json"},
		{"scoop/apps/claude/current", "", "", ""},
	} {
		folder, _ := plays(t, "claude", real(specs[0], "2.1.350"))
		at := filepath.Join(folder, filepath.FromSlash(one.where))
		if err := os.MkdirAll(at, 0o700); err != nil {
			t.Fatal(err)
		}
		files, _ := filepath.Glob(filepath.Join(folder, "claude*"))
		for _, f := range files {
			if os.Rename(f, filepath.Join(at, filepath.Base(f))) != nil {
				t.Fatal("it cannot be moved")
			}
		}
		set := Set{Env: map[string]string{"CLAUDE_CONFIG_DIR": t.TempDir()}}
		if one.channel != "" {
			b, _ := json.Marshal(map[string]string{"autoUpdatesChannel": one.channel})
			_ = os.WriteFile(filepath.Join(set.Env["CLAUDE_CONFIG_DIR"], "settings.json"), b, 0o600)
		}
		asked = ""
		c := &CLI{Finder: Finder{Paths: func() []string { return []string{at} }}}
		v, err := c.Newest(context.Background(), specs, set, State{Version: "2.1.350"})
		if v != one.version || asked != one.from || (err == nil) != (one.version != "") {
			t.Errorf("%s %s: %s from %q, %v", one.where, one.channel, v, asked, err)
		}
	}
}

// WinGet writes a table in the person's language.
func TestAfterID(t *testing.T) {
	said := "Name        ID                   Version Quelle\r\n--------------------------------------------\r\nClaude Code Anthropic.ClaudeCode 2.1.358 winget\r\n"
	if v, err := afterID(said, "Anthropic.ClaudeCode"); v != "2.1.358" {
		t.Error(v, err)
	}
	if _, err := afterID("Es wurde kein Paket gefunden.", "Anthropic.ClaudeCode"); err == nil {
		t.Error("a version was made up")
	}
}

// The owners' addresses say what they are taken to say. Once a day, on GitHub: see companies.yml.
func TestNewestSources(t *testing.T) {
	if os.Getenv("ANYOWL_TEST_NEWEST") == "" {
		t.Skip("it needs the internet")
	}
	all, _ := Load(adapters.Files)
	for id, specs := range all {
		for _, s := range specs {
			if s.Program == nil || s.Update == nil {
				continue
			}
			n := s.Update.Newest
			if n == nil {
				t.Errorf("%s %s does not say where to ask for the newest version", id, s.Since())
				continue
			}
			channels := []string{""}
			if n.Channel != nil {
				channels = nil
				for _, name := range n.Channel.Names {
					channels = append(channels, name)
				}
			}
			for _, channel := range channels {
				if n.From == "" {
					continue
				}
				v, err := ask(context.Background(), strings.ReplaceAll(n.From, "{channel}", channel), strings.ReplaceAll(n.At, "{channel}", channel))
				t.Log(id, s.Since(), channel, v, err)
				if err != nil || Compare(v, s.Since()) < 0 {
					t.Errorf("%s %s: %q, %v", id, channel, v, err)
				}
			}
		}
	}
	for _, kind := range [][3]string{{"cask", "claude-code", "version"}, {"cask", "codex", "version"}, {"cask", "copilot-cli", "version"}, {"cask", "grok-build", "version"}, {"formula", "opencode", "versions.stable"}} {
		if v, err := ask(context.Background(), fmt.Sprintf(brewAddress, kind[0], kind[1]), kind[2]); err != nil {
			t.Errorf("Homebrew on %s: %v", kind[1], err)
		} else {
			t.Log("Homebrew", kind[1], v)
		}
	}
}
