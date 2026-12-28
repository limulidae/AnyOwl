// Package ws is a WebSocket (RFC 6455), as much of it as two sides that send each other JSON need.
package ws

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/sha1"
	"crypto/tls"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// Quiet is how long a line may be silent before it counts as broken.
var Quiet = 70 * time.Second

const (
	guid = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"
	// Most is the longest message taken.
	Most = 32 << 20
	// Quiet is how long the other side may say nothing at all before the line counts as broken.

	beat = 25 * time.Second
)

const (
	opMore  = 0
	opText  = 1
	opBytes = 2
	opClose = 8
	opPing  = 9
	opPong  = 10
)

// Closed is how a line ended, when the other side said so.
type Closed struct {
	Code int
	Why  string
}

func (c Closed) Error() string { return fmt.Sprintf("closed: %d %s", c.Code, c.Why) }

// Refused is an answer to the first request that is not a WebSocket.
type Refused struct{ Status int }

func (r Refused) Error() string {
	return fmt.Sprintf("the site answered %d and no WebSocket", r.Status)
}

// Conn is one line. One goroutine may read, any may write.
type Conn struct {
	c      net.Conn
	client bool
	mu     sync.Mutex
	once   sync.Once
	over   chan struct{}
	r      *bufio.Reader
}

func accept(key string) string {
	h := sha1.Sum([]byte(key + guid))
	return base64.StdEncoding.EncodeToString(h[:])
}

// Dial opens a line to a ws:// or wss:// address, through the proxy of the environment when there is one.
func Dial(ctx context.Context, address string, head http.Header) (*Conn, error) {
	u, err := url.Parse(address)
	if err != nil {
		return nil, err
	}
	secure := u.Scheme == "wss"
	host := u.Host
	if u.Port() == "" {
		host = net.JoinHostPort(u.Hostname(), map[bool]string{false: "80", true: "443"}[secure])
	}
	like := *u
	like.Scheme = map[bool]string{false: "http", true: "https"}[secure]
	c, err := reach(ctx, &like, host)
	if err != nil {
		return nil, err
	}
	fail := func(err error) (*Conn, error) { c.Close(); return nil, err }
	if d, ok := ctx.Deadline(); ok {
		_ = c.SetDeadline(d)
	}
	if secure {
		t := tls.Client(c, &tls.Config{MinVersion: tls.VersionTLS12, NextProtos: []string{"http/1.1"}, ServerName: u.Hostname()})
		if err := t.HandshakeContext(ctx); err != nil {
			return fail(err)
		}
		c = t
	}
	k := make([]byte, 16)
	_, _ = rand.Read(k)
	key := base64.StdEncoding.EncodeToString(k)
	req := &http.Request{Method: "GET", URL: &like, Host: u.Host, Header: head.Clone(), Proto: "HTTP/1.1", ProtoMajor: 1, ProtoMinor: 1}
	if req.Header == nil {
		req.Header = http.Header{}
	}
	req.Header.Set("Connection", "Upgrade")
	req.Header.Set("Upgrade", "websocket")
	req.Header.Set("Sec-WebSocket-Version", "13")
	req.Header.Set("Sec-WebSocket-Key", key)
	if err := req.Write(c); err != nil {
		return fail(err)
	}
	from := &limited{Reader: c, left: 64 << 10}
	r := bufio.NewReaderSize(from, 1<<12)
	res, err := http.ReadResponse(r, req)
	if err != nil {
		return fail(err)
	}
	if res.StatusCode != http.StatusSwitchingProtocols || res.Header.Get("Sec-WebSocket-Accept") != accept(key) {
		return fail(Refused{res.StatusCode})
	}
	_ = c.SetDeadline(time.Time{})
	from.left = math.MaxInt64
	return start(c, r, true), nil
}

// limited ends an answer whose head has no end.
type limited struct {
	io.Reader
	left int64
}

func (l *limited) Read(p []byte) (int, error) {
	if l.left <= 0 {
		return 0, errors.New("the head is too long")
	}
	n, err := l.Reader.Read(p[:min(int64(len(p)), l.left)])
	l.left -= int64(n)
	return n, err
}

