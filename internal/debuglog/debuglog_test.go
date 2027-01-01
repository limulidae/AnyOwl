package debuglog

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRedact(t *testing.T) {
	for _, s := range []string{
		"Authorization: Bearer abcdefgh12345678",
		`{"token":"owl_abcdefgh12345678","code":"busy"}`,
		"api_key=sk-abcdefgh12345678 next",
		"https://meet.example/#code=ABCD2345",
		"ticket: xyz-abcdefgh",
		"pairing_code=ABCD2345",
		"the key is ghp_abcdefgh12345678 here",
		"https://someone:abcdefgh12345678@example.com/v1",
	} {
		out := Redact(s)
		for _, secret := range []string{"abcdefgh12345678", "ABCD2345", "xyz-abcdefgh"} {
			if strings.Contains(out, secret) {
				t.Errorf("Redact(%q) = %q, still holds %q", s, out, secret)
			}
		}
	}
	// An error code is not a secret and stays.
	if out := Redact(`{"code":"ai_failed","kind":"ask_done"}`); !strings.Contains(out, "ai_failed") {
		t.Errorf("Redact took the error code: %q", out)
	}
}

func TestCommandHidesSecretsAndWords(t *testing.T) {
	got := Command([]string{"grok", "--api-key", "sk-abcdefgh12345678", "--token=owl_abcdefgh12345678", "-p", "what is the secret plan?", strings.Repeat("x", 400)}, "what is the secret plan?")
	joined := strings.Join(got, " ")
	for _, secret := range []string{"abcdefgh12345678", "secret plan", strings.Repeat("x", 100)} {
		if strings.Contains(joined, secret) {
			t.Errorf("Command = %q, still holds %q", joined, secret)
		}
	}
	if got[0] != "grok" || got[1] != "--api-key" {
		t.Errorf("Command = %v", got)
	}
}

func TestScrubLineCountsWords(t *testing.T) {
	out := ScrubLine([]byte(`{"type":"text","text":"the whole answer","token":"owl_abcdefgh12345678","model":"m1"}`))
	if strings.Contains(out, "whole answer") || strings.Contains(out, "abcdefgh") || !strings.Contains(out, "m1") || !strings.Contains(out, "bytes") {
		t.Errorf("ScrubLine = %q", out)
	}
	if out := ScrubLine([]byte("the whole answer in plain words")); strings.Contains(out, "answer") {
		t.Errorf("ScrubLine kept plain words: %q", out)
	}
}

func TestTurnAndExport(t *testing.T) {
	dir := t.TempDir()
	l := Open(dir)
	l.most, l.files = 300, 3
	for i := 0; i < 40; i++ {
		l.Log("message", "n", i, "token", "owl_abcdefgh12345678", "pad", strings.Repeat("y", 40))
	}
	l.Close()
	var total int64
	for i := 0; i < 3; i++ {
		s, err := os.Stat(l.name(i))
		if err != nil {
			t.Fatalf("file %d: %v", i, err)
		}
		if s.Size() > 400 {
			t.Errorf("file %d is %d bytes", i, s.Size())
		}
		total += s.Size()
	}
	if _, err := os.Stat(filepath.Join(dir, Name+".3")); !os.IsNotExist(err) {
		t.Errorf("a fourth file is there: %v", err)
	}
	out := string(l.Export("head\n"))
	if !strings.HasPrefix(out, "head\n") || strings.Contains(out, "abcdefgh12345678") {
		t.Errorf("Export = %q", out[:min(200, len(out))])
	}
	// The oldest first: the last line is the newest.
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if last := lines[len(lines)-1]; !strings.Contains(last, `"n":39`) {
		t.Errorf("last line = %q", last)
	}
	if l.Path() != filepath.Join(dir, Name) || l.Size() != total {
		t.Errorf("Path %q Size %d, want %d", l.Path(), l.Size(), total)
	}
	var none *Logger
	none.Log("x") // Must not fall over.
	if none.Path() != "" || none.Size() != 0 {
		t.Error("a nil logger said something")
	}
}

func TestOpenStartsEmpty(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{Name, Name + ".1", Name + ".2"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("old\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	l := Open(dir)
	defer l.Close()
	for _, name := range []string{Name, Name + ".1", Name + ".2"} {
		if _, err := os.Stat(filepath.Join(dir, name)); !os.IsNotExist(err) {
			t.Fatal(name, "still there after Open")
		}
	}
	l.Log("fresh")
	b, err := os.ReadFile(filepath.Join(dir, Name))
	if err != nil || !strings.Contains(string(b), "fresh") || strings.Contains(string(b), "old") {
		t.Fatal(string(b), err)
	}
}
