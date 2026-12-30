package web

import (
	"bufio"
	"context"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/limulidae/AnyOwl/internal/ai"
	"github.com/limulidae/AnyOwl/internal/boot"
	"github.com/limulidae/AnyOwl/internal/keep"
)

// Setup is an AI being installed, brought up to date or signed in to, because the person pressed the button for it. What runs is the
// owner's own command, from the adapter: nothing of it comes from an app, a site or the request.
type Setup struct {
	Began time.Time `json:"began"`
	By    string    `json:"by,omitempty"` // Who does it: npm, WinGet, …
	Code  string    `json:"code,omitempty"`
	Open  string    `json:"open,omitempty"` // Where to sign in, if no browser came up.
	Over  bool      `json:"over"`
	Said  string    `json:"said,omitempty"` // The last that it said.
	What  string    `json:"what"`

	all string
	end func()
	was string // The version that was here before.
}

// What can become of it. Each has its words and its next step on the page.
const (
	setupAdmin  = "admin"  // It needs an administrator, or asks something that only a window can answer.
	setupBroken = "broken" // The program was there before, and now it does not start.
	setupFailed = "failed"
	setupInUse  = "in_use" // Windows does not replace a program that runs.
	setupSame   = "same"   // It went well, and there is no newer version yet.
)

type setups struct {
	mu  sync.Mutex
	all map[string]*Setup
}

func (l *setups) now(id string) *Setup {
	l.mu.Lock()
	defer l.mu.Unlock()
	if s := l.all[id]; s != nil {
		v := *s
		return &v
	}
	return nil
}

// said is what became of it, as long as that still holds: what went wrong with an update is over once another version is here.
func (l *setups) said(id string, st ai.State) *Setup {
	s := l.now(id)
	if s != nil && s.Over && s.What == "update" && st.Version != "" && st.Version != s.was {
		return nil
	}
	return s
}

func (l *setups) change(id string, f func(*Setup)) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if s := l.all[id]; s != nil {
		f(s)
	}
}

// longest is how long a big download on a slow line, or a person at a sign-in, may take.
const longest = 20 * time.Minute

func (s *Server) step(id, what string) (command []string, by string) {
	specs := s.d.Shelf.Specs(id)
	if len(specs) == 0 {
		return nil, ""
	}
	line := ""
	switch what {
	case "install":
		line, by = specs[0].Install[ai.System()], specs[0].Company
	case "signin":
		line, _ = s.d.Shelf.SignIn(id)
	case "update":
		if command, by = s.d.Shelf.Updater(id); by == "" {
			by = specs[0].Company
		}
		return command, by
	}
	if line == "" {
		return nil, ""
	}
	return []string{line}, by
}

func (s *Server) setUp(w http.ResponseWriter, r *http.Request) {
	var in struct{ What string }
	if err := read(w, r, 1<<10, &in); err != nil {
		bad(w, "request")
		return
	}
	id := r.PathValue("id")
	command, by := s.step(id, in.What)
	if command == nil {
		bad(w, "request")
		return
	}
	s.setups.mu.Lock()
	if had := s.setups.all[id]; had != nil && !had.Over {
		s.setups.mu.Unlock()
		w.WriteHeader(http.StatusNoContent) // Pressed twice, it is still done once.
		return
	}
	c := boot.Quiet(command...)
	c.Env = append(c.Environ(), "PATH="+strings.Join(s.d.Shelf.Folders(), string(os.PathListSeparator)), "NO_COLOR=1", "NONINTERACTIVE=1")
	was := s.d.Shelf.State(id)
	now := &Setup{Began: time.Now(), By: by, What: in.What, was: was.Version, end: func() { boot.Interrupt(c) }}
	if s.setups.all == nil {
		s.setups.all = map[string]*Setup{}
	}
	s.setups.all[id] = now
	s.setups.mu.Unlock()
	s.d.Changed()
	go s.runSetup(id, c, now.What, was)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) setUpEnd(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if now := s.setups.now(id); now != nil && !now.Over {
		now.end()
	} else {
		s.setups.mu.Lock()
		delete(s.setups.all, id) // Seen.
		s.setups.mu.Unlock()
	}
	s.d.Changed()
	w.WriteHeader(http.StatusNoContent)
}

var (
	paint     = regexp.MustCompile("\x1b(\\[[0-9;?]*[ -/]*[@-~]|\\][^\x07\x1b]*(\x07|\x1b\\\\)|.)")
	addresses = regexp.MustCompile(`https://[^\s"'<>]+`)
	inUse     = regexp.MustCompile(`(?i)being used by another process|EBUSY|ETXTBSY|text file busy|in use|EPERM.*(rename|unlink)`)
	noNewer   = regexp.MustCompile(`No (available upgrade|newer package|installed package|package found)`) // WinGet ends with an error then.
	needsMore = regexp.MustCompile(`(?i)sudo|administrator|EACCES|permission denied|elevat|access is denied|password`)
)

