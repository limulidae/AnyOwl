package ai

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/limulidae/AnyOwl/adapters"
)

// Every AI is met in three states: it is not here, it is here, and something else is here under its name or at its address. For that, this
// test is itself the programs: it lies in a folder under their name, with a note beside it on what to say.

type role struct {
	Says   map[string]string // By the arguments.
	Else   string
	Code   int
	By     map[string]string // What it answers to a line with this method.
	Of     string            // Only where this is its first argument.
	Framed bool
	Waits  string // For what is said to it ("stdin"), or for nothing at all ("forever").
}

// playing is asked first in TestMain.
func playing() bool {
	self, _ := os.Executable()
	b, err := os.ReadFile(self + ".role")
	if err != nil {
		return false
	}
	var r role
	if json.Unmarshal(b, &r) != nil {
		return false
	}
	switch r.Waits {
	case "stdin": // As one that asks whether it should install the real one.
		fmt.Print("Install it now? [Y/n] ")
		if line, err := bufio.NewReader(os.Stdin).ReadString('\n'); err == nil || line != "" {
			_ = os.WriteFile(self+".installed", nil, 0o600)
		}
	case "but the version": // As a program that is cold, on a slow computer.
		if _, err := os.Stat(self + ".cold"); err == nil && !strings.Contains(strings.ToLower(strings.Join(os.Args[1:], " ")), "version") {
			time.Sleep(3 * time.Second)
		}
	case "forever":
		time.Sleep(time.Hour)
	}
	said, ok := r.Says[strings.Join(os.Args[1:], " ")]
	if !ok {
		said = r.Else
	}
	if r.By != nil && !ok && (r.Of == "" || r.Of == os.Args[1]) {
		in := bufio.NewReader(os.Stdin)
		for {
			line, err := in.ReadString('\n')
			if n, ok := strings.CutPrefix(line, "Content-Length: "); ok && r.Framed {
				length, _ := strconv.Atoi(strings.TrimSpace(n))
				_, _ = in.ReadString('\n')
				b := make([]byte, length)
				_, _ = io.ReadFull(in, b)
				line = string(b)
			}
			var v struct {
				ID     any
				Method string
			}
			if json.Unmarshal([]byte(line), &v) == nil && v.ID != nil {
				b := fmt.Sprintf(`{"id":%v,"error":{"code":-32601,"message":"no such method"}}`, v.ID)
				if by := r.By[v.Method]; by != "" {
					b = fmt.Sprintf(`{"id":%v,"result":%s}`, v.ID, by)
				}
				if r.Framed {
					fmt.Printf("Content-Length: %d\r\n\r\n%s", len(b), b)
				} else {
					fmt.Println(b)
				}
			}
			if err != nil {
				if r.Framed {
					time.Sleep(time.Hour) // It goes on until it is ended.
				}
				return true
			}
		}
	}
	if said == "{lines}" { // It answers every line that has an id.
		for in := bufio.NewScanner(os.Stdin); in.Scan(); {
			var v struct{ ID any }
			if json.Unmarshal(in.Bytes(), &v) == nil && v.ID != nil {
				b, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": v.ID, "result": map[string]any{}})
				fmt.Println(string(b))
			}
		}
		return true
	}
	if r.Code != 0 {
		fmt.Fprintln(os.Stderr, said)
		os.Exit(r.Code)
	}
	fmt.Println(said)
	return true
}

// lines are what the real programs answer when they are asked for their version, word for word.
var lines = map[string]string{
	"antigravity": "%s",
	"claude":      "%s (Claude Code)",
	"codex":       "codex-cli %s",
	"copilot":     "GitHub Copilot CLI %s.\nRun 'copilot update' to check for updates.",
	"grok-build":  "grok %s (6601fc1d2a9d)",
	"opencode":    "opencode v%s",
}

// real is what the program itself says, as far as its adapter asks.
func real(s Spec, version string) role {
	r := role{Says: map[string]string{strings.Join(s.Program.Version, " "): fmt.Sprintf(lines[s.AI], version)}}
	for _, p := range append(slices.Clone(s.Program.Check), *s.SignedIn) {
		said := strings.Join(p.Has, "\n")
		if p.JSON != nil {
			b, _ := json.Marshal(p.JSON)
			said = string(b)
		}
		if len(p.Say) > 0 {
			said = "{lines}"
		}
		r.Says[strings.Join(p.Run, " ")] = said
	}
	return r
}

