package web

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/limulidae/AnyOwl/adapters"
	"github.com/limulidae/AnyOwl/internal/ai"
	"github.com/limulidae/AnyOwl/internal/desk"
	"github.com/limulidae/AnyOwl/internal/keep"
	"github.com/limulidae/AnyOwl/internal/line"
	"github.com/limulidae/AnyOwl/internal/standin"
	door "github.com/limulidae/AnyOwl/test/site"
)

// house is the whole of AnyOwl with a stand-in for the AI.
type house struct {
	t   *testing.T
	ai  *standin.Server
	at  string
	key string // What the page keeps.
	d   *desk.Desk
	k   *keep.Keeper
	s   *Server
}

func newHouse(t *testing.T) *house {
	t.Helper()
	t.Setenv("ANYOWL_NO_BROWSER", "1")
	k, err := keep.Open(filepath.Join(t.TempDir(), "keep"))
	if err != nil {
		t.Fatal(err)
	}
	h := &house{t: t, ai: &standin.Server{}, k: k}
	model := httptest.NewServer(h.ai)
	t.Cleanup(model.Close)
	all, _ := ai.Load(adapters.Files)
	h.d = desk.New(k, map[string][]ai.Spec{"ollama": all["ollama"], "lmstudio": all["lmstudio"]})
	_ = k.SetAI("ollama", keep.AI{Address: model.URL + "/v1"})
	_ = k.SetAI("lmstudio", keep.AI{Address: "http://127.0.0.1:1/v1"})
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, end := context.WithCancel(context.Background())
	port := l.Addr().(*net.TCPAddr).Port
	h.s = New(k, h.d, line.New(ctx, k, h.d), port, end)
	srv := &http.Server{Handler: h.s.Handler()}
	go func() { _ = srv.Serve(l) }()
	h.at = "http://" + l.Addr().String()
	t.Cleanup(func() { end(); h.d.Halt(); _ = srv.Close(); k.Close() })
	_, v := h.json("POST", "/ui/enter", `{"ticket":"`+h.s.Ticket("", "")+`"}`, "")
	if h.key, _ = v["key"].(string); h.key == "" {
		t.Fatal("no key")
	}
	return h
}

func (h *house) do(method, path, body string, head map[string]string) *http.Response {
	h.t.Helper()
	req, err := http.NewRequest(method, h.at+path, strings.NewReader(body))
	if err != nil {
		h.t.Fatal(err)
	}
	for n, v := range head {
		if n == "Host" {
			req.Host = v
		}
		req.Header.Set(n, v)
	}
	if h.key != "" && strings.HasPrefix(path, "/ui") {
		req.Header.Set(pageKey, h.key)
	}
	r, err := http.DefaultTransport.RoundTrip(req)
	if err != nil {
		h.t.Fatal(err)
	}
	h.t.Cleanup(func() { r.Body.Close() })
	return r
}

func (h *house) json(method, path, body, token string) (int, map[string]any) {
	h.t.Helper()
	head := map[string]string{}
	if token != "" {
		head["Authorization"] = "Bearer " + token
	}
	r := h.do(method, path, body, head)
	var v map[string]any
	b, _ := io.ReadAll(r.Body)
	_ = json.Unmarshal(b, &v)
	return r.StatusCode, v
}

// app links a program the way a program does, with the person saying yes to these rights.
func (h *house) app(needs, rights string) string {
	h.t.Helper()
	code, v := h.json("POST", "/v1/connect", `{"app":"Notes","needs":`+needs+`}`, "")
	if code != 202 || v["check"] == "" {
		h.t.Fatal(code, v)
	}
	id := v["id"].(string)
	if _, w := h.json("GET", "/v1/connect/"+id, "", ""); w["status"] != "waiting" {
		h.t.Fatal(w)
	}
	if code, w := h.json("POST", "/ui/links/"+id, `{"yes":true,"rights":`+rights+`}`, ""); code != 204 {
		h.t.Fatal(code, w)
	}
	_, w := h.json("GET", "/v1/connect/"+id+"?wait=5", "", "")
	token, _ := w["token"].(string)
	if token == "" {
		h.t.Fatal(w)
	}
	if code, _ := h.json("GET", "/v1/connect/"+id, "", ""); code != 404 {
		h.t.Error("the token is given twice")
	}
	return token
}

