// Package update brings newer adapters without a new AnyOwl. What comes is signed by those who make AnyOwl, holds no code, and can
// be taken back.
package update

import (
	"cmp"
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/limulidae/AnyOwl/internal/ai"
	"github.com/limulidae/AnyOwl/internal/keep"
)

// PublicKey checks the signature. Without one nothing is ever fetched. The other half is with the maintainers alone.
var PublicKey = "m2bydCOjAYq++a+LHAJ8Ds+8bS2jb4dq1f15gnpxnrY="

// From is where the newest bundle is.
var From = "https://github.com/limulidae/AnyOwl/releases/download/adapters/adapters.json"

const most = 4 << 20

// Bundle is what comes. Serial goes up with every one, so that an old one cannot be passed off as new.
type Bundle struct {
	Serial   int               `json:"serial"`
	Made     string            `json:"made"`
	Adapters []json.RawMessage `json:"adapters"`
	// Newer are those that use something an AnyOwl which is out does not know. Each AnyOwl takes the ones that it can read, before the same
	// ones among Adapters, and goes on with what it has for the others. AnyOwl 0.1.1 does not look here, and refuses a bundle with one among
	// Adapters that it cannot read: there they stand without what it does not know.
	Newer []json.RawMessage `json:"newer,omitempty"`
}

// signed is a bundle as it travels: the very bytes that were signed, and the signature.
type signed struct {
	Bundle    string `json:"bundle"`
	Signature string `json:"signature"`
}

// Sign makes what is published.
func Sign(b Bundle, key ed25519.PrivateKey) ([]byte, error) {
	raw, err := json.Marshal(b)
	if err != nil {
		return nil, err
	}
	return json.Marshal(signed{base64.StdEncoding.EncodeToString(raw), base64.StdEncoding.EncodeToString(ed25519.Sign(key, raw))})
}

// Open checks what came, and gives those of its adapters that this AnyOwl can read. When the signature is wrong, none of it is taken.
func Open(b []byte) (Bundle, []ai.Spec, error) {
	var s signed
	var out Bundle
	key, err := base64.StdEncoding.DecodeString(PublicKey)
	if err != nil || len(key) != ed25519.PublicKeySize {
		return out, nil, errors.New("this AnyOwl takes no updates of its adapters")
	}
	if err := json.Unmarshal(b, &s); err != nil {
		return out, nil, errors.New("what came is not a bundle of adapters")
	}
	raw, err := base64.StdEncoding.DecodeString(s.Bundle)
	signature, err2 := base64.StdEncoding.DecodeString(s.Signature)
	if err != nil || err2 != nil || !ed25519.Verify(key, raw, signature) {
		return out, nil, errors.New("the signature is not right")
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return out, nil, err
	}
	var specs []ai.Spec
	for _, one := range slices.Concat(out.Adapters, out.Newer) {
		spec, bad := ai.Parse(one)
		if err = cmp.Or(err, bad); bad == nil {
			specs = append(specs, spec)
		}
	}
	if len(specs) == 0 && err != nil {
		return out, nil, fmt.Errorf("made for another AnyOwl: %w", err)
	}
	return out, specs, nil
}

// State is what the person sees.
type State struct {
	Can    bool   `json:"can"`
	Serial int    `json:"serial"` // 0: those that came with the program.
	Made   string `json:"made,omitempty"`
	Back   bool   `json:"back"` // The person went back, and stays there until they look again.
}

// Adapters are those in use: what came with the program, and what was fetched since.
type Adapters struct {
	Dir     string
	BuiltIn map[string][]ai.Spec
}

func (a Adapters) path() string { return filepath.Join(a.Dir, "adapters.json") }
func (a Adapters) old() string  { return filepath.Join(a.Dir, "adapters.back.json") }

// Now gives them. A file that is not right any more is passed over.
func (a Adapters) Now() (map[string][]ai.Spec, State) {
	out := map[string][]ai.Spec{}
	for id, l := range a.BuiltIn {
		out[id] = slices.Clone(l)
	}
	st := State{Can: PublicKey != ""}
	if _, err := os.Stat(a.old()); err == nil {
		st.Back = true
	}
	b, err := os.ReadFile(a.path())
	if err != nil {
		return out, st
	}
	bundle, specs, err := Open(b)
	if err != nil {
		return out, st
	}
	if old(bundle) {
		return out, st
	}
	st.Serial, st.Made = bundle.Serial, bundle.Made
	for _, s := range specs {
		l := slices.DeleteFunc(out[s.AI], func(o ai.Spec) bool { return o.Since() == s.Since() })
		l = append(l, s)
		ai.Order(l)
		out[s.AI] = l
	}
	return out, st
}

// old tells whether a bundle was made before this program was: then those that came along are newer.
func old(b Bundle) bool { return b.Made < keep.Made }

// Fetch looks for newer ones and puts them in use. It says whether there were any.
func (a Adapters) Fetch(ctx context.Context) (bool, error) {
	if PublicKey == "" {
		return false, errors.New("this AnyOwl takes no updates of its adapters")
	}
	ctx, end := context.WithTimeout(ctx, 30*time.Second)
	defer end()
	r, err := http.NewRequestWithContext(ctx, "GET", From, nil)
	if err != nil {
		return false, err
	}
	r.Header.Set("User-Agent", keep.Name+"/"+keep.Version)
	got, err := http.DefaultClient.Do(r)
	if err != nil {
		return false, err
	}
	defer got.Body.Close()
	if got.StatusCode == http.StatusNotFound {
		return false, nil // None was ever published.
	}
	if got.StatusCode != http.StatusOK {
		return false, fmt.Errorf("the server answered %d", got.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(got.Body, most))
	if err != nil {
		return false, err
	}
	bundle, _, err := Open(b)
	if err != nil {
		return false, err
	}
	newest := 0
	for _, p := range []string{a.path(), a.old()} {
		if had, err := os.ReadFile(p); err == nil {
			if o, _, err := Open(had); err == nil {
				newest = max(newest, o.Serial)
			}
		}
	}
	if old(bundle) {
		return false, nil
	}
	if bundle.Serial < newest {
		return false, errors.New("what came is older than what was here")
	}
	_, now := a.Now()
	if bundle.Serial == now.Serial {
		return false, nil
	}
	if err := keep.WriteFile(a.path(), b); err != nil {
		return false, err
	}
	_ = os.Remove(a.old())
	return true, nil
}

// Back goes back to the adapters that came with the program.
func (a Adapters) Back() error { return os.Rename(a.path(), a.old()) }
