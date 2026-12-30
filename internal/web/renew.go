package web

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/limulidae/AnyOwl/internal/boot"
	"github.com/limulidae/AnyOwl/internal/keep"
	"github.com/limulidae/AnyOwl/internal/update"
)

// Renewal is a newer AnyOwl, as the page shows it. It is installed only when the person presses the button, and they see each step.
type Renewal struct {
	Version string            `json:"version"`
	New     map[string]string `json:"new"`
	Way     string            `json:"way"`
	renewing
}

type renewing struct {
	Code string `json:"code,omitempty"` // Why it did not work.
	Done int    `json:"done"`           // How much of the download is here, in percent.
	Said string `json:"said,omitempty"`
	Step string `json:"step,omitempty"`
}

// The steps, and what can go wrong. The page has words for each.
const (
	renewGet   = "get"   // It is being downloaded.
	renewWaits = "waits" // An app gets its answer first.
	renewPut   = "put"   // It is being installed. This AnyOwl ends on the way, and the page waits for the next one.

	RenewAdmin   = "admin"   // Windows asked for an administrator, and nobody agreed.
	RenewFailed  = "failed"  // It could not be installed, and the old one goes on.
	renewOdd     = "odd"     // What came is not what was published.
	renewOffline = "offline" // It could not be downloaded.
	RenewSame    = "same"    // Homebrew does not have it yet.
)

type renewer struct {
	mu  sync.Mutex
	now renewing
}

func (r *renewer) set(now renewing) {
	r.mu.Lock()
	r.now = now
	r.mu.Unlock()
}

func (r *renewer) get() renewing {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.now
}

// storeWaits is how long the Microsoft Store has before the page speaks of it: Microsoft looks at each version first, and Windows then brings
// it by itself.
const storeWaits = 7 * 24 * time.Hour

// LookForNewer asks whether there is a newer AnyOwl, and takes away what the last update left.
func (s *Server) LookForNewer(ctx context.Context) {
	if s.renews.get().Step == "" {
		_ = os.RemoveAll(s.Program.Place())
	}
	if s.k.Settings().NoFetch {
		return
	}
	if is, err := s.Program.Fetch(ctx); err == nil && is {
		s.d.Changed()
	}
}

// renewal is nil when there is nothing newer.
func (s *Server) renewal() *Renewal {
	n, is := s.Program.Newer()
	way := boot.Way()
	if !is || way == "" {
		return nil
	}
	if way == boot.ByStore {
		if made, err := time.Parse(time.DateOnly, n.Made); err != nil || time.Since(made) < storeWaits {
			return nil
		}
	}
	return &Renewal{Version: n.Version, New: n.New, Way: way, renewing: s.renews.get()}
}

// renewed is the version that the last update brought, until the person has seen that it runs.
func (s *Server) renewed() string {
	if r, _, ok := s.Program.Noted(); ok && r.To == keep.Version {
		return r.To
	}
	return ""
}

