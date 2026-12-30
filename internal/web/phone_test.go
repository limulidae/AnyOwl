package web

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/limulidae/AnyOwl/internal/keep"
	"github.com/limulidae/AnyOwl/internal/phone"
	far "github.com/limulidae/AnyOwl/test/phone"
)

// pocket is a house that phones can come to.
type pocket struct {
	*house
	ctx   context.Context
	meet  string
	point *far.Point
}

func newPocket(t *testing.T) *pocket {
	p := &pocket{house: newHouse(t), point: &far.Point{}}
	web := httptest.NewServer(p.point)
	t.Cleanup(web.Close)
	t.Setenv("ANYOWL_MEET", web.URL)
	t.Setenv("ANYOWL_STUN", "") // Nobody outside is asked.
	p.meet = web.URL
	ctx, end := context.WithTimeout(context.Background(), 40*time.Second)
	p.ctx = ctx
	phones, err := phone.New(ctx, p.k, p.d, p.s.l)
	if err != nil {
		t.Fatal(err)
	}
	p.s.UsePhones(phones)
	t.Cleanup(func() {
		end()
		for on := true; on; time.Sleep(50 * time.Millisecond) { // What is said last is still written down.
			on = false
			for _, a := range p.k.Apps() {
				on = on || phones.State(a).On
			}
		}
	})
	return p
}

func (p *pocket) code() string {
	p.t.Helper()
	status, v := p.json("POST", "/ui/phone", `{"new":true}`, "")
	c, _ := v["code"].(string)
	if status != 200 || v["address"] != p.meet+"/#"+c || len(c) != 10 {
		p.t.Fatal(status, v)
	}
	return c
}

// come comes with a code. The computer may still be on its way into the room.
func (p *pocket) come(code string, hello map[string]any) *far.Line {
	p.t.Helper()
	for {
		l, err := far.Hello(p.ctx, p.meet, code, hello)
		var no far.ErrNo
		if errors.As(err, &no) && no.Code == "computer_off" && p.ctx.Err() == nil {
			time.Sleep(20 * time.Millisecond)
			continue
		}
		if err != nil {
			p.t.Fatal(err)
		}
		return l
	}
}

func (p *pocket) state() map[string]any {
	_, v := p.json("GET", "/ui/state?rev=-1", "", "")
	return v
}

// asks waits until the page asks about a phone, and gives what it shows.
func (p *pocket) asks() map[string]any {
	p.t.Helper()
	for p.ctx.Err() == nil {
		if l, _ := p.state()["links"].([]any); len(l) > 0 {
			return l[0].(map[string]any)
		}
		time.Sleep(10 * time.Millisecond)
	}
	p.t.Fatal("the page never asks")
	return nil
}

func (p *pocket) add(rights string) (*far.Line, far.Home) {
	p.t.Helper()
	l := p.come(p.code(), nil)
	id := p.asks()["id"].(string)
	done := make(chan far.Home, 1)
	go func() {
		h, err := l.Linked(p.ctx, p.meet)
		if err != nil {
			p.t.Error(err)
		}
		done <- h
	}()
	if status, v := p.json("POST", "/ui/links/"+id, `{"yes":true,"rights":`+rights+`}`, ""); status != 204 {
		p.t.Fatal(status, v)
	}
	return l, <-done
}

func refused(t *testing.T, err error, code string) {
	t.Helper()
	var no far.ErrNo
	if !errors.As(err, &no) || no.Code != code {
		t.Errorf("%v, and not %s", err, code)
	}
}

