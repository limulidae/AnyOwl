// Package debuglog is the record the person can hand to whoever helps them when something does not work: how a line
// was built, what was said over it in kind and size, and how an AI's program was started and ended. It holds no
// question and no answer, and no token, key, pairing code or ticket: those are taken out before anything is
// written, and again when the record is given out.
package debuglog

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	// Name is the file in the person's folder. Older ones are Name.1 and Name.2.
	Name = "debug.log"
	// Most is how large one file grows, and Files how many there are, the one being written among them.
	Most  = 5 << 20
	Files = 3
)

// Logger writes one line of JSON for each thing that happened. It is safe to use from everywhere at once, and a
// nil one writes nothing.
type Logger struct {
	dir    string
	most   int64
	files  int
	mu     sync.Mutex
	file   *os.File
	size   int64
	closed bool
}

// Open makes ready in dir, which is there already, starting from an empty record: what is copied out is
// always this run's, never an older one's. Nothing is written until the first line.
func Open(dir string) *Logger {
	l := &Logger{dir: dir, most: Most, files: Files}
	for i := 0; i < l.files; i++ {
		_ = os.Remove(l.name(i))
	}
	return l
}

// Path is where the newest part of the record is.
func (l *Logger) Path() string {
	if l == nil {
		return ""
	}
	return filepath.Join(l.dir, Name)
}

