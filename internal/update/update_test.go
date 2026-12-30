package update

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/limulidae/AnyOwl/adapters"
	"github.com/limulidae/AnyOwl/internal/ai"
	"github.com/limulidae/AnyOwl/internal/keep"
)

func TestAdaptersComeAndGo(t *testing.T) {
	public, private, _ := ed25519.GenerateKey(nil)
	_, stranger, _ := ed25519.GenerateKey(nil)
	was, from := PublicKey, From
	defer func() { PublicKey, From = was, from }()
	built, _ := ai.Load(adapters.Files)
	a := Adapters{Dir: t.TempDir(), BuiltIn: built}
	if _, err := (Adapters{Dir: t.TempDir()}).Fetch(context.Background()); err == nil && was == "" {
		t.Error("without a key it fetches")
	}
	PublicKey = base64.StdEncoding.EncodeToString(public)

	had := built["claude"][0]
	raw, _ := adapters.Files.ReadFile(had.Path())
	next := json.RawMessage(strings.NewReplacer(`"from": "`+had.Since(), `"from": "2.9.1`, `"tested": [`, `"tested": ["2.9.2"], "scripts": [`).Replace(string(raw)))
	var serve []byte
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(serve) }))
	defer web.Close()
	From = web.URL
	fetch := func(b Bundle, k ed25519.PrivateKey) (bool, error) {
		serve, _ = Sign(b, k)
		return a.Fetch(context.Background())
	}
	version := func() string { l, _ := a.Now(); return l["claude"][0].Since() }

	if _, err := fetch(Bundle{Serial: 5, Adapters: []json.RawMessage{next}}, stranger); err == nil || version() != had.Since() {
		t.Error("a stranger's was taken")
	}
	if _, err := fetch(Bundle{Serial: 5, Adapters: []json.RawMessage{json.RawMessage(`{"ai":"x","new":1}`)}}, private); err == nil || version() != had.Since() {
		t.Error("one that it does not understand was taken")
	}
	if n, err := fetch(Bundle{Serial: 5, Adapters: []json.RawMessage{next}}, private); !n || err != nil || version() != "2.9.1" {
		t.Fatal(n, err)
	}
	if n, _ := fetch(Bundle{Serial: 5, Adapters: []json.RawMessage{next}}, private); n {
		t.Error("the same is new again")
	}
	if _, err := fetch(Bundle{Serial: 4}, private); err == nil || version() != "2.9.1" {
		t.Error("an older one was taken")
	}
	if err := a.Back(); err != nil || version() != had.Since() {
		t.Error("it does not go back")
	}
	if _, st := a.Now(); !st.Back {
		t.Error(st)
	}
	if _, err := fetch(Bundle{Serial: 4}, private); err == nil {
		t.Error("an older one was taken after going back")
	}
	if n, err := fetch(Bundle{Serial: 5, Adapters: []json.RawMessage{next}}, private); !n || err != nil || version() != "2.9.1" {
		t.Error("it does not come again when it is wanted", n, err)
	}
	// A program that is newer than the bundle brought newer ones itself.
	keep.Made = "2026-12-28"
	defer func() { keep.Made = "" }()
	if version() != had.Since() {
		t.Error("adapters from before the program are used")
	}
	if n, _ := fetch(Bundle{Serial: 6, Made: "2026-12-27", Adapters: []json.RawMessage{next}}, private); n {
		t.Error("adapters from before the program are fetched")
	}
	if n, err := fetch(Bundle{Serial: 7, Made: "2026-12-29", Adapters: []json.RawMessage{next}}, private); !n || err != nil || version() != "2.9.1" {
		t.Error("newer ones are not taken", n, err)
	}
	// Somebody who writes into the folder changes nothing either.
	b, _ := os.ReadFile(a.path())
	b[len(b)/2] ^= 1
	_ = os.WriteFile(a.path(), b, 0o600)
	if version() != had.Since() {
		t.Error("a changed file is used")
	}
}

// Each AnyOwl takes what it can read, and what is made for newer ones before what is made for all.
func TestAdaptersForOlderAndNewer(t *testing.T) {
	public, private, _ := ed25519.GenerateKey(nil)
	was := PublicKey
	defer func() { PublicKey = was }()
	PublicKey = base64.StdEncoding.EncodeToString(public)
	built, _ := ai.Load(adapters.Files)
	raw, _ := adapters.Files.ReadFile(built["claude"][0].Path())
	unknown := json.RawMessage(strings.Replace(string(raw), "{", `{"wings": 2,`, 1))
	named := json.RawMessage(strings.Replace(string(raw), `"name": "`, `"name": "New `, 1))
	other, _ := adapters.Files.ReadFile(built["codex"][0].Path())
	a := Adapters{t.TempDir(), built}
	b, _ := Sign(Bundle{Serial: 1, Adapters: []json.RawMessage{other, unknown, raw}, Newer: []json.RawMessage{unknown, named}}, private)
	_ = os.WriteFile(a.path(), b, 0o600)
	if now, st := a.Now(); st.Serial != 1 || len(now["claude"]) != len(built["claude"]) || !strings.HasPrefix(now["claude"][0].Name, "New ") {
		t.Error(st, now["claude"])
	}
}
