// Package apps installs an app that somebody offers in a repository on GitHub: spec/apps.md says how. Apart from the two sample
// apps that come with AnyOwl, it keeps no list of apps and recommends none: the person enters the address. Nothing of what comes
// from there runs before they open it.
package apps

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/limulidae/AnyOwl/internal/keep"
)

// Where GitHub says what a repository has, where it gives a file of it, and where it gives a file of a release.
var (
	apiAt     = "https://api.github.com/repos/"
	fileAt    = "https://raw.githubusercontent.com/"
	releaseAt = "https://github.com/"
)

// Trouble is why it does not go on. Each code has its words on the page.
type Trouble struct {
	Code string
	Err  error
}

func (t *Trouble) Error() string { return t.Code + ": " + fmt.Sprint(t.Err) }
func (t *Trouble) Unwrap() error { return t.Err }

const (
	NoAddress = "address" // It is no address of a repository on GitHub.
	NoRepo    = "repo"    // There is none, or it is not public, or it has no release.
	NoList    = "list"    // It has no anyowl.json, so it offers no app.
	BadList   = "bad"     // The list is not right, or names a file that is not there.
	Busy      = "busy"    // GitHub answers only so many questions in an hour.
	Offline   = "offline"
	Changed   = "changed" // The file is not the one that GitHub knows.
	Disk      = "disk"
	Open      = "open"  // The app runs, so its files cannot be taken away.
	Moved     = "moved" // The person put it somewhere else, or deleted it.
)

func fail(code string, err error) error { return &Trouble{code, err} }

// Offer is one app in the list of a repository.
type Offer struct {
	Name  string `json:"name"`
	About string `json:"about"`
	File  string `json:"file,omitempty"` // Empty when there is none for this computer.
	Size  int64  `json:"size,omitempty"`
	Have  string `json:"have,omitempty"` // The tag of the one that is installed.
	sum   string
}

// List is what a repository offers.
type List struct {
	Repo string  `json:"repo"` // "owner/name"
	Tag  string  `json:"tag"`
	Page string  `json:"page"` // The release, for looking at.
	Apps []Offer `json:"apps"`
}

// Installed is an app that AnyOwl put on this computer.
type Installed struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	About string `json:"about"`
	Repo  string `json:"repo"`
	Tag   string `json:"tag"`
	Open  string `json:"open"` // What is opened, in the app's folder.
	// Menu is what the system shows among the person's programs, so that they find the app without AnyOwl: an entry that opens it, or on a
	// Mac the app itself, which has to be where the others are.
	Menu string `json:"menu,omitempty"`
}

// Store is the folder with the installed apps: each in one of its own.
type Store struct{ Dir string }

