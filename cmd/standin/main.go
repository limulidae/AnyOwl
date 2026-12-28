// The stand-in for the companies' servers, for trying the real programs by hand: go run ./cmd/standin 127.0.0.1:9999
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/limulidae/ai-porter/internal/standin"
)

func main() { log.Fatal(http.ListenAndServe(os.Args[1], &standin.Server{})) }
