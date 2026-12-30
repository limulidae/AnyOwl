package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/limulidae/AnyOwl/internal/keep"
)

// Newest is where the owner of a program says which version is the newest: at an address, or by the program itself.
type Newest struct {
	From    string   `json:"from,omitempty"` // "{channel}" is the person's.
	Run     []string `json:"run,omitempty"`  // Only looks. It installs nothing.
	At      string   `json:"at,omitempty"`   // Where in the JSON that comes. Without it the text is the version.
	Channel *Channel `json:"channel,omitempty"`
}

// Channel is which versions the person chose to get, in the program's own settings.
type Channel struct {
	Env   string            `json:"env"`   // Names the program's folder, where it is not the usual one.
	File  string            `json:"file"`  // In the person's home.
	At    string            `json:"at"`    // In that file.
	Names map[string]string `json:"names"` // What it says there, and what it is called at the address. "" is for one who chose nothing.
}

// The addresses at which npm and Homebrew say what they have.
var (
	npmAddress  = "https://registry.npmjs.org/-/package/%s/dist-tags"
	brewAddress = "https://formulae.brew.sh/api/%s/%s.json"
)

var (
	aVersion  = regexp.MustCompile(`\d+\.\d+(\.\d+)?(-[0-9A-Za-z.-]+)?`)
	brewed    = regexp.MustCompile(`(?i)/(caskroom|cellar)/([^/|]+)/`)
	ofPackage = regexp.MustCompile(`/node_modules/((?:@[^/|]+/)?[^/|.@][^/|]*)/`)
)

// ErrNowhere says that nobody is known who could say which version is the newest.
var ErrNowhere = errors.New("nobody says which version is the newest")

// Newest asks which version is the newest that the person would get by updating: from whom the program came, and by the person's choice of
// early or late versions. It only asks.
func (c *CLI) Newest(ctx context.Context, specs []Spec, set Set, now State) (string, error) {
	command, spec, by, where := c.came(specs, set, now)
	if command == nil || spec.Update == nil {
		return "", ErrNowhere
	}
	ctx, end := context.WithTimeout(ctx, 40*time.Second)
	defer end()
	n := spec.Update.Newest
	channel := ""
	if n != nil {
		channel = n.Channel.chosen(set)
	}
	switch by {
	case "WinGet":
		if spec.Update.WinGet == "" {
			break
		}
		winget := wingetAt()
		if winget == "" {
			return "", ErrNowhere
		}
		said, err := within(ctx, 30*time.Second, []string{winget}, os.Environ(), "search", "--id", spec.Update.WinGet, "--exact", "--source", "winget", "--disable-interactivity")
		if err != nil {
			return "", err
		}
		return afterID(said, spec.Update.WinGet)
	case "Homebrew":
		m := brewed.FindStringSubmatch(where)
		if m == nil {
			return "", ErrNowhere
		}
		if strings.EqualFold(m[1], "cellar") {
			return ask(ctx, fmt.Sprintf(brewAddress, "formula", url.PathEscape(m[2])), "versions.stable")
		}
		return ask(ctx, fmt.Sprintf(brewAddress, "cask", url.PathEscape(m[2])), "version")
	case "npm":
		if m := ofPackage.FindStringSubmatch(where); m != nil {
			from := fmt.Sprintf(npmAddress, m[1])
			if v, err := ask(ctx, from, channel); channel != "" && err == nil {
				return v, nil
			}
			return ask(ctx, from, "latest")
		}
	case "Scoop", "Chocolatey":
		return "", ErrNowhere
	}
	switch {
	case n == nil:
		return "", ErrNowhere
	case len(n.Run) > 0:
		said, err := within(ctx, 30*time.Second, command, c.environmentOf(spec, set, ""), n.Run...)
		if err != nil {
			return "", err
		}
		return version([]byte(said), n.At)
	}
	return ask(ctx, strings.ReplaceAll(n.From, "{channel}", channel), strings.ReplaceAll(n.At, "{channel}", channel))
}

// chosen is the name of the person's channel, as it is called at the address.
func (c *Channel) chosen(set Set) string {
	if c == nil {
		return ""
	}
	home, _ := os.UserHomeDir()
	file := filepath.Join(home, filepath.FromSlash(c.File))
	for _, own := range []string{os.Getenv(c.Env), set.Env[c.Env]} {
		if c.Env != "" && own != "" {
			file = filepath.Join(own, filepath.Base(file))
		}
	}
	var v any
	b, _ := os.ReadFile(file)
	_ = json.Unmarshal(b, &v)
	if name, ok := c.Names[words(at(v, c.At))]; ok {
		return name
	}
	return c.Names[""]
}

func ask(ctx context.Context, from, where string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", from, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", keep.Name)
	r, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer r.Body.Close()
	b, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
	if err != nil {
		return "", err
	}
	if r.StatusCode != 200 {
		return "", fmt.Errorf("%s answers %d", req.URL.Host, r.StatusCode)
	}
	return version(b, where)
}

// version takes the version out of what was said.
func version(b []byte, where string) (string, error) {
	said := strings.TrimSpace(string(b))
	if where != "" {
		var v any
		if json.Unmarshal(b, &v) != nil {
			return "", errors.New("the answer is no JSON")
		}
		said = words(at(v, where))
	}
	if v := aVersion.FindString(said); v != "" && len(said) < 100 {
		return v, nil
	}
	return "", errors.New("the answer names no version")
}

// afterID finds the version in WinGet's table, whose headings are in the person's language: it is the word after the id.
func afterID(said, id string) (string, error) {
	for _, line := range strings.Split(said, "\n") {
		w := strings.Fields(line)
		if i := slices.IndexFunc(w, func(s string) bool { return strings.EqualFold(s, id) }); i >= 0 && i+1 < len(w) && aVersion.MatchString(w[i+1]) {
			return w[i+1], nil
		}
	}
	return "", errors.New("WinGet does not know it")
}

// Later tells whether version a comes after b. One that is still being tried, as 1.0.130-18 is, comes before the 1.0.130 it will be.
func Later(a, b string) bool {
	x, early, _ := strings.Cut(a, "-")
	y, was, _ := strings.Cut(b, "-")
	if d := Compare(x, y); d != 0 {
		return d > 0
	}
	if early == "" || was == "" {
		return early == "" && was != ""
	}
	p, q := digits.FindAllString(early, -1), digits.FindAllString(was, -1)
	for i := range min(len(p), len(q)) {
		m, _ := strconv.Atoi(p[i])
		n, _ := strconv.Atoi(q[i])
		if m != n {
			return m > n
		}
	}
	return len(p) > len(q)
}

var digits = regexp.MustCompile(`\d+`)
