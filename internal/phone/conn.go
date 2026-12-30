package phone

import (
	"context"
	"errors"
	"io"
	"net"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/pion/ice/v4"
	"github.com/pion/logging"
	"github.com/pion/webrtc/v4"
)

const (
	piece     = 16_000   // Every browser takes messages of this length.
	most      = 32 << 20 // The longest message, as on every other way in.
	full      = 1 << 20  // What may wait to be sent before the sender waits too.
	gathering = 2 * time.Second
	arriving  = 25 * time.Second
)

// conn is one direct line to a phone. What is sent over it is cut into pieces, each with one byte in front: 0 when more follows, 1 for the
// last.
type conn struct {
	peer *webrtc.PeerConnection
	raw  io.ReadWriteCloser
	read interface {
		ReadDataChannel([]byte) (int, bool, error)
	}
	channel *webrtc.DataChannel
	room    chan struct{} // Something was sent, and there is place again.
	mu      sync.Mutex
	once    sync.Once
	over    chan struct{}
}

// Send sends one message.
func (c *conn) Send(b []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]byte, 0, piece)
	for {
		n := min(len(b), piece-1)
		last := byte(0)
		if n == len(b) {
			last = 1
		}
		for c.channel.BufferedAmount() > full {
			select {
			case <-c.room:
			case <-time.After(time.Second):
			case <-c.over:
				return io.ErrClosedPipe
			}
		}
		if _, err := c.raw.Write(append(append(out[:0], last), b[:n]...)); err != nil {
			return err
		}
		if b = b[n:]; last == 1 {
			return nil
		}
	}
}

// Read gives the next message.
func (c *conn) Read() ([]byte, error) {
	var whole []byte
	buf := make([]byte, 64<<10)
	for {
		n, _, err := c.read.ReadDataChannel(buf)
		if err != nil {
			c.end()
			return nil, err
		}
		if n == 0 {
			continue
		}
		if len(whole)+n > most {
			c.end()
			return nil, errors.New("a message longer than 32 MB")
		}
		if whole = append(whole, buf[1:n]...); buf[0] == 1 {
			if !utf8.Valid(whole) {
				c.end()
				return nil, errors.New("not UTF-8")
			}
			return whole, nil
		}
	}
}

// Close hangs up, a moment later: what was said last is still on its way.
func (c *conn) Close(int, string) {
	for range 20 {
		if c.channel.BufferedAmount() == 0 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	time.Sleep(100 * time.Millisecond)
	c.end()
}

func (c *conn) end() {
	c.once.Do(func() { close(c.over); go c.peer.Close() })
}

// api is made once. It says nothing by itself, and has no sound and no picture.
var api = sync.OnceValue(func() *webrtc.API {
	s := webrtc.SettingEngine{}
	s.DetachDataChannels()
	quiet := logging.NewDefaultLoggerFactory()
	quiet.DefaultLogLevel = logging.LogLevelDisabled
	s.LoggerFactory = quiet
	s.SetICETimeouts(6*time.Second, 20*time.Second, 2*time.Second)
	// A phone in the same network gives its address there under a made-up name. Windows and a Mac know such names (named).
	mode := ice.MulticastDNSModeDisabled
	if runtime.GOOS == "linux" {
		mode = ice.MulticastDNSModeQueryOnly
	}
	s.SetICEMulticastDNSMode(mode)
	if at, ok := os.LookupEnv("ANYOWL_STUN"); ok && at == "" {
		s.SetIncludeLoopbackCandidate(true) // Nobody outside is to be asked: a test, where phone and computer are the same machine.
	}
	return webrtc.NewAPI(webrtc.WithSettingEngine(s))
})

// answer takes a phone's offer and gives ours. Whoever comes over the line that is then built is handed to take; when nobody does, take
// gets nil.
func answer(ctx context.Context, offer string, servers []webrtc.ICEServer, take func(*conn)) (string, error) {
	peer, err := api().NewPeerConnection(webrtc.Configuration{ICEServers: servers})
	if err != nil {
		return "", err
	}
	var once sync.Once
	done := func(c *conn) {
		once.Do(func() {
			if c == nil {
				_ = peer.Close()
			}
			take(c)
		})
	}
	over := make(chan struct{})
	var ended sync.Once
	peer.OnConnectionStateChange(func(s webrtc.PeerConnectionState) {
		if s == webrtc.PeerConnectionStateFailed || s == webrtc.PeerConnectionStateClosed {
			ended.Do(func() { close(over) })
		}
	})
	peer.OnDataChannel(func(d *webrtc.DataChannel) {
		d.OnOpen(func() {
			raw, err := d.Detach()
			if err != nil {
				done(nil)
				return
			}
			c := &conn{peer: peer, raw: raw, channel: d, over: make(chan struct{}), room: make(chan struct{}, 1)}
			c.read, _ = raw.(interface {
				ReadDataChannel([]byte) (int, bool, error)
			})
			d.SetBufferedAmountLowThreshold(full / 2)
			d.OnBufferedAmountLow(func() {
				select {
				case c.room <- struct{}{}:
				default:
				}
			})
			go func() {
				select {
				case <-over:
				case <-ctx.Done():
				case <-c.over:
				}
				c.end()
			}()
			done(c)
		})
	})
	fail := func(err error) (string, error) { once.Do(func() { _ = peer.Close() }); return "", err }
	if err := peer.SetRemoteDescription(webrtc.SessionDescription{Type: webrtc.SDPTypeOffer, SDP: offer}); err != nil {
		return fail(err)
	}
	named(ctx, peer, offer)
	// All addresses go into the one letter. The one from outside is what counts; after it, not much is worth waiting for.
	outside, all := make(chan struct{}), webrtc.GatheringCompletePromise(peer)
	var seen sync.Once
	peer.OnICECandidate(func(i *webrtc.ICECandidate) {
		if i != nil && i.Typ != webrtc.ICECandidateTypeHost {
			seen.Do(func() { close(outside) })
		}
	})
	a, err := peer.CreateAnswer(nil)
	if err == nil {
		err = peer.SetLocalDescription(a)
	}
	if err != nil {
		return fail(err)
	}
	select {
	case <-all:
	case <-time.After(gathering):
	case <-outside:
		select {
		case <-all:
		case <-time.After(300 * time.Millisecond):
		}
	}
	time.AfterFunc(arriving, func() { done(nil) })
	return peer.LocalDescription().SDP, nil
}

// named finds the addresses behind the names that a browser made up for its own network, where the system knows how. It goes on beside the
// rest: a phone that is somewhere else is found without it.
func named(ctx context.Context, peer *webrtc.PeerConnection, offer string) {
	if runtime.GOOS == "linux" {
		return
	}
	ctx, end := context.WithTimeout(ctx, 5*time.Second)
	time.AfterFunc(5*time.Second, end)
	n := 0
	for l := range strings.Lines(offer) {
		f := strings.Fields(l)
		if len(f) < 6 || !strings.HasPrefix(l, "a=candidate:") || !strings.HasSuffix(f[4], ".local") {
			continue
		}
		if n++; n > 8 {
			break
		}
		go func() {
			at, err := net.DefaultResolver.LookupHost(ctx, f[4])
			for _, a := range at {
				if err == nil {
					_ = peer.AddICECandidate(webrtc.ICECandidateInit{Candidate: strings.TrimSpace(strings.Replace(strings.TrimPrefix(l, "a="), " "+f[4]+" ", " "+a+" ", 1))})
				}
			}
		}()
	}
}

func (c *conn) gone() bool {
	select {
	case <-c.over:
		return true
	default:
		return false
	}
}
