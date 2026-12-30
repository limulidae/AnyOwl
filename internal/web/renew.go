package web

import (
	"context"
	"errors"
	"fmt"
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
	By   string `json:"by,omitempty"`   // Which programs use the files of AnyOwl, where that was the reason.
	Code string `json:"code,omitempty"` // Why it did not work: see update.WhyNot.
	Done int    `json:"done"`           // How much of the download is here, in percent.
	Log  string `json:"log,omitempty"`  // Where everything that is known of a failure stands.
	Said string `json:"said,omitempty"` // The number that Windows gave for it.
	Step string `json:"step,omitempty"`
}

// The steps.
const (
	renewGet   = "get"   // It is being downloaded.
	renewWaits = "waits" // An app gets its answer first.
	renewPut   = "put"   // It is being installed. This AnyOwl ends on the way, and the page waits for the next one.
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
	s.fetchNews(ctx)
}

// fetchNews asks for the newest AnyOwl, and tells whether there is one that was not known.
func (s *Server) fetchNews(ctx context.Context) bool {
	is, err := s.Program.Fetch(ctx)
	now := "latest"
	if err != nil {
		now = "unknown"
	}
	s.mu.Lock()
	s.newest = now
	s.mu.Unlock()
	s.d.Changed()
	return is && err == nil
}

// isNewest tells whether this is the newest AnyOwl, as far as is known. One that somebody built from the code is not compared.
func (s *Server) isNewest() string {
	if _, newer := s.Program.Newer(); newer || !update.Numbered(keep.Version) {
		return ""
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.newest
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
	var in struct{ Seen, Log bool }
	if err := read(w, r, 1<<10, &in); err != nil {
		bad(w, "request")
		return
	}
	if in.Log {
		if boot.Show(s.Program.Log()) != nil {
			bad(w, "log")
			return
		}
		w.WriteHeader(http.StatusNoContent)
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
	fail := func(code string, err error) {
		_ = os.RemoveAll(s.Program.Place())
		s.Program.Forget()
		if boot.Full(err) {
			code = update.Full
		}
		s.Program.WriteLog(n.Version, code, fmt.Sprint(err))
		s.showRenewing(renewing{Code: code, Log: s.Program.Log()})
	}
	ctx, end := context.WithTimeout(context.Background(), 20*time.Minute)
	defer end()
	file := ""
	if way == boot.ByBrew { // It downloads by itself.
		if err := errors.Join(os.RemoveAll(s.Program.Place()), os.MkdirAll(s.Program.Place(), 0o700)); err != nil {
			fail(update.Failed, err)
			return
		}
	} else {
		name := keep.Name + "-" + runtime.GOOS + "-" + runtime.GOARCH + ".tar.gz"
		if way == boot.ByMSI {
			name = map[string]string{"amd64": "AnyOwl-x64.msi", "arm64": "AnyOwl-arm64.msi"}[runtime.GOARCH]
		}
		var err error
		if file, err = s.Program.Get(ctx, n, name, func(percent int) { s.showRenewing(renewing{Step: renewGet, Done: percent}) }); err != nil {
			code := update.Offline
			for e, c := range map[error]string{update.ErrOdd: update.Odd, update.ErrCut: update.Cut, update.ErrDisk: update.Failed} {
				if errors.Is(err, e) {
					code = c
				}
			}
			fail(code, err)
			return
		}
	}
	if way == boot.ByFile {
		if code, err := unpack(file, n.Version); err != nil {
			fail(code, err)
			return
		}
	}
	s.finish()
	s.showRenewing(renewing{Step: renewPut, Done: 100})
	if err := s.Program.Note(update.Renewed{To: n.Version}); err != nil {
		fail(update.Failed, err)
		return
	}
	time.Sleep(time.Second) // So long that the page has this step before AnyOwl ends.
	if way == boot.ByFile {
		if err := boot.Replace(); err != nil {
			fail(update.Failed, err)
			return
		}
		s.Again()
		return
	}
	if err := s.hand(way, file, n.Version); err != nil {
		fail(update.Failed, err)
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
		case !ok:
			s.Program.Forget() // Nothing is on its way, so nothing of a download that ended halfway is needed.
			return
		case r.To == keep.Version:
			return
		case r.Code != "":
			s.showRenewing(renewing{By: r.By, Code: r.Code, Log: s.Program.Log(), Said: r.Said})
			return
		case ago > 15*time.Minute: // The computer was turned off in between, or the copy was ended.
			s.Program.WriteLog(r.To, update.Failed, "It did not come to its end within 15 minutes.")
			_ = s.Program.Note(update.Renewed{To: r.To, Code: update.Failed})
		case s.renews.get().Step != renewPut:
			s.showRenewing(renewing{Step: renewPut, Done: 100})
		}
		time.Sleep(time.Second)
	}
}

// unpack puts the newer program beside this one, and sees that it starts and is the version that it should be.
func unpack(file, version string) (code string, err error) {
	at, err := boot.Beside()
	if err != nil {
		return update.Failed, err
	}
	if err = update.Unpack(file, at); err != nil {
		_ = os.Remove(at)
		return update.Failed, err
	}
	out, err := exec.Command(at, "version").CombinedOutput()
	if said := strings.TrimSpace(string(out)); err != nil || said != keep.Name+" "+version {
		_ = os.Remove(at)
		return update.Start, fmt.Errorf("it said %q: %v", said, err)
	}
	return "", nil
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
