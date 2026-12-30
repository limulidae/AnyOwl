package update

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/limulidae/AnyOwl/internal/keep"
)

func TestOrderOfVersions(t *testing.T) {
	l := []string{"0.1.1", "0.2.0-try-300-abc1234", "0.2.0-try-1001-0123456", "0.2.0", "0.2.1", "0.10.0", "1.0.0"}
	for i, a := range l {
		for j, b := range l {
			if After(a, b) != (i > j) {
				t.Errorf("%s after %s: %v", a, b, After(a, b))
			}
		}
	}
	for _, odd := range []string{"", "0.1.0-dev", "0.0.1-test", "1.2", "v1.2.3", "9.9.9/../x"} {
		if After("1.0.0", odd) || After(odd, "0.0.1") {
			t.Errorf("%q has a place in the order", odd)
		}
	}
}

func TestNewerProgram(t *testing.T) {
	public, private, _ := ed25519.GenerateKey(nil)
	_, stranger, _ := ed25519.GenerateKey(nil)
	was, news, files, version := PublicKey, NewsFrom, FilesFrom, keep.Version
	defer func() { PublicKey, NewsFrom, FilesFrom, keep.Version = was, news, files, version }()
	PublicKey, keep.Version = base64.StdEncoding.EncodeToString(public), "0.1.0"

	var pack bytes.Buffer
	z := gzip.NewWriter(&pack)
	tw := tar.NewWriter(z)
	for name, text := range map[string]string{"LICENSE": "you may", keep.Name: "the program"} {
		_ = tw.WriteHeader(&tar.Header{Name: name, Size: int64(len(text)), Mode: 0o755, Typeflag: tar.TypeReg})
		_, _ = tw.Write([]byte(text))
	}
	tw.Close()
	z.Close()
	good := File{SHA256: fmt.Sprintf("%x", sha256.Sum256(pack.Bytes())), Size: int64(pack.Len())}

	var note, file []byte
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/news.json":
			_, _ = w.Write(note)
		case "/v0.2.0/it.tar.gz":
			_, _ = w.Write(file)
		default:
			http.NotFound(w, r)
		}
	}))
	defer web.Close()
	NewsFrom, FilesFrom = web.URL+"/none", web.URL+"/v"
	p, ctx := Program{Dir: t.TempDir()}, context.Background()
	if is, err := p.Fetch(ctx); is || err != nil {
		t.Error("before there is a note", is, err)
	}
	NewsFrom = web.URL + "/news.json"
	fetch := func(n News, k ed25519.PrivateKey) (bool, error) {
		note, _ = SignNews(n, k)
		return p.Fetch(ctx)
	}
	n := News{Version: "0.2.0", New: map[string]string{"en": "It is better."}, Files: map[string]File{"it.tar.gz": good}}
	if is, err := fetch(n, stranger); is || err == nil {
		t.Error("a stranger's note was taken")
	}
	note, _ = Sign(Bundle{Serial: 1}, private)
	if is, err := p.Fetch(ctx); is || err == nil {
		t.Error("a bundle of adapters was taken for a note")
	}
	note, _ = SignNews(n, private)
	if _, _, err := Open(note); err == nil {
		t.Error("a note was taken for adapters")
	}
	for _, v := range []string{"0.0.9", "0.1.0"} {
		if is, err := fetch(News{Version: v}, private); is || err != nil {
			t.Error(v, is, err)
		}
	}
	if is, err := fetch(News{Version: "1.0.0/../../x"}, private); is || err == nil {
		t.Error("an odd version was taken")
	}
	if is, err := fetch(n, private); !is || err != nil {
		t.Fatal(is, err)
	}
	if is, _ := fetch(n, private); is {
		t.Error("the same is new again")
	}
	got, is := p.Newer()
	if !is || got.New["en"] != "It is better." {
		t.Fatal(got, is)
	}

	last := 0
	file = pack.Bytes()[:20]
	if _, err := p.Get(ctx, got, "it.tar.gz", func(int) {}); !errors.Is(err, ErrCut) {
		t.Error("half of it", err)
	}
	for name, bad := range map[string][]byte{"changed": bytes.Repeat([]byte("x"), pack.Len()), "long": append(bytes.Clone(pack.Bytes()), 1)} {
		file = bad
		if _, err := p.Get(ctx, got, "it.tar.gz", func(int) {}); !errors.Is(err, ErrOdd) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if left, _ := os.ReadDir(p.Place()); len(left) != 0 {
		t.Error("a wrong file was left", left)
	}
	if _, err := p.Get(ctx, got, "other.tar.gz", func(int) {}); !errors.Is(err, ErrOdd) {
		t.Error("a file that the note does not name", err)
	}
	file = pack.Bytes()
	at, err := p.Get(ctx, got, "it.tar.gz", func(n int) { last = n })
	if err != nil || last != 100 {
		t.Fatal(err, last)
	}
	to := filepath.Join(t.TempDir(), "new")
	if err := Unpack(at, to); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(to); string(b) != "the program" {
		t.Errorf("%q", b)
	}

	// Once it is installed it is not newer any more.
	keep.Version = "0.2.0"
	if _, is := p.Newer(); is {
		t.Error("it is newer than itself")
	}
}