var part = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,99}$`)

// repo takes the owner and the name out of what the person entered: the address of any page of the repository.
func repo(address string) (string, error) {
	address = strings.TrimSpace(address)
	if !strings.Contains(address, "://") {
		address = "https://" + address
	}
	u, err := url.Parse(address)
	if err != nil || u.Scheme != "https" && u.Scheme != "http" || !strings.EqualFold(strings.TrimPrefix(strings.ToLower(u.Host), "www."), "github.com") {
		return "", fail(NoAddress, err)
	}
	p := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(p) < 2 {
		return "", fail(NoAddress, nil)
	}
	p[1] = strings.TrimSuffix(p[1], ".git")
	if !part.MatchString(p[0]) || !part.MatchString(p[1]) {
		return "", fail(NoAddress, nil)
	}
	return p[0] + "/" + p[1], nil
}

var client = &http.Client{CheckRedirect: func(r *http.Request, via []*http.Request) error {
	h := r.URL.Hostname()
	if len(via) > 5 || via[0].URL.Scheme == "https" && (r.URL.Scheme != "https" || h != "github.com" && h != "api.github.com" && !strings.HasSuffix(h, ".githubusercontent.com")) {
		return errors.New("it leads away from GitHub")
	}
	return nil
}}

func get(ctx context.Context, at string) (*http.Response, error) {
	r, err := http.NewRequestWithContext(ctx, "GET", at, nil)
	if err != nil {
		return nil, fail(NoAddress, err)
	}
	r.Header.Set("User-Agent", keep.Name+"/"+keep.Version)
	got, err := client.Do(r)
	if err != nil {
		return nil, fail(Offline, err)
	}
	switch got.StatusCode {
	case http.StatusOK:
		return got, nil
	case http.StatusForbidden, http.StatusTooManyRequests:
		err = fail(Busy, errors.New(got.Status))
	case http.StatusNotFound:
		err = fail(NoRepo, errors.New(got.Status))
	default:
		err = fail(Offline, errors.New(got.Status))
	}
	got.Body.Close()
	return nil, err
}

func read(ctx context.Context, at string, most int64, into any) error {
	got, err := get(ctx, at)
	if err != nil {
		return err
	}
	defer got.Body.Close()
	b, err := io.ReadAll(io.LimitReader(got.Body, most+1))
	if err != nil {
		return fail(Offline, err)
	}
	if int64(len(b)) > most {
		return fail(BadList, errors.New("it is too long"))
	}
	if err := json.Unmarshal(b, into); err != nil {
		return fail(BadList, err)
	}
	return nil
}

// the biggest file that is taken.
const biggest = 1 << 30

// Look reads what a repository offers for this computer. It downloads no app.
func (s Store) Look(ctx context.Context, address string) (List, error) {
	name, err := repo(address)
	if err != nil {
		return List{}, err
	}
	ctx, end := context.WithTimeout(ctx, 30*time.Second)
	defer end()
	var release struct {
		Tag    string `json:"tag_name"`
		Assets []struct {
			Name   string
			Size   int64
			Digest string
		}
	}
	if err := read(ctx, apiAt+name+"/releases/latest", 8<<20, &release); err != nil {
		return List{}, err
	}
	if release.Tag == "" || len(release.Tag) > 200 {
		return List{}, fail(NoRepo, nil)
	}
	var list struct {
		Apps []struct {
			Name, About string
			Files       map[string]string
		}
	}
	if err := read(ctx, fileAt+name+"/"+escape(release.Tag)+"/anyowl.json", 256<<10, &list); err != nil {
		if t := (*Trouble)(nil); errors.As(err, &t) && t.Code == NoRepo {
			err = fail(NoList, err)
		}
		return List{}, err
	}
	out := List{Repo: name, Tag: release.Tag, Page: "https://github.com/" + name + "/releases/tag/" + escape(release.Tag), Apps: []Offer{}}
	if len(list.Apps) == 0 || len(list.Apps) > 50 {
		return List{}, fail(BadList, errors.New("it names no app, or more than 50"))
	}
	here := s.All()
	for _, a := range list.Apps {
		o := Offer{Name: line(a.Name), About: line(a.About)}
		if n := len([]rune(o.Name)); n == 0 || n > 40 || len([]rune(o.About)) > 80 {
			return List{}, fail(BadList, fmt.Errorf("the name %q or what it says about it is empty or too long", o.Name))
		}
		if slices.ContainsFunc(out.Apps, func(b Offer) bool { return id(name, b.Name) == id(name, o.Name) }) {
			return List{}, fail(BadList, fmt.Errorf("two apps are called %q", o.Name))
		}
		if o.File = fits(a.Files, runtime.GOOS, runtime.GOARCH); o.File != "" {
			i := slices.IndexFunc(release.Assets, func(f struct {
				Name   string
				Size   int64
				Digest string
			}) bool {
				return f.Name == o.File
			})
			if i < 0 || filepath.Base(o.File) != o.File || !kind(o.File) {
				return List{}, fail(BadList, fmt.Errorf("the release has no file %q that can be used here", o.File))
			}
			f := release.Assets[i]
			sum, ok := strings.CutPrefix(f.Digest, "sha256:")
			if !ok || len(sum) != 64 || f.Size <= 0 || f.Size > biggest {
				return List{}, fail(BadList, fmt.Errorf("GitHub does not say what %q is known by", o.File))
			}
			o.Size, o.sum = f.Size, strings.ToLower(sum)
		}
		if j := slices.IndexFunc(here, func(h Installed) bool { return h.ID == id(name, o.Name) }); j >= 0 {
			o.Have = here[j].Tag
		}
		out.Apps = append(out.Apps, o)
	}
	return out, nil
}

func escape(tag string) string {
	p := strings.Split(tag, "/")
	for i := range p {
		p[i] = url.PathEscape(p[i])
	}
	return strings.Join(p, "/")
}

// line is somebody else's text on one line, without anything that is not seen.
func line(s string) string {
	return strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return ' '
		}
		return r
	}, s)), " ")
}

// fits is the file for a computer.
func fits(files map[string]string, system, processor string) string {
	name := map[string]string{"windows": "windows", "darwin": "mac", "linux": "linux"}[system]
	p := map[string]string{"amd64": "x64", "arm64": "arm64"}[processor]
	if name == "" || p == "" {
		return ""
	}
	for _, k := range []string{name + "-" + p, name} {
		if files[k] != "" {
			return files[k]
		}
	}
	if system == "windows" {
		return files["windows-x64"]
	}
	return ""
}

// kind tells whether this computer can use a file by what its name ends with.
func kind(file string) bool {
	low := strings.ToLower(file)
	switch runtime.GOOS {
	case "windows":
		return strings.HasSuffix(low, ".exe")
	case "darwin":
		return strings.HasSuffix(low, ".zip")
	}
	for _, not := range []string{".deb", ".rpm", ".zip", ".sh", ".exe"} {
		if strings.HasSuffix(low, not) {
			return false
		}
	}
	return true
}

// id is the folder of an app. The same app of the same repository has the same, in every version.
func id(repo, name string) string {
	sum := sha256.Sum256([]byte(strings.ToLower(repo) + "\n" + name))
	plain := strings.Trim(regexp.MustCompile(`[^a-z0-9]+`).ReplaceAllString(strings.ToLower(name), "-"), "-")
	return strings.Trim(plain+"-"+hex.EncodeToString(sum[:5]), "-")
}

// All are the installed apps, by name.
func (s Store) All() []Installed {
	out := []Installed{}
	found, _ := filepath.Glob(filepath.Join(s.Dir, "*", "app.json"))
	for _, f := range found {
		var a Installed
		if b, err := os.ReadFile(f); err == nil && json.Unmarshal(b, &a) == nil && a.ID == filepath.Base(filepath.Dir(f)) && filepath.IsLocal(a.Open) {
			out = append(out, a)
		}
	}
	slices.SortFunc(out, func(a, b Installed) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	return out
}

// Install downloads one app of a list, and puts it in its place once it is known to be the right file. far hears how far it is, in percent.
func (s Store) Install(ctx context.Context, l List, o Offer, far func(int)) (Installed, error) {
	a := Installed{ID: id(l.Repo, o.Name), Name: o.Name, About: o.About, Repo: l.Repo, Tag: l.Tag}
	if o.File == "" || o.sum == "" {
		return a, fail(BadList, errors.New("there is no file for this computer"))
	}
	if err := os.MkdirAll(s.Dir, 0o700); err != nil {
		return a, fail(Disk, err)
	}
	room, err := os.MkdirTemp(s.Dir, ".new-")
	if err != nil {
		return a, fail(Disk, err)
	}
	defer os.RemoveAll(room)
	from := releaseAt + l.Repo + "/releases/download/" + escape(l.Tag) + "/" + url.PathEscape(o.File)
	file := filepath.Join(room, o.File)
	if err := download(ctx, from, file, o, far); err != nil {
		return a, err
	}
	// The system knows then that it came from the internet, and looks at it before it runs, as at every download.
	if err := foreign(file, from); err != nil {
		return a, fail(Disk, err)
	}
	put := filepath.Join(room, "app")
	if err := os.Mkdir(put, 0o700); err != nil {
		return a, fail(Disk, err)
	}
	if a.Open, err = unpack(file, put, from); err != nil {
		return a, err
	}
	if err := a.write(put); err != nil {
		return a, fail(Disk, err)
	}
	had, _ := s.one(a.ID)
	to, was := filepath.Join(s.Dir, a.ID), filepath.Join(room, "was")
	if err := os.Rename(to, was); err != nil && !errors.Is(err, os.ErrNotExist) {
		return a, fail(Open, err)
	}
	if err := os.Rename(put, to); err != nil {
		_ = os.Rename(was, to)
		return a, fail(Disk, err)
	}
	if had.Menu != "" {
		_ = os.RemoveAll(had.Menu)
	}
	return s.enter(a), nil
}

func (a Installed) write(folder string) error {
	b, _ := json.Marshal(a)
	return keep.WriteFile(filepath.Join(folder, "app.json"), b)
}

// enter puts an app among the person's programs. Where that does not work, it is opened on the page as before.
func (s Store) enter(a Installed) Installed {
	at, err := enter(a, filepath.Join(s.Dir, a.ID))
	if err != nil {
		return a
	}
	if a.Menu = at; a.write(filepath.Join(s.Dir, a.ID)) != nil {
		leave(a, filepath.Join(s.Dir, a.ID))
		a.Menu = ""
	}
	return a
}

// file is what an app is called where files are listed.
func (a Installed) file() string {
	return strings.TrimRight(strings.TrimSpace(strings.Map(func(r rune) rune {
		if strings.ContainsRune(`<>:"/\|?*`, r) {
			return '-'
		}
		return r
	}, a.Name)), ". ")
}

