// The stand-in for the companies' servers, for trying the real programs by hand: go run ./test/standin 127.0.0.1:9999
// After the address may come pairs: a piece of a question, and what to do when it is asked, like "<<wait 5>>".
// MODELS=one,two gives it other names.
package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/limulidae/AnyOwl/internal/standin"
)

func main() {
	known := map[string]string{}
	for rest := os.Args[2:]; len(rest) > 1; rest = rest[2:] {
		known[rest[0]] = rest[1]
	}
	models := strings.FieldsFunc(os.Getenv("MODELS"), func(r rune) bool { return r == ',' })
	log.Fatal(http.ListenAndServe(os.Args[1], &standin.Server{Known: known, Models: models}))
}
