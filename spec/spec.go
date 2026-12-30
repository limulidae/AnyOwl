// Package spec holds the protocol's machine-readable parts and plays its cases. The protocol itself is README.md beside it: nothing
// here is needed to implement it.
package spec

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"strings"
	"time"

	"github.com/limulidae/AnyOwl/internal/ws"
)

//go:embed cases/*.json errors.json phone.json messages.schema.json http.openapi.json
var Files embed.FS

type step struct {
	Owl   map[string]any
	Site  map[string]any
	Line  string
	Do    string
	Shows string
}

// Person does at the site what a case asks for.
type Person struct {
	Ask   func()
	Stop  func()
	Shows func(words string) error
	// Patience is how long the person is waited for.
	Patience time.Duration
}

// Play plays every case against a site's door, in the owl's part. It tells of each case as it ends.
func Play(ctx context.Context, door, code string, person Person, tell func(name string, err error)) {
	if person.Patience == 0 {
		person.Patience = 2 * time.Minute
	}
	names, _ := fs.Glob(Files, "cases/*.json")
	known := map[string]string{"code": code}
	for _, n := range names {
		b, _ := Files.ReadFile(n)
		var steps []step
		err := json.Unmarshal(b, &steps)
		if err == nil {
			err = play(ctx, door, steps, known, person)
		}
		tell(strings.TrimSuffix(strings.TrimPrefix(n, "cases/"), ".json"), err)
		if err != nil && n == names[0] {
			return // Nothing goes on without a link.
		}
	}
}

func play(ctx context.Context, door string, steps []step, known map[string]string, person Person) (err error) {
	delete(known, "id") // Each case has its own question.
	var c *ws.Conn
	heard := make(chan map[string]any, 100)
	defer func() {
		if c != nil {
			c.Close(1000, "")
		}
	}()
	answer := "" // For a question with a schema: an answer that fits it.
	for i, s := range steps {
		at := func(f string, a ...any) error { return fmt.Errorf("step %d: %s", i+1, fmt.Sprintf(f, a...)) }
		switch {
		case s.Line == "opens":
			if c != nil {
				c.Close(1000, "")
			}
			dial, end := context.WithTimeout(ctx, 10*time.Second)
			c, err = ws.Dial(dial, door, http.Header{})
			end()
			if err != nil {
				return at("the connection failed: %v", err)
			}
			heard = make(chan map[string]any, 100)
			go func(c *ws.Conn, heard chan map[string]any) {
				defer close(heard)
				for {
					b, err := c.Read()
					if err != nil {
						return
					}
					var m map[string]any
					if json.Unmarshal(b, &m) == nil {
						heard <- m
					}
				}
			}(c, heard)
		case s.Line == "breaks":
			time.Sleep(300 * time.Millisecond) // A busy site may not have read the last words yet.
			c.Break()
		case s.Line == "closed":
			select {
			case m, open := <-heard:
				if open {
					return at("the site should have closed the connection, but it sent %v", m)
				}
			case <-time.After(15 * time.Second):
				return at("the site did not close the connection")
			}
		case s.Owl != nil:
			say := fill(s.Owl, known).(map[string]any)
			if answer != "" && say["id"] == known["id"] {
				switch say["type"] {
				case "text": // The first piece, and later the rest.
					if say["text"] = answer[:1]; s.Owl["n"] != 2.0 {
						say["text"] = answer[1:]
					}
				case "done":
					say["text"], say["json"] = answer, json.RawMessage(answer)
				}
			}
			b, _ := json.Marshal(say)
			if err := c.Send(b); err != nil {
				return at("the site closed the connection")
			}
		case s.Site != nil:
			late := time.After(person.Patience)
			if s.Site["type"] != "ask" && s.Site["type"] != "stop" { // A person may be doing these by hand.
				late = time.After(10 * time.Second)
			}
			for {
				var m map[string]any
				var open bool
				select {
				case m, open = <-heard:
				case <-late:
					return at("%s. Expected %s, but nothing came", lacks(s.Site), short(s.Site))
				}
				if !open {
					return at("expected %s, but the site closed the connection", short(s.Site))
				}
				if m["type"] == "ping" {
					continue
				}
				if why := fits(m, s.Site, known); why != "" {
					if m["type"] == "refused" && s.Site["type"] == "who" {
						return at("the site does not accept this code. Each code works once, within ten minutes. Get a new one on the site")
					}
					return at("expected %s, but got %s: %s", short(s.Site), short(m), why)
				}
				if schema, ok := m["schema"]; ok && m["type"] == "ask" {
					b, _ := json.Marshal(Sample(schema, whole(steps)))
					answer = string(b)
				}
				break
			}
		case s.Do == "ask" && person.Ask != nil:
			person.Ask()
		case s.Do == "stop" && person.Stop != nil:
			person.Stop()
		case s.Shows != "" && person.Shows != nil:
			shows := s.Shows
			if answer != "" && !strings.Contains(answer, shows) {
				shows = "" // The schema has no place for words.
			}
			if err := person.Shows(shows); err != nil {
				return at("%v", err)
			}
		}
	}
	return nil
}

// whole is the answer that a case gives in words.
func whole(steps []step) string {
	for _, s := range steps {
		if t, ok := s.Owl["text"].(string); ok && s.Owl["type"] == "done" {
			return t
		}
	}
	return ""
}

// lacks says in words what a site did not do.
func lacks(want map[string]any) string {
	switch {
	case want["type"] == "ask" && want["seen"] != nil:
		return "after the connection broke, your site did not send the question again"
	case want["type"] == "ask":
		return "your site did not send the question"
	case want["type"] == "stop":
		return "your site did not send the stop"
	case want["type"] == "who":
		return "your site did not answer the code"
	case want["type"] == "welcome":
		return "your site did not accept the token"
	case want["type"] == "refused":
		return "your site did not refuse"
	}
	return "your site did not answer"
}

func short(m map[string]any) string { b, _ := json.Marshal(m); return string(b) }

func fill(v any, known map[string]string) any {
	switch x := v.(type) {
	case map[string]any:
		out := map[string]any{}
		for k, e := range x {
			out[k] = fill(e, known)
		}
		return out
	case string:
		if n, ok := strings.CutPrefix(x, "$"); ok {
			return known[n]
		}
	}
	return v
}

func fits(got, want map[string]any, known map[string]string) string {
	for k, w := range want {
		g, there := got[k]
		s, _ := w.(string)
		name, bind := strings.CutPrefix(s, "$")
		switch {
		case !there || g == nil || g == "":
			return k + " is missing"
		case s == "*":
		case bind:
			v, ok := g.(string)
			if !ok {
				return k + " should be a string"
			}
			if was, ok := known[name]; ok && was != v {
				return k + " is not the same as before"
			}
			known[name] = v
		case fmt.Sprint(g) != fmt.Sprint(w):
			return fmt.Sprintf("%s should be %v", k, w)
		}
	}
	return ""
}