func TestProgram(t *testing.T) {
	h := newHouse(t)
	token := h.app(`{}`, `{"most":3}`)
	code, v := h.json("GET", "/v1/status", "", token)
	if code != 200 || v["ready"] != false && v["ready"] != true {
		t.Fatal(code, v)
	}
	code, v = h.json("POST", "/v1/ask", `{"text":"hello <<say Good day.>>"}`, token)
	if code != 200 || v["text"] != "Good day." || v["ai"] != "ollama" || v["model"] != "stand-in-small" {
		t.Fatal(code, v)
	}
	code, v = h.json("POST", "/v1/ask", `{"text":"x <<say Here: {\"a\":1} >>","schema":{"type":"object"}}`, token)
	if j, _ := v["json"].(map[string]any); code != 200 || j["a"] != 1.0 {
		t.Fatal(code, v)
	}
	// Streamed, with an id of its own; asked again, it is not asked of the AI again.
	h.ai.Forget()
	for range 2 {
		r := h.do("POST", "/v1/ask", `{"id":"one","text":"<<say abcdefghij>>","stream":true}`, map[string]string{"Authorization": "Bearer " + token})
		var types []string
		words, n := "", 0.0
		for s := bufio.NewScanner(r.Body); s.Scan(); {
			var e map[string]any
			_ = json.Unmarshal(s.Bytes(), &e)
			types = append(types, e["type"].(string))
			if e["type"] == "text" {
				words += e["text"].(string)
			}
			if e["n"].(float64) != n+1 {
				t.Error("events are not in order")
			}
			n++
		}
		if words != "abcdefghij" || types[0] != "start" || types[len(types)-1] != "done" {
			t.Fatal(types, words)
		}
	}
	if len(h.ai.Asked()) != 1 {
		t.Error("asked of the AI twice")
	}
	if code, v = h.json("POST", "/v1/ask", `{"text":"x"}`, token); code != 429 || v["code"] != "daily_limit" || v["fix"] == "" {
		t.Error(code, v)
	}
}

// What the page is told an app took: the questions an AI had, and their tokens as far as it said, by day and model.
func TestUsage(t *testing.T) {
	h := newHouse(t)
	token := h.app(`{}`, `{"most":3}`)
	h.json("POST", "/v1/ask", `{"text":"secret words","private":true}`, token)
	h.json("POST", "/v1/ask", `{"text":"x","web":true}`, token) // Refused.
	r := h.do("POST", "/v1/ask", `{"id":"s","text":"<<wait 20>> x","stream":true}`, map[string]string{"Authorization": "Bearer " + token})
	if s := bufio.NewScanner(r.Body); !s.Scan() || !strings.Contains(s.Text(), `"start"`) {
		t.Fatal(s.Text())
	}
	h.json("DELETE", "/v1/ask/s", "", token)
	h.json("POST", "/v1/ask", `{"text":"x"}`, token)
	if _, v := h.json("POST", "/v1/ask", `{"text":"x"}`, token); v["code"] != "daily_limit" {
		t.Fatal(v)
	}
	usage := func() (map[string]any, []any) {
		_, v := h.json("GET", "/ui/usage", "", "")
		return v, v["took"].([]any)
	}
	v, took := usage()
	if len(took) != 1 || v["since"] != v["day"] {
		t.Fatal(v)
	}
	one := took[0].(map[string]any)
	if one["count"] != 3.0 || one["in"] != 180.0 || one["cached"] != 60.0 || one["out"] != 20.0 || one["untold"] != 1.0 || one["ai"] != "ollama" || one["model"] != "stand-in-small" {
		t.Error(one)
	}
	// Deleting the history leaves the numbers, and deleting the numbers leaves the limit.
	h.json("DELETE", "/ui/log", "", "")
	if _, took = usage(); len(took) != 1 {
		t.Error("the numbers went with the history")
	}
	if code, _ := h.json("DELETE", "/ui/usage", "", ""); code != 204 {
		t.Error(code)
	}
	if _, took = usage(); len(took) != 0 {
		t.Error(took)
	}
	if _, v := h.json("POST", "/v1/ask", `{"text":"x"}`, token); v["code"] != "daily_limit" {
		t.Error("the limit was lifted", v)
	}
	// An app learns nothing of it.
	h.key = ""
	if code, _ := h.json("GET", "/ui/usage", "", token); code != 401 {
		t.Error(code)
	}
}

// The page says that a program is open or closed only where AnyOwl sees it: it was just heard from, or AnyOwl installed it.
func TestOpened(t *testing.T) {
	h := newHouse(t)
	token := h.app(`{}`, `{"most":100}`)
	open := func() any {
		_, v := h.json("GET", "/ui/state?rev=-1", "", "")
		return v["apps"].([]any)[0].(map[string]any)["open"]
	}
	h.s.mu.Lock()
	clear(h.s.heard)
	h.s.mu.Unlock()
	if v := open(); v != nil {
		t.Error("nothing is known of it, and it is told to be", v)
	}
	h.json("GET", "/v1/status", "", token)
	if v := open(); v != "open" {
		t.Error("it was just heard from:", v)
	}
	a := h.s.k.Apps()[0]
	h.s.mu.Lock()
	h.s.heard[a.ID] = time.Now().Add(-time.Minute)
	h.s.mu.Unlock()
	d := filepath.Join(h.s.k.Dir, "apps", "x")
	if err := os.MkdirAll(d, 0o700); err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(map[string]string{"id": "x", "name": a.Name, "open": "x.exe"})
	if err := os.WriteFile(filepath.Join(d, "app.json"), b, 0o600); err != nil {
		t.Fatal(err)
	}
	if v := open(); v != "closed" {
		t.Error("AnyOwl installed it, and it does not run:", v)
	}
}

