// ai-porter lets any app use the AI its person already has, as far as that person allows.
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
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/limulidae/ai-porter/adapters"
	"github.com/limulidae/ai-porter/internal/ai"
	"github.com/limulidae/ai-porter/internal/boot"
	"github.com/limulidae/ai-porter/internal/demo"
	"github.com/limulidae/ai-porter/internal/desk"
	"github.com/limulidae/ai-porter/internal/keep"
	"github.com/limulidae/ai-porter/internal/line"
	"github.com/limulidae/ai-porter/internal/update"
	"github.com/limulidae/ai-porter/internal/web"
	"github.com/limulidae/ai-porter/spec"
)

const help = `ai-porter lets your apps use the AI you already have, as far as you allow.

  ai-porter                    open your page (and start ai-porter when it is not running)
  ai-porter link <site> <code> link a site with the code it showed you
  ai-porter demo               a small chat site on this computer, to try the whole way
  ai-porter status             what runs, which AIs were found, what is linked
  ai-porter check <ai>         try an AI with three short questions; the report holds nothing private
  ai-porter check-site <address> <code>
                               for those who build a site: play the protocol's cases against its door
  ai-porter page               print an address that opens your page, for another browser or an SSH tunnel
  ai-porter start | restart | stop
  ai-porter install            start with this computer, for you alone
  ai-porter uninstall [--all]  take it out; --all also deletes what you linked and the log
  ai-porter version
`

func main() {
	boot.Console()
	if err := command(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "ai-porter: "+err.Error())
		os.Exit(1)
	}
}

func command(args []string) error {
	name := ""
	if len(args) > 0 {
		name, args = args[0], args[1:]
	}
	switch name {
	case "run":
		return run()
	case "", "open":
		return show("", "")
	case "link":
		// The button of a website gives the whole address: ai-porter://link?site=…&code=…
		if len(args) == 1 {
			u, err := url.Parse(args[0])
			if err != nil || u.Scheme != keep.Name || u.Host != "link" {
				return errors.New("use: ai-porter link <site> <code>")
			}
			args = []string{u.Query().Get("site"), u.Query().Get("code")}
		}
		if len(args) != 2 || args[0] == "" || args[1] == "" {
			return errors.New("use: ai-porter link <site> <code>")
		}
		return show(args[0], args[1])
	case "start":
		return ensure()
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
			return errors.New("use: ai-porter check <ai>, as in: ai-porter check claude")
		}
		return check(args[0])
	case "check-site":
		return checkSite(args)
	case "status":
		return status()
	case "stop":
		return stop()
	case "restart":
		if err := stop(); err != nil {
			return err
		}
		return ensure()
	case "install":
		return install()
	case "uninstall":
		return uninstall(len(args) > 0 && args[0] == "--all")
	case "version", "--version", "-v":
		fmt.Println(keep.Name, keep.Version)
		return nil
	case "help", "--help", "-h":
		fmt.Print(help)
		return nil
	}
	return errors.New("there is no " + name + "; see ai-porter help")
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
	return errors.New("it did not start; see what it says with: ai-porter run")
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
		return fmt.Errorf("it answered %d", a.StatusCode)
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

// demonstrate runs a site that uses ai-porter, here and for this computer alone, until it is ended.
func demonstrate() error {
	if err := ensure(); err != nil {
		return err
	}
	l, err := net.Listen("tcp", "127.0.0.1:7788")
	if err != nil {
		if l, err = net.Listen("tcp", "127.0.0.1:0"); err != nil {
			return err
		}
	}
	at := fmt.Sprintf("127.0.0.1:%d", l.Addr().(*net.TCPAddr).Port)
	site := demo.NewSite("Small talk")
	site.About, site.File = "A small chat that comes with ai-porter, on this computer only.", filepath.Join(home(), "demo.json")
	site.Read()
	fmt.Printf("A small chat site runs at http://%s\nCtrl+C ends it.\n", at)
	_ = boot.Open("http://" + at)
	server := &http.Server{Handler: site.Chat("http://127.0.0.1:"+port(), "http://"+at+"/porter"), ReadHeaderTimeout: 10 * time.Second}
	return server.Serve(l)
}

func status() error {
	if !alive() {
		fmt.Println("ai-porter is not running. Start it with: ai-porter")
		return nil
	}
	var s struct {
		AI []struct {
			Name  string
			Off   bool
			Ready bool
			State ai.State
			Way   string
		}
		Apps []struct {
			Kind   string
			Line   *line.State
			Name   string
			Paused bool
			Rights keep.Rights
			Today  int
		}
		Version string
	}
	if err := call("GET", "/command/status", nil, &s); err != nil {
		return err
	}
	fmt.Printf("ai-porter %s runs at http://127.0.0.1:%s\n\nAI\n", s.Version, port())
	for _, a := range s.AI {
		if !a.State.Found && a.Way != "subscription" || a.Way == "key" && !a.State.SignedIn {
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
			how = map[bool]string{false: "not connected", true: "connected"}[a.Line.On]
		}
		if a.Paused {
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
	fmt.Printf("ai-porter check %s\nadapter v%d (%s), program %s, ai-porter %s, %s %s\n", id, v.Adapter, v.Fit, v.Version, keep.Version, runtime.GOOS, runtime.GOARCH)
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
	const use = "use: ai-porter check-site <address> <code> [--ask <a command that asks and prints the answer>]"
	if len(args) != 2 && (len(args) != 4 || args[2] != "--ask") {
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
	if len(args) == 4 {
		var c *exec.Cmd
		var said *bytes.Buffer
		person.Patience = 15 * time.Second
		person.Ask = func() {
			said = &bytes.Buffer{}
			c = exec.Command("sh", "-c", args[3])
			c.Stdout, c.Stderr = said, os.Stderr
			if err := c.Start(); err != nil {
				fmt.Fprintln(os.Stderr, err)
			}
		}
		person.Stop = func() { time.Sleep(300 * time.Millisecond); _ = c.Process.Kill() }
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
	fmt.Println("ai-porter " + note)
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
	if err := boot.RemoveSelf(self); err != nil {
		return err
	}
	fmt.Println("ai-porter is taken out.")
	if !all {
		fmt.Println("What you linked and the log are still in " + home() + "; delete that folder to forget them too.")
	}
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
		fmt.Fprintln(os.Stderr, "ai-porter: an adapter is left out:", w)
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
	fmt.Printf("ai-porter %s at http://127.0.0.1:%d\n", keep.Version, at)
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
