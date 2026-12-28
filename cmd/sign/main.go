// Command sign makes the bundle of adapters that ai-porter fetches: go run ./cmd/sign <serial> > adapters.json
// ADAPTERS_KEY holds the private key. go run ./cmd/sign new makes a pair.
package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"strconv"
	"time"

	"github.com/limulidae/ai-porter/adapters"
	"github.com/limulidae/ai-porter/internal/update"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) == 2 && os.Args[1] == "new" {
		public, private, err := ed25519.GenerateKey(nil)
		if err != nil {
			return err
		}
		fmt.Printf("Into internal/update/update.go, as PublicKey: %s\nA secret of the repository, ADAPTERS_KEY:       %s\n",
			base64.StdEncoding.EncodeToString(public), base64.StdEncoding.EncodeToString(private))
		return nil
	}
	if len(os.Args) != 2 {
		return fmt.Errorf("use: sign <serial>, a number that goes up")
	}
	serial, err := strconv.Atoi(os.Args[1])
	if err != nil {
		return err
	}
	key, err := base64.StdEncoding.DecodeString(os.Getenv("ADAPTERS_KEY"))
	if err != nil || len(key) != ed25519.PrivateKeySize {
		return fmt.Errorf("ADAPTERS_KEY is not a private key")
	}
	b := update.Bundle{Serial: serial, Made: time.Now().UTC().Format("2006-01-02")}
	files, _ := fs.Glob(adapters.Files, "*/v*.json")
	for _, f := range files {
		raw, err := fs.ReadFile(adapters.Files, f)
		if err != nil {
			return err
		}
		b.Adapters = append(b.Adapters, json.RawMessage(raw))
	}
	update.PublicKey = base64.StdEncoding.EncodeToString(ed25519.PrivateKey(key).Public().(ed25519.PublicKey))
	out, err := update.Sign(b, key)
	if err != nil {
		return err
	}
	if _, _, err := update.Open(out); err != nil {
		return err
	}
	_, err = os.Stdout.Write(out)
	return err
}