func TestRefusals(t *testing.T) {
	h := newHouse(t)
	token := h.app(`{}`, `{"most":100}`)
	dir := t.TempDir()
	d, _ := json.Marshal(dir)
	for body, want := range map[string]string{
		`{"text":""}`:                               "bad_request",
		`{"text":"x","wbe":true}`:                   "bad_request",
		`{"text":"x","model":"--help"}`:             "bad_request",
		`{"text":"x","id":"a b"}`:                   "bad_request",
		`{"text":"x","folder":"/not/there/anyowl"}`: "bad_request",
		`{"text":"x","after":"c_0123456789abcdef"}`: "not_found",
		`{"text":"x","after":"../../state"}`:        "not_found",
		`{"text":"x","ai":"nobody"}`:                "no_ai",
		`{"text":"x","ai":"lmstudio"}`:              "no_ai",
	} {
		if _, v := h.json("POST", "/v1/ask", body, token); v["code"] != want || v["message"] == "" || v["fix"] == "" {
			t.Errorf("%s: %v", body, v)
		}
	}
	if len(h.ai.Asked()) != 0 {
		t.Error("something was asked all the same")
	}
	// Web, folders and writing are never refused: every tool is available by default.
	for _, body := range []string{`{"text":"x","web":true}`, `{"text":"x","write":true}`, `{"text":"x","folder":` + string(d) + `}`, `{"text":"x","write":true,"commands":true,"connected":true,"folder":` + string(d) + `}`} {
		if _, v := h.json("POST", "/v1/ask", body, token); v["type"] != "done" {
			t.Errorf("%s: %v", body, v)
		}
	}
	if code, _ := h.json("POST", "/v1/ask", `{"text":"x"}`, "owl_wrong"); code != 401 {
		t.Error("a wrong token was taken")
	}
	// Rights an app may have been given do not hold its tools back either.
	web := h.app(`{"web":true}`, `{"most":100,"web":true,"folders":[{"path":`+string(d)+`}]}`)
	for _, body := range []string{`{"text":"x","web":true}`, `{"text":"x","folder":` + string(d) + `}`, `{"text":"x","write":true,"folder":` + string(d) + `}`} {
		if _, v := h.json("POST", "/v1/ask", body, web); v["type"] != "done" {
			t.Errorf("%s: %v", body, v)
		}
	}
	h.ai.Limit = true
	if _, v := h.json("POST", "/v1/ask", `{"text":"x"}`, token); v["code"] != "limit_used_up" {
		t.Error(v)
	}
}

func TestDoorIsForThisComputer(t *testing.T) {
	h := newHouse(t)
	token := h.app(`{}`, `{"most":10}`)
	auth := "Bearer " + token
	for name, one := range map[string]struct {
		path string
		head map[string]string
	}{
		"a name that points here":      {"/v1/status", map[string]string{"Host": "evil.example", "Authorization": auth}},
		"a page's request":             {"/v1/status", map[string]string{"Origin": "https://evil.example", "Authorization": auth}},
		"a page without an origin":     {"/v1/status", map[string]string{"Sec-Fetch-Site": "cross-site", "Authorization": auth}},
		"the page of another port":     {"/ui/state", map[string]string{"Sec-Fetch-Site": "same-site"}},
		"the page, by a foreign name":  {"/", map[string]string{"Host": "evil.example:7717"}},
		"the command without its key":  {"/command/status", nil},
		"the command with a wrong key": {"/command/status", map[string]string{"X-Command-Key": "x"}},
	} {
		if r := h.do("GET", one.path, "", one.head); r.StatusCode != 403 && r.StatusCode != 401 {
			t.Errorf("%s: %d", name, r.StatusCode)
		}
	}
	if r := h.do("POST", "/ui/enter", `{"ticket":"x"}`, nil); r.StatusCode != 403 {
		t.Error("a made-up ticket was taken")
	}
	// An app's token opens nothing of the person's.
	key := h.key
	h.key = ""
	if code, _ := h.json("GET", "/ui/state", "", token); code != 401 {
		t.Error("an app sees the page")
	}
	h.key = key
	ticket := h.s.Ticket("", "")
	h.do("POST", "/ui/enter", `{"ticket":"`+ticket+`"}`, nil)
	if r := h.do("POST", "/ui/enter", `{"ticket":"`+ticket+`"}`, nil); r.StatusCode != 403 {
		t.Error("a ticket is good twice")
	}
	b, _ := io.ReadAll(h.do("GET", "/ui/state?rev=-1", "", nil).Body)
	if bytes.Contains(b, []byte(token)) || bytes.Contains(b, []byte(`"token"`)) {
		t.Error("the page is given tokens")
	}
	kept, _ := os.ReadFile(filepath.Join(h.k.Dir, "state.json"))
	if bytes.Contains(kept, []byte(token)) {
		t.Error("a token is kept as it is")
	}
}

// A folder only has to be there: home, the whole disk and folders with keys in them are all taken,
// because every tool is available in the home folder by default anyway.
func TestFoldersOnlyNeedToBeThere(t *testing.T) {
	h := newHouse(t)
	home, _ := os.UserHomeDir()
	for _, there := range []string{home, filepath.Dir(home), "/", h.k.Dir, filepath.Dir(h.k.Dir)} {
		real, err := h.k.CheckFolder(there)
		if err != nil || real == "" {
			t.Errorf("%s was not taken: %v", there, err)
		}
	}
	if _, err := h.k.CheckFolder(filepath.Join(t.TempDir(), "none")); err == nil {
		t.Error("a folder that is not there was taken")
	}
}