func TestPhone(t *testing.T) {
	p := newPocket(t)
	if v := p.state()["phone"].(map[string]any); v["can"] != true || v["code"] != nil {
		t.Error("something is open before the person asked for it", v)
	}
	l := p.come(p.code(), map[string]any{"about": "Asks while you walk", "needs": map[string]any{"web": true, "daily": 7, "folders": []any{map[string]any{"path": "/"}}, "commands": "yes"}})
	if m, err := l.Hear(p.ctx, "waiting"); err != nil || m["computer"] == "" {
		t.Fatal(m, err)
	}
	link := p.asks()
	b, _ := json.Marshal(link["needs"])
	if link["app"] != "Pocket" || link["account"] != "iPhone" || link["kind"] != "phone" || strings.Contains(string(b), "folder") || strings.Contains(string(b), "command") {
		t.Error("the page shows", link)
	}
	got := make(chan far.Home, 1)
	go func() { h, _ := l.Linked(p.ctx, p.meet); got <- h }()
	if status, v := p.json("POST", "/ui/links/"+link["id"].(string), `{"yes":true,"rights":{"most":50}}`, ""); status != 204 {
		t.Fatal(status, v)
	}
	home := <-got
	if m, err := l.Hear(p.ctx, "status"); err != nil {
		t.Error(m, err)
	}
	if m, err := l.Ask(p.ctx, map[string]any{"text": "<<say hello from home>>"}); err != nil || m["text"] != "hello from home" {
		t.Error(m, err)
	}
	// Long words go both ways, in pieces.
	long := strings.Repeat("Grüße aus dem Garten. ", 5000)
	if m, err := l.Ask(p.ctx, map[string]any{"text": "<<say " + long + ">>"}); err != nil || m["text"] != strings.TrimSpace(long) && m["text"] != long {
		t.Error(len(m["text"].(string)), len(long), err)
	}
	// What the page knows of it, and that the secrets are not on it.
	s, _ := json.Marshal(p.state())
	a := p.k.Apps()[0]
	if a.Kind != keep.Phone || a.Came.IsZero() || !strings.Contains(string(s), `"on":true`) {
		t.Error(a, string(s))
	}
	if strings.Contains(string(s), a.Secret) {
		t.Error("the page is given the secret of a phone")
	}
	// It comes back without a code.
	l.End()
	l, err := home.Back(p.ctx)
	if err != nil {
		t.Fatal(err)
	}
	if m, err := l.Ask(p.ctx, map[string]any{"text": "x"}); err != nil || m["type"] != "done" {
		t.Error(m, err)
	}
	// Whoever carries the letters read nothing in them.
	for _, letter := range p.point.Sent() {
		if strings.Contains(letter, "candidate") || strings.Contains(letter, "fingerprint") || strings.Contains(letter, "Pocket") {
			t.Error("a letter can be read:", letter)
		}
	}
	// Removed: it hears so at once, and does not come in again.
	p.json("DELETE", "/ui/apps/"+a.ID, "", "")
	if _, err := l.Hear(p.ctx, "bye"); err != nil {
		t.Error("it is not told", err)
	}
	if _, err := home.Back(p.ctx); err == nil {
		t.Error("a phone that was removed comes in")
	}
	if len(p.k.Apps()) != 0 {
		t.Error(p.k.Apps())
	}
}

// A code lets one phone in, and no other: not a second one, not after a new code, not after the person closed the window.
func TestPhoneCodeWorksOnce(t *testing.T) {
	p := newPocket(t)
	code := p.code()
	first := p.come(code, nil)
	id := p.asks()["id"].(string)
	second := p.come(code, map[string]any{"app": "Thief"})
	if m, err := second.Hear(p.ctx, "no"); err != nil || m["code"] != "code_wrong" {
		t.Error(m, err)
	}
	if n := len(p.state()["links"].([]any)); n != 1 {
		t.Error(n, "phones are asked about")
	}
	p.json("POST", "/ui/links/"+id, `{"yes":false}`, "")
	if _, err := first.Linked(p.ctx, p.meet); err == nil {
		t.Error("a no is a yes")
	} else {
		refused(t, err, "refused")
	}
	if _, err := far.Hello(p.ctx, p.meet, code, nil); err == nil {
		t.Error("the code works after a no")
	}
	old := p.code()
	now := p.code()
	time.Sleep(200 * time.Millisecond)
	if _, err := far.Hello(p.ctx, p.meet, old, nil); err == nil {
		t.Error("an older code works")
	}
	p.come(now, nil)
	p.asks()
	last := p.code()
	p.json("DELETE", "/ui/phone", "", "")
	time.Sleep(200 * time.Millisecond)
	if _, err := far.Hello(p.ctx, p.meet, last, nil); err == nil {
		t.Error("the code works after the window was closed")
	}
	if len(p.k.Apps()) != 0 {
		t.Error("somebody is in without a yes")
	}
}

