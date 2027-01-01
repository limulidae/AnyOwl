package web

import (
	"io"
	"strings"
	"testing"
)

// The debug record is the person's alone: no key, no record. With the key it comes as a file, and what is in
// it holds no secret and no words of a question.
func TestDebugLogNeedsThePerson(t *testing.T) {
	h := newHouse(t)
	h.k.Debug().Log("message", "type", "ask", "token", "owl_abcdefgh12345678", "bytes", 42)

	key := h.key
	h.key = ""
	r := h.do("GET", "/ui/debug-log", "", nil)
	if r.StatusCode != 401 {
		t.Fatalf("without the key: %d", r.StatusCode)
	}
	h.key = key
	r = h.do("GET", "/ui/debug-log", "", nil)
	b, _ := io.ReadAll(r.Body)
	if r.StatusCode != 200 || !strings.Contains(r.Header.Get("Content-Disposition"), "anyowl-debug-") {
		t.Fatalf("with the key: %d %q", r.StatusCode, r.Header.Get("Content-Disposition"))
	}
	if !strings.Contains(string(b), "# AnyOwl debug log") || !strings.Contains(string(b), `"kind":"message"`) {
		t.Errorf("the record is not there:\n%s", b)
	}
	if strings.Contains(string(b), "abcdefgh12345678") {
		t.Errorf("a secret is in the record:\n%s", b)
	}
	// The page is told where the file is.
	_, v := h.json("GET", "/ui/state", "", "")
	at, _ := v["debugLog"].(map[string]any)
	if at == nil || !strings.HasSuffix(at["path"].(string), "debug.log") {
		t.Errorf("state debugLog = %v", v["debugLog"])
	}
}