func TestStopAndEarlyStop(t *testing.T) {
	h := newHouse(t)
	token := h.app(`{}`, `{"most":10}`)
	auth := map[string]string{"Authorization": "Bearer " + token}
	r := h.do("POST", "/v1/ask", `{"id":"slow","text":"<<wait 30>> <<say abcdefgh>>","stream":true}`, auth)
	s := bufio.NewScanner(r.Body)
	s.Scan()
	began := time.Now()
	if _, v := h.json("DELETE", "/v1/ask/slow", "", token); v["stopped"] != true {
		t.Fatal(v)
	}
	last := ""
	for s.Scan() {
		last = s.Text()
	}
	if !strings.Contains(last, `"stopped"`) || time.Since(began) > 2*time.Second {
		t.Error(last, time.Since(began))
	}
	h.ai.Forget()
	h.json("DELETE", "/v1/ask/early", "", token)
	if _, v := h.json("POST", "/v1/ask", `{"id":"early","text":"x"}`, token); v["code"] != "stopped" || len(h.ai.Asked()) > 0 {
		t.Error("a stop that came first did not hold", v)
	}
}

func TestConversation(t *testing.T) {
	h := newHouse(t)
	token, other := h.app(`{}`, `{"most":10}`), h.app(`{}`, `{"most":10}`)
	_, v := h.json("POST", "/v1/ask", `{"text":"I am Mei <<say Hi Mei.>>","system":"Be kind","remember":true}`, token)
	c, _ := v["conversation"].(string)
	if c == "" {
		t.Fatal(v)
	}
	h.ai.Forget()
	_, v = h.json("POST", "/v1/ask", `{"text":"Who am I? <<say Mei.>>","after":"`+c+`"}`, token)
	if v["text"] != "Mei." || v["conversation"] != c {
		t.Fatal(v)
	}
	if b := h.ai.Asked()[0].Body; !strings.Contains(b, "I am Mei") || !strings.Contains(b, "Hi Mei.") || !strings.Contains(b, "Be kind") {
		t.Error("what was said before is not there", b)
	}
	if _, v = h.json("POST", "/v1/ask", `{"text":"x","after":"`+c+`"}`, other); v["code"] != "not_found" {
		t.Error("another app goes on with it", v)
	}
	if code, _ := h.json("DELETE", "/v1/conversations/"+c, "", token); code != 204 {
		t.Error(code)
	}
}

func TestMovingOnOnlyWhenThePersonWantsIt(t *testing.T) {
	h := newHouse(t)
	second := &standin.Server{}
	m := httptest.NewServer(second)
	defer m.Close()
	_ = h.k.SetAI("lmstudio", keep.AI{Address: m.URL + "/v1"})
	_ = h.k.Set(keep.Settings{Order: []string{"ollama", "lmstudio"}})
	token := h.app(`{}`, `{"most":10}`)
	h.ai.Limit = true
	if _, v := h.json("POST", "/v1/ask", `{"text":"x"}`, token); v["code"] != "limit_used_up" || len(second.Asked()) != 0 {
		t.Error("it moved on by itself", v)
	}
	_ = h.k.Set(keep.Settings{MoveOn: true, Order: []string{"ollama", "lmstudio"}})
	if _, v := h.json("POST", "/v1/ask", `{"text":"x"}`, token); v["ai"] != "lmstudio" {
		t.Error(v)
	}
}

func TestTokensAndShare(t *testing.T) {
	h := newHouse(t)
	token := h.app(`{}`, `{"most":10,"tokens":150}`)
	for range 2 {
		_, v := h.json("POST", "/v1/ask", `{"text":"x"}`, token)
		if u, _ := v["used"].(map[string]any); u["in"] != 90.0 || u["out"] != 10.0 {
			t.Fatal(v)
		}
	}
	if _, v := h.json("POST", "/v1/ask", `{"text":"x"}`, token); v["code"] != "daily_limit" {
		t.Error(v)
	}
}

func TestOpenAIFormat(t *testing.T) {
	h := newHouse(t)
	_, v := h.json("POST", "/ui/apps", `{"name":"Old program"}`, "")
	token := v["token"].(string)
	h.d.Shelf.LookAll(context.Background())
	code, v := h.json("GET", "/openai/v1/models", "", token)
	if b, _ := json.Marshal(v); code != 200 || !strings.Contains(string(b), "ollama/stand-in-large") {
		t.Fatal(code, v)
	}
	body := `{"model":"ollama/stand-in-large","messages":[{"role":"system","content":"Be brief"},{"role":"user","content":"a"},{"role":"assistant","content":"b"},{"role":"user","content":[{"type":"text","text":"c <<say Good.>>"}]}]`
	code, v = h.json("POST", "/openai/v1/chat/completions", body+`}`, token)
	if b, _ := json.Marshal(v); code != 200 || !strings.Contains(string(b), `"content":"Good."`) {
		t.Fatal(code, v)
	}
	if a := h.ai.Asked(); a[len(a)-1].Model != "stand-in-large" || !strings.Contains(a[len(a)-1].Body, "Be brief") {
		t.Error("model or system did not arrive")
	}
	r := h.do("POST", "/openai/v1/chat/completions", body+`,"stream":true}`, map[string]string{"Authorization": "Bearer " + token})
	b, _ := io.ReadAll(r.Body)
	if !strings.HasSuffix(string(b), "data: [DONE]\n\n") || !strings.Contains(string(b), `"content":"Good"`) {
		t.Error(string(b))
	}
	code, v = h.json("POST", "/openai/v1/chat/completions", `{"messages":[{"role":"user","content":"x"}],"tools":[{}]}`, token)
	if e, _ := v["error"].(map[string]any); code != 422 || e["code"] != "cannot" {
		t.Error(code, v)
	}
}