// The line breaks in the moment of the yes. The phone comes again with the same code, and gets what it was given.
func TestPhoneIsBackAfterTheYes(t *testing.T) {
	p := newPocket(t)
	code, me := p.code(), map[string]any{"me": "a phone that is the same one"}
	l := p.come(code, me)
	id := p.asks()["id"].(string)
	l.End()
	done := make(chan int, 1)
	go func() {
		status, _ := p.json("POST", "/ui/links/"+id, `{"yes":true,"rights":{"most":5}}`, "")
		done <- status
	}()
	home, err := p.come(code, me).Linked(p.ctx, p.meet)
	if err != nil || <-done != 204 {
		t.Fatal(err)
	}
	if _, err := home.Back(p.ctx); err != nil {
		t.Error(err)
	}
}

// Who runs the meeting point, or got hold of what goes through it, can neither read, nor change, nor send again.
func TestPhoneMeetingPointIsNotTrusted(t *testing.T) {
	p := newPocket(t)
	l, home := p.add(`{"most":50}`)
	l.End()
	try := func(what string, h far.Home) {
		t.Helper()
		ctx, end := context.WithTimeout(p.ctx, 5*time.Second)
		defer end()
		if l, err := h.Back(ctx); err == nil {
			l.End()
			t.Error(what, "goes through")
		}
	}
	letters := p.point.Sent()
	old := letters[0]
	p.point.Set(func(letter string) string {
		name, sealed, _ := strings.Cut(letter, ".")
		return name + "." + other(sealed)
	}, nil)
	try("a letter that was changed", home)
	p.point.Set(nil, func(_, a string) string { return other(a) })
	try("an answer that was changed", home)
	p.point.Set(func(string) string { return old }, nil)
	try("the letter of a code, sent again", home)
	p.point.Set(nil, nil)
	l, err := home.Back(p.ctx)
	if err != nil {
		t.Fatal(err)
	}
	l.End()
	mine := p.point.Sent()
	p.point.Set(func(string) string { return mine[len(mine)-1] }, nil)
	try("a letter sent a second time", home)
	p.point.Set(nil, nil)
	stranger := home
	stranger.Seed = far.Seed("AAAAAAAAAA")
	try("somebody who knows the room and no secret", stranger)
	// The answer to one letter is no answer to another.
	var kept string
	p.point.Set(nil, func(_, a string) string {
		if kept == "" {
			kept = a
		}
		return kept
	})
	if l, err := home.Back(p.ctx); err != nil {
		t.Fatal(err)
	} else {
		l.End()
	}
	try("an old answer", home)
}

