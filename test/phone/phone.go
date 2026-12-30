// Package phone plays both that a computer meets when an app on a phone comes: the meeting point (meet/worker.js is the real one) and the
// phone. It is written from spec/phone.md alone and takes nothing from internal/phone, so that the two show whether the words there are
// enough to build an app from.
package phone

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/pion/logging"
	"github.com/pion/webrtc/v4"

	"github.com/limulidae/AnyOwl/internal/ws"
)

var b64 = base64.RawURLEncoding

// Point is a meeting point.
type Point struct {
	mu      sync.Mutex
	rooms   map[string]*ws.Conn
	waits   map[string]chan *string
	Letters []string                      // Everything that phones sent, as whoever runs the point sees it.
	Change  func(letter string) string    // What a bad one makes of a letter on its way to the computer.
	Turn    func(letter, a string) string // And of the answer.
}

func room(secret string) string {
	s := sha256.Sum256([]byte(secret))
	return b64.EncodeToString(s[:])[:22]
}

func (p *Point) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/")
	no := func(status int, code string) {
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(map[string]string{"code": code})
	}
	if r.Header.Get("Upgrade") != "" {
		if secret := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "); room(secret) != name {
			no(403, "not_yours")
			return
		}
		c, err := ws.Accept(w, r)
		if err != nil {
			return
		}
		p.mu.Lock()
		if p.rooms == nil {
			p.rooms, p.waits = map[string]*ws.Conn{}, map[string]chan *string{}
		}
		p.rooms[name] = c
		p.mu.Unlock()
		for {
			b, err := c.Read()
			if err != nil {
				break
			}
			var m struct {
				ID   string
				Body *string
			}
			_ = json.Unmarshal(b, &m)
			p.mu.Lock()
			if got := p.waits[m.ID]; got != nil {
				got <- m.Body
				delete(p.waits, m.ID)
			}
			p.mu.Unlock()
		}
		p.mu.Lock()
		if p.rooms[name] == c {
			delete(p.rooms, name)
		}
		p.mu.Unlock()
		return
	}
	b, _ := io.ReadAll(r.Body)
	letter, id, got := string(b), rand.Text(), make(chan *string, 1)
	p.mu.Lock()
	c := p.rooms[name]
	p.Letters = append(p.Letters, letter)
	change, turn := p.Change, p.Turn
	if c != nil {
		p.waits[id] = got
	}
	p.mu.Unlock()
	if c == nil {
		no(404, "computer_off")
		return
	}
	if change != nil {
		letter = change(letter)
	}
	out, _ := json.Marshal(map[string]string{"id": id, "body": letter})
	_ = c.Send(out)
	select {
	case a := <-got:
		if a == nil {
			no(410, "not_linked")
			return
		}
		if turn != nil {
			*a = turn(letter, *a)
		}
		_, _ = io.WriteString(w, *a)
	case <-time.After(3 * time.Second):
		no(404, "computer_off")
	}
}

// Sent is what phones sent until now.
func (p *Point) Sent() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]string(nil), p.Letters...)
}

// Set changes what the point does with letters.
func (p *Point) Set(change func(string) string, turn func(letter, a string) string) {
	p.mu.Lock()
	p.Change, p.Turn = change, turn
	p.mu.Unlock()
}

// Seed is the secret that follows from a code.
func Seed(code string) []byte {
	b, _ := pbkdf2.Key(sha256.New, code, []byte("anyowl phone 1"), 600_000, 32)
	return b
}

// Key is one of the things that follow from a secret: name, room, to phone, to computer.
func Key(seed []byte, what string, n int) []byte {
	b, _ := hkdf.Key(sha256.New, seed, nil, "anyowl "+what, n)
	return b
}

func box(key []byte) cipher.AEAD {
	c, _ := aes.NewCipher(key)
	g, _ := cipher.NewGCM(c)
	return g
}

// Line is a direct line to a computer.
type Line struct {
	Heard chan map[string]any
	c     *webrtc.DataChannel
	peer  *webrtc.PeerConnection
	parts []byte
}

// ErrNo is what the meeting point or the answer said no with.
type ErrNo struct{ Code string }

func (e ErrNo) Error() string { return e.Code }