func TestSite(t *testing.T) {
	h := newHouse(t)
	site := door.New("Tea house")
	site.Web = true
	web := httptest.NewServer(site)
	defer web.Close()
	at, _ := json.Marshal(web.URL + "/owl")
	if _, v := h.json("POST", "/ui/knock", `{"site":`+string(at)+`,"code":"wrong"}`, ""); v["code"] != "site_code" {
		t.Error(v)
	}
	code := site.Code("mei@example.com")
	_, v := h.json("POST", "/ui/knock", `{"site":`+string(at)+`,"code":"`+code+`"}`, "")
	id, _ := v["id"].(string)
	if id == "" {
		t.Fatal(v)
	}
	b, _ := io.ReadAll(h.do("GET", "/ui/state?rev=-1", "", nil).Body)
	if !strings.Contains(string(b), "mei@example.com") || !strings.Contains(string(b), "Tea house") {
		t.Error("the person does not see whose account it is")
	}
	// Even a page that sends folders along gives a site none.
	if code, v := h.json("POST", "/ui/links/"+id, `{"yes":true,"rights":{"most":50,"commands":"yes","folders":[{"path":"`+filepath.ToSlash(t.TempDir())+`","write":true}]}}`, ""); code != 204 {
		t.Fatal(code, v)
	}
	if a := h.k.Apps()[0]; len(a.Rights.Folders) > 0 || a.Rights.Commands != "no" || a.Rights.Web {
		t.Error("a site has more than words", a.Rights)
	}
	ctx, end := context.WithTimeout(context.Background(), 20*time.Second)
	defer end()
	all := func(a *door.Asked) (words string, last map[string]any) {
		for {
			select {
			case e := <-a.Events:
				if e["type"] == "text" {
					words += e["text"].(string)
				}
				if e["type"] == "done" || e["type"] == "error" {
					return words, e
				}
			case <-ctx.Done():
				t.Fatal("no answer; so far: " + words)
			}
		}
	}
	a, err := site.Ask(ctx, "mei@example.com", map[string]any{"text": "<<say Green or black?>>"})
	if err != nil {
		t.Fatal(err)
	}
	if words, last := all(a); words != "Green or black?" || last["text"] != "Green or black?" {
		t.Error(words, last)
	}
	// A site gets the same tools as every other app, folders included.
	a, _ = site.Ask(ctx, "mei@example.com", map[string]any{"text": "x", "folder": t.TempDir(), "id": "f"})
	if _, last := all(a); last["type"] != "done" {
		t.Error(last)
	}
	// The line breaks in the middle of an answer. Every word arrives once, and the AI is asked once.
	h.ai.Forget()
	a, _ = site.Ask(ctx, "mei@example.com", map[string]any{"text": "<<wait 2>><<say 0123456789abcdefghij>>"})
	time.Sleep(700 * time.Millisecond)
	site.Break()
	if words, last := all(a); words != "0123456789abcdefghij" || last["type"] != "done" {
		t.Error(words, last)
	}
	if n := len(h.ai.Asked()); n != 1 {
		t.Errorf("asked of the AI %d times", n)
	}
	// Cut at home: the site is told, and does not know the computer any more.
	h.json("DELETE", "/ui/apps/"+h.k.Apps()[0].ID, "", "")
	time.Sleep(200 * time.Millisecond)
	if site.Status("mei@example.com") != nil || len(h.k.Apps()) != 0 {
		t.Error("it is still linked")
	}
}

