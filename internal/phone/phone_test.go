package phone

import (
	"bytes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/limulidae/AnyOwl/spec"
)

var update = flag.Bool("update", false, "write spec/phone.json anew")

// example is spec/phone.json: what an app that is written from spec/phone.md must work out too.
type example struct {
	Code       string `json:"code"`
	Seed       string `json:"seed"`
	Name       string `json:"name"`
	RoomSecret string `json:"opensRoom"`
	Room       string `json:"room"`
	ToComputer string `json:"toComputer"`
	ToPhone    string `json:"toPhone"`
	Nonce      string `json:"nonce"`
	Offer      string `json:"offer"`
	Letter     string `json:"letter"`
	Answer     string `json:"answer"`
	Reply      string `json:"reply"`
}

func made() example {
	e := example{Code: "K7M2PQRSTU", Nonce: "000102030405060708090a0b", Offer: `{"offer":"v=0 the phone"}`, Answer: `{"answer":"v=0 the computer"}`}
	seed := fromCode(e.Code)
	k := derive(seed)
	key := func(what string) string {
		b, _ := hkdf.Key(sha256.New, seed, nil, "anyowl "+what, 32)
		return hex.EncodeToString(b)
	}
	e.Seed, e.Name, e.RoomSecret, e.Room, e.ToComputer, e.ToPhone = hex.EncodeToString(seed), k.name, k.room, roomOf(k.room), key("to computer"), key("to phone")
	n, _ := hex.DecodeString(e.Nonce)
	put := func(c cipher.AEAD, words, with string) string {
		return b64.EncodeToString(c.Seal(n[:12:12], n, []byte(words), []byte(with)))
	}
	e.Letter = e.Name + "." + put(k.from, e.Offer, e.Room+" "+e.Name)
	e.Reply = put(k.to, e.Answer, e.Letter)
	return e
}

func TestKeysAreAsWrittenDown(t *testing.T) {
	var b bytes.Buffer
	w := json.NewEncoder(&b)
	w.SetIndent("", "  ")
	_ = w.Encode(made())
	if *update {
		if err := os.WriteFile("../../spec/phone.json", b.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	was, err := spec.Files.ReadFile("phone.json")
	if err != nil || !bytes.Equal(was, b.Bytes()) {
		t.Error("spec/phone.json is not what the program does. Phones that are out there no longer find their computer. If that is meant: go test ./internal/phone -update")
	}
}

func TestLetters(t *testing.T) {
	k, other := derive(fromCode("AAAAAAAAAA")), derive(fromCode("AAAAAAAAAB"))
	s := seal(k.to, []byte("words"), "for this")
	if w, err := unseal(k.to, s, "for this"); err != nil || string(w) != "words" {
		t.Error(string(w), err)
	}
	one := "-"
	if s[30:31] == one {
		one = "_"
	}
	for what, try := range map[string]func() ([]byte, error){
		"another code":       func() ([]byte, error) { return unseal(other.to, s, "for this") },
		"the other way":      func() ([]byte, error) { return unseal(k.from, s, "for this") },
		"for something else": func() ([]byte, error) { return unseal(k.to, s, "for that") },
		"changed":            func() ([]byte, error) { return unseal(k.to, s[:30]+one+s[31:], "for this") },
		"cut":                func() ([]byte, error) { return unseal(k.to, s[:10], "for this") },
		"nothing":            func() ([]byte, error) { return unseal(k.to, "", "for this") },
	} {
		if w, err := try(); err == nil {
			t.Errorf("%s: %q", what, w)
		}
	}
	if s == seal(k.to, []byte("words"), "for this") {
		t.Error("the same words are sealed the same")
	}
	if len(s) != len(b64.EncodeToString(make([]byte, 12+5+16))) || strings.ContainsAny(s, "+/=") {
		t.Error(s)
	}
}

func TestAddress(t *testing.T) {
	for in, want := range map[string]string{
		"meet.example": "https://meet.example", " https://meet.example/ ": "https://meet.example", "https://meet.example:8443": "https://meet.example:8443", "http://127.0.0.1:8787": "http://127.0.0.1:8787", "http://localhost:1": "http://localhost:1",
		"http://meet.example": "", "https://meet.example/a": "", "https://a@meet.example": "", "https://meet.example?a": "", "ftp://meet.example": "", "": "", "http://192.168.1.5": "",
	} {
		if got, err := Address(in); got != want || (err == nil) != (want != "") {
			t.Errorf("%q gives %q, %v", in, got, err)
		}
	}
}

// Letters are few in a minute, and none works twice.
func TestLettersAreCounted(t *testing.T) {
	p := &Phones{busy: make(chan struct{}, peersMost), seen: map[[32]byte]time.Time{}}
	n := 0
	for range 200 {
		if p.may() {
			n++
			<-p.busy
		}
	}
	if n != aMinute {
		t.Error(n, "letters in a minute")
	}
	p.came = nil
	for range peersMost {
		if !p.may() {
			t.Fatal("too few at once")
		}
	}
	if p.may() {
		t.Error("too many at once")
	}
	if !p.once("a") || p.once("a") || !p.once("b") {
		t.Error("a letter works twice")
	}
}
