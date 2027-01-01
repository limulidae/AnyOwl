package line

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/limulidae/AnyOwl/adapters"
	"github.com/limulidae/AnyOwl/internal/ai"
	"github.com/limulidae/AnyOwl/internal/desk"
	"github.com/limulidae/AnyOwl/internal/keep"
	"github.com/limulidae/AnyOwl/internal/standin"
)

// wire is a phone line in memory: what the test says, and what was said back.
type wire struct {
	in  chan []byte
	mu  sync.Mutex
	out [][]byte
}

func (w *wire) Send(b []byte) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.out = append(w.out, append([]byte(nil), b...))
	return nil
}

func (w *wire) Read() ([]byte, error) {
	b, ok := <-w.in
	if !ok {
		return nil, errors.New("gone")
	}
	return b, nil
}

func (w *wire) Close(int, string) {}

func (w *wire) said() []map[string]any {
	w.mu.Lock()
	defer w.mu.Unlock()
	var out []map[string]any
	for _, b := range w.out {
		var m map[string]any
		if json.Unmarshal(b, &m) == nil {
			out = append(out, m)
		}
	}
	return out
}

// A question over a phone line is noted and answered with waiting the moment it arrives, before any
// check or probe, and every layer after that leaves its own line in the debug record.
func TestPhoneAskSaysWaitingAtOnce(t *testing.T) {
	k, err := keep.Open(filepath.Join(t.TempDir(), "keep"))
	if err != nil {
		t.Fatal(err)
	}
	defer k.Close()
	model := httptest.NewServer(&standin.Server{})
	defer model.Close()
	all, _ := ai.Load(adapters.Files)
	d := desk.New(k, map[string][]ai.Spec{"ollama": all["ollama"]})
	defer d.Halt()
	_ = k.SetAI("ollama", keep.AI{Address: model.URL + "/v1"})
	a, _, err := k.Add(keep.App{Kind: keep.Phone, Name: "Phone", Rights: keep.Rights{Most: 10, Choose: true}})
	if err != nil {
		t.Fatal(err)
	}
	ctx, end := context.WithCancel(context.Background())
	defer end()
	l := New(ctx, k, d)
	w := &wire{in: make(chan []byte, 4)}
	served := make(chan error, 1)
	go func() { served <- l.Serve(ctx, w, a.ID) }()
	w.in <- []byte(`{"type":"ask","id":"q1","ai":"ollama","only":true,"remember":true,"text":"<<say hello>>"}`)
	w.in <- []byte(`{"type":"ping"}`)

	deadline := time.Now().Add(10 * time.Second)
	waitingAt, doneAt := -1, -1
	for time.Now().Before(deadline) && doneAt < 0 {
		for i, m := range w.said() {
			if m["type"] == "waiting" && m["id"] == "q1" && waitingAt < 0 {
				waitingAt = i
			}
			if m["type"] == "done" && m["id"] == "q1" {
				doneAt = i
			}
		}
		if doneAt < 0 {
			time.Sleep(20 * time.Millisecond)
		}
	}
	if waitingAt < 0 {
		t.Fatal("no waiting event for the question", w.said())
	}
	if doneAt < 0 {
		t.Fatal("question never answered", w.said())
	}
	close(w.in)
	<-served

	raw, err := os.ReadFile(k.Debug().Path())
	if err != nil {
		t.Fatal(err)
	}
	record := string(raw)
	seen, received, entered := strings.Index(record, `"ask_seen"`), strings.Index(record, `"ask_received"`), strings.Index(record, `"ask_entered"`)
	if seen < 0 || received < 0 || entered < 0 || !(seen < received && received < entered) {
		t.Fatalf("layers out of order or missing: seen=%d received=%d entered=%d\n%s", seen, received, entered, record)
	}
}