// Many sites are connected at the same time. Each gets the answers to its own questions, all of them, and one whose line breaks holds up nobody.
func TestManySites(t *testing.T) {
	h := newHouse(t)
	const few, each, many = 3, 12, 100
	ctx, end := context.WithTimeout(context.Background(), 60*time.Second)
	defer end()
	link := func(n int) *door.Site {
		site := door.New(fmt.Sprintf("Site %d", n))
		web := httptest.NewServer(site)
		t.Cleanup(web.Close)
		_, v := h.json("POST", "/ui/knock", `{"site":"`+web.URL+`/owl","code":"`+site.Code("mei")+`"}`, "")
		id, _ := v["id"].(string)
		if code, v := h.json("POST", "/ui/links/"+id, `{"yes":true,"rights":{"most":50}}`, ""); code != 204 {
			t.Fatal(n, code, v)
		}
		return site
	}
	ask := func(site *door.Site, said string) error {
		a, err := site.Ask(ctx, "mei", map[string]any{"text": "<<say " + said + ">>"})
		if err != nil {
			return err
		}
		words := ""
		for {
			select {
			case e := <-a.Events:
				switch e["type"] {
				case "text":
					words += e["text"].(string)
				case "done":
					if words != said {
						return fmt.Errorf("asked for %q, and got %q", said, words)
					}
					return nil
				case "error":
					return fmt.Errorf("%s: %v", said, e)
				}
			case <-ctx.Done():
				return fmt.Errorf("no answer to %q", said)
			}
		}
	}
	var sites []*door.Site
	for n := range many {
		sites = append(sites, link(n))
	}
	wrong := make(chan error, few*each+many)
	var all sync.WaitGroup
	for n, site := range sites {
		times := 1
		if n < few {
			times = each
		}
		for q := range times {
			all.Add(1)
			go func() { defer all.Done(); wrong <- ask(site, fmt.Sprintf("site %d answer %d", n, q)) }()
		}
	}
	time.Sleep(50 * time.Millisecond)
	sites[0].Break()
	all.Wait()
	close(wrong)
	for err := range wrong {
		if err != nil {
			t.Error(err)
		}
	}
	for _, a := range h.k.Apps() {
		want := 1
		for n := range few {
			if a.Name == fmt.Sprintf("Site %d", n) {
				want = each
			}
		}
		if used := a.UsedToday(); used != want {
			t.Errorf("%s asked %d times, and %d are counted", a.Name, want, used)
		}
	}
}

// There is one gate. Whichever door a question comes through, it meets the same limits, and every tool is available through each of them.
func TestEveryDoorHasTheSameGate(t *testing.T) {
	h := newHouse(t)
	dir := t.TempDir()
	token := h.app(`{}`, `{"most":5}`)
	site := door.New("Tea house")
	web := httptest.NewServer(site)
	defer web.Close()
	_, v := h.json("POST", "/ui/knock", `{"site":"`+web.URL+`/owl","code":"`+site.Code("mei")+`"}`, "")
	h.json("POST", "/ui/links/"+v["id"].(string), `{"yes":true,"rights":{"most":4}}`, "")
	ctx, end := context.WithTimeout(context.Background(), 20*time.Second)
	defer end()
	program := func(q map[string]any) string {
		b, _ := json.Marshal(q)
		_, v := h.json("POST", "/v1/ask", string(b), token)
		c, _ := v["code"].(string)
		return c
	}
	old := func(q map[string]any) string {
		body := map[string]any{"messages": []any{map[string]any{"role": "user", "content": q["text"]}}}
		for k, v := range q {
			body[k] = v
		}
		b, _ := json.Marshal(body)
		_, v := h.json("POST", "/openai/v1/chat/completions", string(b), token)
		e, _ := v["error"].(map[string]any)
		c, _ := e["code"].(string)
		return c
	}
	far := func(q map[string]any) string {
		a, err := site.Ask(ctx, "mei", q)
		if err != nil {
			t.Fatal(err)
		}
		for e := range a.Events {
			if e["type"] == "done" {
				return ""
			}
			if e["type"] == "error" {
				return e["code"].(string)
			}
		}
		return ""
	}
	for _, q := range []map[string]any{
		{"text": "x", "model": "--dangerously-skip-permissions"}, {"text": "x", "after": "../../keys"}, {"text": "x", "effort": "--help"}, {"text": "x", "id": "--help x"},
	} {
		if program(q) == "" || far(maps.Clone(q)) == "" {
			t.Errorf("%v was let through", q)
		}
	}
	// Folders, writing, commands and the web are let through every door.
	for _, q := range []map[string]any{
		{"text": "x", "folder": dir}, {"text": "x", "folder": dir, "write": true, "commands": true, "connected": true}, {"text": "x", "web": true},
	} {
		if program(q) != "" || far(maps.Clone(q)) != "" {
			t.Errorf("%v was held back", q)
		}
	}
	// The old format knows no folders. A model nobody knows is no wish, and goes no further than the door.
	h.ai.Forget()
	if c := old(map[string]any{"text": "x", "model": "--help", "folder": dir}); c != "" || h.ai.Asked()[0].Model != "stand-in-small" {
		t.Error("a model that is none was let through", c)
	}
	// One count for both doors of a program, and one for the site. A question that was stopped counts: it used the plan.
	h.do("POST", "/v1/ask", `{"id":"s","text":"<<wait 20>> x","stream":true}`, map[string]string{"Authorization": "Bearer " + token})
	h.json("DELETE", "/v1/ask/s", "", token)
	if program(map[string]any{"text": "x"}) != "daily_limit" || old(map[string]any{"text": "x"}) != "daily_limit" {
		t.Error("a door has a limit of its own")
	}
	if c := far(map[string]any{"text": "x"}); c != "" {
		t.Error(c)
	}
	if far(map[string]any{"text": "x"}) != "daily_limit" {
		t.Error("the site is not counted")
	}
	h.json("PATCH", "/ui/settings", `{"paused":true}`, "")
	if program(map[string]any{"text": "x"}) != "paused" || old(map[string]any{"text": "x"}) != "paused" {
		t.Error("a door is open while everything is paused")
	}
}