// Reach finds the computer that waits in the room of this secret. Name is the room when the secret is not of a code.
func Reach(ctx context.Context, at, name string, seed []byte) (*Line, error) {
	if name == "" {
		name = room(b64.EncodeToString(Key(seed, "room", 32)))
	}
	s := webrtc.SettingEngine{}
	s.SetIncludeLoopbackCandidate(true)
	quiet := logging.NewDefaultLoggerFactory()
	quiet.DefaultLogLevel = logging.LogLevelDisabled
	s.LoggerFactory = quiet
	peer, err := webrtc.NewAPI(webrtc.WithSettingEngine(s)).NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		return nil, err
	}
	l := &Line{Heard: make(chan map[string]any, 10_000), peer: peer}
	fail := func(err error) (*Line, error) { _ = peer.Close(); return nil, err }
	if l.c, err = peer.CreateDataChannel("owl", nil); err != nil {
		return fail(err)
	}
	open := make(chan struct{})
	l.c.OnOpen(func() { close(open) })
	l.c.OnClose(func() { close(l.Heard) })
	l.c.OnMessage(func(m webrtc.DataChannelMessage) {
		l.parts = append(l.parts, m.Data[1:]...)
		if m.Data[0] == 1 {
			var v map[string]any
			_ = json.Unmarshal(l.parts, &v)
			l.parts = nil
			l.Heard <- v
		}
	})
	offer, _ := peer.CreateOffer(nil)
	all := webrtc.GatheringCompletePromise(peer)
	if err := peer.SetLocalDescription(offer); err != nil {
		return fail(err)
	}
	<-all
	who := b64.EncodeToString(Key(seed, "name", 16))
	letter := who + "." + Seal(Key(seed, "to computer", 32), map[string]any{"offer": peer.LocalDescription().SDP}, name+" "+who)
	r, err := http.NewRequestWithContext(ctx, "POST", at+"/"+name, strings.NewReader(letter))
	if err != nil {
		return fail(err)
	}
	a, err := http.DefaultClient.Do(r)
	if err != nil {
		return fail(err)
	}
	defer a.Body.Close()
	b, _ := io.ReadAll(a.Body)
	if a.StatusCode != 200 {
		var v struct{ Code string }
		_ = json.Unmarshal(b, &v)
		return fail(ErrNo{v.Code})
	}
	sealed, _ := b64.DecodeString(string(b))
	if len(sealed) < 12 {
		return fail(ErrNo{"forged"})
	}
	words, err := box(Key(seed, "to phone", 32)).Open(nil, sealed[:12], sealed[12:], []byte(letter))
	if err != nil {
		return fail(ErrNo{"forged"})
	}
	var v struct{ Answer string }
	_ = json.Unmarshal(words, &v)
	if err := peer.SetRemoteDescription(webrtc.SessionDescription{Type: webrtc.SDPTypeAnswer, SDP: v.Answer}); err != nil {
		return fail(err)
	}
	select {
	case <-open:
		return l, nil
	case <-ctx.Done():
		return fail(ctx.Err())
	}
}

// Seal makes a letter's words unreadable, bound to what with says.
func Seal(key []byte, v any, with string) string {
	b, _ := json.Marshal(v)
	n := make([]byte, 12)
	_, _ = rand.Read(n)
	return b64.EncodeToString(box(key).Seal(n, n, b, []byte(with)))
}

// Say sends a message, in as many pieces as it needs.
func (l *Line) Say(v map[string]any) {
	b, _ := json.Marshal(v)
	for {
		n := min(len(b), 15_999)
		last := byte(0)
		if n == len(b) {
			last = 1
		}
		_ = l.c.Send(append([]byte{last}, b[:n]...))
		if b = b[n:]; last == 1 {
			return
		}
	}
}

// Hear waits for a message of one of these types.
func (l *Line) Hear(ctx context.Context, types ...string) (map[string]any, error) {
	for {
		select {
		case m, ok := <-l.Heard:
			if !ok {
				return nil, io.EOF
			}
			for _, t := range types {
				if m["type"] == t {
					return m, nil
				}
			}
		case <-ctx.Done():
			return nil, errors.New("waited in vain for " + strings.Join(types, " or "))
		}
	}
}

// End hangs up without a word.
func (l *Line) End() { _ = l.peer.Close() }

// Home is a computer that a phone knows.
type Home struct {
	At, Room string
	Seed     []byte
}

// Hello comes with a code and waits until the person said yes or no.
func Hello(ctx context.Context, at, code string, hello map[string]any) (*Line, error) {
	l, err := Reach(ctx, at, "", Seed(code))
	if err != nil {
		return nil, err
	}
	h := map[string]any{"type": "hello", "protocol": 1, "app": "Pocket", "phone": "iPhone", "me": rand.Text()}
	for k, v := range hello {
		h[k] = v
	}
	l.Say(h)
	return l, nil
}

// Linked waits for the person's yes, and keeps what comes with it.
func (l *Line) Linked(ctx context.Context, at string) (Home, error) {
	m, err := l.Hear(ctx, "linked", "no")
	if err != nil {
		return Home{}, err
	}
	if m["type"] == "no" {
		return Home{}, ErrNo{m["code"].(string)}
	}
	seed, err := b64.DecodeString(m["secret"].(string))
	if err != nil {
		return Home{}, err
	}
	l.Say(map[string]any{"type": "kept"})
	_, err = l.Hear(ctx, "welcome")
	return Home{At: at, Room: m["room"].(string), Seed: seed}, err
}

// Back is the same phone another time.
func (h Home) Back(ctx context.Context) (*Line, error) {
	l, err := Reach(ctx, h.At, h.Room, h.Seed)
	if err != nil {
		return nil, err
	}
	l.Say(map[string]any{"type": "hello", "protocol": 1})
	m, err := l.Hear(ctx, "welcome", "bye")
	if err != nil {
		return nil, err
	}
	if m["type"] == "bye" {
		return nil, ErrNo{"not_linked"}
	}
	return l, nil
}

// Ask asks and gives the last event.
func (l *Line) Ask(ctx context.Context, q map[string]any) (map[string]any, error) {
	ask := map[string]any{"type": "ask", "id": rand.Text()}
	for k, v := range q {
		ask[k] = v
	}
	l.Say(ask)
	for {
		m, err := l.Hear(ctx, "done", "error")
		if err != nil || m["id"] == ask["id"] {
			return m, err
		}
	}
}
