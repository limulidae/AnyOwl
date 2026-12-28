// The stand-in for the companies' servers, for trying the real programs by hand: go run ./cmd/standin 127.0.0.1:9999
// After the address may come pairs: a piece of a question, and what to do when it is asked, like "<<wait 5>>".
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/limulidae/AnyOwl/internal/standin"
)

func main() {
	known := map[string]string{}
	for rest := os.Args[2:]; len(rest) > 1; rest = rest[2:] {
		known[rest[0]] = rest[1]
	}
	log.Fatal(http.ListenAndServe(os.Args[1], &standin.Server{Known: known}))
}
