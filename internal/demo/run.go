package demo

import (
	"crypto/subtle"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"time"

	"github.com/limulidae/AnyOwl/internal/keep"
)

// Me is the one person that the chat knows.
const Me = "you@demo"

// Running is the chat, at an address of this computer.
type Running struct {
	*Site
	At  string
	key string // Without it the chat answers nobody: others may use this computer too.
}

// Start runs the chat until AnyOwl ends. page is where AnyOwl's own page is, and file is where the links are kept: for the usual address
// alone, since at another it is another site.
func Start(page, file string, words func(lang string) map[string]string) (*Running, error) {
	l, err := net.Listen("tcp", "127.0.0.1:7788")
	if err != nil {
		file = ""
		if l, err = net.Listen("tcp", "127.0.0.1:0"); err != nil {
			return nil, err
		}
	}
	r := &Running{Site: NewSite("Small talk"), At: "http://" + l.Addr().String(), key: keep.Random(24)}
	r.Words = words
	r.About, r.File = "A small chat that comes with AnyOwl. It runs on this computer.", file
	r.Read()
	chat := r.Chat(page, r.Door())
	server := &http.Server{ReadHeaderTimeout: 10 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		if q.URL.Path == "/owl" {
			chat.ServeHTTP(w, q) // A computer comes with a secret of its own.
			return
		}
		same := func(s string) bool { return subtle.ConstantTimeCompare([]byte(s), []byte(r.key)) == 1 }
		if same(q.URL.Query().Get("key")) {
			// The page that opened it says in which language it is read.
			http.SetCookie(w, &http.Cookie{Name: "small-talk-lang", Value: url.QueryEscape(q.URL.Query().Get("lang")), Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
			http.SetCookie(w, &http.Cookie{Name: "small-talk", Value: r.key, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			// Not a redirect: a cookie that is this strict does not go along with one that began at another site.
			fmt.Fprint(w, `<!doctype html><meta http-equiv="refresh" content="0;url=/"><title>Small talk</title>`)
			return
		}
		if c, err := q.Cookie("small-talk"); err != nil || !same(c.Value) {
			http.Error(w, "Open the chat from the AnyOwl page.", http.StatusForbidden)
			return
		}
		chat.ServeHTTP(w, q)
	})}
	go func() { _ = server.Serve(l) }()
	return r, nil
}

// Door is where an AnyOwl finds the chat.
func (r *Running) Door() string { return r.At + "/owl" }

// Open is the address that lets the person in.
func (r *Running) Open() string { return r.At + "/?key=" + url.QueryEscape(r.key) }

// Knows tells whether the secret of a link was given by the chat whose links are kept in file.
func Knows(file, secret string) bool {
	s := NewSite("")
	s.File = file
	s.Read()
	return s.tokens[hash(secret)] != ""
}