// free is the first of these names that nothing has yet: no other program loses its place.
func free(folder, name, end string) string {
	for _, more := range []string{"", " (AnyOwl)", " (AnyOwl 2)", " (AnyOwl 3)"} {
		if at := filepath.Join(folder, name+more+end); !there(at) {
			return at
		}
	}
	return ""
}

func there(at string) bool {
	_, err := os.Lstat(at)
	return err == nil
}

func download(ctx context.Context, from, to string, o Offer, far func(int)) error {
	got, err := get(ctx, from)
	if err != nil {
		return err
	}
	defer got.Body.Close()
	f, err := os.OpenFile(to, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return fail(Disk, err)
	}
	sum, n, last := sha256.New(), int64(0), 0
	b := make([]byte, 64<<10)
	for err == nil {
		var k int
		k, err = got.Body.Read(b)
		if n += int64(k); n > o.Size {
			break
		}
		sum.Write(b[:k])
		if _, e := f.Write(b[:k]); e != nil {
			f.Close()
			return fail(Disk, e)
		}
		if p := int(n * 100 / o.Size); p != last {
			last = p
			far(p)
		}
	}
	if e := f.Close(); e != nil {
		return fail(Disk, e)
	}
	if err != nil && err != io.EOF || n < o.Size {
		return fail(Offline, errors.Join(errors.New("the download ended before its end"), err))
	}
	if n != o.Size || hex.EncodeToString(sum.Sum(nil)) != o.sum {
		return fail(Changed, errors.New("the file is not the one that GitHub knows"))
	}
	return nil
}

