// AnyOwl lets any app use the AI its person already has, as far as that person allows.
package main

import (
	"bytes"
	"context"
	"crypto/hmac"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/limulidae/AnyOwl/adapters"
	"github.com/limulidae/AnyOwl/internal/ai"
	"github.com/limulidae/AnyOwl/internal/boot"
	"github.com/limulidae/AnyOwl/internal/demo"
	"github.com/limulidae/AnyOwl/internal/desk"
	"github.com/limulidae/AnyOwl/internal/keep"
	"github.com/limulidae/AnyOwl/internal/line"
	"github.com/limulidae/AnyOwl/internal/update"
	"github.com/limulidae/AnyOwl/internal/web"
	"github.com/limulidae/AnyOwl/spec"
)

const help = `AnyOwl lets your apps use the AI you already have, as far as you allow.

  anyowl                    open your page (and start AnyOwl when it is not running)
  anyowl link <site> <code> link a site with the code it showed you
  anyowl demo               a small chat site on this computer, to try the whole way
  anyowl status             what runs, which AIs were found, what is linked
  anyowl check <ai>         try an AI with three short questions; the report holds nothing private
  anyowl check-site <address> <code>
                            for those who build a site: play the protocol's cases against its door
  anyowl page               print an address that opens your page, for another browser or an SSH tunnel
  anyowl start | restart | stop
  anyowl install            start with this computer, for you alone
  anyowl uninstall [--all]  take it out; --all also deletes what you linked and the log
  anyowl version
`

func main() {
	boot.Console()
	if err := command(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "AnyOwl: "+err.Error())
		os.Exit(1)
	}
}

func command(args []string) error {
	name := ""
	if len(args) > 0 {
		name, args = args[0], args[1:]
	}
	if len(args) > 0 && slices.Contains([]string{"", "open", "run", "start", "page", "demo", "status", "stop", "restart", "install", "version"}, name) {
		return errors.New("anyowl " + name + " takes nothing more; see anyowl help")
	}
	switch name {
	case "run":
		return run()
	case "", "open":
		return show("", "")
	case "link":
		// The button of a website gives the whole address: anyowl://link?site=…&code=…
		pressed := len(args) == 1
		if pressed {
			u, err := url.Parse(args[0])
			if err != nil || u.Scheme != keep.Name || u.Host != "link" {
				return errors.New("use: anyowl link <site> <code>")
			}
			args = []string{u.Query().Get("site"), u.Query().Get("code")}
		}
		if len(args) != 2 || args[0] == "" || args[1] == "" {
			return errors.New("use: anyowl link <site> <code>")
		}
		if !pressed {
			// Typed in a terminal: what is wrong is said here, before any page is opened.
			if err := ensure(); err != nil {
				return err
			}
			if err := call("POST", "/command/knock", map[string]string{"site": args[0], "code": args[1]}, nil); err != nil {
				return err
			}
			fmt.Println("The site waits for your yes on the page.")
			return show("", "")
		}
		return show(args[0], args[1])
	case "start":
		if alive() {
			fmt.Println("AnyOwl runs already.")
			return nil
		}
		if err := ensure(); err != nil {
			return err
		}
		fmt.Println("AnyOwl runs. Open your page with: " + myself())
		return nil
	case "page":
		if err := ensure(); err != nil {
			return err
		}
		at, err := page("", "")
		if err != nil {
			return err
		}
		fmt.Println(at)
		fmt.Printf("\nGood once, for five minutes. From another computer, first run there:\n  ssh -L %s:127.0.0.1:%s <this computer>\n", port(), port())
		return nil
	case "demo":
		return demonstrate()
	case "check":
		if len(args) != 1 {
			return errors.New("use: anyowl check <ai>, as in: anyowl check claude")
		}
		return check(args[0])
	case "check-site":
		return checkSite(args)
	case "status":
		return status()
	case "stop":
		if !alive() {
			fmt.Println("AnyOwl was not running.")
			return nil
		}
		if err := stop(); err != nil {
			return err
		}
		fmt.Println("AnyOwl is stopped.")
		return nil
	case "restart":
		if err := stop(); err != nil {
			return err
		}
		if err := ensure(); err != nil {
			return err
		}
		fmt.Println("AnyOwl runs again.")
		return nil
	case "install":
		return install()
	case "uninstall":
		if len(args) > 1 || len(args) == 1 && args[0] != "--all" {
			return errors.New("use: anyowl uninstall [--all]")
		}
		return uninstall(len(args) == 1)
	case "version", "--version", "-v":
		fmt.Println(keep.Name, keep.Version)
		return nil
	case "help", "--help", "-h":
		fmt.Print(help)
		return nil
	}
	return errors.New("there is no " + name + "; see anyowl help")
}

