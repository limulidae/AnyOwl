package ai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"maps"
	"math"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/limulidae/AnyOwl/internal/keep"
)

// Tell is one thing that an AI's own program, or its company's address, can say of the person's plan, account or money without asking an
// AI, and where in its answer each part stands. It is asked in its own words. AnyOwl reads no sign-in itself.
//
// A path is as for `at`. "a|b" is a, or else b. "=words" is those words themselves.
type Tell struct {
	Probe
	// Framed is for a program that puts the length before each message, and goes on until it is ended.
	Framed bool   `json:"framed,omitempty"`
	From   string `json:"from,omitempty"` // The first version that can. An older one could take it for a question.
	// Line is for a program that answers in words for people: a pattern, with a name for each part that says something. Every line that fits is
	// then one member of a list, with those parts in it.
	Line string `json:"line,omitempty"`
	// Get is what a company is asked with the person's key: a path at the host of its address, or an https address of the same company.
	Get  string `json:"get,omitempty"`
	Post bool   `json:"post,omitempty"`

	Who  string `json:"who,omitempty"` // The address or name of the account.
	Of   string `json:"of,omitempty"`  // The organization.
	Plan string `json:"plan,omitempty"`
	// Plans are the program's names for the plans, and what the company calls them. One that is not here is not shown.
	Plans  map[string]string `json:"plans,omitempty"`
	Ends   string            `json:"ends,omitempty"` // When what is paid for ends, or begins again.
	Limits []Meter           `json:"limits,omitempty"`
	Money  []Purse           `json:"money,omitempty"`
}

// Meter finds limits, and how much of each is used.
type Meter struct {
	// Each is a list to look through, or an object whose every member is looked at; "a > b" is every b in every a, and "[a]" is a alone.
	Each   string            `json:"each,omitempty"`
	Where  map[string]any    `json:"where,omitempty"`
	Kind   string            `json:"kind,omitempty"`  // How long it lasts: words like "weekly", or minutes.
	Kinds  map[string]string `json:"kinds,omitempty"` // For words that do not say how long.
	Model  string            `json:"model,omitempty"` // The one model it is for.
	Name   string            `json:"name,omitempty"`  // What the company calls it. "@" is the name of the member in Each.
	Names  map[string]string `json:"names,omitempty"`
	Used   string            `json:"used,omitempty"` // In percent. Or else:
	Left   string            `json:"left,omitempty"` // What is left, in percent. Or else both of these:
	All    float64           `json:"all,omitempty"`  // The number that Used or Left has when it is all of it, where that is not 100.
	Part   string            `json:"part,omitempty"`
	Rest   string            `json:"rest,omitempty"` // In place of Part: what is left of Whole.
	Whole  string            `json:"whole,omitempty"`
	In     string            `json:"in,omitempty"` // The currency of Part and Whole.
	Per    float64           `json:"per,omitempty"`
	Resets string            `json:"resets,omitempty"`
}

// Purse finds an amount: money, or what a company counts in its place.
type Purse struct {
	Each   string         `json:"each,omitempty"`
	Where  map[string]any `json:"where,omitempty"`
	Kind   string         `json:"kind"`           // One of purses.
	Last   string         `json:"last,omitempty"` // Over how long it was spent: "day", "week", "month", "30 days". Nothing is since ever.
	Amount string         `json:"amount"`         // "a+b" is both together.
	Less   string         `json:"less,omitempty"` // Taken from it.
	Whole  string         `json:"whole,omitempty"`
	Sum    bool           `json:"sum,omitempty"` // Each is a part of one amount.
	In     string         `json:"in,omitempty"`
	Per    float64        `json:"per,omitempty"` // How many of these make one: 100 for cents.
	Resets string         `json:"resets,omitempty"`
}

// purses are the kinds of amount: a balance; what came with the plan and is left; what was spent; what was used beyond the plan; what the
// use of the plan would have cost; times that a limit may be begun anew; and tokens.
var purses = []string{"balance", "beyond", "included", "resets", "spent", "tokens", "worth"}

