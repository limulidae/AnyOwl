package ai

import (
	"cmp"
	"context"
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/limulidae/AnyOwl/internal/keep"
)

// This is the way in which a program is spoken to line by line and gives its words as it writes them. See Live in spec.go.

// lively is how long a program may take until it is told the question.
var lively = 20 * time.Second

// again is how long the usual way is taken without another try, after this one did not work.
const again = 10 * time.Minute

// talk is where the lines to a program are.
type talk struct {
	asked bool // From here on there is no other way.
	fell  *Whole
	left  []Line
	line  Line
	open  any // The id of what was said last and is not answered yet.
}

// spec is an adapter as it is while a program is spoken to in this way.
func (l Live) spec(s Spec) Spec {
	s.Args, s.Read, s.Reply, s.Forget, s.after = l.Args, l.Read, l.Reply, l.Forget, l.After
	s.Input = &Input{Image: s.Input.Image, Open: true}
	s.Report = nil
	if s.Gone != nil {
		s.Gone = &Gone{Says: s.Gone.Says} // It says so itself, before it is asked.
	}
	return s
}

// live asks in that way, when the question, the program and the person's settings allow it. Without an answer the usual way is still open.
func (c *CLI) live(ctx context.Context, h *held, set Set, job Job, hooks Hooks) (Result, *Trouble, bool) {
	l := h.spec.Live
	if l == nil || !holds(l.If, job.on()) || !takes(l.Extra, set.Extra) {
		return Result{}, nil, false
	}
	c.mu.Lock()
	wait := time.Since(h.fell) < again
	c.mu.Unlock()
	if wait {
		return Result{}, nil, false
	}
	now := *h
	now.spec = l.spec(h.spec)
	r := &run{c: c, h: &now, hooks: hooks, job: job, talk: &talk{left: l.Talk}, tried: map[string][2]string{}}
	got, bad := r.run(ctx, set)
	c.mu.Lock()
	defer c.mu.Unlock()
	if r.talk.fell == nil || ctx.Err() != nil {
		h.whole = nil
		return got, bad, true
	}
	h.fell, h.whole = time.Now(), r.talk.fell
	return Result{}, nil, false
}

// takes tells whether all that the person added to the arguments is known there too.
func takes(known, extra []string) bool {
	for i := 0; i < len(extra); i += 2 {
		if !slices.Contains(known, extra[i]) || i+1 == len(extra) {
			return false
		}
	}
	return true
}

// next says what comes next, up to a line that wants an answer.
func (r *run) next() {
	t := r.talk
	for t.open = nil; t.open == nil && len(t.left) > 0; {
		t.line, t.left = t.left[0], t.left[1:]
		if !holds(t.line.If, r.on) {
			continue
		}
		if r.got.Session == "" {
			r.got.Session = r.job.Resume // One that goes on need not say its name again.
		}
		r.values["session"], r.values["answering"] = r.got.Session, r.got.Model
		if t.line.Ask {
			t.asked = true
			if r.got.Model != "" {
				r.hooks.Began(r.got.Model)
			}
		}
		var v any
		_ = json.Unmarshal(t.line.Say, &v)
		v = bare(v, r.values)
		b, _ := json.Marshal(v)
		t.open = at(v, "id")
		r.mu.Lock()
		_, _ = r.in.Write(append(b, '\n'))
		r.mu.Unlock()
	}
}

// answered looks at a line that may be the answer to what was said last, and goes on.
func (r *run) answered(v any) {
	t := r.talk
	if t.asked || t.fell != nil || t.open == nil || at(v, "id") != t.open || at(v, "method") != nil {
		return
	}
	if e := at(v, "error"); e != nil {
		said := words(at(e, "message"))
		if r.gone(said) {
			r.done, r.bad = true, &Trouble{Forgot, said}
			r.finish(5 * time.Second)
			return
		}
		r.fall(Whole{Words: cmp.Or(said, "it refused a line")})
		return
	}
	if l := t.line.Look; l != nil {
		if why := r.settings(*l, v); why != nil {
			r.fall(*why)
			return
		}
	}
	for _, f := range t.line.Find {
		if !f.in(v, r.values) {
			r.fall(Whole{Words: "it does not say what it takes by itself"})
			return
		}
	}
	r.next()
}