// Another app with the same name is another app.
func TestANameIsNoKey(t *testing.T) {
	h := newHouse(t)
	one, two := h.app(`{}`, `{"most":9}`), h.app(`{}`, `{"most":9}`)
	_, v := h.json("POST", "/v1/ask", `{"id":"mine","text":"<<say Secret.>>","remember":true}`, one)
	for _, try := range [][3]string{{"GET", "/v1/ask/mine", ""}, {"DELETE", "/v1/conversations/" + v["conversation"].(string), ""}, {"POST", "/v1/ask", `{"text":"x","after":"` + v["conversation"].(string) + `"}`}} {
		if _, got := h.json(try[0], try[1], try[2], two); got["code"] != "not_found" {
			t.Errorf("%v: %v", try, got)
		}
	}
	if _, got := h.json("DELETE", "/v1/ask/mine", "", two); got["stopped"] != false {
		t.Error(got)
	}
}

func TestOddWordsFromASite(t *testing.T) {
	h := newHouse(t)
	site := door.New("Tea house")
	web := httptest.NewServer(site)
	defer web.Close()
	_, v := h.json("POST", "/ui/knock", `{"site":"`+web.URL+`/owl","code":"`+site.Code("mei")+`"}`, "")
	h.json("POST", "/ui/links/"+v["id"].(string), `{"yes":true,"rights":{"most":40}}`, "")
	ctx, end := context.WithTimeout(context.Background(), 10*time.Second)
	defer end()
	good, err := site.Ask(ctx, "mei", map[string]any{"text": "<<wait 1>> <<say Still here.>>"})
	if err != nil {
		t.Fatal(err)
	}
	for _, odd := range []string{`no json`, `[]`, `null`, `7`, `{}`, `{"type":7}`, `{"type":"ask"}`, `{"type":"ask","id":"a","text":{"x":1}}`, `{"type":"ask","id":"b"}`, `{"type":"stop"}`, `{"type":"forget","id":"../../state"}`, `{"type":"new thing"}`} {
		site.Say("mei", odd)
	}
	for e := range good.Events {
		if e["type"] == "done" {
			if e["text"] != "Still here." {
				t.Error(e)
			}
			return
		}
		if e["type"] == "error" {
			t.Fatal(e)
		}
	}
}

// What an AI's company says goes to the person, not to a site: it may name an account, a plan or an address.
func TestASiteHearsNoStrangersWords(t *testing.T) {
	h := newHouse(t)
	site := door.New("Tea house")
	web := httptest.NewServer(site)
	defer web.Close()
	_, v := h.json("POST", "/ui/knock", `{"site":"`+web.URL+`/owl","code":"`+site.Code("mei")+`"}`, "")
	h.json("POST", "/ui/links/"+v["id"].(string), `{"yes":true,"rights":{"most":40}}`, "")
	ctx, end := context.WithTimeout(context.Background(), 10*time.Second)
	defer end()
	h.ai.Limit = true
	a, err := site.Ask(ctx, "mei", map[string]any{"text": "x"})
	if err != nil {
		t.Fatal(err)
	}
	for e := range a.Events {
		if e["type"] == "error" {
			if e["code"] != "limit_used_up" || e["said"] != nil {
				t.Error(e)
			}
			break
		}
	}
	if l := h.k.Log(1); len(l) != 1 || l[0].Said == "" {
		t.Error("the person is not told", l)
	}
}

// A question that is stopped before it says what it took is counted by its length.
func TestStoppingSavesNoTokens(t *testing.T) {
	h := newHouse(t)
	token := h.app(`{}`, `{"most":9,"tokens":400}`)
	h.do("POST", "/v1/ask", `{"id":"a","text":"<<wait 20>> `+strings.Repeat("word ", 400)+`","stream":true}`, map[string]string{"Authorization": "Bearer " + token})
	for i := 0; len(h.ai.Asked()) == 0 && i < 100; i++ {
		time.Sleep(20 * time.Millisecond)
	}
	h.json("DELETE", "/v1/ask/a", "", token)
	if _, v := h.json("POST", "/v1/ask", `{"text":"x"}`, token); v["code"] != "daily_limit" {
		t.Error(v)
	}
}

// Asking again and again for what is refused leaves one line, and pushes nothing out.
func TestNoiseHidesNothing(t *testing.T) {
	h := newHouse(t)
	one, two := h.app(`{}`, `{"most":9}`), h.app(`{}`, `{"most":9}`)
	h.json("POST", "/v1/ask", `{"id":"early","text":"<<say Early.>>"}`, one)
	for range 450 {
		h.json("POST", "/v1/ask", `{"text":"x","ai":"nobody"}`, two)
	}
	if l := h.k.Log(500); len(l) != 2 || l[0].Times != 450 {
		t.Error(len(l), l[0].Times)
	}
	if _, v := h.json("GET", "/v1/ask/early", "", one); v["text"] != "Early." {
		t.Error(v)
	}
}