// Account is whose plan an AI uses. Only the person's own page has it: no app is told, and it is in no log.
type Account struct {
	Who  string    `json:"who,omitempty"`
	Of   string    `json:"of,omitempty"`
	Plan string    `json:"plan,omitempty"`
	Ends time.Time `json:"ends,omitzero"`
}

// Or fills in from another what this one does not say.
func (a Account) Or(b Account) Account {
	if a.Who == "" {
		a.Who = b.Who
	}
	if a.Of == "" {
		a.Of = b.Of
	}
	if a.Plan == "" {
		a.Plan = b.Plan
	}
	if a.Ends.IsZero() {
		a.Ends = b.Ends
	}
	return a
}

// Plan is one limit of the person's allowance, as the AI itself says it.
type Plan struct {
	Kind   string    `json:"kind"`
	Model  string    `json:"model,omitempty"` // The one model this limit is for, by a name for people.
	Name   string    `json:"name,omitempty"`  // What the company calls it, where it has a name of its own.
	Resets time.Time `json:"resets,omitzero"`
	Used   float64   `json:"used"` // 0 to 1.
	Part   float64   `json:"part,omitempty"`
	Whole  float64   `json:"whole,omitempty"` // Where the AI says it in numbers too.
	In     string    `json:"in,omitempty"`
}

// Money is an amount, as the AI itself says it.
type Money struct {
	Kind   string    `json:"kind"`
	Last   string    `json:"last,omitempty"`
	Amount float64   `json:"amount"`
	Whole  float64   `json:"whole,omitempty"`
	In     string    `json:"in,omitempty"`
	Resets time.Time `json:"resets,omitzero"`
}

// Told is what an AI said of the person's plan.
type Told struct {
	Account Account
	Plans   []Plan
	Money   []Money
	Fields  []string // The names of what it said, never a value, so that an answer of another shape can be seen.
}

// Nothing tells whether there is nothing in it for the person.
func (t Told) Nothing() bool {
	return t.Account == Account{} && len(t.Plans) == 0 && len(t.Money) == 0
}

// Teller is an AI that can be asked about the plan.
type Teller interface {
	Tell(ctx context.Context, specs []Spec, set Set, asks func(Spec) []Tell) Told
}

// planLike is what a plan may be called where the program says it in the company's own words.
var planLike = regexp.MustCompile(`^[A-Z][\w+]*( [\w+]+){0,3}$`)

// Tell asks a program. No AI is asked, and nothing is used up.
func (c *CLI) Tell(ctx context.Context, specs []Spec, set Set, asks func(Spec) []Tell) (out Told) {
	all := c.real(specs, set)
	if len(all) == 0 {
		return out
	}
	h := c.hold(ctx, specs, set, all[0])
	if h.trouble != nil {
		return out
	}
	env := c.environmentOf(h.spec, set, "")
	for _, a := range asks(h.spec) {
		if a.From != "" && Compare(h.version, a.From) < 0 {
			continue
		}
		hear := func(v any) { a.read(v, &out) }
		switch {
		case a.Framed:
			framed(h.command, env, a.Probe, hear)
		case len(a.Say) > 0 || len(a.When) > 0:
			listen(h.command, env, a.Probe, nil, hear)
		default:
			said, _ := short(ctx, h.command, env, a.Run...)
			var v any
			if a.Line != "" {
				if l := lined(said, a.Line); len(l) > 0 {
					hear(l[0])
				}
			} else if json.Unmarshal([]byte(said), &v) == nil {
				hear(v)
			}
		}
	}
	return out
}

