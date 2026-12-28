package ws

import (
	"bufio"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// pair gives both ends of a line, the second as bare as it is.
func pair(t *testing.T) (*Conn, net.Conn, *bufio.Reader) {
	t.Helper()
	got := make(chan net.Conn, 1)
	var from *bufio.Reader
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, rw, _ := http.NewResponseController(w).Hijack()
		_, _ = rw.WriteString("HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: " + accept(r.Header.Get("Sec-WebSocket-Key")) + "\r\n\r\n")
		_ = rw.Flush()
		from = rw.Reader
		got <- c
	}))
	t.Cleanup(s.Close)
	c, err := Dial(context.Background(), "ws"+strings.TrimPrefix(s.URL, "http"), nil)
	if err != nil {
		t.Fatal(err)
	}
	other := <-got
	t.Cleanup(func() { c.Break(); other.Close() })
	return c, other, from
}

func frame(first byte, p string) []byte {
	if len(p) < 126 {
		return append([]byte{first, byte(len(p))}, p...)
	}
	return append(binary.BigEndian.AppendUint16([]byte{first, 126}, uint16(len(p))), p...)
}

func TestFrames(t *testing.T) {
	c, other, _ := pair(t)
	long := strings.Repeat("長", 5000)
	for _, f := range [][]byte{frame(0x81, "one"), frame(0x01, "tw"), frame(0x89, "still there?"), frame(0x80, "o"), frame(0x81, long)} {
		_, _ = other.Write(f)
	}
	for _, want := range []string{"one", "two", long} {
		if b, err := c.Read(); err != nil || string(b) != want {
			t.Fatalf("%.20q %v", b, err)
		}
	}
}

// Whatever a site sends ends at most its own line, and quickly.
func TestOddLinesEnd(t *testing.T) {
	for name, f := range map[string][]byte{
		"longer than allowed":     binary.BigEndian.AppendUint64([]byte{0x81, 127}, Most+1),
		"longer than anything":    binary.BigEndian.AppendUint64([]byte{0x81, 127}, 1<<63),
		"masked by a server":      {0x81, 0x81, 1, 2, 3, 4, 5},
		"compressed, unasked for": {0xc1, 1, 'x'},
		"a kind that is not":      {0x83, 1, 'x'},
		"the rest of nothing":     frame(0x80, "x"),
		"not UTF-8":               {0x81, 2, 0xff, 0xfe},
		"closed":                  {0x88, 0},
	} {
		c, other, _ := pair(t)
		_, _ = other.Write(f)
		began := time.Now()
		if _, err := c.Read(); err == nil {
			t.Errorf("%s was taken", name)
		}
		if time.Since(began) > time.Second {
			t.Errorf("%s was waited for", name)
		}
	}
}

// A line on which nothing comes any more, and which nobody closed: a laptop that sleeps, a router that forgot.
func TestSilenceIsTheEnd(t *testing.T) {
	was := Quiet
	Quiet = 200 * time.Millisecond
	defer func() { Quiet = was }()
	c, _, _ := pair(t)
	began := time.Now()
	_, err := c.Read()
	var timeout net.Error
	if !errors.As(err, &timeout) || !timeout.Timeout() || time.Since(began) > time.Second {
		t.Error(err, time.Since(began))
	}
}

// Whatever bytes come, reading ends, without a crash and without more memory than the bytes call for.
func FuzzRead(f *testing.F) {
	f.Add(frame(0x81, "one"))
	f.Add(append(frame(0x01, "tw"), frame(0x80, "o")...))
	f.Add(frame(0x88, "\x03\xe8bye"))
	f.Add([]byte{0x81, 127, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff})
	f.Fuzz(func(t *testing.T, sent []byte) {
		here, there := net.Pipe()
		go func() { _, _ = io.Copy(io.Discard, there) }()
		go func() { _, _ = there.Write(sent); time.Sleep(time.Millisecond); there.Close() }()
		c := start(here, bufio.NewReader(here), true)
		defer c.Break()
		for {
			if b, err := c.Read(); err != nil {
				return
			} else if len(b) > len(sent) {
				t.Fatal("more came out than went in")
			}
		}
	})
}
