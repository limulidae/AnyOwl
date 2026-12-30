// Command sign signs what AnyOwl gives out. All keys come from one secret, SIGNING_KEY: a long random text.
//
//	go run ./pack/sign adapters < bundle > adapters.json   the adapters that AnyOwl fetches; go run ./pack/adapters makes the bundle
//	go run ./pack/sign adapters-good adapters.json         whether it is signed with the key that AnyOwl knows
//	go run ./pack/sign adapters-key                        what belongs into internal/update/update.go, as PublicKey
//	go run ./pack/sign news 0.1.0 dist > news.json         what AnyOwl reads to see that this version is newer, and to know its files
//	go run ./pack/sign news-good 0.1.0 dist                whether dist/news.json is right, and signed with the key that AnyOwl knows
//	go run ./pack/sign apt-key > anyowl.asc                the key by which APT knows our packages
//	go run ./pack/sign apt < Release > InRelease           a list for APT, with its signature
//	go run ./pack/sign file <signature> [<file>]           a signature in a file of its own, for RPM; readable letters if it ends with .asc
package main

import (
	"crypto/ed25519"
	"crypto/pbkdf2"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/limulidae/AnyOwl/internal/update"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// key gives each use a key of its own, always the same one from the same secret.
func key(use string) (ed25519.PrivateKey, error) {
	secret := os.Getenv("SIGNING_KEY")
	seen := map[rune]bool{}
	for _, c := range secret {
		seen[c] = true
	}
	if len(secret) < 40 || len(seen) < 16 {
		return nil, errors.New("the secret SIGNING_KEY is missing, or it is not a long random text (40 characters or more)")
	}
	seed, err := pbkdf2.Key(sha256.New, secret, []byte("AnyOwl "+use), 1_000_000, ed25519.SeedSize)
	if err != nil {
		return nil, err
	}
	return ed25519.NewKeyFromSeed(seed), nil
}

func run(args []string) error {
	what := ""
	if len(args) > 0 {
		what = args[0]
	}
	switch {
	case what == "adapters" && len(args) == 1:
		k, err := key("adapters")
		if err != nil {
			return err
		}
		out, err := bundle(os.Stdin, k)
		if err != nil {
			return err
		}
		_, err = os.Stdout.Write(out)
		return err
	case what == "adapters-good" && len(args) == 2:
		b, err := os.ReadFile(args[1])
		if err != nil {
			return err
		}
		_, _, err = update.Open(b)
		return err
	case what == "adapters-key" && len(args) == 1:
		k, err := key("adapters")
		if err == nil {
			fmt.Println(public(k))
		}
		return err
	case what == "news" && len(args) == 3:
		k, err := key("adapters")
		if err != nil {
			return err
		}
		out, err := news(args[1], args[2], k)
		if err != nil {
			return err
		}
		_, err = os.Stdout.Write(out)
		return err
	case what == "news-good" && len(args) == 3:
		return newsGood(args[1], args[2])
	case what == "apt-key" && len(args) == 1:
		k, err := key("apt")
		if err == nil {
			fmt.Print(armor("PUBLIC KEY BLOCK", newPGP(k).public()))
		}
		return err
	case what == "apt" && len(args) == 1:
		k, err := key("apt")
		if err != nil {
			return err
		}
		text, err := io.ReadAll(os.Stdin)
		if err == nil {
			fmt.Print(newPGP(k).clearsign(string(text), time.Now()))
		}
		return err
	case what == "file" && (len(args) == 2 || len(args) == 3):
		k, err := key("apt")
		if err != nil {
			return err
		}
		from := os.Stdin
		if len(args) == 3 && args[2] != "-" {
			if from, err = os.Open(args[2]); err != nil {
				return err
			}
		}
		b, err := io.ReadAll(from)
		if err != nil {
			return err
		}
		return os.WriteFile(args[1], newPGP(k).beside(b, time.Now(), strings.HasSuffix(args[1], ".asc")), 0o644)
	}
	return errors.New("use: sign adapters | adapters-good <file> | adapters-key | news <version> <folder> | news-good <version> <folder> | apt-key | apt | file <signature> [<file>]")
}

func public(k ed25519.PrivateKey) string {
	return base64.StdEncoding.EncodeToString(k.Public().(ed25519.PublicKey))
}

func bundle(from io.Reader, k ed25519.PrivateKey) ([]byte, error) {
	var b update.Bundle
	d := json.NewDecoder(from)
	d.DisallowUnknownFields()
	if err := d.Decode(&b); err != nil {
		return nil, err
	}
	if b.Serial < 1 || b.Made == "" || len(b.Adapters) == 0 {
		return nil, errors.New("this is no bundle of adapters")
	}
	update.PublicKey = public(k)
	out, err := update.Sign(b, k)
	if err != nil {
		return nil, err
	}
	_, _, err = update.Open(out)
	return out, err
}

// news says what is new (pack/new.json, one line in each language of the page), and by what each file that AnyOwl may download is known.
func news(version, dir string, k ed25519.PrivateKey) ([]byte, error) {
	b, err := os.ReadFile(filepath.Join("pack", "new.json"))
	if err != nil {
		return nil, err
	}
	n := update.News{Version: version, Made: time.Now().UTC().Format(time.DateOnly), New: map[string]string{}}
	var all map[string]any
	if err := json.Unmarshal(b, &all); err != nil {
		return nil, err
	}
	for k, v := range all {
		if s, ok := v.(string); ok { // "list" is for the page of that version itself.
			n.New[k] = s
		}
	}
	number, _, _ := strings.Cut(version, "-")
	// What is only tried out may have no number of its own yet.
	if is := n.New["version"]; is != number && !(is == "" && number != version) || n.New["en"] == "" {
		return nil, errors.New("pack/new.json does not say what is new in " + number)
	}
	delete(n.New, "version")
	if n.Files, err = files(dir); err != nil {
		return nil, err
	}
	update.PublicKey = public(k)
	out, err := update.SignNews(n, k)
	if err != nil {
		return nil, err
	}
	_, err = update.OpenNews(out)
	return out, err
}

// files are those that AnyOwl downloads to update itself.
func files(dir string) (map[string]update.File, error) {
	out := map[string]update.File{}
	for _, like := range []string{"*.msi", "*.tar.gz"} {
		found, _ := filepath.Glob(filepath.Join(dir, like))
		for _, f := range found {
			b, err := os.ReadFile(f)
			if err != nil {
				return nil, err
			}
			out[filepath.Base(f)] = update.File{SHA256: fmt.Sprintf("%x", sha256.Sum256(b)), Size: int64(len(b))}
		}
	}
	if len(out) == 0 {
		return nil, errors.New("no files are in " + dir)
	}
	return out, nil
}

func newsGood(version, dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, "news.json"))
	if err != nil {
		return err
	}
	n, err := update.OpenNews(b)
	if err != nil {
		return err
	}
	have, err := files(dir)
	if err != nil {
		return err
	}
	if n.Version != version || !maps.Equal(n.Files, have) {
		return errors.New("news.json does not fit the files")
	}
	return nil
}
