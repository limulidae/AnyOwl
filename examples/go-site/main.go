// A small chat site, answered by the AI its visitor already has. From this folder: go run main.go
//
// The page talks to this server by plain HTTP. The visitor's own computer calls it too, at /porter: a program there,
// ai-porter, opens a WebSocket, takes questions and sends back answers.
package main

import (
	"bufio"
	"cmp"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"maps"
	"net"
	"net/http"
	"net/url"
	"os"
	"sync"
	"time"
)

// What to change for a site of your own.
const (
	name   = "Small talk"
	about  = "A small chat site"
	system = "You are a friendly partner in a chat. Answer briefly, in the language you are spoken to."
	pages  = "../chat-site/public"
	links  = "links.json" // Which computers are linked. A table in your database does the same.
)

var port = cmp.Or(os.Getenv("PORT"), "7790")
var address = "http://127.0.0.1:" + port // https://your.site, once it is on the web

// me says who is signed in. Your own sign-in goes here: until then everybody is one person.
func me(*http.Request) string { return "you@example.com" }

type object = map[string]any

// A computer that is linked. It stays when its line breaks.
type computer struct {
	Account string // The rest is not saved.
	line    *line
	since   time.Time // when it came, or went away
	here    int       // 0 away, 1 connected, 2 ready to answer
	status  json.RawMessage
}

// A question that somebody waits for.
type question struct {
	id, account string
	ask         object
	computer    *computer // the one it was asked of
	line        *line     // and on which line
	events      []json.RawMessage
	seen        int // the n of the last event
	stop, over  bool
	news        chan bool
}

// All that the server knows. Hold mu to touch it, and send nothing meanwhile.
var (
	mu        sync.Mutex
	codes     = map[string]string{}    // whose code it is
	computers = map[string]*computer{} // by the SHA-256 of the token, so that the file is of no use to a thief
	questions = map[string]*question{}
)

func main() {
	if data, err := os.ReadFile(links); err == nil && json.Unmarshal(data, &computers) != nil {
		log.Fatal(links, " cannot be read")
	}
	for _, c := range computers {
		c.since = time.Now()
	}
	http.Handle("GET /", http.FileServer(http.Dir(pages)))
	http.HandleFunc("GET /porter", door)
	http.HandleFunc("GET /api/me", showMe)
	http.HandleFunc("POST /api/link", newCode)
	http.HandleFunc("POST /api/ask", ask)
	http.HandleFunc("POST /api/stop", stop)
	log.Print("Open ", address)
	log.Fatal((&http.Server{Addr: "127.0.0.1:" + port, ReadHeaderTimeout: 10 * time.Second}).ListenAndServe())
}

// ---- For the page ----

func showMe(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	answer := object{"linked": false, "status": nil}
	if c := choose(me(r)); c != nil {
		answer = object{"linked": true, "status": c.status}
	}
	mu.Unlock()
	json.NewEncoder(w).Encode(answer)
}

func newCode(w http.ResponseWriter, r *http.Request) {
	if !read(w, r, &object{}) {
		return
	}
	code, site := rand.Text()[:10], address+"/porter"
	mu.Lock()
	codes[code] = me(r)
	mu.Unlock()
	time.AfterFunc(10*time.Minute, func() { useCode(code) })
	open := "ai-porter://link?site=" + url.QueryEscape(site) + "&code=" + code
	json.NewEncoder(w).Encode(object{"code": code, "site": site, "open": open})
}

// What the site says itself. All other errors come from ai-porter, in the visitor's language.
var problems = map[string]map[string]string{
	"computer_off": {"en": "Your computer is not connected. Start ai-porter there and try again.", "zh-TW": "你的電腦沒有連線。請在那台電腦啟動 ai-porter，再試一次。"},
	"not_linked":   {"en": "No computer is linked to this site any more. Link one again.", "zh-TW": "已經沒有電腦連上這個網站了，請再連一次。"},
	"stopped":      {"en": "The question was stopped.", "zh-TW": "這個問題被停掉了。"},
}

func ask(w http.ResponseWriter, r *http.Request) {
	var in struct{ ID, Text, After, Lang string }
	if !read(w, r, &in) {
		return
	}
	q := &question{id: in.ID, account: me(r), news: make(chan bool, 1)}
	q.ask = object{"type": "ask", "id": in.ID, "text": in.Text, "system": system, "remember": true}
	if in.After != "" {
		q.ask["after"] = in.After
	}
	if in.Lang != "" {
		q.ask["lang"] = in.Lang
	}
	mu.Lock()
	if questions[q.id] != nil {
		mu.Unlock()
		http.Error(w, "This question is being answered.", http.StatusConflict)
		return
	}
	questions[q.id] = q
	mu.Unlock()
	defer q.leave()

	out := json.NewEncoder(w) // one event to a line
	w.Header().Set("Content-Type", "application/x-ndjson")
	look := time.NewTicker(200 * time.Millisecond)
	defer look.Stop()
	for {
		mu.Lock()
		events, over := q.events, q.over
		q.events = nil
		line, problem := q.place()
		mu.Unlock()
		for _, event := range events {
			out.Encode(event)
		}
		http.NewResponseController(w).Flush()
		if over {
			return
		} else if problem != "" {
			message := cmp.Or(problems[problem][in.Lang], problems[problem]["en"])
			out.Encode(object{"type": "error", "id": q.id, "code": problem, "message": message})
			return
		} else if line != nil {
			line.say(q.ask)
		}
		select {
		case <-q.news:
		case <-look.C:
		case <-r.Context().Done(): // Whoever asked went away.
			return
		}
	}
}

