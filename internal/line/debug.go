package line

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/limulidae/AnyOwl/internal/debuglog"
)

// logged is a line that writes down what goes over it in kind and size, never in words: a question, an answer
// and a secret all look the same here, a type and a number of bytes.
type logged struct {
	Wire
	log   *debuglog.Logger
	app   string
	via   string // site or phone
	began time.Time
	mu    sync.Mutex
	in    int
	out   int
	inB   int64
	outB  int64
	pings int
}

// Logged wraps a line so that what is said over it is noted. Serve does it itself; what is said before Serve,
// while a phone is still being paired, goes through this too.
func Logged(c Wire, log *debuglog.Logger, app, via string) Wire {
	if w, ok := c.(*logged); ok {
		return w
	}
	return &logged{Wire: c, log: log, app: app, via: via, began: time.Now()}
}

// meta is what may be said of a message: its type, which question it belongs to, and the AI, model and effort
// it names. Nothing else in it is read.
func meta(b []byte) (kind, id, ai, model, effort, code string) {
	var m map[string]json.RawMessage
	if json.Unmarshal(b, &m) != nil {
		return "?", "", "", "", "", ""
	}
	get := func(name string) string {
		var s string
		_ = json.Unmarshal(m[name], &s)
		return debuglog.Clip(s, 150)
	}
	return get("type"), get("id"), get("ai"), get("model"), get("effort"), get("code")
}

func (w *logged) note(dir string, b []byte, err error) {
	kind, id, ai, model, effort, code := meta(b)
	w.mu.Lock()
	if dir == "in" {
		w.in, w.inB = w.in+1, w.inB+int64(len(b))
		if kind == "ping" {
			w.pings++
		}
	} else {
		w.out, w.outB = w.out+1, w.outB+int64(len(b))
	}
	w.mu.Unlock()
	pairs := []any{"app", w.app, "via", w.via, "dir", dir, "type", kind, "bytes", len(b)}
	if id != "" {
		pairs = append(pairs, "id", id)
	}
	if ai != "" {
		pairs = append(pairs, "ai", ai)
	}
	if model != "" {
		pairs = append(pairs, "model", model)
	}
	if effort != "" {
		pairs = append(pairs, "effort", effort)
	}
	if code != "" {
		pairs = append(pairs, "code", code)
	}
	if err != nil {
		pairs = append(pairs, "error", err.Error())
	}
	w.log.Log("message", pairs...)
}

func (w *logged) Send(b []byte) error {
	err := w.Wire.Send(b)
	w.note("out", b, err)
	return err
}

func (w *logged) Read() ([]byte, error) {
	b, err := w.Wire.Read()
	if err == nil {
		w.note("in", b, nil)
	}
	return b, err
}

// summary is the whole line in numbers: how much went each way, and how long it stood.
func (w *logged) summary() []any {
	w.mu.Lock()
	defer w.mu.Unlock()
	return []any{"app", w.app, "via", w.via, "ms", time.Since(w.began).Milliseconds(),
		"in", w.in, "in_bytes", w.inB, "out", w.out, "out_bytes", w.outB, "pings", w.pings}
}
