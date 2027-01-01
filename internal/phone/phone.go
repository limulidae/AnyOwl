package phone

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"math/rand/v2"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/pion/stun/v4"
	"github.com/pion/webrtc/v4"

	"github.com/limulidae/AnyOwl/internal/desk"
	"github.com/limulidae/AnyOwl/internal/keep"
	"github.com/limulidae/AnyOwl/internal/line"
	"github.com/limulidae/AnyOwl/internal/ws"
)

// Meet is the usual meeting point: meet/worker.js. The person can name another one in the settings, and run it themselves.
var Meet = "https://anyowl.anyowl.workers.dev"

const (
	// outsideUsual tells a computer how it is seen from outside. Cloudflare offers this one to everybody.
	outsideUsual = "stun:stun.cloudflare.com:3478"
	// RelayKey is where the password of the person's own relay is kept.
	RelayKey  = " relay"
	codeGood  = 10 * time.Minute
	helloIn   = 20 * time.Second
	peersMost = 12  // How many letters are answered at the same time.
	linesMost = 5   // How many lines one app has open: some browser windows, and one that is not known to be gone.
	aMinute   = 60  // How many letters are answered in a minute.
	seenMost  = 500 // How many letters are remembered, so that none works twice.
)

// Phones are the apps on the person's phones, and the code for one more.
type Phones struct {
	// Arrive puts a phone that came with the code before the person. False when there are too many already.
	Arrive func(*Waiting) bool
	// Left is for an app that ended the connection for good.
	Left func(id string)

	all    context.Context
	d      *desk.Desk
	k      *keep.Keeper
	l      *line.Lines
	mu     sync.Mutex
	busy   chan struct{}
	came   []time.Time
	known  map[string]keys // By the secret they follow from.
	lines  map[string]map[*conn]bool
	missed map[string]time.Time // When an app's phone last came and no line could be built.
	pair   *pairing
	rooms  map[string]*room // By meeting point.
	secret string           // Of the computer's own room.
	seen   map[[32]byte]time.Time
}

// room is where the computer waits at a meeting point.
type room struct {
	stop    context.CancelFunc
	tried   chan struct{} // Closed once the computer is in for the first time, or could not get in.
	trouble string
}

// Adding is the code on the page, for one more phone.
type Adding struct {
	Address string    `json:"address"` // What the picture of the code holds: a page that opens on the phone.
	Code    string    `json:"code"`
	Until   time.Time `json:"until"`
	Trouble string    `json:"trouble,omitempty"`
}

type pairing struct {
	Adding
	keys keys
	meet string
	me   string // The phone that came first with the code. Another one is turned away.
	room *room
	w    *Waiting
}

// Waiting is a phone that came with the code, and waits for the person's yes.
type Waiting struct {
	About  string
	App    string
	Device string
	Needs  line.Needs
	Meet   string

	p    *Phones
	pair *pairing
	conn *conn
	lost time.Time // Since when it is not there.
	id   string    // The app it became.
	give map[string]any
	kept chan *conn
}

// Message is what is said over a line before the usual questions.
type hello struct {
	Type     string     `json:"type"`
	About    string     `json:"about"`
	App      string     `json:"app"`
	Me       string     `json:"me"`
	Needs    line.Needs `json:"needs"`
	Phone    string     `json:"phone"`
	Protocol int        `json:"protocol"`
}

// New makes ready. Nothing is opened before the person asks for a code or has a phone.
func New(ctx context.Context, k *keep.Keeper, d *desk.Desk, l *line.Lines) (*Phones, error) {
	file := filepath.Join(k.Dir, "phone.key")
	b, err := os.ReadFile(file)
	secret := strings.TrimSpace(string(b))
	if err != nil || len(secret) != 43 {
		secret = keep.Random(32)
		if err := keep.WriteFile(file, []byte(secret)); err != nil {
			return nil, err
		}
	}
	p := &Phones{all: ctx, busy: make(chan struct{}, peersMost), d: d, k: k, known: map[string]keys{}, l: l, lines: map[string]map[*conn]bool{}, missed: map[string]time.Time{}, rooms: map[string]*room{}, secret: secret, seen: map[[32]byte]time.Time{}}
	return p, nil
}