// Tell asks a company, or a program on this computer, at its address. That costs nothing.
func (c remote) Tell(ctx context.Context, specs []Spec, set Set, asks func(Spec) []Tell) (out Told) {
	spec := specs[0]
	base, t := address(spec, set)
	if t != nil {
		return out
	}
	ctx, end := context.WithTimeout(ctx, 30*time.Second)
	defer end()
	for _, a := range asks(spec) {
		to := a.address(base, time.Now())
		method := "GET"
		if a.Post {
			method = "POST"
		}
		req, err := http.NewRequestWithContext(ctx, method, to, nil)
		if to == "" || err != nil {
			continue
		}
		c.head(req.Header, set.Key)
		req.Header.Set("Accept", "application/json")
		r, err := client.Do(req)
		if err != nil {
			continue
		}
		var v any
		err = json.NewDecoder(io.LimitReader(r.Body, 8<<20)).Decode(&v)
		_ = r.Body.Close()
		if r.StatusCode == 200 && err == nil && fits(v, a.When) {
			a.read(v, &out)
		}
	}
	return out
}

// address is where a company is asked. The key goes to nobody else: see Valid.
func (a Tell) address(base string, now time.Time) string {
	u, err := url.Parse(base)
	if err != nil {
		return ""
	}
	to := a.Get
	if strings.HasPrefix(to, "/") {
		to = u.Scheme + "://" + u.Host + to
	}
	now = now.UTC()
	month := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	for name, is := range map[string]string{
		"month": month.Format("2006-01"), "since": strconv.FormatInt(month.Unix(), 10), "now": strconv.FormatInt(now.Unix(), 10),
		"since_day": month.Format(time.RFC3339), "now_day": now.Format(time.RFC3339),
	} {
		to = strings.ReplaceAll(to, "{{"+name+"}}", is)
	}
	return to
}

// sameCompany tells whether two hosts belong to one company, by the last two parts of their names.
func sameCompany(a, b string) bool {
	end := func(at string) string {
		u, err := url.Parse(at)
		if err != nil {
			return at
		}
		p := strings.Split(u.Hostname(), ".")
		return strings.Join(p[max(0, len(p)-2):], ".")
	}
	return end(a) == end(b)
}

// read takes from an answer what the adapter says is in it.
func (a Tell) read(v any, out *Told) {
	out.Fields = append(out.Fields, names(v)...)
	said := func(paths string) string {
		return keep.Clip(strings.Join(strings.Fields(words(pick(v, paths))), " "), 120)
	}
	var is Account
	is.Who = said(a.Who)
	// Someone alone has an organization too, named after them.
	if of := said(a.Of); is.Who == "" || !strings.Contains(of, is.Who) {
		is.Of = of
	}
	if p := said(a.Plan); a.Plans[p] != "" {
		is.Plan = a.Plans[p]
	} else if a.Plans == nil && planLike.MatchString(p) && !strings.Contains(p, "_") {
		is.Plan = p
	}
	is.Ends = moment(pick(v, a.Ends))
	out.Account = out.Account.Or(is)
	if out.Account.Who != "" && strings.Contains(out.Account.Of, out.Account.Who) {
		out.Account.Of = ""
	}
	for _, m := range a.Limits {
		for _, e := range members(v, m.Each) {
			if p, ok := m.read(e); ok && fits(e, m.Where) {
				out.Plans = append(out.Plans, p)
			}
		}
	}
	for _, m := range a.Money {
		var one Money
		found := false
		for _, e := range members(v, m.Each) {
			got, ok := m.read(e)
			if !ok || !fits(e, m.Where) {
				continue
			}
			if !m.Sum {
				out.Money = append(out.Money, got)
				continue
			}
			got.Amount += one.Amount
			one, found = got, true
		}
		if found {
			out.Money = append(out.Money, one)
		}
	}
}

