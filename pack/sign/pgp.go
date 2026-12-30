package main

import (
	"crypto/ed25519"
	"crypto/sha1"
	"crypto/sha512"
	"encoding/base64"
	"encoding/binary"
	"math/bits"
	"strings"
	"time"
)

// pgp is as much of OpenPGP (RFC 4880, with the Ed25519 keys that GnuPG uses) as APT and RPM need: one key, a signature around a text, and one beside a file.
// The program gpg would keep the key in a folder of its own; so it never leaves this process.
type pgp struct {
	key    ed25519.PrivateKey
	packet []byte // The body of the public key.
	print  []byte
}

const owner = "AnyOwl"

// born is the same each time, because it is a part of what the key is known by.
var born = time.Date(2026, 12, 29, 0, 0, 0, 0, time.UTC)

func newPGP(k ed25519.PrivateKey) pgp {
	curve := []byte{0x2B, 0x06, 0x01, 0x04, 0x01, 0xDA, 0x47, 0x0F, 0x01}
	body := append(when([]byte{4}, born), 22, byte(len(curve)))
	body = append(append(body, curve...), number(append([]byte{0x40}, k.Public().(ed25519.PublicKey)...))...)
	h := sha1.New()
	h.Write(frame(0x99, body))
	return pgp{k, body, h.Sum(nil)}
}

func when(b []byte, t time.Time) []byte { return binary.BigEndian.AppendUint32(b, uint32(t.Unix())) }

// number is how OpenPGP writes a big number: its length in bits, and no zeros before it.
func number(b []byte) []byte {
	for len(b) > 0 && b[0] == 0 {
		b = b[1:]
	}
	if len(b) == 0 {
		return []byte{0, 0}
	}
	return append(binary.BigEndian.AppendUint16(nil, uint16(len(b)*8-bits.LeadingZeros8(b[0]))), b...)
}

func frame(mark byte, b []byte) []byte {
	return append(binary.BigEndian.AppendUint16([]byte{mark}, uint16(len(b))), b...)
}

func packet(tag byte, b []byte) []byte {
	return append(binary.BigEndian.AppendUint32([]byte{0xC0 | tag, 255}, uint32(len(b))), b...)
}

// sign makes the packet of a signature over what is signed, of a kind, at a time, with notes that are signed too.
func (p pgp) sign(kind byte, what []byte, at time.Time, notes ...[]byte) []byte {
	note := func(kind byte, b []byte) []byte { return append([]byte{byte(len(b) + 1), kind}, b...) }
	hashed := append(note(2, when(nil, at)), note(33, append([]byte{4}, p.print...))...)
	for _, n := range notes {
		hashed = append(hashed, note(n[0], n[1:])...)
	}
	const eddsa, sha2 = 22, 10
	head := append(binary.BigEndian.AppendUint16([]byte{4, kind, eddsa, sha2}, uint16(len(hashed))), hashed...)
	h := sha512.New()
	h.Write(what)
	h.Write(head)
	h.Write(binary.BigEndian.AppendUint32([]byte{4, 0xFF}, uint32(len(head))))
	sum := h.Sum(nil)
	s := ed25519.Sign(p.key, sum)
	issuer := note(16, p.print[12:])
	out := append(binary.BigEndian.AppendUint16(head, uint16(len(issuer))), issuer...)
	out = append(out, sum[:2]...)
	return packet(2, append(append(out, number(s[:32])...), number(s[32:])...))
}

func (p pgp) public() []byte {
	what := append(frame(0x99, p.packet), binary.BigEndian.AppendUint32([]byte{0xB4}, uint32(len(owner)))...)
	const signs, sha2, sha2short = 0x02, 10, 8
	self := p.sign(0x13, append(what, owner...), born, []byte{27, signs}, []byte{21, sha2, sha2short})
	return append(append(packet(6, p.packet), packet(13, []byte(owner))...), self...)
}

// clearsign leaves the text readable.
func (p pgp) clearsign(text string, at time.Time) string {
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " \t\r")
	}
	s := p.sign(1, []byte(strings.Join(lines, "\r\n")), at)
	for i, l := range lines {
		if strings.HasPrefix(l, "-") {
			lines[i] = "- " + l
		}
	}
	return "-----BEGIN PGP SIGNED MESSAGE-----\nHash: SHA512\n\n" + strings.Join(lines, "\n") + "\n" + armor("SIGNATURE", s)
}

// beside is a signature over a file, for a file of its own.
func (p pgp) beside(b []byte, at time.Time, readable bool) []byte {
	s := p.sign(0, b, at)
	if readable {
		return []byte(armor("SIGNATURE", s))
	}
	return s
}

func armor(what string, b []byte) string {
	crc := uint32(0xB704CE)
	for _, c := range b {
		crc ^= uint32(c) << 16
		for range 8 {
			if crc <<= 1; crc&0x1000000 != 0 {
				crc ^= 0x1864CFB
			}
		}
	}
	var out strings.Builder
	out.WriteString("-----BEGIN PGP " + what + "-----\n\n")
	for t := base64.StdEncoding.EncodeToString(b); t != ""; {
		n := min(64, len(t))
		out.WriteString(t[:n] + "\n")
		t = t[n:]
	}
	out.WriteString("=" + base64.StdEncoding.EncodeToString([]byte{byte(crc >> 16), byte(crc >> 8), byte(crc)}) + "\n-----END PGP " + what + "-----\n")
	return out.String()
}