func (s *Server) runSetup(id string, c *exec.Cmd, what string, was ai.State) {
	s.d.Changing(id, true)
	defer s.d.Changing(id, false)
	from, to := io.Pipe()
	c.Stdout, c.Stderr = to, to
	in, _ := c.StdinPipe() // Left open: a sign-in ends when it hears no more.
	err := c.Start()
	late := time.AfterFunc(longest, func() {
		if c.Process != nil {
			boot.Interrupt(c)
		}
	})
	defer late.Stop()
	heard := make(chan struct{})
	go func() {
		defer close(heard)
		lines := bufio.NewScanner(from)
		lines.Buffer(make([]byte, 0, 1<<16), 1<<20)
		lines.Split(eitherEnd)
		shown := time.Time{}
		for lines.Scan() {
			line := strings.TrimSpace(paint.ReplaceAllString(lines.Text(), ""))
			if line == "" {
				continue
			}
			s.setups.change(id, func(now *Setup) {
				now.Said, now.all = keep.Clip(line, 160), last(now.all+line+"\n", 8000)
				if u, err := url.Parse(addresses.FindString(line)); what == "signin" && now.Open == "" && err == nil && u.Host != "" {
					now.Open = u.String()
				}
			})
			if time.Since(shown) > 300*time.Millisecond {
				shown = time.Now()
				s.d.Changed()
			}
		}
		_, _ = io.Copy(io.Discard, from)
	}()
	if err == nil {
		err = c.Wait()
	}
	if in != nil {
		_ = in.Close()
	}
	_ = to.Close()
	<-heard
	st := s.d.Shelf.Look(context.Background(), id)
	s.setups.change(id, func(now *Setup) {
		now.Over, now.Open = true, ""
		now.Code = become(what, now.all, err, was, st)
		if now.Code != "" {
			now.Said = strings.TrimSpace(last(now.all, 600)) // For whoever is asked for help.
		}
		now.all = ""
		if now.Code == "" {
			now.Said = ""
		}
	})
	s.d.Changed()
}

// become tells what came of it: by how the AI is now, not by what a command says of itself.
func become(what, said string, err error, was, st ai.State) string {
	switch {
	case what == "signin" && st.SignedIn, what != "signin" && st.Found && st.Trouble == nil && (what == "install" || st.Version != was.Version):
		return ""
	case what == "update" && st.Found && st.Version == was.Version && err == nil:
		return setupSame
	case what == "update" && (!st.Found || st.Trouble != nil && st.Trouble.Code == ai.Down):
		return setupBroken
	case what == "update" && st.Version != was.Version:
		return "" // It is another version, and the page says what is wrong with that one.
	case runtime.GOOS == "windows" && inUse.MatchString(said):
		return setupInUse
	case what == "update" && noNewer.MatchString(said):
		return setupSame
	case needsMore.MatchString(said):
		return setupAdmin
	}
	return setupFailed
}

// eitherEnd splits at the end of a line and at a return to its beginning, by which programs draw how far they are.
func eitherEnd(data []byte, end bool) (int, []byte, error) {
	for i, b := range data {
		if b == '\n' || b == '\r' {
			return i + 1, data[:i], nil
		}
	}
	if end && len(data) > 0 {
		return len(data), data, nil
	}
	return 0, nil, nil
}

func last(s string, n int) string {
	if len(s) > n {
		return s[len(s)-n:]
	}
	return s
}

// window opens a window in which the same command runs before the person's eyes, for what a page cannot answer.
func (s *Server) window(w http.ResponseWriter, r *http.Request) {
	var in struct{ What string }
	if err := read(w, r, 1<<10, &in); err != nil {
		bad(w, "request")
		return
	}
	id := r.PathValue("id")
	command, _ := s.step(id, in.What)
	if command == nil {
		bad(w, "request")
		return
	}
	s.d.Changing(id, true)
	if err := boot.Terminal(asLine(command), s.d.Shelf.Folders()); err != nil {
		s.d.Changing(id, false)
		bad(w, "no_screen")
		return
	}
	s.setups.mu.Lock()
	delete(s.setups.all, id)
	s.setups.mu.Unlock()
	was := s.d.Shelf.State(id)
	// The person is at it now. Look again for a while, so that the page follows by itself.
	go func() {
		defer s.d.Changing(id, false)
		for range 100 {
			time.Sleep(3 * time.Second)
			if st := s.d.Shelf.Look(context.Background(), id); become(in.What, "", nil, was, st) == "" {
				return
			}
		}
	}()
	w.WriteHeader(http.StatusNoContent)
}

// asLine is a command as the person's own shell takes it.
func asLine(command []string) string {
	if len(command) == 1 {
		return command[0]
	}
	out := make([]string, len(command))
	for i, a := range command {
		if runtime.GOOS == "windows" {
			out[i] = "'" + strings.ReplaceAll(a, "'", "''") + "'"
		} else {
			out[i] = "'" + strings.ReplaceAll(a, "'", `'\''`) + "'"
		}
	}
	if runtime.GOOS == "windows" {
		return "& " + strings.Join(out, " ")
	}
	return strings.Join(out, " ")
}

// chooseFolder opens the system's own window for it, one at a time.
func (s *Server) chooseFolder(w http.ResponseWriter, r *http.Request) {
	if !s.choosing.TryLock() {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	defer s.choosing.Unlock()
	at, err := boot.ChooseFolder()
	if err != nil {
		bad(w, "folder")
		return
	}
	give(w, 200, map[string]any{"path": at})
}
