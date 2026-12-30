// Package phone lets an app on the person's phone ask from anywhere, without a port that is open to the internet and without anything of it
// going through a server. Phone and computer find each other at a meeting point (meet/worker.js), where each leaves the other one sealed
// letter, and then talk directly, over WebRTC. The protocol is in spec/phone.md. What an app may do there is what a website may do: it goes
// through internal/line, and gets answers in words.
package phone

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strings"
)

const (
	codeLetters = 10
	// rounds makes trying all codes too slow, for the short time that a code is good.
	rounds = 600_000
)

var b64 = base64.RawURLEncoding

// keys are what follows from a secret that phone and computer share. Each direction has a key of its own, so that no letter can be sent
// back to who wrote it.
type keys struct {
	name string // By this the computer knows which secret a letter was sealed with. It says nothing about the secret.
	room string // The secret of the room for a code. A phone that is known comes to the computer's own room.
	to   cipher.AEAD
	from cipher.AEAD
}

func derive(seed []byte) keys {
	get := func(what string, n int) []byte {
		b, err := hkdf.Key(sha256.New, seed, nil, "anyowl "+what, n)
		if err != nil {
			panic(err)
		}
		return b
	}
	box := func(what string) cipher.AEAD {
		c, err := aes.NewCipher(get(what, 32))
		if err != nil {
			panic(err)
		}
		g, err := cipher.NewGCM(c)
		if err != nil {
			panic(err)
		}
		return g
	}
	return keys{name: b64.EncodeToString(get("name", 16)), room: b64.EncodeToString(get("room", 32)), to: box("to phone"), from: box("to computer")}
}

// fromCode is the secret behind a code that a person reads or scans.
func fromCode(code string) []byte {
	b, err := pbkdf2.Key(sha256.New, code, []byte("anyowl phone 1"), rounds, 32)
	if err != nil {
		panic(err)
	}
	return b
}

// roomOf is the name of a room, for who knows its secret.
func roomOf(secret string) string {
	s := sha256.Sum256([]byte(secret))
	return b64.EncodeToString(s[:])[:22]
}

func seal(box cipher.AEAD, words []byte, with string) string {
	n := make([]byte, box.NonceSize())
	if _, err := rand.Read(n); err != nil {
		panic(err)
	}
	return b64.EncodeToString(box.Seal(n, n, words, []byte(with)))
}

var errLetter = errors.New("this letter was not sealed by who it says")

func unseal(box cipher.AEAD, sealed, with string) ([]byte, error) {
	b, err := b64.DecodeString(sealed)
	if err != nil || len(b) < box.NonceSize() {
		return nil, errLetter
	}
	words, err := box.Open(nil, b[:box.NonceSize()], b[box.NonceSize():], []byte(with))
	if err != nil {
		return nil, errLetter
	}
	return words, nil
}

// A letter from a phone is "name.sealed". It is sealed for one room, and the answer is sealed for one letter: neither fits anywhere else.
func split(letter string) (name, sealed string, ok bool) { return strings.Cut(letter, ".") }