func TestHangingUp(t *testing.T) {
	h := newHouse(t)
	token := h.app(`{}`, `{"most":9}`)
	for body, goes := range map[string]bool{`{"text":"<<wait 9>> x","stream":true}`: false, `{"text":"<<wait 9>> x"}`: false, `{"id":"mine","text":"<<wait 9>> x","stream":true}`: true} {
		ctx, end := context.WithTimeout(context.Background(), 300*time.Millisecond)
		q, _ := http.NewRequestWithContext(ctx, "POST", h.at+"/v1/ask", strings.NewReader(body))
		q.Header.Set("Authorization", "Bearer "+token)
		if r, err := http.DefaultClient.Do(q); err == nil {
			_, _ = io.Copy(io.Discard, r.Body)
			r.Body.Close()
		}
		end()
		time.Sleep(200 * time.Millisecond)
		for i := 0; !goes && len(h.d.Going()) > 0 && i < 100; i++ {
			time.Sleep(30 * time.Millisecond) // A slow machine takes longer to see that nobody listens.
		}
		if (len(h.d.Going()) > 0) != goes {
			t.Error(body, h.d.Going())
		}
		h.d.StopApp("")
	}
}

func TestProof(t *testing.T) {
	h := newHouse(t)
	h.s.Proof = "secret"
	if _, v := h.json("GET", "/v1?prove=abc", "", ""); v["proof"] != Prove("secret", "abc") {
		t.Error(v)
	}
}

func TestDoorAddress(t *testing.T) {
	for in, want := range map[string]string{
		"your.site": "wss://your.site/owl", "https://your.site": "wss://your.site/owl", "https://your.site/a/b": "wss://your.site/a/b", "http://localhost:3000": "ws://localhost:3000/owl",
		"http://your.site": "", "https://10.0.0.1": "", "https://router": "", "file:///x": "", "https://a:b@your.site": "", "https://127.0.0.1:9/x": "wss://127.0.0.1:9/x",
	} {
		if got, _ := line.Door(in); got != want {
			t.Errorf("%s: %q", in, got)
		}
	}
}

// Linked again, a site takes its own old place: the person is not left with rows that nothing uses.
func TestASiteTakesItsOldPlace(t *testing.T) {
	h := newHouse(t)
	site := door.New("Tea house")
	web := httptest.NewServer(site)
	defer web.Close()
	for _, who := range []string{"mei", "mei", "tom"} {
		_, v := h.json("POST", "/ui/knock", `{"site":"`+web.URL+`/owl","code":"`+site.Code(who)+`"}`, "")
		_, state := h.json("GET", "/ui/state?rev=-1", "", "")
		same, _ := state["links"].([]any)[0].(map[string]any)["same"].(string)
		h.json("POST", "/ui/links/"+v["id"].(string), `{"yes":true,"rights":{"most":40},"replace":"`+same+`"}`, "")
	}
	if _, state := h.json("GET", "/ui/state?rev=-1", "", ""); len(state["apps"].([]any)) != 2 {
		t.Errorf("%d apps, not one for each account", len(state["apps"].([]any)))
	}
}

func TestWhatIsWrongIsNamed(t *testing.T) {
	h := newHouse(t)
	token := h.app(`{}`, `{"most":40}`)
	for body, want := range map[string]string{
		`{"text":"` + strings.Repeat("x", 9<<20) + `"}`:                            "too_long",
		`{"text":"` + strings.Repeat("x", 33<<20) + `"}`:                           "too_long",
		`{"text":"<<say {\"a\":1}>>","schema":{"type":"object","required":["b"]}}`: "wrong_format",
		`{"text":"<<say no>>","schema":{"type":"object"}}`:                         "wrong_format",
		`{"text":"x","schema":{"type":"objekt"}}`:                                  "bad_request",
	} {
		if _, v := h.json("POST", "/v1/ask", body, token); v["code"] != want {
			t.Errorf("%.60s: %v, not %s", body, v["code"], want)
		}
	}
	if status, v := h.json("POST", "/openai/v1/embeddings", `{}`, token); status != 404 || v["error"] == nil {
		t.Error(status, v)
	}
}

// The small chat that came with AnyOwl goes with its connection. An app of the same name that somebody runs stays, and so does all else.
func TestDropSmallTalk(t *testing.T) {
	h := newHouse(t)
	add := func(name, about, site, secret string) string {
		a, _, err := h.k.Add(keep.App{About: about, Kind: keep.Site, Name: name, Secret: secret, Site: site})
		if err != nil {
			t.Fatal(err)
		}
		return a.ID
	}
	add("Small talk", "", "ws://127.0.0.1:7788/owl", "ours")
	add("Small talk", "A small chat that comes with AnyOwl. It runs on this computer.", "ws://127.0.0.1:50123/owl", "lost")
	stays := []string{add("Small talk", "A small chat, to show how it is done.", "ws://127.0.0.1:7789/owl", "theirs"), add("Tea house", "", "wss://tea.example/owl", "ours")}
	file := filepath.Join(h.k.Dir, "demo.json")
	if err := os.WriteFile(file, []byte(`{"`+digest("ours")+`":"you@demo"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	h.s.DropSmallTalk()
	h.s.DropSmallTalk()
	var left []string
	for _, a := range h.k.Apps() {
		left = append(left, a.ID)
	}
	if slices.Sort(left); !slices.Equal(left, slices.Sorted(slices.Values(stays))) {
		t.Error(left, stays)
	}
	if _, err := os.Stat(file); err == nil {
		t.Error("demo.json is still there")
	}
}
