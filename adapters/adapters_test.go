package adapters_test

import (
	"io/fs"
	"testing"

	"github.com/limulidae/ai-porter/adapters"
	"github.com/limulidae/ai-porter/internal/ai"
)

func TestEveryAdapterIsWhole(t *testing.T) {
	all, bad := ai.Load(adapters.Files)
	for _, b := range bad {
		t.Error(b)
	}
	files, _ := fs.Glob(adapters.Files, "*/v*.json")
	n := 0
	for id, l := range all {
		n += len(l)
		for i := 1; i < len(l); i++ {
			if l[i].Adapter == l[i-1].Adapter {
				t.Errorf("%s has v%d twice", id, l[i].Adapter)
			}
		}
	}
	if n != len(files) || n == 0 {
		t.Errorf("%d adapters from %d files", n, len(files))
	}
}
