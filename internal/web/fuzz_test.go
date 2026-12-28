package web

import (
	"encoding/json"
	"testing"
	"unicode/utf8"

	"github.com/limulidae/AnyOwl/internal/desk"
)

// Whatever a program sends in OpenAI's format becomes a question or a refusal in words.
func FuzzMessages(f *testing.F) {
	for _, s := range []string{
		`[{"role":"user","content":"x"}]`,
		`[{"role":"system","content":null},{"role":"user","content":[{"type":"text","text":"a"},{"type":"image_url","image_url":{"url":"data:image/png;base64,AAAA"}}]}]`,
		`[{"role":"user","content":[{"type":"image_url","image_url":{"url":"data:;,"}}]}]`,
		`[{"role":"user","content":"a"},{"role":"assistant","content":[]},{"role":"user","content":"b"}]`,
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		var m []chatMessage
		if json.Unmarshal([]byte(s), &m) != nil {
			return
		}
		var q desk.Question
		if bad := fold(m, &q); bad == "" && !utf8.ValidString(q.Text) {
			t.Fatalf("%q", q.Text)
		}
	})
}