func plays(t *testing.T, name string, r role) (folder, program string) {
	t.Helper()
	folder = t.TempDir()
	program = filepath.Join(folder, name)
	if runtime.GOOS == "windows" {
		program += ".exe"
	}
	self, _ := os.Executable()
	if os.Link(self, program) != nil {
		b, err := os.ReadFile(self)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(program, b, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	b, _ := json.Marshal(r)
	if err := os.WriteFile(program+".role", b, 0o600); err != nil {
		t.Fatal(err)
	}
	return folder, program
}

func TestProgramIsWhatItsNameSays(t *testing.T) {
	// Nothing of this computer is found.
	none := t.TempDir()
	for _, n := range []string{"HOME", "USERPROFILE", "APPDATA", "LOCALAPPDATA", "PATH"} {
		t.Setenv(n, none)
	}
	all, _ := Load(adapters.Files)
	for id, specs := range all {
		s := specs[0]
		if s.Program == nil {
			continue
		}
		name := s.Program.Names[0]
		look := func(folders ...string) (State, time.Duration) {
			c := &CLI{Finder: Finder{Apart: t.TempDir(), Paths: func() []string { return folders }}}
			began := time.Now()
			return c.Look(context.Background(), specs, Set{}), time.Since(began)
		}
		t.Run(id, func(t *testing.T) {
			if c := (&CLI{Finder: Finder{Paths: func() []string { return nil }}}).copies(specs, Set{}); len(c) > 0 {
				t.Skip("the real one is in a folder of this system: ", c)
			}
			if st, _ := look(); st.Found {
				t.Error("found where there is nothing")
			}
			if lines[id] == "" {
				t.Fatal("write down in lines what it answers when it is asked for its version")
			}
			here, program := plays(t, name, real(s, s.Program.From))
			if st, _ := look(here); !st.Found || !st.SignedIn || st.Trouble != nil || st.Version != s.Program.From {
				t.Errorf("the program itself: %+v, %+v", st, st.Trouble)
			}
			// One that is too old or too new for its adapter is still the program, and the person is told.
			for version, code := range map[string]string{"0.0.1": OldProgram, "99.0.0": NewProgram} {
				one, _ := plays(t, name, real(s, version))
				if st, _ := look(one); !st.Found || st.Version != version || st.Trouble == nil || st.Trouble.Code != code {
					t.Errorf("version %s of the program itself: %+v, %+v", version, st, st.Trouble)
				}
			}
			// One that answers late is not told as too new, and is there as soon as it answers.
			t.Run("one that is slow", func(t *testing.T) {
				defer func(a, b time.Duration) { most, bored = a, b }(most, bored)
				most, bored = time.Second, time.Second
				next := s.Program.Tested[len(s.Program.Tested)-1] + "1" // Not among the tested ones, so it is checked.
				r := real(s, next)
				r.Waits = "but the version"
				one, file := plays(t, name, r)
				_ = os.WriteFile(file+".cold", nil, 0o600)
				c := &CLI{Finder: Finder{Apart: t.TempDir(), Paths: func() []string { return []string{one} }}}
				st := c.Look(context.Background(), specs, Set{})
				if !st.Found || !st.Slow || st.Trouble == nil || st.Trouble.Code != Down {
					t.Errorf("while it is slow: %+v, %+v", st, st.Trouble)
				}
				_ = os.Remove(file + ".cold")
				most, bored = time.Minute, time.Minute
				if st := c.Look(context.Background(), specs, Set{}); !st.SignedIn || st.Slow || st.Trouble != nil {
					t.Errorf("when it answers: %+v, %+v", st, st.Trouble)
				}
			})
			for what, r := range map[string]role{
				// As Visual Studio Code puts one on PATH, for Copilot.
				"a stand-in that offers to install":       {Else: s.Name + " was not found. Run " + name + " in a terminal to install it.", Code: 1},
				"one that says so and ends well":          {Else: s.Name + " was not found. Run " + name + " in a terminal to install it."},
				"one that asks whether to install it":     {Waits: "stdin", Else: "Nothing was installed.", Code: 1},
				"one that never answers":                  {Waits: "forever"},
				"another program with a version":          {Else: name + " version: v" + s.Program.From},
				"another program that knows no such word": {Else: "unknown option", Code: 2},
			} {
				t.Run(what, func(t *testing.T) {
					if r.Waits == "forever" {
						defer func(was time.Duration) { patient = was }(patient)
						patient = 2 * time.Second
					}
					other, file := plays(t, name, r)
					st, took := look(other)
					if st.Found {
						t.Errorf("it counts as installed: version %q, %+v", st.Version, st.Trouble)
					}
					if took > 15*time.Second {
						t.Errorf("it is waited for too long: %v", took)
					}
					if _, err := os.Stat(file + ".installed"); err == nil {
						t.Error("looking at it had it install something")
					}
					if st, _ := look(other, here); !st.Found || st.Path != program || st.Trouble != nil || !st.SignedIn {
						t.Errorf("the real one stands behind it, and is not used: %s, %+v", st.Path, st.Trouble)
					}
				})
			}
		})
	}
}

// What the programs for models on one's own computer answer at /models is what they really answered: see test/local.mjs.
func TestAddressIsWhatItsPortSays(t *testing.T) {
	all, _ := Load(adapters.Files)
	for id, specs := range all {
		s := specs[0]
		if s.Way != "local" {
			continue
		}
		look := func(h http.HandlerFunc) State {
			srv := httptest.NewServer(h)
			defer srv.Close()
			c := OpenAI()
			return c.Look(context.Background(), specs, Set{Address: srv.URL + "/v1"})
		}
		t.Run(id, func(t *testing.T) {
			gone := httptest.NewServer(http.NotFoundHandler())
			gone.Close()
			if st := OpenAI().Look(context.Background(), specs, Set{Address: gone.URL}); st.Found || st.Trouble != nil {
				t.Errorf("nothing is there: %+v", st)
			}
			for what, h := range map[string]http.HandlerFunc{
				"a website": func(w http.ResponseWriter, _ *http.Request) {
					_, _ = io.WriteString(w, "<!doctype html><title>Mine</title>")
				},
				"a website that asks who": func(w http.ResponseWriter, _ *http.Request) {
					w.Header().Set("WWW-Authenticate", "Basic")
					http.Error(w, "Unauthorized", 401)
				},
				"a website that sends away": func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/login", 302) },
				"another API": func(w http.ResponseWriter, _ *http.Request) {
					_, _ = io.WriteString(w, `{"models":["a"],"status":"ok"}`)
				},
				"an API with other data": func(w http.ResponseWriter, _ *http.Request) {
					_, _ = io.WriteString(w, `{"data":[{"title":"One"},{"title":"Two"}]}`)
				},
				"an API with data in words": func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, `{"data":"none"}`) },
				"what is broken":            func(w http.ResponseWriter, _ *http.Request) { http.Error(w, "it broke", 500) },
			} {
				if st := look(h); st.Found {
					t.Errorf("%s counts as %s: %+v, %+v", what, s.Name, st.Models, st.Trouble)
				}
			}
		})
	}
}
