// Command reads prints the adapters among those in a folder that this AnyOwl cannot read. It is put into the source of an AnyOwl that is out,
// and says there which of the new adapters that one would refuse: go run ./pack/adapters/reads <folder>
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/limulidae/AnyOwl/internal/ai"
)

func main() {
	files, _ := filepath.Glob(filepath.Join(os.Args[1], "*", "*.json"))
	if len(files) == 0 {
		fmt.Fprintln(os.Stderr, "there are no adapters")
		os.Exit(1)
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if _, err := ai.Parse(b); err != nil {
			fmt.Fprintln(os.Stderr, err)
			fmt.Println(filepath.Base(filepath.Dir(f)) + "/" + filepath.Base(f))
		}
	}
}
