// Package demo is a small chat site with the door a site needs. `anyowl demo` starts it on this computer, so that anyone can see
// the whole way without a site of their own; the tests use the same one. examples/chat-site is the same thing written for others to copy.
package demo

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/limulidae/AnyOwl/internal/keep"
	"github.com/limulidae/AnyOwl/internal/ws"
)

// Site is the site's side of the protocol (spec/README.md).
type Site struct {
	App, About string
	Web        bool
	Words      func(lang string) map[string]string // What the page says in a language, for those that are not English.
	File       string                              // Where the links are kept; empty to forget them at the end.
	mu         sync.Mutex
	codes      map[string]pass
	refused    map[string]bool   // Who said no when their AnyOwl asked, until they get a new code.
	tokens     map[string]string // Digest of the token, and whose it is.
	lines      []*computer       // The one that connected last comes first.
	open       map[string]*Asked
	came       chan struct{} // Closed and made anew when a computer connects.
}

type pass struct {
	user  string
	until time.Time
}

type computer struct {
	key    string // The digest of its token: which computer it is.
	c      *ws.Conn
	ready  bool
	status json.RawMessage
	user   string
}

// Asked is a question that waits for its answer.
type Asked struct {
	Events chan map[string]any
	ask    map[string]any
	seen   int
	to     string // The computer that was asked. Another is not asked the same.
	user   string
}

func NewSite(app string) *Site {
	return &Site{App: app, came: make(chan struct{}), codes: map[string]pass{}, open: map[string]*Asked{}, refused: map[string]bool{}, tokens: map[string]string{}}
}

func hash(s string) string {
	d := sha256.Sum256([]byte(s))
	return hex.EncodeToString(d[:])
}

// Read takes up the links that were kept.
func (s *Site) Read() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if b, err := os.ReadFile(s.File); err == nil {
		_ = json.Unmarshal(b, &s.tokens)
	}
}

func (s *Site) write() {
	if s.File != "" {
		b, _ := json.Marshal(s.tokens)
		_ = keep.WriteFile(s.File, b)
	}
}

// Linked tells whether a person linked a computer, on or off.
func (s *Site) Linked(user string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, u := range s.tokens {
		if u == user {
			return true
		}
	}
	return false
}

// Refused tells whether a person said no since they got their last code.
func (s *Site) Refused(user string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.refused[user]
}

// Code is for the person who is signed in: good once, for ten minutes.
func (s *Site) Code(user string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	code := keep.Code(10)
	delete(s.refused, user)
	s.codes[code] = pass{user, time.Now().Add(10 * time.Minute)}
	return code
}

// ServeHTTP is the door.
func (s *Site) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	c, err := ws.Accept(w, r)
	if err != nil {
		return
	}
	defer c.Close(1000, "")
	say := func(v any) error {
		b, _ := json.Marshal(v)
		return c.Send(b)
	}
	hear := func() (m struct{ Type, Code, Token, Computer string }) {
		if b, err := c.Read(); err == nil {
			_ = json.Unmarshal(b, &m)
		}
		return
	}
	hello := hear()
	if hello.Type != "hello" {
		return
	}
	if hello.Code != "" {
		s.mu.Lock()
		code := strings.ToUpper(hello.Code)
		p, ok := s.codes[code]
		delete(s.codes, code)
		s.mu.Unlock()
		if !ok || time.Now().After(p.until) {
			_ = say(map[string]any{"type": "refused"})
			return
		}
		_ = say(map[string]any{"type": "who", "app": s.App, "about": s.About, "account": p.user, "needs": map[string]any{"daily": 50, "web": s.Web}})
		if a := hear().Type; a != "agree" {
			s.mu.Lock()
			s.refused[p.user] = a == "no"
			s.mu.Unlock()
			return
		}
		token := keep.Random(32)
		s.mu.Lock()
		s.tokens[hash(token)] = p.user
		s.write()
		s.mu.Unlock()
		_ = say(map[string]any{"type": "linked", "token": token})
		return
	}
	s.mu.Lock()
	user, ok := s.tokens[hash(hello.Token)]
	s.mu.Unlock()
	if !ok {
		_ = say(map[string]any{"type": "refused"})
		return
	}
	if say(map[string]any{"type": "welcome"}) != nil {
		return
	}
	me := &computer{c: c, key: hash(hello.Token), user: user}
	s.mu.Lock()
	s.lines = append([]*computer{me}, s.lines...)
	// What was asked and not answered is asked again; it goes on from the last event that arrived.
	for _, a := range s.open {
		if a.to == me.key {
			a.ask["seen"] = a.seen
			_ = say(a.ask)
		}
	}
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.lines = slices.DeleteFunc(s.lines, func(l *computer) bool { return l == me })
		s.mu.Unlock()
	}()
	for {
		b, err := c.Read()
		if err != nil {
			return
		}
		var e map[string]any
		if json.Unmarshal(b, &e) != nil {
			return
		}
		s.mu.Lock()
		if e["type"] == "status" {
			me.ready, me.status = e["ready"] == true, b
			close(s.came)
			s.came = make(chan struct{})
			s.mu.Unlock()
			continue
		}
		if e["type"] == "bye" {
			delete(s.tokens, me.key)
			s.write()
			s.mu.Unlock()
			return
		}
		id, _ := e["id"].(string)
		a := s.open[id]
		n, _ := e["n"].(float64)
		if a == nil || a.to != me.key || n > 0 && int(n) <= a.seen {
			s.mu.Unlock()
			continue
		}
		a.seen = max(a.seen, int(n))
		if e["type"] == "done" || e["type"] == "error" {
			delete(s.open, id)
		}
		s.mu.Unlock()
		a.Events <- e
	}
}

// Status is what a person's computer last said of itself; nil when none is connected.
func (s *Site) Status(user string) json.RawMessage {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, l := range s.lines {
		if l.user == user && l.status != nil {
			return l.status
		}
	}
	return nil
}

// Ask puts a question to this person's own computer.
func (s *Site) Ask(ctx context.Context, user string, ask map[string]any) (*Asked, error) {
	until := time.After(75 * time.Second)
	for {
		s.mu.Lock()
		var to *computer
		for _, l := range s.lines {
			if l.user == user && (to == nil || l.ready && !to.ready) {
				to = l
			}
		}
		if to != nil && to.status != nil {
			a := &Asked{Events: make(chan map[string]any, 100_000), ask: ask, to: to.key, user: user}
			ask["type"] = "ask"
			if ask["id"] == nil {
				ask["id"] = keep.Random(9)
			}
			s.open[ask["id"].(string)] = a
			b, _ := json.Marshal(ask)
			s.mu.Unlock()
			_ = to.c.Send(b)
			return a, nil
		}
		came := s.came
		s.mu.Unlock()
		select {
		case <-came:
		case <-until:
			return nil, errors.New("no computer is connected")
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

// Stop ends a question.
func (s *Site) Stop(user, id string) {
	b, _ := json.Marshal(map[string]any{"type": "stop", "id": id})
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, l := range s.lines {
		if l.user == user {
			_ = l.c.Send(b)
		}
	}
}

// Break hangs up on everyone, as a server does that is replaced.
func (s *Site) Break() {
	s.mu.Lock()
	lines := slices.Clone(s.lines)
	s.mu.Unlock()
	for _, l := range lines {
		l.c.Close(1012, "restarting")
	}
}

// ID is the question's name.
func (a *Asked) ID() string { return a.ask["id"].(string) }

// Say sends words as they are; the tests send odd ones.
func (s *Site) Say(user, text string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, l := range s.lines {
		if l.user == user {
			_ = l.c.Send([]byte(text))
		}
	}
}