// Address checks where a meeting point is. Only https is used, but for one on this very computer.
func Address(s string) (string, error) {
	if s = strings.TrimRight(strings.TrimSpace(s), "/"); !strings.Contains(s, "://") {
		s = "https://" + s
	}
	u, err := url.Parse(s)
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Path != "" {
		return "", errors.New("meet_address")
	}
	ip := net.ParseIP(u.Hostname())
	if u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "localhost" || ip != nil && ip.IsLoopback())) {
		return "", errors.New("meet_address")
	}
	return u.String(), nil
}

// At is the meeting point for a new phone. Without one, there are no phones.
func (p *Phones) At() string {
	for _, at := range []string{os.Getenv("ANYOWL_MEET"), p.k.Settings().Meet, Meet} {
		if at != "" {
			at, _ = Address(at)
			return at
		}
	}
	return ""
}

// CheckRelay tells whether this is the address of a TURN server.
func CheckRelay(s string) error {
	u, err := stun.ParseURI(s)
	if err != nil || strings.ContainsAny(s, " \t") || u.Scheme != stun.SchemeTypeTURN && u.Scheme != stun.SchemeTypeTURNS {
		return errors.New("relay_address")
	}
	return nil
}

// servers are what helps to find a way through: who tells how we are seen from outside, and the person's own relay when there is one.
func (p *Phones) servers() (all, relays []webrtc.ICEServer) {
	outside, ok := os.LookupEnv("ANYOWL_STUN")
	if !ok {
		outside = outsideUsual
	}
	if outside != "" {
		all = append(all, webrtc.ICEServer{URLs: []string{outside}})
	}
	if s := p.k.Settings(); s.Relay != "" && CheckRelay(s.Relay) == nil {
		relays = []webrtc.ICEServer{{URLs: []string{s.Relay}, Username: s.RelayAs, Credential: p.k.Key(RelayKey)}}
	}
	return append(all, relays...), relays
}

// Tend waits at the meeting points where phones of this person come, and nowhere else.
func (p *Phones) Tend() {
	want := map[string]bool{}
	for _, a := range p.k.Apps() {
		if a.Kind == keep.Phone && a.Site != "" {
			want[a.Site] = true
		}
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	for at, r := range p.rooms {
		if !want[at] {
			r.stop()
			delete(p.rooms, at)
		}
	}
	for at := range want {
		if p.rooms[at] == nil {
			p.rooms[at] = p.wait(at, p.secret, p.known_)
		}
	}
}

// wait opens a room and keeps it open. It is called while p.mu is held.
func (p *Phones) wait(at, secret string, open func(room, letter string) string) *room {
	ctx, stop := context.WithCancel(p.all)
	r := &room{stop: stop, tried: make(chan struct{})}
	go func() {
		name, pause := roomOf(secret), time.Second
		door := "ws" + strings.TrimPrefix(at, "http") + "/" + name
		for ctx.Err() == nil {
			began := time.Now()
			err := p.stay(ctx, r, door, secret, func(letter string) string { return open(name, letter) })
			if ctx.Err() != nil {
				return
			}
			if time.Since(began) > time.Minute {
				pause = time.Second
			}
			p.trouble(r, "meet_off")
			longest := time.Minute
			var no ws.Refused
			if errors.As(err, &no) {
				// It answers, and does not want us now: asking often makes it worse.
				longest, pause = 15*time.Minute, max(pause, 10*time.Second)
			}
			select {
			case <-time.After(time.Duration(float64(pause) * (0.5 + rand.Float64()))):
			case <-ctx.Done():
			}
			pause = min(longest, pause*2)
		}
	}()
	return r
}

func (p *Phones) trouble(r *room, what string) {
	p.mu.Lock()
	changed := r.trouble != what
	r.trouble = what
	select {
	case <-r.tried:
	default:
		close(r.tried)
	}
	p.mu.Unlock()
	if changed {
		p.d.Changed()
	}
}

// stay is one time in the room, from coming in to being cut off.
func (p *Phones) stay(ctx context.Context, r *room, door, secret string, open func(string) string) error {
	in, end := context.WithTimeout(ctx, 30*time.Second)
	c, err := ws.Dial(in, door, http.Header{"Authorization": {"Bearer " + secret}, "User-Agent": {keep.Name + "/" + keep.Version}})
	end()
	if err != nil {
		p.k.Debug().Log("meet_room", "state", "refused", "door", doorHost(door), "error", err.Error())
		return err
	}
	p.k.Debug().Log("meet_room", "state", "in", "door", doorHost(door))
	defer func() { p.k.Debug().Log("meet_room", "state", "out", "door", doorHost(door)) }()
	over, end := context.WithCancel(ctx)
	defer end()
	go func() { <-over.Done(); c.Close(1000, "") }()
	go awake(over, c.Break)
	p.trouble(r, "")
	for {
		b, err := c.Read()
		if err != nil {
			return err
		}
		var m struct{ ID, Body string }
		if json.Unmarshal(b, &m) != nil || m.ID == "" {
			continue
		}
		if !p.may() {
			continue // The phone hears from the meeting point that nobody answered, and tries again.
		}
		go func() {
			defer func() { <-p.busy }()
			began := time.Now()
			out := map[string]any{"id": m.ID}
			if a := open(m.Body); a != "" {
				out["body"] = a
			}
			p.k.Debug().Log("meet_letter", "bytes", len(m.Body), "answered", out["body"] != nil, "ms", time.Since(began).Milliseconds())
			_ = line.Say(c, out)
		}()
	}
}

// awake notices that the computer slept: the clock on the wall went on, and ours did not. What was connected before is not any more.
func awake(ctx context.Context, slept func()) {
	const every = 5 * time.Second
	t := time.NewTicker(every)
	defer t.Stop()
	for last := time.Now().Round(0); ; {
		select {
		case <-t.C:
			now := time.Now().Round(0)
			if now.Sub(last) > every+20*time.Second {
				slept()
				return
			}
			last = now
		case <-ctx.Done():
			return
		}
	}
}

// may holds letters to a number. Whoever took a phone away from the person, or found a room, cannot keep this computer busy.
func (p *Phones) may() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	now := time.Now()
	p.came = slices.DeleteFunc(p.came, func(at time.Time) bool { return now.Sub(at) > time.Minute })
	if len(p.came) >= aMinute {
		return false
	}
	select {
	case p.busy <- struct{}{}:
		p.came = append(p.came, now)
		return true
	default:
		return false
	}
}

