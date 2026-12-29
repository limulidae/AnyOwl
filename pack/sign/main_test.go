package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The keys must never change: every computer that installed AnyOwl knows them.
func TestKeysStay(t *testing.T) {
	t.Setenv("SIGNING_KEY", "made up for this test, 0123456789 abcdefghijklmnopqrstuvwxyz")
	a, err := key("adapters")
	if err != nil {
		t.Fatal(err)
	}
	if got := public(a); got != "4digk22wfJ7W0GaDOuP0NxzJep59SUWOUfkE/HHMELM=" {
		t.Errorf("the key for adapters became %s", got)
	}
	k, _ := key("apt")
	if got := strings.ToUpper(hexed(newPGP(k).print)); got != "E7D78D5E9603A08A2AF832F03C550BF535E3C1AA" {
		t.Errorf("the key for APT became %s", got)
	}
}

func TestShortSecret(t *testing.T) {
	for _, s := range []string{"", "secret", strings.Repeat("a", 64)} {
		t.Setenv("SIGNING_KEY", s)
		if _, err := key("apt"); err == nil {
			t.Errorf("%q was taken", s)
		}
	}
}

func hexed(b []byte) string {
	const digits = "0123456789abcdef"
	var out strings.Builder
	for _, c := range b {
		out.WriteByte(digits[c>>4])
		out.WriteByte(digits[c&15])
	}
	return out.String()
}

func TestGPGAgrees(t *testing.T) {
	gpg, err := exec.LookPath("gpg")
	if err != nil || os.PathSeparator != '/' {
		t.Skip("no gpg here")
	}
	t.Setenv("SIGNING_KEY", "made up for this test, 0123456789 abcdefghijklmnopqrstuvwxyz")
	k, _ := key("apt")
	p := newPGP(k)
	home, err := os.MkdirTemp("", "gpg") // Its socket wants a short path.
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(home)
	do := func(good bool, in string, args ...string) {
		t.Helper()
		f := filepath.Join(home, "in")
		_ = os.WriteFile(f, []byte(in), 0o600)
		out, err := exec.Command(gpg, append(append([]string{"--homedir", home, "--batch", "--no-autostart"}, args...), f)...).CombinedOutput()
		if (err == nil) != good {
			t.Errorf("gpg %v: %v\n%s", args, err, out)
		}
	}
	do(true, armor("PUBLIC KEY BLOCK", p.public()), "--import")
	text := "Origin: AnyOwl\n- a line with a dash\nspaces at its end  \n\nSHA256:\n 00 1 Packages\n"
	for range 20 { // Numbers that begin with zeros are written shorter.
		text += "x\n"
		signed := p.clearsign(text, time.Now())
		do(true, signed, "--verify")
		do(false, strings.Replace(signed, "Origin: AnyOwl", "Origin: Another", 1), "--verify")
	}
}