func (m Meter) read(e any) (Plan, bool) {
	p := Plan{Kind: lasting(pick(e, m.Kind), m.Kinds), Resets: moment(pick(e, m.Resets))}
	if m.Model != "" {
		p.Model = keep.Clip(words(pick(e, m.Model)), 60)
	}
	if m.Name != "" {
		n := words(pick(e, m.Name))
		if m.Names != nil {
			n = m.Names[n] // One that is not there has a name for programs alone.
		}
		p.Name = keep.Clip(n, 60)
	}
	per := m.Per
	if per == 0 {
		per = 1
	}
	if whole, ok := amount(pick(e, m.Whole)); ok && whole > 0 && m.Whole != "" {
		part, ok := amount(pick(e, m.Part))
		if m.Rest != "" {
			part, ok = amount(pick(e, m.Rest))
			part = whole - part
		}
		if ok {
			p.Part, p.Whole, p.In = max(0, part)/per, whole/per, words(pick(e, m.In))
			p.Used = part / whole
		}
		if !ok && m.Used == "" && m.Left == "" {
			return p, false
		}
	} else if m.Used == "" && m.Left == "" {
		return p, false
	}
	all := m.All
	if all == 0 {
		all = 100
	}
	if m.Used != "" {
		n, ok := amount(pick(e, m.Used))
		if !ok {
			return p, false
		}
		p.Used = n / all
	} else if m.Left != "" {
		n, ok := amount(pick(e, m.Left))
		if !ok {
			return p, false
		}
		p.Used = 1 - n/all
	}
	p.Used = max(0, min(1, math.Round(p.Used*1e6)/1e6))
	return p, true
}

func (m Purse) read(e any) (Money, bool) {
	out := Money{Kind: m.Kind, Last: m.Last, In: words(pick(e, m.In)), Resets: moment(pick(e, m.Resets))}
	per := m.Per
	if per == 0 {
		per = 1
	}
	found := false
	for _, p := range strings.Split(m.Amount, "+") {
		if n, ok := amount(pick(e, p)); ok {
			out.Amount, found = out.Amount+n, true
		}
	}
	if m.Less != "" {
		n, ok := amount(pick(e, m.Less))
		out.Amount, found = out.Amount-n, found && ok
	}
	if n, ok := amount(pick(e, m.Whole)); ok && m.Whole != "" {
		out.Whole = n / per
	}
	out.Amount /= per
	return out, found
}

// pick finds a value: at the first path that has one, or the words themselves after "=".
func pick(v any, paths string) any {
	if paths == "" {
		return nil
	}
	if is, ok := strings.CutPrefix(paths, "="); ok {
		return is
	}
	for _, p := range strings.Split(paths, "|") {
		if got := at(v, p); got != nil && got != "" {
			return got
		}
	}
	return nil
}

// lineLike tells whether a pattern for lines can be used. None can.
func lineLike(pattern string) bool {
	p, err := regexp.Compile(pattern)
	return pattern == "" || err == nil && slices.ContainsFunc(p.SubexpNames(), func(n string) bool { return n != "" })
}

// lined gives the lines of an answer in words that a pattern fits, each as an object with the named parts of the pattern.
func lined(said, pattern string) (out []any) {
	p, err := regexp.Compile(pattern)
	if err != nil {
		return nil
	}
	for _, l := range strings.Split(said, "\n") {
		if m := p.FindStringSubmatch(strings.TrimRight(l, "\r")); m != nil {
			one := map[string]any{}
			for i, n := range p.SubexpNames() {
				if n != "" && m[i] != "" {
					one[n] = m[i]
				}
			}
			out = append(out, one)
		}
	}
	return out
}