// once tells whether a letter is new. The same one a second time is from somebody who only copied it.
func (p *Phones) once(letter string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	id := sha256.Sum256([]byte(letter))
	if _, was := p.seen[id]; was {
		return false
	}
	if len(p.seen) >= seenMost {
		var oldest [32]byte
		first := time.Now()
		for i, at := range p.seen {
			if at.Before(first) {
				oldest, first = i, at
			}
		}
		delete(p.seen, oldest)
	}
	p.seen[id] = time.Now()
	return true
}

// open reads a letter and answers it. Take gets the line that comes of it, or nil when none does.
func (p *Phones) open(k keys, room, letter string, take func(*conn)) string {
	name, sealed, _ := split(letter)
	words, err := unseal(k.from, sealed, room+" "+name)
	if err != nil || !p.once(letter) {
		p.k.Debug().Log("meet_letter", "stage", "unseal", "code", "refused")
		return ""
	}
	var in struct{ Offer string }
	if json.Unmarshal(words, &in) != nil {
		p.k.Debug().Log("meet_letter", "stage", "offer", "code", "bad_request")
		return ""
	}
	all, relays := p.servers()
	sdp, err := answer(p.all, in.Offer, all, p.k.Debug(), take)
	if err != nil {
		p.k.Debug().Log("meet_letter", "stage", "answer", "error", err.Error())
		return ""
	}
	out := map[string]any{"answer": sdp}
	if len(relays) > 0 {
		out["relays"] = relays
	}
	b, _ := json.Marshal(out)
	return seal(k.to, b, letter)
}

// keysOf are an app's keys. They are worked out once.
func (p *Phones) keysOf(a keep.App) (keys, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if k, ok := p.known[a.Secret]; ok {
		return k, true
	}
	seed, err := b64.DecodeString(a.Secret)
	if err != nil || len(seed) != 32 {
		return keys{}, false
	}
	k := derive(seed)
	p.known[a.Secret] = k
	return k, true
}