// A phone is behind the same gate as everything else: words only, the same count, the same pause.
func TestPhoneHasTheSameGate(t *testing.T) {
	p := newPocket(t)
	// Not even the page can give a phone more than words.
	p.add(`{"most":4,"commands":"yes","folders":[{"path":"` + strings.ReplaceAll(t.TempDir(), `\`, `\\`) + `","write":true}]}`)
	if r := p.k.Apps()[0].Rights; r.Commands != keep.CommandsNo || len(r.Folders)+len(r.CommandsFor) > 0 {
		t.Error("a phone was given", r)
	}
	l, _ := p.add(`{"most":4}`)
	ask := func(q map[string]any) string {
		m, err := l.Ask(p.ctx, q)
		if err != nil {
			t.Fatal(err)
		}
		c, _ := m["code"].(string)
		return c
	}
	for _, q := range []map[string]any{
		{"text": "x", "folder": t.TempDir()}, {"text": "x", "folder": t.TempDir(), "write": true, "commands": true}, {"text": "x", "web": true},
		{"text": "x", "commands": true}, {"text": "x", "connected": true}, {"text": "x", "after": "../../keys"}, {"text": "x", "id": "--help x"},
	} {
		if ask(maps.Clone(q)) == "" {
			t.Errorf("%v was let through", q)
		}
	}
	for range 4 {
		if c := ask(map[string]any{"text": "x"}); c != "" {
			t.Error(c)
		}
	}
	if c := ask(map[string]any{"text": "x"}); c != "daily_limit" {
		t.Error("a phone is not counted", c)
	}
	p.json("PATCH", "/ui/settings", `{"paused":true}`, "")
	if c := ask(map[string]any{"text": "x"}); c != "paused" {
		t.Error(c)
	}
}

// Each phone has a secret of its own: one goes, and the others stay.
func TestPhonesAreApart(t *testing.T) {
	p := newPocket(t)
	one, home := p.add(`{"most":5}`)
	two, other := p.add(`{"most":5}`)
	apps := p.k.Apps()
	if len(apps) != 2 || string(home.Seed) == string(other.Seed) {
		t.Fatal(len(apps))
	}
	gone, stays := one, two
	p.json("DELETE", "/ui/apps/"+apps[0].ID, "", "")
	if apps[0].Secret == p.k.Apps()[0].Secret {
		t.Fatal("the wrong one is gone")
	}
	if _, err := gone.Hear(p.ctx, "bye"); err != nil {
		gone, stays = two, one
		if _, err := gone.Hear(p.ctx, "bye"); err != nil {
			t.Error(err)
		}
	}
	if m, err := stays.Ask(p.ctx, map[string]any{"text": "x"}); err != nil || m["type"] != "done" {
		t.Error(m, err)
	}
	// It says goodbye itself: then it is gone here too.
	stays.Say(map[string]any{"type": "bye"})
	for p.ctx.Err() == nil && len(p.k.Apps()) > 0 {
		time.Sleep(20 * time.Millisecond)
	}
	if len(p.k.Apps()) != 0 {
		t.Error("it said goodbye and is still here")
	}
}

// Whoever asks for an app on a phone gets what the page checks: where to meet, and the person's own relay.
func TestPhoneSettings(t *testing.T) {
	p := newPocket(t)
	for body, want := range map[string]string{
		`{"meet":"http://meet.example"}`: "meet_address", `{"meet":"https://me@meet.example"}`: "meet_address", `{"meet":"https://meet.example/x?y"}`: "meet_address",
		`{"relay":"stun:relay.example"}`: "relay_address", `{"relay":"a b"}`: "relay_address",
	} {
		if status, v := p.json("PATCH", "/ui/phone", body, ""); status != 400 || v["code"] != want && v["problem"] != want {
			t.Error(body, status, v)
		}
	}
	if status, v := p.json("PATCH", "/ui/phone", `{"meet":"meet.example/","relay":"relay.example:3478","relayAs":"sam","password":"quiet"}`, ""); status != 204 {
		t.Error(status, v)
	}
	s := p.k.Settings()
	b, _ := json.Marshal(p.state())
	if s.Meet != "https://meet.example" || s.Relay != "turn:relay.example:3478" || strings.Contains(string(b), "quiet") {
		t.Error(s, "or the password is on the page")
	}
}

// other is that text with one letter that is not the same.
func other(s string) string {
	if s[40] == 'A' {
		return s[:40] + "B" + s[41:]
	}
	return s[:40] + "A" + s[41:]
}
