package ai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/limulidae/AnyOwl/internal/keep"
)

// Accounts is how a program says who is signed in to it and with which plan. It is asked in its own words. AnyOwl reads no sign-in itself.
type Accounts struct {
	Probe
	// Framed is for a program that puts the length before each message, and goes on until it is ended.
	Framed bool   `json:"framed,omitempty"`
	Who    string `json:"who,omitempty"` // Where the answer has the address or name of the account. "a|b" is a, or else b.
	Of     string `json:"of,omitempty"`  // The organization.
	Plan   string `json:"plan,omitempty"`
	// Plans are the program's names for the plans, and what the company calls them. One that is not here is not shown.
	Plans map[string]string `json:"plans,omitempty"`
}

// Account is whose plan an AI uses. Only the person's own page has it: no app is told, and it is in no log.
type Account struct {
	Who  string `json:"who,omitempty"`
	Of   string `json:"of,omitempty"`
	Plan string `json:"plan,omitempty"`
}

// planLike is what a plan may be called where the program says it in the company's own words.
var planLike = regexp.MustCompile(`^[A-Z][\w+]*( [\w+]+){0,3}$`)

// Account asks a program who is signed in. No AI is asked, and nothing is used up.
func (c *CLI) Account(ctx context.Context, specs []Spec, set Set) (out Account) {
	all := c.real(specs, set)
	if len(all) == 0 {
		return out
	}
	h := c.hold(ctx, specs, set, all[0])
	if h.trouble != nil {
		return out
	}
	for _, a := range h.spec.Account {
		look := func(v any) {
			first := func(paths string) string {
				for _, p := range strings.Split(paths, "|") {
					if w := words(at(v, p)); p != "" && w != "" {
						return keep.Clip(strings.Join(strings.Fields(w), " "), 120)
					}
				}
				return ""
			}
			if w := first(a.Who); w != "" {
				out.Who = w
			}
			// Someone alone has an organization too, named after them.
			if of := first(a.Of); of != "" && (out.Who == "" || !strings.Contains(of, out.Who)) {
				out.Of = of
			}
			if p := first(a.Plan); a.Plans[p] != "" {
				out.Plan = a.Plans[p]
			} else if a.Plans == nil && planLike.MatchString(p) && !strings.Contains(p, "_") {
				out.Plan = p
			}
		}
		env := c.environmentOf(h.spec, set, "")
		switch {
		case a.Framed:
			framed(h.command, env, a.Probe, look)
		case len(a.Say) > 0:
			listen(h.command, env, a.Probe, nil, look)
		default:
			said, _ := short(ctx, h.command, env, a.Run...)
			var v any
			if json.Unmarshal([]byte(said), &v) == nil {
				look(v)
			}
		}
	}
	return out
}

// framed is `listen` for a program that puts the length before each message. It is told all at once, and ended when it has answered.
func framed(command, env []string, ask Probe, hear func(any)) {
	p, in, from, err := begin(command, ask.Run, env, os.TempDir(), "", nil)
	if err != nil {
		return
	}
	over := make(chan struct{})
	go func() {
		defer close(over)
		lines := bufio.NewReader(from)
		for {
			length := 0
			for {
				line, err := lines.ReadString('\n')
				if err != nil {
					return
				}
				line = strings.TrimSpace(line)
				if n, ok := strings.CutPrefix(strings.ToLower(line), "content-length:"); ok {
					length, _ = strconv.Atoi(strings.TrimSpace(n))
				}
				if line == "" && length > 0 {
					break
				}
			}
			if length > 4<<20 {
				return
			}
			b := make([]byte, length)
			if _, err := io.ReadFull(lines, b); err != nil {
				return
			}
			var v any
			if json.Unmarshal(b, &v) == nil && fits(v, ask.When) {
				hear(v)
				return
			}
		}
	}()
	for _, m := range ask.Say {
		var b bytes.Buffer
		if json.Compact(&b, m) == nil {
			_, _ = io.WriteString(in, "Content-Length: "+strconv.Itoa(b.Len())+"\r\n\r\n"+b.String())
		}
	}
	select {
	case <-over:
	case <-time.After(20 * time.Second):
	}
	_ = in.Close()
	go func() { _, _ = io.Copy(io.Discard, from); _ = p.wait() }()
	p.stop(nil)
}