// fall gives this way up. The question was not said, so nothing is lost.
func (r *run) fall(why Whole) {
	if r.talk.fell == nil {
		why.Words = keep.Clip(why.Words, 300)
		r.talk.fell = &why
		go r.p.stop(nil)
	}
}

// settings looks which settings are the person's own. It gives the name of one that must not count for an app.
func (r *run) settings(l Look, v any) *Whole {
	all, ok := at(v, l.At).(map[string]any)
	if !ok {
		return &Whole{Words: "it does not say who set what"}
	}
	for name, by := range all {
		if slices.Contains(l.Not, words(at(by, l.From))) {
			continue
		}
		if !named(l.May, name) {
			return &Whole{Setting: name}
		}
		for on, names := range l.Marks {
			r.on[on] = r.on[on] || named(names, name)
		}
	}
	for n, c := range l.Closed {
		shut := map[string]any{}
		list, _ := at(v, c.Each).(map[string]any)
		for one := range list {
			var as any
			_ = json.Unmarshal(c.As, &as)
			shut[one] = as
		}
		r.values[n] = shut
	}
	return nil
}

// named tells whether a name is in a list, where * stands for the rest of one.
func named(list []string, name string) bool {
	return slices.ContainsFunc(list, func(l string) bool {
		if first, ok := strings.CutSuffix(l, "*"); ok {
			return strings.HasPrefix(name, first)
		}
		return l == name
	})
}

func (f Find) in(v any, values map[string]any) bool {
	where, _ := filled(anyMap(f.Where), values).(map[string]any)
	list, _ := at(v, f.Each).([]any)
	for _, one := range list {
		if !fits(one, where) {
			continue
		}
		for n, p := range f.Get {
			if words(values[n]) == "" {
				values[n] = at(one, p)
			}
			if words(values[n]) == "" {
				return false
			}
		}
		return true
	}
	return false
}

func anyMap(m map[string]any) any {
	if m == nil {
		return map[string]any{}
	}
	return m
}

// bare fills a template in, and leaves out what comes to nothing.
func bare(v any, values map[string]any) any {
	switch x := v.(type) {
	case map[string]any:
		out := map[string]any{}
		for k, e := range x {
			if e = bare(e, values); !nothing(x[k], e) {
				out[k] = e
			}
		}
		return out
	case []any:
		out := []any{}
		for _, e := range x {
			if m, ok := e.(map[string]any); ok {
				out = append(out, bare(m, values))
				continue
			}
			out = append(out, filled([]any{e}, values).([]any)...)
		}
		return out
	}
	return filled(v, values)
}

var whole = regexp.MustCompile(`^\{\{\w+\}\}$`)

func nothing(was, is any) bool {
	if s, ok := was.(string); !ok || !whole.MatchString(s) {
		return false
	}
	m, isMap := is.(map[string]any)
	return is == nil || is == "" || isMap && len(m) == 0
}

// valid finds what would make this way fail before it is taken.
func (l Live) valid(no func(string, ...any), check func(where, cond string)) {
	if !strings.HasPrefix(l.Official, "https://") {
		no("live has no official address")
	}
	marks := []string{}
	ask, done := 0, false
	for _, t := range l.Talk {
		for _, c := range strings.Fields(t.If) {
			if !slices.Contains(marks, strings.TrimPrefix(c, "!")) {
				check("live.talk", c)
			}
		}
		if t.Look != nil {
			for m := range t.Look.Marks {
				marks = append(marks, m)
			}
			if t.Look.At == "" || t.Look.From == "" || len(t.Look.Not) == 0 {
				no("live.talk: look needs at, from and not")
			}
		}
		var v map[string]any
		if json.Unmarshal(t.Say, &v) != nil || (t.Ask || t.Look != nil || len(t.Find) > 0) && v["id"] == nil {
			no("live.talk: a line is JSON, and one that is asked, looked at or searched has an id")
		}
		if ask > 0 && !t.Ask {
			no("live.talk: nothing is said after the question")
		}
		if t.Ask {
			ask++
		}
	}
	if ask == 0 {
		no("live.talk has no line with ask: the question")
	}
	for _, a := range l.Args {
		check("live.args", a.If)
	}
	check("live", l.If)
	for _, r := range l.Read {
		done = done || r.Is == "done"
		if !slices.Contains(meanings, r.Is) {
			no("live.read: %q is not a valid value for is", r.Is)
		}
	}
	if !done {
		no("live.read has no rule with is: done")
	}
}
