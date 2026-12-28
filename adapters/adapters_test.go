package adapters_test

import (
	"io/fs"
	"testing"

	"github.com/limulidae/AnyOwl/adapters"
	"github.com/limulidae/AnyOwl/internal/ai"
)

func TestEveryAdapterIsWhole(t *testing.T) {
	all, bad := ai.Load(adapters.Files)
	for _, b := range bad {
		t.Error(b)
	}
	files, _ := fs.Glob(adapters.Files, "*/*.json")
	n := 0
	for _, l := range all {
		n += len(l)
		for i := 1; i < len(l); i++ {
			if l[i].Since() == l[i-1].Since() {
				t.Errorf("%s is there twice", l[i].Path())
			}
		}
	}
	if n != len(files) || n == 0 {
		t.Errorf("%d adapters from %d files", n, len(files))
	}
}