// known_ opens a letter from a phone that the person has allowed.
func (p *Phones) known_(room, letter string) string {
	name, _, _ := split(letter)
	for _, a := range p.k.Apps() {
		if a.Kind != keep.Phone {
			continue
		}
		if k, ok := p.keysOf(a); ok && k.name == name {
			p.k.Debug().Log("phone_letter", "app", a.ID)
			return p.open(k, room, letter, func(c *conn) {
				if c == nil {
					p.k.Debug().Log("phone_missed", "app", a.ID)
					p.miss(a.ID)
				} else {
					p.talk(c, a.ID)
				}
			})
		}
	}
	return ""
}

func (p *Phones) miss(id string) {
	p.mu.Lock()
	p.missed[id] = time.Now()
	p.mu.Unlock()
	p.d.Changed()
}

// first hears what a phone says first. One that says nothing is hung up on.
func (p *Phones) first(c *conn) (hello, bool) {
	late := time.AfterFunc(helloIn, c.end)
	_, raw, err := line.Hear(line.Logged(c, p.k.Debug(), "", keep.Phone))
	var h hello
	if !late.Stop() || err != nil || json.Unmarshal(raw, &h) != nil || h.Type != "hello" {
		p.k.Debug().Log("phone_hello", "conn", c.id, "code", "refused", "error", errText(err))
		c.end()
		return h, false
	}
	p.k.Debug().Log("phone_hello", "conn", c.id, "app_name", line.Line(h.App, 60), "device", line.Line(h.Phone, 40), "protocol", h.Protocol)
	return h, true
}

