// Command sign signs what AnyOwl gives out. All keys come from one secret, SIGNING_KEY: a long random text.
//
//	go run ./pack/sign adapters <serial> > adapters.json   the bundle of adapters that AnyOwl fetches; the serial goes up
//	go run ./pack/sign adapters-key                        what belongs into internal/update/update.go, as PublicKey
//	go run ./pack/sign apt-key > anyowl.asc                the key by which APT knows our packages
//	go run ./pack/sign apt < Release > InRelease           a list for APT, with its signature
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
	"io/fs"
	"os"
	"strconv"
	"time"

	"github.com/limulidae/AnyOwl/adapters"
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
	case what == "adapters" && len(args) == 2:
		serial, err := strconv.Atoi(args[1])
		if err != nil {
			return err
		}
		k, err := key("adapters")
		if err != nil {
			return err
		}
		out, err := bundle(serial, k)
		if err != nil {
			return err
		}
		_, err = os.Stdout.Write(out)
		return err
	case what == "adapters-key" && len(args) == 1:
		k, err := key("adapters")
		if err == nil {
			fmt.Println(public(k))
		}
		return err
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
	}
	return errors.New("use: sign adapters <serial> | adapters-key | apt-key | apt")
}

func public(k ed25519.PrivateKey) string {
	return base64.StdEncoding.EncodeToString(k.Public().(ed25519.PublicKey))
}

func bundle(serial int, k ed25519.PrivateKey) ([]byte, error) {
	b := update.Bundle{Serial: serial, Made: time.Now().UTC().Format("2006-01-02")}
	files, _ := fs.Glob(adapters.Files, "*/*.json")
	for _, f := range files {
		raw, err := fs.ReadFile(adapters.Files, f)
		if err != nil {
			return nil, err
		}
		b.Adapters = append(b.Adapters, json.RawMessage(raw))
	}
	update.PublicKey = public(k)
	out, err := update.Sign(b, k)
	if err != nil {
		return nil, err
	}
	_, _, err = update.Open(out)
	return out, err
}
