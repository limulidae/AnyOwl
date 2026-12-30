package update

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/limulidae/AnyOwl/internal/keep"
)

// Where the note on the newest version is, and where the files of a version are.
var (
	NewsFrom  = "https://github.com/limulidae/AnyOwl/releases/latest/download/news.json"
	FilesFrom = "https://github.com/limulidae/AnyOwl/releases/download/v"
)

// News is what every release says about itself: what is new, and by what its files are known.
type News struct {
	Version string            `json:"version"`
	Made    string            `json:"made"`
	New     map[string]string `json:"new"` // One line, by language.
	Files   map[string]File   `json:"files"`
}

type File struct {
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
}

type signedNews struct {
	News      string `json:"news"`
	Signature string `json:"signature"`
}

// The key also signs adapters. By this neither can be passed off as the other.
const newsMark = "AnyOwl release\n"

func SignNews(n News, key ed25519.PrivateKey) ([]byte, error) {
	raw, err := json.Marshal(n)
	if err != nil {
		return nil, err
	}
	return json.Marshal(signedNews{base64.StdEncoding.EncodeToString(raw), base64.StdEncoding.EncodeToString(ed25519.Sign(key, append([]byte(newsMark), raw...)))})
}

// OpenNews checks what came.
func OpenNews(b []byte) (News, error) {
	var s signedNews
	var n News
	key, err := base64.StdEncoding.DecodeString(PublicKey)
	if err != nil || len(key) != ed25519.PublicKeySize {
		return n, errors.New("this AnyOwl does not look for newer versions")
	}
	if err := json.Unmarshal(b, &s); err != nil {
		return n, errors.New("what came is not a note on a version")
	}
	raw, err := base64.StdEncoding.DecodeString(s.News)
	signature, err2 := base64.StdEncoding.DecodeString(s.Signature)
	if err != nil || err2 != nil || !ed25519.Verify(key, append([]byte(newsMark), raw...), signature) {
		return n, errors.New("the signature is not right")
	}
	if err := json.Unmarshal(raw, &n); err != nil {
		return n, err
	}
	if numbers(n.Version) == nil {
		return n, errors.New("the note names no version")
	}
	return n, nil
}

var versions = regexp.MustCompile(`^(\d{1,6})\.(\d{1,6})\.(\d{1,6})(?:-try-(\d{1,9})-[0-9a-f]+)?$`)

// numbers are those by which versions are put in order. One that was made to try out comes before the one that it is named after.
func numbers(version string) []int {
	m := versions.FindStringSubmatch(version)
	if m == nil {
		return nil
	}
	out := []int{0, 0, 0, 1 << 40}
	for i, s := range m[1:] {
		if s != "" {
			out[i], _ = strconv.Atoi(s)
		}
	}
	return out
}

// Numbered tells whether a version can be compared with others.
func Numbered(version string) bool { return numbers(version) != nil }

// After tells whether version a is newer than b. What somebody built without a number is never too old.
func After(a, b string) bool {
	x, y := numbers(a), numbers(b)
	for i := range min(len(x), len(y)) {
		if x[i] != y[i] {
			return x[i] > y[i]
		}
	}
	return false
}

// Program is AnyOwl itself.
type Program struct{ Dir string }

func (p Program) path() string { return filepath.Join(p.Dir, "news.json") }

// Place is where a newer version is put until it is installed. Only this person can write there.
func (p Program) Place() string { return filepath.Join(p.Dir, "update") }

// Newer gives the note on a version that is newer than this one, if one was found.
func (p Program) Newer() (News, bool) {
	b, err := os.ReadFile(p.path())
	if err != nil {
		return News{}, false
	}
	n, err := OpenNews(b)
	return n, err == nil && After(n.Version, keep.Version)
}