// members gives those of a list, or of an object, where each then has its own name at "@". What a member of a member lies in stands at "^".
func members(v any, paths string) []any {
	if paths == "" {
		return []any{v}
	}
	for _, p := range strings.Split(paths, "|") {
		if one, ok := strings.CutPrefix(p, "["); ok {
			if got := at(v, strings.TrimSuffix(one, "]")); got != nil {
				return []any{got}
			}
			continue
		}
		out := []any{v}
		there := true
		for i, step := range strings.Split(p, " > ") {
			var next []any
			for _, e := range out {
				switch x := at(e, step).(type) {
				case []any:
					for _, one := range x {
						if m, ok := one.(map[string]any); ok && i > 0 {
							m = maps.Clone(m)
							m["^"] = e
							one = m
						}
						next = append(next, one)
					}
				case map[string]any:
					for _, k := range slices.Sorted(maps.Keys(x)) {
						if one, ok := x[k].(map[string]any); ok {
							one = maps.Clone(one)
							one["@"] = k
							next = append(next, one)
						}
					}
				default:
					there = there && len(out) > 1
				}
			}
			out = next
		}
		if there {
			return out
		}
	}
	return nil
}

// amount reads a number, which some write as words: "12.50", "8%". Some of xAI's stand in an object.
func amount(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case string:
		n, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(x, "%")), 64)
		return n, err == nil && !math.IsNaN(n) && !math.IsInf(n, 0)
	case map[string]any:
		return amount(x["val"])
	}
	return 0, false
}

// moment reads a time: a date, or seconds or thousandths of a second since 1970.
func moment(v any) time.Time {
	switch x := v.(type) {
	case float64:
		if x > 1e11 {
			return time.UnixMilli(int64(x)).UTC()
		} else if x > 0 {
			return time.Unix(int64(x), 0).UTC()
		}
	case string:
		for _, shape := range []string{time.RFC3339, "2006-01-02T15:04:05", "2006-01-02 15:04:05", time.DateOnly} {
			if t, err := time.Parse(shape, x); err == nil {
				return t.UTC()
			}
		}
		if n, err := strconv.ParseFloat(x, 64); err == nil {
			return moment(n)
		}
	}
	return time.Time{}
}

// lasting is how long a limit lasts, in the few words that the page has for it. What it does not know stays as it is.
func lasting(v any, kinds map[string]string) string {
	k := words(v)
	if kinds[k] != "" {
		return kinds[k]
	}
	if n, err := strconv.ParseFloat(k, 64); err == nil {
		switch {
		case n >= 28*1440 && n <= 31*1440:
			return "month"
		case n == 7*1440:
			return "seven_day"
		case n == 1440:
			return "day"
		case n == 300:
			return "five_hour"
		case n > 1440 && math.Mod(n, 1440) == 0:
			return strconv.Itoa(int(n/1440)) + " days"
		case n >= 60 && math.Mod(n, 60) == 0:
			return strconv.Itoa(int(n/60)) + " hours"
		}
		return "limit"
	}
	low := strings.ToLower(k)
	for _, w := range [][2]string{{"month", "month"}, {"week", "seven_day"}, {"day", "day"}, {"daily", "day"}} {
		if strings.Contains(low, w[0]) && k != "seven_day" {
			return w[1]
		}
	}
	if k == "" {
		return "limit"
	}
	return k
}

var fieldLike = regexp.MustCompile(`^[A-Za-z@][A-Za-z_]{0,40}$`)

// names gives the names of the fields in an answer, one path for each. A name that could be a value, as one with a number in it, is left out.
func names(v any) []string {
	var out []string
	var in func(v any, path string, deep int)
	in = func(v any, path string, deep int) {
		if len(out) >= 80 {
			return
		}
		switch x := v.(type) {
		case map[string]any:
			if deep > 6 {
				return
			}
			for _, k := range slices.Sorted(maps.Keys(x)) {
				n := k
				if !fieldLike.MatchString(k) {
					n = "?"
				}
				in(x[k], strings.TrimPrefix(path+"."+n, "."), deep+1)
			}
		case []any:
			if len(x) == 0 {
				out = append(out, path+"[]")
			}
			for _, e := range x {
				in(e, path+"[]", deep+1)
			}
		case nil:
			out = append(out, path+" (nothing)")
		default:
			out = append(out, path)
		}
	}
	in(v, "", 0)
	slices.Sort(out)
	return slices.Compact(out)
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
