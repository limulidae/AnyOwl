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

	"github.com/limulidae/ai-porter/adapters"
	"github.com/limulidae/ai-porter/internal/ai"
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

	raw, _ := adapters.Files.ReadFile("claude/v1.json")
	next := json.RawMessage(strings.Replace(string(raw), `"adapter": 1`, `"adapter": 2`, 1))
	var serve []byte
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(serve) }))
	defer web.Close()
	From = web.URL
	fetch := func(b Bundle, k ed25519.PrivateKey) (bool, error) {
		serve, _ = Sign(b, k)
		return a.Fetch(context.Background())
	}
	version := func() int { l, _ := a.Now(); return l["claude"][0].Adapter }

	if _, err := fetch(Bundle{Serial: 5, Adapters: []json.RawMessage{next}}, stranger); err == nil || version() != 1 {
		t.Error("a stranger's was taken")
	}
	if _, err := fetch(Bundle{Serial: 5, Adapters: []json.RawMessage{next, json.RawMessage(`{"ai":"x","new":1}`)}}, private); err == nil || version() != 1 {
		t.Error("one that it does not understand was taken")
	}
	if n, err := fetch(Bundle{Serial: 5, Adapters: []json.RawMessage{next}}, private); !n || err != nil || version() != 2 {
		t.Fatal(n, err)
	}
	if n, _ := fetch(Bundle{Serial: 5, Adapters: []json.RawMessage{next}}, private); n {
		t.Error("the same is new again")
	}
	if _, err := fetch(Bundle{Serial: 4}, private); err == nil || version() != 2 {
		t.Error("an older one was taken")
	}
	if err := a.Back(); err != nil || version() != 1 {
		t.Error("it does not go back")
	}
	if _, st := a.Now(); !st.Back {
		t.Error(st)
	}
	if _, err := fetch(Bundle{Serial: 4}, private); err == nil {
		t.Error("an older one was taken after going back")
	}
	if n, err := fetch(Bundle{Serial: 5, Adapters: []json.RawMessage{next}}, private); !n || err != nil || version() != 2 {
		t.Error("it does not come again when it is wanted", n, err)
	}
	// Somebody who writes into the folder changes nothing either.
	b, _ := os.ReadFile(a.path())
	b[len(b)/2] ^= 1
	_ = os.WriteFile(a.path(), b, 0o600)
	if version() != 1 {
		t.Error("a changed file is used")
	}
}