// Fetch looks for a newer version, and says whether it found one that was not known yet. It installs nothing.
func (p Program) Fetch(ctx context.Context) (bool, error) {
	if PublicKey == "" || numbers(keep.Version) == nil {
		return false, nil
	}
	ctx, end := context.WithTimeout(ctx, 30*time.Second)
	defer end()
	got, err := get(ctx, NewsFrom)
	if err != nil {
		return false, err
	}
	defer got.Body.Close()
	if got.StatusCode == http.StatusNotFound {
		return false, nil // Versions before this one had no note.
	}
	if got.StatusCode != http.StatusOK {
		return false, fmt.Errorf("the server answered %d", got.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(got.Body, 1<<20))
	if err != nil {
		return false, err
	}
	n, err := OpenNews(b)
	if err != nil {
		return false, err
	}
	known, is := p.Newer()
	if !After(n.Version, keep.Version) || is && !After(n.Version, known.Version) {
		return false, nil
	}
	return true, keep.WriteFile(p.path(), b)
}

func get(ctx context.Context, from string) (*http.Response, error) {
	r, err := http.NewRequestWithContext(ctx, "GET", from, nil)
	if err != nil {
		return nil, err
	}
	r.Header.Set("User-Agent", keep.Name+"/"+keep.Version)
	return http.DefaultClient.Do(r)
}

var (
	// ErrOdd says that what came is not what the signed note says.
	ErrOdd = errors.New("the file is not the one that was published")
	// ErrCut says that not all of it came.
	ErrCut = errors.New("the download ended before its end")
	// ErrDisk says that it could not be written here.
	ErrDisk = errors.New("the file could not be written")
)

// Get downloads a file of a version, and gives the way to it once it is known to be the right one.
func (p Program) Get(ctx context.Context, n News, name string, far func(percent int)) (string, error) {
	want, ok := n.Files[name]
	if !ok || want.Size <= 0 || filepath.Base(name) != name {
		return "", ErrOdd
	}
	if err := os.RemoveAll(p.Place()); err != nil {
		return "", err
	}
	if err := os.MkdirAll(p.Place(), 0o700); err != nil {
		return "", err
	}
	got, err := get(ctx, FilesFrom+n.Version+"/"+name)
	if err != nil {
		return "", err
	}
	defer got.Body.Close()
	if got.StatusCode != http.StatusOK {
		return "", fmt.Errorf("the server answered %d", got.StatusCode)
	}
	at := filepath.Join(p.Place(), name)
	f, err := os.OpenFile(at, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return "", err
	}
	sum := sha256.New()
	count := &counter{all: want.Size, far: far}
	disk := &written{to: f}
	_, err = io.Copy(io.MultiWriter(disk, sum, count), io.LimitReader(got.Body, want.Size+1))
	if e := f.Close(); disk.err == nil {
		disk.err = e
	}
	switch {
	case disk.err != nil:
		err = fmt.Errorf("%w: %w", ErrDisk, disk.err)
	case count.n < want.Size:
		err = errors.Join(ErrCut, err)
	case err == nil && (count.n != want.Size || hex.EncodeToString(sum.Sum(nil)) != want.SHA256):
		err = ErrOdd
	}
	if err != nil {
		_ = os.Remove(at)
		return "", err
	}
	return at, nil
}

// written remembers whether it was the disk that failed, and not the line.
type written struct {
	to  io.Writer
	err error
}

func (w *written) Write(b []byte) (int, error) {
	n, err := w.to.Write(b)
	w.err = err
	return n, err
}

type counter struct {
	n, all int64
	last   int
	far    func(int)
}

func (c *counter) Write(b []byte) (int, error) {
	c.n += int64(len(b))
	if p := int(c.n * 100 / c.all); p >= c.last+5 && p <= 100 {
		c.last = p
		c.far(p)
	}
	return len(b), nil
}

// Unpack takes the program out of a .tar.gz, and puts it where it is told.
func Unpack(from, to string) error {
	f, err := os.Open(from)
	if err != nil {
		return err
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	for t := tar.NewReader(z); ; {
		h, err := t.Next()
		if err != nil {
			return errors.New("the program is not in the file")
		}
		if h.Name != keep.Name || h.Typeflag != tar.TypeReg {
			continue
		}
		_ = os.Remove(to)
		out, err := os.OpenFile(to, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o755)
		if err != nil {
			return err
		}
		_, err = io.Copy(out, t)
		return errors.Join(err, out.Close())
	}
}

// Renewed is what became of the last update. The next AnyOwl reads it, or this one if there is none.
type Renewed struct {
	To   string `json:"to"`
	Code string `json:"code,omitempty"` // Why it did not work. Empty: it is still going on, or it worked.
	By   string `json:"by,omitempty"`   // Which programs use the files of AnyOwl, where that was the reason.
	Said string `json:"said,omitempty"` // The number that Windows gave for it.
}

func (p Program) renewed() string { return filepath.Join(p.Dir, "renewed.json") }

func (p Program) Note(r Renewed) error {
	b, _ := json.Marshal(r)
	return keep.WriteFile(p.renewed(), b)
}

// Noted gives it, and how long ago it was written. Without an update there is none.
func (p Program) Noted() (r Renewed, ago time.Duration, ok bool) {
	i, err := os.Stat(p.renewed())
	if err != nil {
		return r, 0, false
	}
	b, err := os.ReadFile(p.renewed())
	ok = err == nil && json.Unmarshal(b, &r) == nil
	return r, time.Since(i.ModTime()), ok
}

// Log is where everything that is known of a failure is kept, for whoever wants to read it. It stays on this computer.
func (p Program) Log() string { return filepath.Join(p.Dir, "update.log") }

func (p Program) WriteLog(to, code string, wrote ...string) {
	text := fmt.Sprintf("%s\nFrom AnyOwl %s to %s: %s\n%s\n", time.Now().Format(time.DateTime), keep.Version, to, code, strings.Join(wrote, "\n"))
	_ = keep.WriteFile(p.Log(), []byte(text))
}

// Forget is for when an update is over: the note goes, and what was downloaded for it.
func (p Program) Forget() {
	_ = os.Remove(p.renewed())
	_ = os.RemoveAll(p.Place())
}
