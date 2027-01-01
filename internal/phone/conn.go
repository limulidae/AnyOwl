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
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/pion/ice/v4"
	"github.com/pion/logging"
	"github.com/pion/webrtc/v4"

	"github.com/limulidae/AnyOwl/internal/debuglog"
	"github.com/limulidae/AnyOwl/internal/keep"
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
	log     *debuglog.Logger
	id      string // This line's name in the debug record.
	began   time.Time
	sent    atomic.Int64 // Messages, and the pieces they were cut into.
	sentP   atomic.Int64
	sentB   atomic.Int64
	got     atomic.Int64
	gotP    atomic.Int64
	gotB    atomic.Int64
}

// Send sends one message.
func (c *conn) Send(b []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	defer func() { c.sent.Add(1); c.sentB.Add(int64(len(b))) }()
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
		c.sentP.Add(1)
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
		c.gotP.Add(1)
		if whole = append(whole, buf[1:n]...); buf[0] == 1 {
			c.got.Add(1)
			c.gotB.Add(int64(len(whole)))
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
	c.once.Do(func() {
		pairs := []any{"conn", c.id, "ms", time.Since(c.began).Milliseconds(),
			"sent", c.sent.Load(), "sent_pieces", c.sentP.Load(), "sent_bytes", c.sentB.Load(),
			"got", c.got.Load(), "got_pieces", c.gotP.Load(), "got_bytes", c.gotB.Load()}
		if st, ok := c.peer.SCTP().Transport().ICETransport().GetSelectedCandidatePairStats(); ok {
			pairs = append(pairs, "rtt_ms", int64(st.CurrentRoundTripTime*1000),
				"requests_sent", st.RequestsSent, "responses_got", st.ResponsesReceived)
		}
		c.log.Log("phone_close", pairs...)
		close(c.over)
		go c.peer.Close()
	})
}

// candidate is one address a side can be reached at, as it may be written down.
func candidate(side string, i *webrtc.ICECandidate) []any {
	pairs := []any{"side", side, "type", i.Typ.String(), "ip", i.Address, "port", i.Port, "protocol", i.Protocol.String()}
	if i.RelatedAddress != "" {
		pairs = append(pairs, "related_ip", i.RelatedAddress, "related_port", i.RelatedPort)
	}
	return pairs
}

// offered writes down the addresses in a phone's offer: their kinds and where they are, nothing else of it.
func offered(log *debuglog.Logger, id, offer string) {
	for l := range strings.Lines(offer) {
		f := strings.Fields(strings.TrimSpace(l))
		// a=candidate:foundation component protocol priority ip port typ type …
		if len(f) < 8 || !strings.HasPrefix(f[0], "a=candidate:") || f[6] != "typ" {
			continue
		}
		log.Log("ice_candidate", "conn", id, "side", "phone", "type", f[7], "ip", f[4], "port", f[5], "protocol", strings.ToLower(f[2]))
	}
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
func answer(ctx context.Context, offer string, servers []webrtc.ICEServer, log *debuglog.Logger, take func(*conn)) (string, error) {
	id := keep.Random(6)
	began := time.Now()
	iceServers := []string{}
	for _, s := range servers {
		iceServers = append(iceServers, s.URLs...)
	}
	log.Log("phone_offer", "conn", id, "offer_bytes", len(offer), "ice_servers", iceServers)
	offered(log, id, offer)
	peer, err := api().NewPeerConnection(webrtc.Configuration{ICEServers: servers})
	if err != nil {
		log.Log("phone_failed", "conn", id, "stage", "new_peer", "error", err.Error())
		return "", err
	}
	var once sync.Once
	var arrivingTimer *time.Timer
	done := func(c *conn) {
		once.Do(func() {
			if arrivingTimer != nil {
				arrivingTimer.Stop() // It arrived: no timeout is logged for a line that is open.
			}
			if c == nil {
				log.Log("phone_no_line", "conn", id, "ms", time.Since(began).Milliseconds(),
					"ice", peer.ICEConnectionState().String(), "peer", peer.ConnectionState().String())
				_ = peer.Close()
			}
			take(c)
		})
	}
	arrivingTimer = time.AfterFunc(arriving, func() {
		log.Log("phone_timeout", "conn", id, "after_ms", arriving.Milliseconds())
		done(nil)
	})
	over := make(chan struct{})
	var ended sync.Once
	peer.OnConnectionStateChange(func(s webrtc.PeerConnectionState) {
		log.Log("peer_state", "conn", id, "state", s.String(), "ms", time.Since(began).Milliseconds())
		if s == webrtc.PeerConnectionStateFailed || s == webrtc.PeerConnectionStateClosed {
			ended.Do(func() { close(over) })
		}
	})
	peer.OnICEConnectionStateChange(func(s webrtc.ICEConnectionState) {
		pairs := []any{"conn", id, "state", s.String(), "ms", time.Since(began).Milliseconds()}
		if s == webrtc.ICEConnectionStateConnected || s == webrtc.ICEConnectionStateCompleted {
			if pair, err := peer.SCTP().Transport().ICETransport().GetSelectedCandidatePair(); err == nil && pair != nil {
				pairs = append(pairs,
					"local_type", pair.Local.Typ.String(), "local_ip", pair.Local.Address, "local_port", pair.Local.Port,
					"remote_type", pair.Remote.Typ.String(), "remote_ip", pair.Remote.Address, "remote_port", pair.Remote.Port,
					"protocol", pair.Local.Protocol.String())
			}
		}
		log.Log("ice_state", pairs...)
	})
	peer.OnICEGatheringStateChange(func(s webrtc.ICEGatheringState) {
		log.Log("ice_gathering", "conn", id, "state", s.String(), "ms", time.Since(began).Milliseconds())
	})
	peer.OnDataChannel(func(d *webrtc.DataChannel) {
		log.Log("channel", "conn", id, "state", "arrived", "label", d.Label(), "ms", time.Since(began).Milliseconds())
		d.OnClose(func() { log.Log("channel", "conn", id, "state", "closed", "ms", time.Since(began).Milliseconds()) })
		d.OnError(func(err error) { log.Log("channel", "conn", id, "state", "error", "error", err.Error()) })
		d.OnOpen(func() {
			raw, err := d.Detach()
			if err != nil {
				log.Log("phone_failed", "conn", id, "stage", "detach", "error", err.Error())
				done(nil)
				return
			}
			log.Log("channel", "conn", id, "state", "open", "ms", time.Since(began).Milliseconds())
			c := &conn{peer: peer, raw: raw, channel: d, over: make(chan struct{}), room: make(chan struct{}, 1), log: log, id: id, began: time.Now()}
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
	fail := func(err error) (string, error) {
		log.Log("phone_failed", "conn", id, "stage", "answer", "ms", time.Since(began).Milliseconds(), "error", err.Error())
		once.Do(func() { _ = peer.Close() })
		return "", err
	}
	if err := peer.SetRemoteDescription(webrtc.SessionDescription{Type: webrtc.SDPTypeOffer, SDP: offer}); err != nil {
		return fail(err)
	}
	named(ctx, peer, offer)
	// All addresses go into the one letter. The one from outside is what counts; after it, not much is worth waiting for.
	outside, all := make(chan struct{}), webrtc.GatheringCompletePromise(peer)
	var seen sync.Once
	peer.OnICECandidate(func(i *webrtc.ICECandidate) {
		if i == nil {
			log.Log("ice_candidate", "conn", id, "side", "computer", "type", "done", "ms", time.Since(began).Milliseconds())
			return
		}
		log.Log("ice_candidate", append([]any{"conn", id, "ms", time.Since(began).Milliseconds()}, candidate("computer", i)...)...)
		if i.Typ != webrtc.ICECandidateTypeHost {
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
	log.Log("phone_answer", "conn", id, "ms", time.Since(began).Milliseconds(), "answer_bytes", len(peer.LocalDescription().SDP))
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
