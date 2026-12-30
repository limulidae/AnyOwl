package spec_test

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/limulidae/AnyOwl/internal/ai"
	"github.com/limulidae/AnyOwl/internal/desk"
	"github.com/limulidae/AnyOwl/internal/line"
	"github.com/limulidae/AnyOwl/spec"
	door "github.com/limulidae/AnyOwl/test/site"
)

var update = flag.Bool("update", false, "write errors.json anew")

// The table in the program is the one that counts; the file is made from it.
func TestErrors(t *testing.T) {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	e.SetIndent("", "  ")
	if err := e.Encode(desk.Errors); err != nil {
		t.Fatal(err)
	}
	if *update {
		if err := os.WriteFile("errors.json", b.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	if was, _ := spec.Files.ReadFile("errors.json"); !bytes.Equal(was, b.Bytes()) {
		t.Error("errors.json is not what the program says: go test ./spec -update")
	}
}

// What is written down and what is sent have the same names.
func TestSchemaNamesWhatIsSent(t *testing.T) {
	var s struct {
		Defs map[string]struct {
			Properties map[string]any
		} `json:"$defs"`
	}
	b, _ := spec.Files.ReadFile("messages.schema.json")
	if err := json.Unmarshal(b, &s); err != nil {
		t.Fatal(err)
	}
	for name, v := range map[string]any{"question": desk.Question{}, "event": desk.Event{}, "about": desk.About{}, "needs": line.Needs{}} {
		written := s.Defs[name].Properties
		r := reflect.TypeOf(v)
		for i := range r.NumField() {
			n, _, _ := strings.Cut(r.Field(i).Tag.Get("json"), ",")
			if n == "-" {
				continue // It is not sent.
			}
			if written[n] == nil {
				t.Errorf("%s.%s is sent and not written down", name, n)
			}
			delete(written, n)
		}
		for n := range written {
			t.Errorf("%s.%s is written down and never sent", name, n)
		}
	}
	can, _ := s.Defs["about"].Properties["can"].(map[string]any)
	_ = can
	if n := reflect.TypeOf(ai.Can{}).NumField(); n != 7 {
		t.Errorf("can has %d fields; the schema lists 7", n)
	}
	var o map[string]any
	b, _ = spec.Files.ReadFile("http.openapi.json")
	if err := json.Unmarshal(b, &o); err != nil {
		t.Fatal(err)
	}
}

func TestCasesAgainstTheDemo(t *testing.T) {
	site := door.New("Tea house")
	web := httptest.NewServer(site)
	defer web.Close()
	ctx, end := context.WithTimeout(context.Background(), 30*time.Second)
	defer end()
	asking := make(chan *door.Asked, 1)
	now := func() *door.Asked { a := <-asking; asking <- a; return a }
	person := spec.Person{
		Ask: func() {
			select {
			case <-asking:
			default:
			}
			go func() {
				a, err := site.Ask(ctx, "mei", map[string]any{"text": "Count"})
				if err != nil {
					t.Error(err)
				}
				asking <- a
			}()
		},
		Stop: func() { site.Stop("mei", now().ID()) },
		Shows: func(want string) error {
			asked := now()
			for {
				select {
				case e := <-asked.Events:
					if e["type"] == "text" && strings.Contains(fmt.Sprint(e["text"]), "NOT THIS") {
						return fmt.Errorf("somebody else's words are shown")
					}
					if e["type"] == "done" && e["text"] == want || e["type"] == "error" && e["message"] == want {
						return nil
					}
				case <-ctx.Done():
					return ctx.Err()
				}
			}
		},
	}
	n := 0
	spec.Play(ctx, "ws"+strings.TrimPrefix(web.URL, "http")+"/owl", site.Code("mei"), person, func(name string, err error) {
		n++
		if err != nil {
			t.Errorf("%s: %v", name, err)
		}
	})
	if n != 5 {
		t.Errorf("%d cases were played", n)
	}
}