// Size is how much record there is, all files together.
func (l *Logger) Size() int64 {
	if l == nil {
		return 0
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	var n int64
	for i := 0; i < l.files; i++ {
		if s, err := os.Stat(l.name(i)); err == nil {
			n += s.Size()
		}
	}
	return n
}

func (l *Logger) name(i int) string {
	if i == 0 {
		return filepath.Join(l.dir, Name)
	}
	return filepath.Join(l.dir, fmt.Sprintf("%s.%d", Name, i))
}

// Log writes one line: when, what kind of thing, and the pairs that say more. A value that is a secret under its
// name, or that looks like one, is never written as it stands.
func (l *Logger) Log(kind string, pairs ...any) {
	if l == nil {
		return
	}
	line := map[string]any{"at": time.Now().Format(time.RFC3339Nano), "kind": kind}
	for i := 0; i+1 < len(pairs); i += 2 {
		name, _ := pairs[i].(string)
		// at and kind are the line's own: a pair under either name would silently rename the line.
		if name == "" || name == "at" || name == "kind" || pairs[i+1] == nil {
			continue
		}
		line[name] = clean(name, pairs[i+1])
	}
	b, err := json.Marshal(line)
	if err != nil {
		return
	}
	b = append(b, '\n')
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		return
	}
	if l.file == nil {
		f, err := os.OpenFile(l.name(0), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
		if err != nil {
			return
		}
		l.file = f
		if s, err := f.Stat(); err == nil {
			l.size = s.Size()
		}
	}
	if l.size > 0 && l.size+int64(len(b)) > l.most {
		l.turn()
	}
	if l.file == nil {
		return
	}
	if n, err := l.file.Write(b); err == nil {
		l.size += int64(n)
	}
}

// turn puts the file that is full aside and starts a new one. The oldest goes.
func (l *Logger) turn() {
	_ = l.file.Close()
	l.file = nil
	l.size = 0
	for i := l.files - 1; i >= 1; i-- {
		_ = os.Remove(l.name(i))
		if i > 1 {
			_ = os.Rename(l.name(i-1), l.name(i))
		}
	}
	if l.files > 1 {
		_ = os.Rename(l.name(0), l.name(1))
	} else {
		_ = os.Remove(l.name(0))
	}
	f, err := os.OpenFile(l.name(0), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err == nil {
		l.file = f
	}
}

// Close lets go of the file, for good: what is logged after it is not written.
func (l *Logger) Close() {
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.closed = true
	if l.file != nil {
		_ = l.file.Close()
		l.file = nil
	}
}

// Export is the whole record, the oldest first, with a head that says what it is and what is not in it. Every
// line is cleaned once more on the way out.
func (l *Logger) Export(head string) []byte {
	if l == nil {
		return []byte(head)
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.file != nil {
		_ = l.file.Sync()
	}
	var b strings.Builder
	b.WriteString(head)
	for i := l.files - 1; i >= 0; i-- {
		raw, err := os.ReadFile(l.name(i))
		if err != nil {
			continue
		}
		for _, line := range strings.SplitAfter(string(raw), "\n") {
			if line != "" {
				b.WriteString(Redact(line))
			}
		}
	}
	return []byte(b.String())
}

// clean takes the secrets out of one value, by the name it goes under and by what it looks like.
func clean(name string, v any) any {
	if secretName(name) {
		return "[hidden]"
	}
	switch x := v.(type) {
	case string:
		return Redact(x)
	case []string:
		out := make([]string, len(x))
		for i, s := range x {
			out[i] = Redact(s)
		}
		return out
	case map[string]any:
		out := make(map[string]any, len(x))
		for n, one := range x {
			out[n] = clean(n, one)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, one := range x {
			out[i] = clean("", one)
		}
		return out
	case error:
		return Redact(x.Error())
	default:
		return v
	}
}

// secretName tells whether a name is one a secret goes under. "code" alone is not: an error code is the most
// useful thing in the record. The pairing code is never logged under any name.
func secretName(name string) bool {
	n := strings.ToLower(name)
	for _, word := range []string{"token", "secret", "password", "passwd", "ticket", "authorization", "credential", "api_key", "apikey", "api-key", "pairing", "pair_code", "relay_password"} {
		if strings.Contains(n, word) {
			return true
		}
	}
	return n == "key" || strings.HasSuffix(n, "_key") || strings.HasSuffix(n, "key") && len(n) > 3 && !strings.HasSuffix(n, "monkey")
}

var (
	// Authorization: Bearer …, and a bare Bearer … after it.
	bearer = regexp.MustCompile(`(?i)\b(bearer|basic)\s+[A-Za-z0-9._~+/=-]{8,}`)
	// name=value and "name": "value" and name: value, for the names secrets go under.
	named = regexp.MustCompile(`(?i)(["']?(?:[a-z0-9_-]*(?:token|secret|password|passwd|ticket|authorization|credential|api[_-]?key|pairing[_-]?code|pair[_-]?code)[a-z0-9_-]*)["']?\s*[:=]\s*["']?)([^\s"',}\]]+)`)
	// A secret in an address: ?token=…&… or #code=… after a meeting point.
	inURL = regexp.MustCompile(`(?i)([?&#](?:token|secret|password|ticket|code|key|api[_-]?key)=)([^&\s"']+)`)
	// What tokens look like, wherever they stand.
	// A password in an address: https://name:password@host.
	userinfo = regexp.MustCompile(`(://[^/\s:@]+:)[^/\s@]+@`)
	shapes   = regexp.MustCompile(`\b(?:owl_[A-Za-z0-9_-]{8,}|sk-[A-Za-z0-9_-]{8,}|gh[pousr]_[A-Za-z0-9]{8,}|github_pat_[A-Za-z0-9_]{8,}|AKIA[0-9A-Z]{16}|xox[baprs]-[A-Za-z0-9-]{8,}|AIza[0-9A-Za-z_-]{10,}|eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{5,})`)
)

// Redact takes secrets out of a piece of text, leaving the rest as it was.
func Redact(s string) string {
	s = bearer.ReplaceAllString(s, "$1 [hidden]")
	s = named.ReplaceAllString(s, "$1[hidden]")
	s = inURL.ReplaceAllString(s, "$1[hidden]")
	s = userinfo.ReplaceAllString(s, "$1[hidden]@")
	return shapes.ReplaceAllString(s, "[hidden]")
}

// Hide takes the very words named out of a text: the question and the system words, which a program may echo.
func Hide(s string, words ...string) string {
	for _, w := range words {
		if len(w) >= 4 {
			s = strings.ReplaceAll(s, w, "[words hidden]")
		}
	}
	return Redact(s)
}

// Command is a program and its arguments as they may be written down: a secret after its switch is hidden, the
// words of the question are hidden, and a long argument is only counted, since it is likely to be words.
func Command(args []string, words ...string) []string {
	out := make([]string, 0, len(args))
	hideNext := false
	for _, a := range args {
		switch {
		case hideNext:
			out, hideNext = append(out, "[hidden]"), false
		case secretSwitch(a):
			if name, _, ok := strings.Cut(a, "="); ok {
				out = append(out, name+"=[hidden]")
			} else {
				out, hideNext = append(out, a), true
			}
		default:
			for _, w := range words {
				if len(w) >= 4 && strings.Contains(a, w) {
					a = "[words hidden]"
					break
				}
			}
			if len(a) > 300 {
				a = fmt.Sprintf("[%d bytes]", len(a))
			}
			out = append(out, Redact(a))
		}
	}
	return out
}

// secretSwitch tells whether an argument names a secret, as --api-key or --token=….
func secretSwitch(a string) bool {
	if !strings.HasPrefix(a, "-") {
		return false
	}
	name, _, _ := strings.Cut(strings.TrimLeft(a, "-"), "=")
	return secretName(name)
}

// HeadTail is the first and last of a text, cleaned, with how much was left out between them.
func HeadTail(s string, each int, words ...string) string {
	s = Hide(s, words...)
	if len(s) <= 2*each {
		return s
	}
	head := strings.ToValidUTF8(s[:each], "")
	tail := strings.ToValidUTF8(s[len(s)-each:], "")
	return fmt.Sprintf("%s\n[… %d bytes left out …]\n%s", head, len(s)-len(head)-len(tail), tail)
}

// wordsKeys are the names under which a program says the question or the answer. Their values are counted, not kept.
var wordsKeys = map[string]bool{
	"answer": true, "content": true, "delta": true, "input": true, "message": true, "output": true,
	"prompt": true, "question": true, "system": true, "text": true, "thinking": true, "thought": true,
}

// ScrubLine is one line a program wrote, as it may be kept: where it is JSON, the words in it are counted and
// the secrets hidden, and what is left is the shape of it. A line that is not JSON may be the answer itself,
// so only its length is kept.
func ScrubLine(line []byte, words ...string) string {
	var v any
	if json.Unmarshal(line, &v) != nil {
		return fmt.Sprintf("[%d bytes, not JSON]", len(line))
	}
	b, err := json.Marshal(scrub("", v, words))
	if err != nil {
		return fmt.Sprintf("[%d bytes]", len(line))
	}
	return HeadTail(string(b), 400)
}

func scrub(name string, v any, words []string) any {
	if secretName(name) {
		return "[hidden]"
	}
	switch x := v.(type) {
	case string:
		if wordsKeys[strings.ToLower(name)] {
			return fmt.Sprintf("[%d bytes]", len(x))
		}
		return HeadTail(Hide(x, words...), 120)
	case map[string]any:
		keys := make([]string, 0, len(x))
		for n := range x {
			keys = append(keys, n)
		}
		sort.Strings(keys)
		out := make(map[string]any, len(x))
		for _, n := range keys {
			out[n] = scrub(n, x[n], words)
		}
		return out
	case []any:
		if len(x) > 8 {
			x = append(append([]any{}, x[:8]...), fmt.Sprintf("[%d more]", len(x)-8))
		}
		out := make([]any, len(x))
		for i, one := range x {
			out[i] = scrub(name, one, words)
		}
		return out
	default:
		return v
	}
}

// Clip shortens a text without cutting a letter in half.
func Clip(s string, most int) string {
	if len(s) <= most {
		return s
	}
	for most > 0 && !utf8.RuneStart(s[most]) {
		most--
	}
	return s[:most] + "…"
}
