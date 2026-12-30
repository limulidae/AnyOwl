package web

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode"

	"github.com/limulidae/AnyOwl/internal/desk"
)

type wordsFile struct {
	Language string            `json:"language"`
	Page     map[string]string `json:"page"`
}

func words(t *testing.T, lang string) (w wordsFile) {
	t.Helper()
	b, err := files.ReadFile("page/words/" + lang + ".json")
	if err == nil {
		err = json.Unmarshal(b, &w)
	}
	if err != nil {
		t.Fatal(err)
	}
	return w
}

// Every text the page uses exists in English. The translation has no others, and puts in the same things.
func TestWords(t *testing.T) {
	en, zh := words(t, "en"), words(t, "zh-TW")
	var page []byte
	scripts, _ := fs.Glob(files, "page/*.js")
	for _, f := range scripts {
		b, _ := files.ReadFile(f)
		page = append(page, b...)
	}
	used := map[string]bool{}
	for _, m := range regexp.MustCompile(`'([a-z0-9]+(?:[._][a-z0-9]+)*)'`).FindAllStringSubmatch(string(page), -1) {
		used[m[1]] = true
	}
	for _, m := range regexp.MustCompile(`\b(?:t|parts)\('([\w.]+)'`).FindAllStringSubmatch(string(page), -1) {
		if en.Page[m[1]] == "" && !strings.HasSuffix(m[1], ".") {
			t.Errorf("%s is not in en.json", m[1])
		}
	}
	// The owl beside the clock speaks with the same words.
	if b, err := os.ReadFile("owl.go"); err != nil {
		t.Fatal(err)
	} else {
		for _, m := range regexp.MustCompile(`say\("([\w.]+)"`).FindAllStringSubmatch(string(b), -1) {
			known := false
			for key := range en.Page {
				if key == m[1] || strings.HasPrefix(key, m[1]) && strings.HasSuffix(m[1], "_") {
					used[key], known = true, true
				}
			}
			if !known && !strings.HasSuffix(m[1], ".") {
				t.Errorf("%s is not in en.json", m[1])
			}
		}
	}
	// The small chat has its English in its own file, since that is one for others to copy.
	chat, err := os.ReadFile(filepath.Join("..", "..", "examples", "chat-site", "public", "chat.js"))
	if err != nil {
		t.Fatal(err)
	}
	own, _, _ := strings.Cut(string(chat), "\n}\n")
	for _, m := range regexp.MustCompile(`(?m)^  (\w+): '(.*)',$`).FindAllStringSubmatch(own, -1) {
		used["chat."+m[1]] = true
		if en.Page["chat."+m[1]] != m[2] {
			t.Errorf("chat.%s is %q in chat.js and %q in en.json", m[1], m[2], en.Page["chat."+m[1]])
		}
	}
	for key := range en.Page {
		if first, _, _ := strings.Cut(key, "."); !used[strings.TrimSuffix(key, "_one")] && !strings.Contains(string(page), "'"+first+".'") {
			t.Errorf("nothing uses %s", key)
		}
	}
	for _, m := range desk.Errors {
		if en.Page["failed."+m.Code] == "" {
			t.Errorf("the page has no words for %s", m.Code)
		}
	}
	put := func(s string) []string {
		all := regexp.MustCompile(`\{\w+\}`).FindAllString(s, -1)
		slices.Sort(all)
		return slices.Compact(all)
	}
	for key, text := range zh.Page {
		if en.Page[key] == "" {
			t.Errorf("%s is not in en.json", key)
		} else if !slices.Equal(put(text), put(en.Page[key])) {
			t.Errorf("%s: %q does not put in what %q does", key, text, en.Page[key])
		}
	}
	for key := range en.Page {
		if zh.Page[key] == "" {
			t.Logf("not translated, shown in English: %s", key)
		}
	}
}

// The code and the documents are in English. One file holds the page's Chinese; a few tests ask in other languages on purpose.
func TestEnglishOnly(t *testing.T) {
	allowed := []string{"pack/new.json", "internal/web/page/words/zh-TW.json", "internal/ai/cli_test.go", "internal/ws/ws_test.go", "test/programs.mjs", "test/ways.ps1", "test/msi.ps1"}
	root := filepath.Join("..", "..")
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if slices.Contains([]string{".git", "node_modules", "site", "bin", "obj", "pictures", ".venv", "dist"}, d.Name()) {
				return fs.SkipDir
			}
			return nil
		}
		name, _ := filepath.Rel(root, path)
		if slices.Contains(allowed, filepath.ToSlash(name)) || !slices.Contains(strings.Fields(".go .js .mjs .ts .py .php .java .cs .html .css .svg .json .md .txt .yml .sh .ps1"), filepath.Ext(path)) {
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for i, l := range strings.Split(string(b), "\n") {
			if strings.ContainsFunc(l, func(r rune) bool { return unicode.Is(unicode.Han, r) }) {
				t.Errorf("%s:%d has Chinese in it", name, i+1)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