// here is the file by which the command finds the daemon.
type here struct {
	PID     int    `json:"pid"`
	Port    int    `json:"port"`
	Secret  string `json:"secret"` // Only the person's own programs can read it, and only the daemon can prove that it knows it.
	Version string `json:"version"`
}

func home() string {
	d, err := keep.Home()
	if err != nil {
		return "."
	}
	return d
}

func found() (here, bool) {
	var h here
	b, err := os.ReadFile(filepath.Join(home(), "daemon.json"))
	return h, err == nil && json.Unmarshal(b, &h) == nil && h.Port > 0
}

func port() string {
	h, _ := found()
	return strconv.Itoa(h.Port)
}

var near = &http.Client{Timeout: 10 * time.Minute, Transport: &http.Transport{Proxy: nil}}

// alive asks the daemon itself: a file left behind, or another program on its port, is not it.
func alive() bool {
	h, ok := found()
	if !ok {
		return false
	}
	ctx, end := context.WithTimeout(context.Background(), 5*time.Second)
	defer end()
	n := keep.Random(16)
	q, _ := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("http://127.0.0.1:%d/v1?prove=%s", h.Port, n), nil)
	r, err := near.Do(q)
	if err != nil {
		return false
	}
	defer r.Body.Close()
	var v struct{ Name, Proof string }
	return json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&v) == nil && v.Name == keep.Name && hmac.Equal([]byte(v.Proof), []byte(web.Prove(h.Secret, n)))
}

func ensure() error {
	if alive() {
		return nil
	}
	self, err := boot.Self()
	if err != nil {
		return err
	}
	if err := boot.Detach(self, "run"); err != nil {
		return err
	}
	return settle()
}