// renew is the press on "Update", or on "OK" once it is done or did not work.
func (s *Server) renew(w http.ResponseWriter, r *http.Request) {
	var in struct{ Seen bool }
	if err := read(w, r, 1<<10, &in); err != nil {
		bad(w, "request")
		return
	}
	if in.Seen {
		if s.renews.get().Step == "" {
			s.Program.Forget()
			s.renews.set(renewing{})
			s.d.Changed()
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	n, is := s.Program.Newer()
	way := boot.Way()
	if !is || way == "" || way == boot.ByAPT || way == boot.ByStore && boot.OpenStore() != nil {
		bad(w, "request")
		return
	}
	if way != boot.ByStore {
		s.renews.mu.Lock()
		doing := s.renews.now.Step != ""
		if !doing {
			s.renews.now = renewing{Step: renewGet}
		}
		s.renews.mu.Unlock()
		if !doing { // Pressed twice, it is still done once.
			s.d.Changed()
			go s.bring(way, n)
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) showRenewing(now renewing) {
	s.renews.set(now)
	s.d.Changed()
}

// bring downloads the newer version and has it installed.
func (s *Server) bring(way string, n update.News) {
	fail := func(code string) {
		_ = os.RemoveAll(s.Program.Place())
		s.Program.Forget()
		s.showRenewing(renewing{Code: code})
	}
	ctx, end := context.WithTimeout(context.Background(), 20*time.Minute)
	defer end()
	file := ""
	if way == boot.ByBrew { // It downloads by itself.
		if os.RemoveAll(s.Program.Place()) != nil || os.MkdirAll(s.Program.Place(), 0o700) != nil {
			fail(RenewFailed)
			return
		}
	} else {
		name := keep.Name + "-" + runtime.GOOS + "-" + runtime.GOARCH + ".tar.gz"
		if way == boot.ByMSI {
			name = map[string]string{"amd64": "AnyOwl-x64.msi", "arm64": "AnyOwl-arm64.msi"}[runtime.GOARCH]
		}
		var err error
		file, err = s.Program.Get(ctx, n, name, func(percent int) { s.showRenewing(renewing{Step: renewGet, Done: percent}) })
		if errors.Is(err, update.ErrOdd) {
			fail(renewOdd)
			return
		} else if err != nil {
			fail(renewOffline)
			return
		}
	}
	if way == boot.ByFile && unpack(file, n.Version) != nil {
		fail(RenewFailed)
		return
	}
	s.finish()
	s.showRenewing(renewing{Step: renewPut, Done: 100})
	if s.Program.Note(update.Renewed{To: n.Version}) != nil {
		fail(RenewFailed)
		return
	}
	time.Sleep(time.Second) // So long that the page has this step before AnyOwl ends.
	if way == boot.ByFile {
		if boot.Replace() != nil {
			fail(RenewFailed)
			return
		}
		s.Again()
		return
	}
	if s.hand(way, file, n.Version) != nil {
		fail(RenewFailed)
		return
	}
	s.FollowRenewal()
}

// hand leaves the rest to a copy of this program that lies elsewhere: Windows and Homebrew end this one and replace it. The copy sees to it
// that one of the two runs in the end, and writes down which. See renew in main.go.
func (s *Server) hand(way, file, version string) error {
	self, err := boot.Self()
	if err != nil {
		return err
	}
	b, err := os.ReadFile(self)
	if err != nil {
		return err
	}
	helper := filepath.Join(s.Program.Place(), keep.Name+"-update"+filepath.Ext(self))
	if err := os.WriteFile(helper, b, 0o700); err != nil {
		return err
	}
	return boot.Detach(helper, append([]string{"renew", way, self, version, file}, boot.Renew(file)...)...)
}

// FollowRenewal waits for what the copy writes down, as long as this version goes on.
func (s *Server) FollowRenewal() {
	for {
		r, ago, ok := s.Program.Noted()
		switch {
		case !ok || r.To == keep.Version:
			return
		case r.Code != "":
			s.showRenewing(renewing{Code: r.Code, Said: r.Said})
			return
		case ago > 15*time.Minute: // The computer was turned off in between, or the copy was ended.
			_ = s.Program.Note(update.Renewed{To: r.To, Code: RenewFailed})
		case s.renews.get().Step != renewPut:
			s.showRenewing(renewing{Step: renewPut, Done: 100})
		}
		time.Sleep(time.Second)
	}
}

// unpack puts the newer program beside this one, and sees that it starts and is the version that it should be.
func unpack(file, version string) error {
	at, err := boot.Beside()
	if err != nil {
		return err
	}
	if err = update.Unpack(file, at); err == nil {
		var out []byte
		if out, err = exec.Command(at, "version").Output(); err == nil && strings.TrimSpace(string(out)) != keep.Name+" "+version {
			err = errors.New("another version")
		}
	}
	if err != nil {
		_ = os.Remove(at)
	}
	return err
}

// finish lets answers come to their end, for a while.
func (s *Server) finish() {
	for i := range 120 {
		if len(s.d.Going()) == 0 {
			return
		}
		if i == 0 {
			s.showRenewing(renewing{Step: renewWaits, Done: 100})
		}
		time.Sleep(time.Second)
	}
}
