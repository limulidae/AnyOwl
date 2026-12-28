package ai

import (
	"encoding/json"
	"io/fs"
	"testing"

	"github.com/limulidae/AnyOwl/adapters"
)

// An adapter is a file that somebody wrote: a wrong one is refused in words.
func FuzzAdapter(f *testing.F) {
	_ = fs.WalkDir(adapters.Files, ".", func(p string, d fs.DirEntry, err error) error {
		if b, err := fs.ReadFile(adapters.Files, p); err == nil {
			f.Add(b)
		}
		return nil
	})
	f.Fuzz(func(t *testing.T, b []byte) {
		if s, err := Parse(b); err == nil {
			_ = s.Valid()
			_, _ = s.Tells()
			_ = s.needsCommands()
		}
	})
}

// A program may print any line at all.
func FuzzLine(f *testing.F) {
	f.Add(`{"type":"x","message":{"content":[{"type":"text","text":"a"}]}}`, "message.content.0.text", `{"type":"x"}`)
	f.Add(`[1,[2]]`, "9.-1", `{"a.b":["x",null]}`)
	f.Fuzz(func(t *testing.T, line, path, want string) {
		var v any
		var w map[string]any
		_ = json.Unmarshal([]byte(line), &v)
		_ = json.Unmarshal([]byte(want), &w)
		_, _, _, _ = at(v, path), number(v, path), words(v), fits(v, w)
		_ = Compare(line, path)
	})
}
