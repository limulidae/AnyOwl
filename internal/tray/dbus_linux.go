package tray

import (
	"bufio"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// What follows is as much of D-Bus as the owl needs: the way in which the programs of a Linux desktop talk to each other.
// https://dbus.freedesktop.org/doc/dbus-specification.html

// A value is written by its signature: y and b as byte and bool, the numbers as int32, uint32 and so on, s, o and g as string, a list and a
// struct as []any, an entry of a dictionary as [2]any, and v as variant.
type variant struct {
	sig string
	is  any
}

// first cuts one complete type off a signature.
func first(sig string) (one, rest string, err error) {
	if sig == "" {
		return "", "", errors.New("a type is missing")
	}
	switch sig[0] {
	case 'a':
		one, rest, err = first(sig[1:])
		return "a" + one, rest, err
	case '(', '{':
		depth := 0
		for i, c := range sig {
			switch c {
			case '(', '{':
				depth++
			case ')', '}':
				if depth--; depth == 0 {
					return sig[:i+1], sig[i+1:], nil
				}
			}
		}
		return "", "", errors.New("a type does not end")
	}
	return sig[:1], sig[1:], nil
}

// types are the complete types of a signature.
func types(sig string) (out []string, err error) {
	for sig != "" {
		one, rest, err := first(sig)
		if err != nil {
			return nil, err
		}
		out, sig = append(out, one), rest
	}
	return out, nil
}

var widths = map[byte]int{'y': 1, 'g': 1, 'v': 1, 'n': 2, 'q': 2, 'b': 4, 'i': 4, 'u': 4, 'h': 4, 's': 4, 'o': 4, 'a': 4, 'x': 8, 't': 8, 'd': 8, '(': 8, '{': 8}

type writer struct{ b []byte }

func (w *writer) align(n int) {
	for len(w.b)%n != 0 {
		w.b = append(w.b, 0)
	}
}

func (w *writer) put(sig string, v any) error {
	w.align(max(1, widths[sig[0]]))
	wrong := fmt.Errorf("%T is no %s", v, sig)
	le := binary.LittleEndian
	switch sig[0] {
	case 'y':
		x, ok := v.(byte)
		if !ok {
			return wrong
		}
		w.b = append(w.b, x)
	case 'b':
		x, ok := v.(bool)
		if !ok {
			return wrong
		}
		n := uint32(0)
		if x {
			n = 1
		}
		w.b = le.AppendUint32(w.b, n)
	case 'i':
		x, ok := v.(int32)
		if !ok {
			return wrong
		}
		w.b = le.AppendUint32(w.b, uint32(x))
	case 'u':
		x, ok := v.(uint32)
		if !ok {
			return wrong
		}
		w.b = le.AppendUint32(w.b, x)
	case 's', 'o', 'g':
		x, ok := v.(string)
		if !ok {
			return wrong
		}
		if sig[0] == 'g' {
			w.b = append(w.b, byte(len(x)))
		} else {
			w.b = le.AppendUint32(w.b, uint32(len(x)))
		}
		w.b = append(append(w.b, x...), 0)
	case 'v':
		x, ok := v.(variant)
		if !ok {
			return wrong
		}
		if err := w.put("g", x.sig); err != nil {
			return err
		}
		return w.put(x.sig, x.is)
	case 'a':
		at := len(w.b)
		w.b = append(w.b, 0, 0, 0, 0)
		w.align(widths[sig[1]])
		from := len(w.b)
		if b, ok := v.([]byte); ok && sig == "ay" {
			w.b = append(w.b, b...)
		} else {
			all, ok := v.([]any)
			if !ok {
				return wrong
			}
			for _, x := range all {
				if err := w.put(sig[1:], x); err != nil {
					return err
				}
			}
		}
		le.PutUint32(w.b[at:], uint32(len(w.b)-from))
	case '(', '{':
		in, err := types(sig[1 : len(sig)-1])
		if err != nil {
			return err
		}
		parts, ok := v.([]any)
		if two, is := v.([2]any); is {
			parts, ok = two[:], true
		}
		if !ok || len(parts) != len(in) {
			return wrong
		}
		for i, t := range in {
			if err := w.put(t, parts[i]); err != nil {
				return err
			}
		}
	default:
		return wrong
	}
	return nil
}

type reader struct {
	b  []byte
	at int
	by binary.ByteOrder
}

var errShort = errors.New("the message is too short")

func (r *reader) take(n int) ([]byte, error) {
	if n < 0 || r.at+n > len(r.b) {
		return nil, errShort
	}
	r.at += n
	return r.b[r.at-n : r.at], nil
}

func (r *reader) align(n int) { r.at = (r.at + n - 1) / n * n }

func (r *reader) get(sig string, depth int) (any, error) {
	if depth > 32 {
		return nil, errors.New("the message is too deep")
	}
	width := widths[sig[0]]
	if width == 0 {
		return nil, errors.New("unknown type " + sig)
	}
	r.align(width)
	switch sig[0] {
	case '(', '{':
		in, err := types(sig[1 : len(sig)-1])
		if err != nil {
			return nil, err
		}
		out := []any{}
		for _, t := range in {
			v, err := r.get(t, depth+1)
			if err != nil {
				return nil, err
			}
			out = append(out, v)
		}
		return out, nil
	case 'v':
		s, err := r.get("g", depth+1)
		if err != nil {
			return nil, err
		}
		one, rest, err := first(s.(string))
		if err != nil || rest != "" {
			return nil, errors.New("a wrong variant")
		}
		v, err := r.get(one, depth+1)
		return variant{one, v}, err
	}
	b, err := r.take(width)
	if err != nil {
		return nil, err
	}
	switch sig[0] {
	case 'y':
		return b[0], nil
	case 'n':
		return int16(r.by.Uint16(b)), nil
	case 'q':
		return r.by.Uint16(b), nil
	case 'b':
		return r.by.Uint32(b) != 0, nil
	case 'i':
		return int32(r.by.Uint32(b)), nil
	case 'u', 'h':
		return r.by.Uint32(b), nil
	case 'x':
		return int64(r.by.Uint64(b)), nil
	case 't':
		return r.by.Uint64(b), nil
	case 'd':
		return math.Float64frombits(r.by.Uint64(b)), nil
	case 'g':
		s, err := r.take(int(b[0]) + 1)
		if err != nil {
			return nil, err
		}
		return string(s[:len(s)-1]), nil
	case 's', 'o':
		s, err := r.take(int(r.by.Uint32(b)) + 1)
		if err != nil {
			return nil, err
		}
		return string(s[:len(s)-1]), nil
	}
	n := int(r.by.Uint32(b)) // A list.
	if sig[1:] == "" || widths[sig[1]] == 0 {
		return nil, errors.New("a wrong list")
	}
	r.align(widths[sig[1]])
	if r.at+n > len(r.b) {
		return nil, errShort
	}
	if sig == "ay" {
		return r.take(n)
	}
	out := []any{}
	for end := r.at + n; r.at < end; {
		v, err := r.get(sig[1:], depth+1)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

// message is one that goes over the bus.
type message struct {
	kind, flags                                    byte
	serial, answers                                uint32
	path, face, member, wrong, to, from, signature string
	body                                           []any
}

const (
	isCall   = 1
	isReturn = 2
	isWrong  = 3
	isSignal = 4
)

func (m *message) bytes() ([]byte, error) {
	in, err := types(m.signature)
	if err != nil || len(in) != len(m.body) {
		return nil, fmt.Errorf("a body of %d for %q", len(m.body), m.signature)
	}
	body := writer{}
	for i, t := range in {
		if err := body.put(t, m.body[i]); err != nil {
			return nil, err
		}
	}
	fields := []any{}
	for _, f := range []struct {
		code byte
		sig  string
		is   string
	}{{1, "o", m.path}, {2, "s", m.face}, {3, "s", m.member}, {4, "s", m.wrong}, {6, "s", m.to}, {8, "g", m.signature}} {
		if f.is != "" {
			fields = append(fields, []any{f.code, variant{f.sig, f.is}})
		}
	}
	if m.answers != 0 {
		fields = append(fields, []any{byte(5), variant{"u", m.answers}})
	}
	w := writer{}
	if err := w.put("(yyyyuua(yv))", []any{byte('l'), m.kind, m.flags, byte(1), uint32(len(body.b)), m.serial, fields}); err != nil {
		return nil, err
	}
	w.align(8)
	return append(w.b, body.b...), nil
}

func readMessage(from io.Reader) (*message, error) {
	start := make([]byte, 16)
	if _, err := io.ReadFull(from, start); err != nil {
		return nil, err
	}
	var by binary.ByteOrder = binary.LittleEndian
	if start[0] == 'B' {
		by = binary.BigEndian
	}
	long, fields := by.Uint32(start[4:]), by.Uint32(start[12:])
	if long > 1<<24 || fields > 1<<24 {
		return nil, errors.New("the message is too long")
	}
	head := (16 + int(fields) + 7) / 8 * 8
	all := append(start, make([]byte, head-16+int(long))...)
	if _, err := io.ReadFull(from, all[16:]); err != nil {
		return nil, err
	}
	r := reader{b: all[:head], at: 12, by: by}
	list, err := r.get("a(yv)", 0)
	if err != nil {
		return nil, err
	}
	m := &message{kind: start[1], flags: start[2], serial: by.Uint32(start[8:])}
	for _, f := range list.([]any) {
		f := f.([]any)
		v := f[1].(variant)
		s, _ := v.is.(string)
		switch f[0].(byte) {
		case 1:
			m.path = s
		case 2:
			m.face = s
		case 3:
			m.member = s
		case 4:
			m.wrong = s
		case 5:
			m.answers, _ = v.is.(uint32)
		case 6:
			m.to = s
		case 7:
			m.from = s
		case 8:
			m.signature = s
		}
	}
	in, err := types(m.signature)
	if err != nil {
		return nil, err
	}
	body := reader{b: all[head:], by: by}
	for _, t := range in {
		v, err := body.get(t, 0)
		if err != nil {
			return nil, err
		}
		m.body = append(m.body, v)
	}
	return m, nil
}

// bus is a connection to the programs of this person's desktop.
type bus struct {
	c      net.Conn
	mu     sync.Mutex
	serial uint32
	waits  map[uint32]chan *message
	hears  func(*message)
	over   chan struct{}
}

func busAddress() string {
	for _, one := range strings.Split(os.Getenv("DBUS_SESSION_BUS_ADDRESS"), ";") {
		rest, ok := strings.CutPrefix(one, "unix:")
		if !ok {
			continue
		}
		for _, p := range strings.Split(rest, ",") {
			if at, ok := strings.CutPrefix(p, "path="); ok {
				return at
			}
			if at, ok := strings.CutPrefix(p, "abstract="); ok {
				return "@" + at
			}
		}
	}
	dir := os.Getenv("XDG_RUNTIME_DIR")
	if dir == "" {
		dir = "/run/user/" + strconv.Itoa(os.Getuid())
	}
	return filepath.Join(dir, "bus")
}

// meet connects to the bus. What others say to this program goes to hears, one after the other.
func meet(hears func(*message)) (*bus, error) {
	c, err := net.DialTimeout("unix", busAddress(), 5*time.Second)
	if err != nil {
		return nil, err
	}
	_ = c.SetDeadline(time.Now().Add(10 * time.Second))
	from := bufio.NewReader(c)
	if _, err = c.Write([]byte("\x00AUTH EXTERNAL " + hex.EncodeToString([]byte(strconv.Itoa(os.Getuid()))) + "\r\n")); err == nil {
		var said string
		if said, err = from.ReadString('\n'); err == nil && !strings.HasPrefix(said, "OK ") {
			err = errors.New("the bus says: " + strings.TrimSpace(said))
		}
	}
	if err == nil {
		_, err = c.Write([]byte("BEGIN\r\n"))
	}
	if err != nil {
		c.Close()
		return nil, err
	}
	_ = c.SetDeadline(time.Time{})
	b := &bus{c: c, waits: map[uint32]chan *message{}, hears: hears, over: make(chan struct{})}
	heard := make(chan *message, 100)
	go func() {
		for m := range heard {
			b.hears(m)
		}
	}()
	go func() {
		defer close(b.over)
		defer close(heard)
		for {
			m, err := readMessage(from)
			if err != nil {
				c.Close()
				return
			}
			b.mu.Lock()
			wait := b.waits[m.answers]
			if m.answers != 0 {
				delete(b.waits, m.answers)
			}
			b.mu.Unlock()
			if m.answers == 0 {
				heard <- m
			} else if wait != nil {
				wait <- m
			}
		}
	}()
	if _, err := b.call("org.freedesktop.DBus", "/org/freedesktop/DBus", "org.freedesktop.DBus", "Hello", ""); err != nil {
		c.Close()
		return nil, err
	}
	return b, nil
}

func (b *bus) send(m *message, wait chan *message) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.serial++
	m.serial = b.serial
	all, err := m.bytes()
	if err != nil {
		return err
	}
	if wait != nil {
		b.waits[m.serial] = wait
	}
	_ = b.c.SetWriteDeadline(time.Now().Add(10 * time.Second))
	_, err = b.c.Write(all)
	return err
}

// call asks another program, and waits for its answer.
func (b *bus) call(to, path, face, member, signature string, body ...any) ([]any, error) {
	wait := make(chan *message, 1)
	if err := b.send(&message{kind: isCall, to: to, path: path, face: face, member: member, signature: signature, body: body}, wait); err != nil {
		return nil, err
	}
	select {
	case m := <-wait:
		if m.kind == isWrong {
			return nil, fmt.Errorf("%s: %s %v", member, m.wrong, m.body)
		}
		return m.body, nil
	case <-b.over:
		return nil, errors.New("the bus is gone")
	case <-time.After(10 * time.Second):
		return nil, errors.New(member + ": no answer")
	}
}

func (b *bus) signal(path, face, member, signature string, body ...any) {
	_ = b.send(&message{kind: isSignal, path: path, face: face, member: member, signature: signature, body: body}, nil)
}

func (b *bus) answer(m *message, signature string, body ...any) {
	if m.flags&1 == 0 { // Else it wants no answer.
		_ = b.send(&message{kind: isReturn, answers: m.serial, to: m.from, signature: signature, body: body}, nil)
	}
}

func (b *bus) refuse(m *message) {
	if m.flags&1 == 0 {
		_ = b.send(&message{kind: isWrong, answers: m.serial, to: m.from, wrong: "org.freedesktop.DBus.Error.UnknownMethod", signature: "s", body: []any{"there is no " + m.member}}, nil)
	}
}