// reach opens the connection itself, asking the proxy for it when one is set.
func reach(ctx context.Context, u *url.URL, host string) (net.Conn, error) {
	d := net.Dialer{Timeout: 20 * time.Second, KeepAlive: 30 * time.Second}
	p, err := http.ProxyFromEnvironment(&http.Request{URL: u})
	if err != nil {
		return nil, err
	}
	if p == nil {
		return d.DialContext(ctx, "tcp", host)
	}
	if p.Scheme != "http" && p.Scheme != "https" {
		return nil, errors.New("a proxy that speaks " + p.Scheme + " is not supported")
	}
	at := p.Host
	if p.Port() == "" {
		at = net.JoinHostPort(p.Hostname(), map[bool]string{false: "80", true: "443"}[p.Scheme == "https"])
	}
	c, err := d.DialContext(ctx, "tcp", at)
	if err != nil {
		return nil, err
	}
	if p.Scheme == "https" {
		c = tls.Client(c, &tls.Config{MinVersion: tls.VersionTLS12, ServerName: p.Hostname()})
	}
	req := &http.Request{Method: "CONNECT", URL: &url.URL{Opaque: host}, Host: host, Header: http.Header{}}
	if p.User != nil {
		word, _ := p.User.Password()
		req.Header.Set("Proxy-Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(p.User.Username()+":"+word)))
	}
	if t, ok := ctx.Deadline(); ok {
		_ = c.SetDeadline(t)
	}
	if err := req.Write(c); err != nil {
		c.Close()
		return nil, err
	}
	// Byte by byte: what follows belongs to the site.
	res, err := http.ReadResponse(bufio.NewReaderSize(oneByte{&limited{c, 64 << 10}}, 16), req)
	if err != nil {
		c.Close()
		return nil, err
	}
	if res.StatusCode != 200 {
		c.Close()
		return nil, fmt.Errorf("the proxy answered %d", res.StatusCode)
	}
	return c, nil
}

type oneByte struct{ io.Reader }

func (o oneByte) Read(p []byte) (int, error) { return o.Reader.Read(p[:1]) }

// Accept takes a line that is asked for.
func Accept(w http.ResponseWriter, r *http.Request) (*Conn, error) {
	key := r.Header.Get("Sec-WebSocket-Key")
	if !strings.EqualFold(r.Header.Get("Upgrade"), "websocket") || key == "" || r.Header.Get("Sec-WebSocket-Version") != "13" {
		w.Header().Set("Upgrade", "websocket")
		http.Error(w, "this is a WebSocket", http.StatusUpgradeRequired)
		return nil, errors.New("not a WebSocket request")
	}
	c, rw, err := http.NewResponseController(w).Hijack()
	if err != nil {
		return nil, err
	}
	_ = c.SetDeadline(time.Time{})
	_, _ = fmt.Fprintf(rw, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: %s\r\n\r\n", accept(key))
	if err := rw.Flush(); err != nil {
		c.Close()
		return nil, err
	}
	return start(c, rw.Reader, false), nil
}

func start(c net.Conn, r *bufio.Reader, client bool) *Conn {
	w := &Conn{c: c, client: client, over: make(chan struct{}), r: r}
	go func() {
		t := time.NewTicker(beat)
		defer t.Stop()
		for {
			select {
			case <-t.C:
				if w.write(opPing, nil) != nil {
					return
				}
			case <-w.over:
				return
			}
		}
	}()
	return w
}

func (w *Conn) write(op byte, p []byte) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	head := make([]byte, 0, 14)
	head = append(head, 0x80|op)
	mask := byte(0)
	if w.client {
		mask = 0x80
	}
	switch n := len(p); {
	case n < 126:
		head = append(head, mask|byte(n))
	case n < 1<<16:
		head = binary.BigEndian.AppendUint16(append(head, mask|126), uint16(n))
	default:
		head = binary.BigEndian.AppendUint64(append(head, mask|127), uint64(n))
	}
	if w.client {
		var m [4]byte
		_, _ = rand.Read(m[:])
		head = append(head, m[:]...)
		q := make([]byte, len(p))
		for i := range p {
			q[i] = p[i] ^ m[i&3]
		}
		p = q
	}
	_ = w.c.SetWriteDeadline(time.Now().Add(Quiet))
	_, err := w.c.Write(append(head, p...))
	return err
}

// Send sends one message.
func (w *Conn) Send(text []byte) error { return w.write(opText, text) }

// Read gives the next message.
func (w *Conn) Read() ([]byte, error) {
	var whole []byte
	open := false
	for {
		_ = w.c.SetReadDeadline(time.Now().Add(Quiet))
		var h [2]byte
		if _, err := io.ReadFull(w.r, h[:]); err != nil {
			return nil, err
		}
		op, last, masked, n := h[0]&15, h[0]&0x80 != 0, h[1]&0x80 != 0, uint64(h[1]&0x7f)
		if h[0]&0x70 != 0 || masked == w.client {
			return nil, w.fail(1002, "a frame that is not allowed")
		}
		if n == 126 {
			var b [2]byte
			if _, err := io.ReadFull(w.r, b[:]); err != nil {
				return nil, err
			}
			n = uint64(binary.BigEndian.Uint16(b[:]))
		} else if n == 127 {
			var b [8]byte
			if _, err := io.ReadFull(w.r, b[:]); err != nil {
				return nil, err
			}
			n = binary.BigEndian.Uint64(b[:])
		}
		if n > Most || uint64(len(whole))+n > Most {
			return nil, w.fail(1009, "a message longer than 32 MB")
		}
		var m [4]byte
		if masked {
			if _, err := io.ReadFull(w.r, m[:]); err != nil {
				return nil, err
			}
		}
		p := make([]byte, n)
		if _, err := io.ReadFull(w.r, p); err != nil {
			return nil, err
		}
		if masked {
			for i := range p {
				p[i] ^= m[i&3]
			}
		}
		switch op {
		case opPing:
			if err := w.write(opPong, p); err != nil {
				return nil, err
			}
		case opPong:
		case opClose:
			c := Closed{Code: 1005}
			if len(p) >= 2 {
				c.Code, c.Why = int(binary.BigEndian.Uint16(p)), string(p[2:])
			}
			_ = w.write(opClose, p)
			w.end()
			return nil, c
		case opText, opBytes, opMore:
			if open == (op != opMore) {
				return nil, w.fail(1002, "messages mixed up")
			}
			open = true
			whole = append(whole, p...)
			if last {
				if !utf8.Valid(whole) {
					return nil, w.fail(1007, "not UTF-8")
				}
				return whole, nil
			}
		default:
			return nil, w.fail(1002, "a frame of no known kind")
		}
	}
}

func (w *Conn) fail(code int, why string) error {
	w.Close(code, why)
	return errors.New(why)
}

func (w *Conn) end() {
	w.once.Do(func() { close(w.over); _ = w.c.Close() })
}

// Close says goodbye and hangs up.
func (w *Conn) Close(code int, why string) {
	_ = w.write(opClose, append(binary.BigEndian.AppendUint16(nil, uint16(code)), why...))
	w.end()
}

// Break cuts the line without a word, as a network does.
func (w *Conn) Break() { w.end() }