func settle() error {
	for range 100 {
		if alive() {
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return errors.New("it did not start; see what it says with: anyowl run")
}

// meant are the page's codes in words, for a terminal.
var meant = map[string]string{
	"ai_unknown":       "there is no AI by that name; `anyowl status` shows yours, and the page all there are",
	"links_many":       "other sites wait for your yes already; open your page with: anyowl",
	"site_address":     "that is not the address of a site",
	"site_code":        "the site does not know this code; codes are good once and for ten minutes, so make a new one there",
	"site_insecure":    "a site has to be reached over https",
	"site_no_door":     "that site does not work with AnyOwl",
	"site_odd":         "the site answered in a way AnyOwl does not understand",
	"site_unreachable": "the site cannot be reached",
}

// myself is how this very program is started from here.
func myself() string {
	self, err := boot.Self()
	if err != nil {
		return keep.Name
	}
	if at, err := exec.LookPath(keep.Name); err == nil {
		if at, err = filepath.EvalSymlinks(at); err == nil && at == self {
			return keep.Name
		}
	}
	return self
}

func call(method, path string, in, out any) error {
	h, ok := found()
	if !ok {
		return errors.New("it is not running")
	}
	key, err := os.ReadFile(filepath.Join(home(), "command.key"))
	if err != nil {
		return err
	}
	var body bytes.Buffer
	if in != nil {
		_ = json.NewEncoder(&body).Encode(in)
	}
	r, err := http.NewRequest(method, fmt.Sprintf("http://127.0.0.1:%d%s", h.Port, path), &body)
	if err != nil {
		return err
	}
	r.Header.Set("X-Command-Key", string(bytes.TrimSpace(key)))
	a, err := near.Do(r)
	if err != nil {
		return err
	}
	defer a.Body.Close()
	if a.StatusCode == http.StatusNoContent {
		return nil
	}
	if a.StatusCode != 200 {
		var v struct{ Code string }
		_ = json.NewDecoder(a.Body).Decode(&v)
		if words, ok := meant[v.Code]; ok {
			return errors.New(words)
		}
		return fmt.Errorf("it answered %d %s", a.StatusCode, v.Code)
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(a.Body).Decode(out)
}

func page(site, code string) (string, error) {
	var t struct{ Ticket string }
	if err := call("POST", "/command/ticket", map[string]string{"site": site, "code": code}, &t); err != nil {
		return "", err
	}
	return "http://127.0.0.1:" + port() + "/#ticket=" + t.Ticket, nil
}

func show(site, code string) error {
	if err := ensure(); err != nil {
		return err
	}
	at, err := page(site, code)
	if err != nil {
		return err
	}
	if boot.Open(at) != nil {
		fmt.Println("Open this in a browser on this computer (good once, for five minutes):\n  " + at)
		fmt.Printf("From another computer, first run there: ssh -L %s:127.0.0.1:%s <this computer>\n", port(), port())
		return nil
	}
	fmt.Println("Your page is open in the browser: http://127.0.0.1:" + port())
	return nil
}

// demonstrate runs a site that uses AnyOwl, here and for this computer alone, until it is ended.
func demonstrate() error {
	if err := ensure(); err != nil {
		return err
	}
	// Links are kept for the usual address alone: at another it is another site.
	file := filepath.Join(home(), "demo.json")
	l, err := net.Listen("tcp", "127.0.0.1:7788")
	if err != nil {
		file = ""
		if l, err = net.Listen("tcp", "127.0.0.1:0"); err != nil {
			return err
		}
	}
	at := fmt.Sprintf("127.0.0.1:%d", l.Addr().(*net.TCPAddr).Port)
	site := demo.NewSite("Small talk")
	site.About, site.File = "A small chat that comes with AnyOwl, on this computer only.", file
	site.Read()
	fmt.Printf("A small chat site runs at http://%s\nCtrl+C ends it.\n", at)
	_ = boot.Open("http://" + at)
	server := &http.Server{Handler: site.Chat("http://127.0.0.1:"+port(), "http://"+at+"/owl"), ReadHeaderTimeout: 10 * time.Second}
	return server.Serve(l)
}

func status() error {
	if !alive() {
		return errors.New("not running; start it with: " + myself())
	}
	var s struct {
		AI []struct {
			HasKey bool
			Name   string
			Off    bool
			Ready  bool
			State  ai.State
			Way    string
		}
		Apps []struct {
			Kind   string
			Line   *line.State
			Name   string
			Paused bool
			Rights keep.Rights
			Today  int
		}
		Settings struct{ Paused bool }
		Version  string
	}
	if err := call("GET", "/command/status", nil, &s); err != nil {
		return err
	}
	fmt.Printf("AnyOwl %s runs at http://127.0.0.1:%s\n", s.Version, port())
	if s.Settings.Paused {
		fmt.Println("Everything is paused. Go on from your page.")
	}
	fmt.Println("\nAI")
	for _, a := range s.AI {
		if !a.State.Found && a.Way != "subscription" || a.Way == "key" && !a.HasKey {
			continue
		}
		say := "ready"
		switch {
		case !a.State.Found:
			say = "not on this computer"
		case a.Off:
			say = "switched off"
		case a.State.Trouble != nil:
			say = a.State.Trouble.Words
		case !a.State.SignedIn:
			say = "not signed in"
		}
		adapter := ""
		if a.State.Version != "" && a.State.Fit != ai.FitNone {
			adapter = fmt.Sprintf(", adapter v%d (%s)", a.State.Adapter, a.State.Fit)
		}
		fmt.Printf("  %-14s %-10s %s%s\n", a.Name, a.State.Version, say, adapter)
	}
	fmt.Println("\nApps")
	if len(s.Apps) == 0 {
		fmt.Println("  none yet")
	}
	for _, a := range s.Apps {
		how := "on this computer"
		if a.Line != nil {
			how = "connected"
			if !a.Line.On {
				how = "not connected"
				if a.Line.Trouble == "site_cut" {
					how = "unlinked by the site"
				}
			}
		}
		if a.Paused || s.Settings.Paused {
			how += ", paused"
		}
		fmt.Printf("  %-24s %s, %d of %d today\n", a.Name, how, a.Today, a.Rights.Most)
	}
	return nil
}

// check prints what an AI does with a real account, fit to be pasted where everyone can read it.
func check(id string) error {
	if err := ensure(); err != nil {
		return err
	}
	var v struct {
		Adapter int
		Checked []desk.Checked
		Fit     string
		Version string
	}
	fmt.Fprintln(os.Stderr, "Asking three short questions…")
	if err := call("POST", "/command/check/"+url.PathEscape(id), nil, &v); err != nil {
		return err
	}
	adapter := fmt.Sprintf("adapter v%d", v.Adapter)
	if v.Version != "" {
		adapter += fmt.Sprintf(" (%s), program %s", v.Fit, v.Version)
	}
	fmt.Printf("anyowl check %s\n%s, AnyOwl %s, %s %s\n", id, adapter, keep.Version, runtime.GOOS, runtime.GOARCH)
	bad := false
	for _, c := range v.Checked {
		mark := "ok  "
		if !c.OK {
			mark, bad = "NOT ", true
		}
		fmt.Println(strings.TrimRight(mark+" "+c.Name+"  "+c.Note, " "))
	}
	if bad {
		return errors.New("not all of it works")
	}
	return nil
}

// checkSite plays the cases of the protocol against a site. What a person does there is left to whoever runs it, or to a command
// that asks and prints the answer.
func checkSite(args []string) error {
	const use = "use: anyowl check-site <address> <code> [--ask <a command that asks and prints the answer> [--stop <a command that stops it>]]"
	asks, stops := "", ""
	for rest := args[min(2, len(args)):]; len(rest) > 0; rest = rest[2:] {
		switch {
		case len(rest) >= 2 && rest[0] == "--ask":
			asks = rest[1]
		case len(rest) >= 2 && rest[0] == "--stop":
			stops = rest[1]
		default:
			return errors.New(use)
		}
	}
	if len(args) < 2 || stops != "" && asks == "" {
		return errors.New(use)
	}
	door, err := line.Door(args[0])
	if err != nil {
		return errors.New("that is not the address of a site's door; " + use)
	}
	person := spec.Person{
		Ask:   func() { fmt.Println("     Now ask something on your site.") },
		Stop:  func() { fmt.Println("     Now stop it.") },
		Shows: func(words string) error { fmt.Printf("     It should show: %s\n", words); return nil },
	}
	if asks == "" {
		fmt.Println("You play the person: when it says so, ask on your site, or stop. Four minutes are given for each.")
	} else {
		var c *exec.Cmd
		var said *bytes.Buffer
		person.Patience = 15 * time.Second
		person.Ask = func() {
			said = &bytes.Buffer{}
			c = boot.Shell(asks)
			c.Stdout, c.Stderr = said, os.Stderr
			if err := c.Start(); err != nil {
				fmt.Fprintln(os.Stderr, err)
			}
		}
		person.Stop = func() {
			time.Sleep(300 * time.Millisecond)
			if stops != "" {
				if out, err := boot.Shell(stops).CombinedOutput(); err != nil {
					fmt.Fprintf(os.Stderr, "%v\n%s", err, out)
				}
			} else {
				boot.Interrupt(c) // As if somebody pressed Ctrl+C: it can still tell the site.
			}
		}
		person.Shows = func(words string) error {
			_ = c.Wait()
			if strings.Contains(words, "stopped") {
				return nil // It was ended to stop it, and shows nothing any more.
			}
			if strings.Contains(said.String(), "NOT THIS") || !strings.Contains(strings.Join(strings.Fields(said.String()), " "), words) {
				return fmt.Errorf("it should have shown %q and showed %q", words, said.String())
			}
			return nil
		}
	}
	bad := 0
	spec.Play(context.Background(), door, args[1], person, func(name string, err error) {
		if err != nil {
			bad++
			fmt.Printf("NOT  %s: %v\n", name, err)
			return
		}
		fmt.Println("ok   " + name)
	})
	if bad > 0 {
		return errors.New("see spec/cases for what each case says")
	}
	return nil
}

func stop() error {
	h, ok := found()
	if !ok || !alive() {
		return nil
	}
	if call("POST", "/command/stop", nil, nil) != nil {
		if err := boot.End(h.PID); err != nil {
			return err
		}
	}
	for range 100 {
		// It is gone when it lets go of its folder, a moment after it stops answering.
		if !alive() {
			if free, ok := boot.Lock(home()); ok {
				free()
				return nil
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	return errors.New("it does not stop")
}

func install() error {
	self, err := boot.Self()
	if err != nil {
		return err
	}
	k, err := keep.Open(home())
	if err != nil {
		return err
	}
	// Started at sign-in it is given a shorter PATH than this terminal has.
	var paths []string
	for _, p := range filepath.SplitList(os.Getenv("PATH")) {
		if filepath.IsAbs(p) {
			paths = append(paths, p)
		}
	}
	if err := stop(); err != nil {
		return err
	}
	if err := k.SetPaths(paths); err != nil {
		return err
	}
	note, err := boot.Install(self)
	if err != nil {
		return err
	}
	if err := settle(); err != nil {
		return err
	}
	if err := boot.Register(self); err != nil {
		note += "\nThe button of a website may not open it: " + err.Error()
	}
	fmt.Println("AnyOwl " + note)
	fmt.Println("Open your page with: " + myself())
	return nil
}

func uninstall(all bool) error {
	boot.Uninstall()
	if err := stop(); err != nil {
		return err
	}
	if all {
		if err := os.RemoveAll(home()); err != nil {
			return err
		}
	}
	self, err := boot.Self()
	if err != nil {
		return err
	}
	gone := "AnyOwl is taken out."
	if _, err := os.Stat(filepath.Join(filepath.Dir(self), "go.mod")); err == nil {
		gone += " The program you built is still there: " + self
	} else if err := boot.RemoveSelf(self); err != nil {
		return err
	}
	fmt.Println(gone)
	if !all {
		fmt.Println("Your links, API keys, conversations and history are still in " + home() + ". Delete that folder to forget them too.")
	}
	fmt.Println("What Claude Code, Codex and the others keep themselves was not touched.")
	return nil
}

// look asks once a day whether there are newer adapters, unless the person does not want it or went back to the old ones.
func look(ctx context.Context, k *keep.Keeper, s *web.Server) {
	for wait := 2 * time.Minute; ; wait = 24 * time.Hour {
		select {
		case <-time.After(wait):
		case <-ctx.Done():
			return
		}
		if _, st := s.Newer.Now(); !st.Can || st.Back || k.Settings().NoFetch {
			continue
		}
		if is, err := s.Newer.Fetch(ctx); err == nil && is {
			s.UseAdapters(ctx)
		}
	}
}

// run is the daemon.
func run() error {
	dir := home()
	k, err := keep.Open(dir)
	if err != nil {
		return err
	}
	free, ok := boot.Lock(dir)
	if !ok {
		return errors.New("it is running already")
	}
	defer free()
	specs, wrong := ai.Load(adapters.Files)
	for _, w := range wrong {
		fmt.Fprintln(os.Stderr, "AnyOwl: an adapter is left out:", w)
	}
	newer := update.Adapters{Dir: dir, BuiltIn: specs}
	specs, _ = newer.Now()
	// Its own place when that is free; another when it is not, and the file says which.
	var l net.Listener
	for p := keep.Port; p < keep.Port+20; p++ {
		if l, err = net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(p)); err == nil {
			break
		}
	}
	if err != nil {
		return err
	}
	at := l.Addr().(*net.TCPAddr).Port
	ctx, end := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer end()
	d := desk.New(k, specs)
	d.Clean()
	lines := line.New(ctx, k, d)
	s := web.New(k, d, lines, at, end)
	s.Newer = newer
	go look(ctx, k, s)
	if err := web.Key(k); err != nil {
		return err
	}
	s.Proof = keep.Random(32)
	b, _ := json.Marshal(here{PID: os.Getpid(), Port: at, Secret: s.Proof, Version: keep.Version})
	if err := keep.WriteFile(filepath.Join(dir, "daemon.json"), b); err != nil {
		return err
	}
	defer os.Remove(filepath.Join(dir, "daemon.json"))
	server := &http.Server{Handler: s.Handler(), ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute}
	go d.Shelf.LookAll(ctx)
	lines.OpenAll()
	fmt.Printf("AnyOwl %s at http://127.0.0.1:%d\n", keep.Version, at)
	failed := make(chan error, 1)
	go func() { failed <- server.Serve(l) }()
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	d.Halt()
	k.Close()
	last, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = server.Shutdown(last)
	return nil
}