func (s Store) one(id string) (Installed, bool) {
	all := s.All()
	i := slices.IndexFunc(all, func(a Installed) bool { return a.ID == id })
	if i < 0 {
		return Installed{}, false
	}
	return all[i], true
}

// Start opens an app as the person would.
func (s Store) Start(id string) error {
	a, ok := s.one(id)
	if !ok {
		return os.ErrNotExist
	}
	at := a.program(filepath.Join(s.Dir, a.ID))
	if !there(at) {
		return fail(Moved, os.ErrNotExist)
	}
	return open(at)
}

// Running are the apps whose program runs now, by their id.
func (s Store) Running() map[string]bool {
	all, out := s.All(), map[string]bool{}
	if len(all) == 0 {
		return out
	}
	dir, err := filepath.EvalSymlinks(s.Dir)
	if err != nil {
		dir = s.Dir
	}
	runs := programs(all)
	for _, a := range all {
		if slices.ContainsFunc(runs, func(at string) bool {
			return a.is(filepath.Join(s.Dir, a.ID), at) || a.is(filepath.Join(dir, a.ID), at)
		}) {
			out[a.ID] = true
		}
	}
	return out
}

// Remove takes an app away, with its whole folder. It gives the app that is gone.
func (s Store) Remove(id string) (Installed, error) {
	a, ok := s.one(id)
	if !ok {
		return a, os.ErrNotExist
	}
	at := filepath.Join(s.Dir, a.ID)
	// Moved first: Windows does not let go of a program that runs, and then nothing of it is to be missing.
	room, err := os.MkdirTemp(s.Dir, ".old-")
	if err != nil {
		return a, fail(Disk, err)
	}
	if err := os.Rename(at, filepath.Join(room, "app")); err != nil {
		_ = os.Remove(room)
		return a, fail(Open, err)
	}
	if a.Menu != "" {
		_ = os.RemoveAll(a.Menu)
	}
	if err := os.RemoveAll(room); err != nil {
		if _, e := os.Stat(filepath.Join(room, "app", "app.json")); e == nil && os.Rename(filepath.Join(room, "app"), at) == nil {
			s.enter(a)
			return a, fail(Open, err)
		}
		go func() { // Windows may still look at a program that has just ended.
			for range 60 {
				time.Sleep(2 * time.Second)
				if os.RemoveAll(room) == nil {
					return
				}
			}
		}()
	}
	return a, nil
}

// Clear takes everything of all apps out of the person's programs, when AnyOwl goes with all that it brought.
func (s Store) Clear() {
	for _, a := range s.All() {
		if a.Menu != "" {
			_ = os.RemoveAll(a.Menu)
		}
	}
}

// Tidy takes away what an installation left that was cut off, and puts an app among the person's programs that an older AnyOwl installed.
func (s Store) Tidy() {
	for _, like := range []string{".new-*", ".old-*"} {
		found, _ := filepath.Glob(filepath.Join(s.Dir, like))
		for _, f := range found {
			_ = os.RemoveAll(f)
		}
	}
	for _, a := range s.All() {
		if a.Menu == "" {
			s.enter(a)
		}
	}
}