func stop(w http.ResponseWriter, r *http.Request) {
	var in struct{ ID string }
	if !read(w, r, &in) {
		return
	}
	mu.Lock()
	if q := questions[in.ID]; q != nil && q.account == me(r) {
		q.stop = true
	}
	mu.Unlock()
	w.WriteHeader(http.StatusNoContent)
}

// read takes what the page sent, unless it was another website that had the browser send it.
func read(w http.ResponseWriter, r *http.Request, into any) bool {
	if from := r.Header.Get("Sec-Fetch-Site"); from != "" && from != "same-origin" {
		http.Error(w, "Not from another site.", http.StatusForbidden)
		return false
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil || len(body) > 0 && json.Unmarshal(body, into) != nil {
		http.Error(w, "This cannot be read.", http.StatusBadRequest)
		return false
	}
	return true
}

// ---- Questions and computers ----

// choose finds the account's computer that is best asked: ready if there is one, and the last that came.
func choose(account string) (best *computer) {
	for _, c := range computers {
		if c.Account == account && (best == nil || c.here > best.here || c.here == best.here && c.since.After(best.since)) {
			best = c
		}
	}
	return best
}

// place finds the line on which to ask now, at first and again after it broke, or the problem that ends the waiting.
func (q *question) place() (on *line, problem string) {
	best := choose(q.account)
	if q.stop {
		return nil, "stopped"
	} else if best == nil {
		return nil, "not_linked"
	}
	// Another computer may take over, but only while the first has not begun.
	if q.computer == nil || q.computer.line == nil && best.line != nil && q.seen == 0 {
		if q.line != nil && q.computer != best {
			go q.computer.stop(q.id)
		}
		q.computer = best
	}
	if q.computer.line == nil {
		// Laptops sleep and servers are replaced, so a computer that was just here is given time to come back.
		if time.Since(q.computer.since) > 75*time.Second {
			problem = "computer_off"
		}
	} else if q.line != q.computer.line {
		q.line, q.ask["seen"] = q.computer.line, q.seen
		on = q.line
	}
	return on, problem
}

// leave is for when nobody waits for the question any more: if it still runs, it is stopped.
func (q *question) leave() {
	mu.Lock()
	defer mu.Unlock()
	delete(questions, q.id)
	if !q.over && q.line != nil {
		go q.computer.stop(q.id)
	}
}

// stop stops a question, at once or as soon as the computer is back. After 20 minutes nothing of it is left there.
func (c *computer) stop(id string) {
	for range 20 * 60 {
		mu.Lock()
		l := c.line
		mu.Unlock()
		if l != nil && l.say(object{"type": "stop", "id": id}) == nil {
			return
		}
		time.Sleep(time.Second)
	}
}

// ---- The door of ai-porter: one JSON object to a message ----

func door(w http.ResponseWriter, r *http.Request) {
	l, err := upgrade(w, r)
	if err != nil {
		http.Error(w, "This address is for ai-porter.", http.StatusBadRequest)
		return
	}
	defer l.conn.Close()
	silent := time.AfterFunc(10*time.Second, func() { l.conn.Close() })
	defer silent.Stop()
	var account string // whose code it brought
	var c *computer    // which one it is, once it has shown its token
	for {
		raw, err := l.hear()
		var m struct {
			Type, Code, Token, ID string
			N                     int
			Ready                 bool
		}
		if err != nil || json.Unmarshal(raw, &m) != nil {
			return
		}
		silent.Stop()
		switch {
		case c == nil && m.Type == "hello" && m.Code != "":
			if account = useCode(m.Code); account == "" {
				l.say(object{"type": "refused"})
				return
			}
			l.say(object{"type": "who", "app": name, "about": about, "account": account})
		case c == nil && m.Type == "agree" && account != "":
			token := rand.Text() + rand.Text()
			mu.Lock()
			computers[hash(token)] = &computer{Account: account, since: time.Now()}
			save()
			mu.Unlock()
			l.say(object{"type": "linked", "token": token})
		case c == nil && m.Type == "hello":
			mu.Lock()
			c = computers[hash(m.Token)]
			mu.Unlock()
			if c == nil {
				l.say(object{"type": "refused"})
				return
			}
			l.known = true
			l.say(object{"type": "welcome"})
			c.comes(l)
			defer c.goes(l)
		case c == nil: // Whoever says anything else first is no ai-porter.
			return
		case m.Type == "status":
			mu.Lock()
			c.status, c.here = raw, 1
			if m.Ready {
				c.here = 2
			}
			mu.Unlock()
		case m.Type == "bye": // The person unlinked this site.
			mu.Lock()
			maps.DeleteFunc(computers, func(_ string, other *computer) bool { return other == c })
			save()
			mu.Unlock()
			return
		default:
			l.pass(m.ID, m.N, m.Type == "done" || m.Type == "error", raw)
		}
	}
}

func (c *computer) comes(l *line) {
	mu.Lock()
	defer mu.Unlock()
	c.line, c.here, c.since = l, 1, time.Now()
}

func (c *computer) goes(l *line) {
	mu.Lock()
	defer mu.Unlock()
	if c.line == l { // Else it has come back on another line already.
		c.line, c.here, c.since, c.status = nil, 0, time.Now(), nil
	}
}

// pass gives an event to whoever waits for it. After a broken line some come twice, and some are for nobody here.
func (l *line) pass(id string, n int, last bool, event json.RawMessage) {
	mu.Lock()
	defer mu.Unlock()
	q := questions[id]
	if q == nil || q.line != l || q.over || n <= q.seen && !last {
		return
	}
	q.events, q.seen, q.over = append(q.events, event), n, last
	select {
	case q.news <- true:
	default: // It has been told already.
	}
}

// useCode says whose code it is. It is good once.
func useCode(code string) string {
	mu.Lock()
	defer mu.Unlock()
	defer delete(codes, code)
	return codes[code]
}

func hash(token string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(token))) }

