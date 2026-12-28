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

	"github.com/limulidae/AnyOwl/adapters"
	"github.com/limulidae/AnyOwl/internal/ai"
	"github.com/limulidae/AnyOwl/internal/desk"
)

type wordsFile struct {
	Language string            `json:"language"`
	Page     map[string]string `json:"page"`
	Rules    map[string]struct {
		Read string `json:"read"`
		Says string `json:"says"`
	} `json:"rules"`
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
	page, _ := files.ReadFile("page/app.js")
	more, _ := files.ReadFile("page/home.js")
	page = append(page, more...)
	used := map[string]bool{}
	for _, m := range regexp.MustCompile(`'([a-z0-9]+(?:[._][a-z0-9]+)*)'`).FindAllStringSubmatch(string(page), -1) {
		used[m[1]] = true
	}
	for _, m := range regexp.MustCompile(`\b(?:t|parts)\('([\w.]+)'`).FindAllStringSubmatch(string(page), -1) {
		if en.Page[m[1]] == "" && !strings.HasSuffix(m[1], ".") {
			t.Errorf("%s is not in en.json", m[1])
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
	all, _ := ai.Load(adapters.Files)
	for id, specs := range all {
		if r, there := zh.Rules[id]; there && r.Read != specs[len(specs)-1].Terms.Read || !there && specs[0].Terms.Says != "" {
			t.Logf("the rules of %s are shown in English: they were read again, or not translated", id)
		}
	}
}

// The code and the documents are in English. One file holds the page's Chinese; a few tests ask in other languages on purpose.
func TestEnglishOnly(t *testing.T) {
	allowed := []string{"internal/web/page/words/zh-TW.json", "internal/ai/cli_test.go", "internal/ws/ws_test.go", "test/programs.mjs"}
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