// doorHost is where a room is, without the room's name: that is worked out from a secret.
func doorHost(door string) string {
	if i := strings.Index(door, "://"); i >= 0 {
		if j := strings.Index(door[i+3:], "/"); j >= 0 {
			return door[:i+3+j]
		}
	}
	return door
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// talk is a line to a phone that is known, from its first word to the end.
func (p *Phones) talk(c *conn, id string) {
	if _, ok := p.first(c); !ok {
		return
	}
	p.serve(c, id, true)
}

func (p *Phones) serve(c *conn, id string, welcome bool) {
	a, ok := p.k.App(id)
	if !ok {
		_ = line.Say(line.Logged(c, p.k.Debug(), id, keep.Phone), map[string]any{"type": "bye"})
		c.Close(0, "")
		return
	}
	p.k.Debug().Log("phone_serve", "app", id, "conn", c.id)
	p.mu.Lock()
	if p.lines[id] == nil {
		p.lines[id] = map[*conn]bool{}
	}
	if len(p.lines[id]) >= linesMost {
		for old := range p.lines[id] {
			old.end()
			delete(p.lines[id], old)
			break
		}
	}
	p.lines[id][c] = true
	delete(p.missed, id)
	if w := p.waiting(); w != nil && w.id == id {
		select {
		case w.kept <- nil: // It has what it was given, and is here with it.
		default:
		}
	}
	p.mu.Unlock()
	_ = p.k.Change(id, func(a *keep.App) { a.Came = time.Now() })
	p.d.Changed()
	if welcome {
		_ = line.Say(line.Logged(c, p.k.Debug(), id, keep.Phone), map[string]any{"type": "welcome", "computer": computer(), "app": a.Name})
	}
	over, end := context.WithCancel(p.all)
	go func() {
		select {
		case <-c.over:
		case <-over.Done():
		}
		end()
	}()
	err := p.l.Serve(over, c, id)
	p.k.Debug().Log("phone_serve_end", "app", id, "conn", c.id, "gone", line.Gone(err), "error", errText(err))
	end()
	c.end()
	p.mu.Lock()
	delete(p.lines[id], c)
	p.mu.Unlock()
	if _, still := p.k.App(id); still && line.Gone(err) {
		p.Left(id)
	} else if still {
		_ = p.k.Change(id, func(a *keep.App) { a.Came = time.Now() })
	}
	p.d.Changed()
}

func computer() string {
	n, _ := os.Hostname()
	n, _, _ = strings.Cut(n, ".") // A Mac adds .local.
	return n
}

// Close ends an app's lines, and tells the phone that this is for good.
func (p *Phones) Close(id string) {
	p.mu.Lock()
	all := p.lines[id]
	delete(p.lines, id)
	delete(p.missed, id)
	p.mu.Unlock()
	for c := range all {
		go func() {
			_ = line.Say(line.Logged(c, p.k.Debug(), id, keep.Phone), map[string]any{"type": "bye"})
			c.Close(0, "")
		}()
	}
	p.Tend()
}

// State is how it stands with an app on a phone. That none of it is connected is usual: it comes when it is opened.
func (p *Phones) State(a keep.App) line.State {
	p.mu.Lock()
	defer p.mu.Unlock()
	s := line.State{On: len(p.lines[a.ID]) > 0}
	if r := p.rooms[a.Site]; !s.On && r != nil {
		s.Trouble = r.trouble
	}
	if at, ok := p.missed[a.ID]; ok && !s.On && s.Trouble == "" {
		s.Trouble, s.Since = "no_way", at
	}
	return s
}

// The code for one more phone

// waiting is the phone that came with the code. It is called while p.mu is held.
func (p *Phones) waiting() *Waiting {
	if p.pair == nil {
		return nil
	}
	return p.pair.w
}

// Begin gives the code. The same one goes on while it is good, unless a new one is wanted.
func (p *Phones) Begin(anew bool) (Adding, error) {
	at := p.At()
	if at == "" {
		return Adding{}, errors.New("meet_none")
	}
	if now := p.Now(); now != nil && !anew && strings.HasPrefix(now.Address, at+"/") {
		return *now, nil
	}
	code := keep.Code(codeLetters)
	p.k.Debug().Log("pairing_phone", "stage", "code_issued", "meet", at, "good_for_ms", codeGood.Milliseconds())
	n := &pairing{Adding: Adding{Address: at + "/#" + code, Code: code, Until: time.Now().Add(codeGood)}, keys: derive(fromCode(code)), meet: at}
	p.mu.Lock()
	p.drop()
	p.pair = n
	n.room = p.wait(at, n.keys.room, func(room, letter string) string {
		if name, _, _ := split(letter); name != n.keys.name || time.Now().After(n.Until) {
			return ""
		}
		p.k.Debug().Log("pairing_phone", "stage", "letter", "meet", at)
		return p.open(n.keys, room, letter, func(c *conn) {
			if c == nil {
				p.k.Debug().Log("pairing_phone", "stage", "no_line", "meet", at)
			} else {
				p.newcomer(n, c)
			}
		})
	})
	p.mu.Unlock()
	time.AfterFunc(codeGood, func() {
		p.mu.Lock()
		if p.pair == n && n.w == nil {
			p.drop()
		}
		p.mu.Unlock()
		p.d.Changed()
	})
	// A phone that is quicker than this computer would hear that the code is wrong.
	select {
	case <-n.room.tried:
	case <-time.After(3 * time.Second):
	}
	p.d.Changed()
	return n.Adding, nil
}

// drop ends the code. It is called while p.mu is held.
func (p *Phones) drop() {
	if p.pair != nil {
		p.pair.room.stop()
		p.pair = nil
	}
}

// End takes the code back, unless a phone came with it and waits.
func (p *Phones) End() {
	p.mu.Lock()
	if p.pair != nil && p.pair.w == nil {
		p.drop()
	}
	p.mu.Unlock()
	p.d.Changed()
}

// Now is the code that is good at this moment, or nil.
func (p *Phones) Now() *Adding {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.pair == nil || p.pair.w != nil || time.Now().After(p.pair.Until) {
		return nil
	}
	a := p.pair.Adding
	a.Trouble = p.pair.room.trouble
	return &a
}

// newcomer is a phone that came with the code.
func (p *Phones) newcomer(n *pairing, c *conn) {
	h, ok := p.first(c)
	if !ok {
		return
	}
	wire := line.Logged(c, p.k.Debug(), "", keep.Phone)
	no := func(code string) {
		p.k.Debug().Log("pairing_phone", "stage", "refused", "conn", c.id, "code", code)
		_ = line.Say(wire, map[string]any{"type": "no", "code": code})
		c.Close(0, "")
	}
	app := line.Line(h.App, 60)
	if app == "" || len(h.Me) < 16 || len(h.Me) > 100 {
		no("bad_request")
		return
	}
	p.mu.Lock()
	if p.pair != n || n.me != "" && n.me != h.Me {
		p.mu.Unlock()
		no("code_wrong") // It was used already.
		return
	}
	w, back := n.w, n.w != nil
	if !back {
		n.me = h.Me
		w = &Waiting{About: line.Line(h.About, 200), App: app, Device: line.Line(h.Phone, 40), Meet: n.meet, Needs: line.Needs{Daily: max(0, h.Needs.Daily), Web: h.Needs.Web, Choose: h.Needs.Choose, AIs: h.Needs.AIs}, kept: make(chan *conn, 1), p: p, pair: n}
		n.w = w
	}
	if w.conn != nil {
		w.conn.end()
	}
	w.conn = c
	give := w.give
	p.mu.Unlock()
	p.k.Debug().Log("pairing_phone", "stage", "waiting", "conn", c.id, "app_name", app, "device", w.Device, "back", back)
	if !back && !p.Arrive(w) {
		p.mu.Lock()
		p.drop()
		p.mu.Unlock()
		no("busy")
		return
	}
	_ = line.Say(wire, map[string]any{"type": "waiting", "computer": computer()})
	if give != nil {
		_ = line.Say(wire, give) // It was away in the moment of the yes.
	}
	for {
		m, _, err := line.Hear(wire)
		if err != nil {
			if c.gone() {
				break
			}
			continue
		}
		switch m.Type {
		case "ping":
			_ = line.Say(wire, map[string]any{"type": "pong"})
		case "kept":
			p.mu.Lock()
			given := w.give != nil
			p.mu.Unlock()
			if given {
				w.kept <- c
				return // From here on, Yes has the line.
			}
		}
	}
	p.mu.Lock()
	if w.conn == c {
		w.conn, w.lost = nil, time.Now()
	}
	p.mu.Unlock()
}

// Yes makes an app of a phone that waits: it gets a secret of its own, and goes on over the same line.
func (w *Waiting) Yes(rights keep.Rights, ai, model string) (keep.App, error) {
	p := w.p
	rights.Folders, rights.Commands, rights.CommandsFor = nil, keep.CommandsNo, nil
	seed := keep.Random(32)
	a, _, err := p.k.Add(keep.App{About: w.About, Account: w.Device, AI: ai, Came: time.Now(), Kind: keep.Phone, Model: model, Name: w.App, Rights: rights, Secret: seed, Site: w.Meet})
	if err != nil {
		return a, errors.New("disk")
	}
	p.Tend()
	p.mu.Lock()
	w.id = a.ID
	w.give = map[string]any{"type": "linked", "computer": computer(), "room": roomOf(p.secret), "secret": seed}
	c, give := w.conn, w.give
	p.mu.Unlock()
	if c != nil {
		_ = line.Say(line.Logged(c, p.k.Debug(), a.ID, keep.Phone), give)
	}
	select {
	case c = <-w.kept:
		p.k.Debug().Log("pairing_phone", "stage", "linked", "app", a.ID)
	case <-time.After(20 * time.Second):
		p.k.Debug().Log("pairing_phone", "stage", "gone", "app", a.ID)
		// The phone is gone, and never got its secret.
		_ = p.k.Drop(a.ID)
		p.Tend()
		w.No()
		return keep.App{}, errors.New("phone_gone")
	}
	if c != nil {
		go p.serve(c, a.ID, true)
	}
	p.mu.Lock()
	if p.pair == w.pair {
		p.drop()
	}
	p.mu.Unlock()
	return a, nil
}

// Away is how long the phone has not been there. It comes back by itself, unless the person put it away.
func (w *Waiting) Away() time.Duration {
	w.p.mu.Lock()
	defer w.p.mu.Unlock()
	if w.conn != nil {
		return 0
	}
	return time.Since(w.lost)
}

// No turns a phone away.
func (w *Waiting) No() {
	w.p.mu.Lock()
	c := w.conn
	if w.p.pair == w.pair {
		w.p.drop()
	}
	w.p.mu.Unlock()
	w.p.k.Debug().Log("pairing_phone", "stage", "refused_by_person")
	if c != nil {
		_ = line.Say(line.Logged(c, w.p.k.Debug(), "", keep.Phone), map[string]any{"type": "no", "code": "refused"})
		c.Close(0, "")
	}
}