func save() {
	data, _ := json.Marshal(computers)
	if err := os.WriteFile(links, data, 0o600); err != nil {
		log.Print(err)
	}
}

// ---- WebSocket, as much of it as this needs. A package can do this for you. ----

type line struct {
	conn    net.Conn
	from    *bufio.Reader
	known   bool // Strangers have little to say, computers we know up to 32 MB.
	writing sync.Mutex
}

func upgrade(w http.ResponseWriter, r *http.Request) (*line, error) {
	key := r.Header.Get("Sec-WebSocket-Key")
	if key == "" {
		return nil, errors.New("not a WebSocket")
	}
	conn, buffer, err := http.NewResponseController(w).Hijack()
	if err != nil {
		return nil, err
	}
	sum := sha1.Sum([]byte(key + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
	fmt.Fprintf(conn, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: %s\r\n\r\n",
		base64.StdEncoding.EncodeToString(sum[:]))
	return &line{conn: conn, from: buffer.Reader}, nil
}

// hear waits for the next whole message. It gives up when nothing came for 70 seconds: ai-porter sends a ping every 25.
func (l *line) hear() (message []byte, err error) {
	most := uint64(10_000)
	if l.known {
		most = 32 << 20
	}
	for {
		l.conn.SetReadDeadline(time.Now().Add(70 * time.Second))
		var head [2]byte
		if _, err := io.ReadFull(l.from, head[:]); err != nil {
			return nil, err
		}
		size := uint64(head[1] & 127)
		switch size {
		case 126:
			var long uint16
			err = binary.Read(l.from, binary.BigEndian, &long)
			size = uint64(long)
		case 127:
			err = binary.Read(l.from, binary.BigEndian, &size)
		}
		if err != nil || head[1] < 128 || size+uint64(len(message)) > most {
			return nil, errors.New("not a message for a server")
		}
		data := make([]byte, 4+size)
		if _, err := io.ReadFull(l.from, data); err != nil {
			return nil, err
		}
		mask, data := data[:4], data[4:]
		for i := range data {
			data[i] ^= mask[i%4]
		}
		switch head[0] & 15 {
		case 8:
			return nil, io.EOF
		case 9:
			l.write(10, data) // ping, pong
		case 0, 1, 2:
			message = append(message, data...)
			if head[0] >= 128 { // The last part of it.
				return message, nil
			}
		}
	}
}

func (l *line) say(what object) error {
	data, err := json.Marshal(what)
	if err != nil {
		return err
	}
	return l.write(1, data)
}

func (l *line) write(kind byte, data []byte) error {
	frame := []byte{128 | kind}
	switch size := len(data); {
	case size < 126:
		frame = append(frame, byte(size))
	case size < 1<<16:
		frame = binary.BigEndian.AppendUint16(append(frame, 126), uint16(size))
	default:
		frame = binary.BigEndian.AppendUint64(append(frame, 127), uint64(size))
	}
	l.writing.Lock()
	defer l.writing.Unlock()
	l.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	_, err := l.conn.Write(append(frame, data...))
	return err
}
