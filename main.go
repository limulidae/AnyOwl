// AnyOwl lets any app use the AI its person already has, as far as that person allows.
package main

import (
	"bytes"
	"context"
	"crypto/hmac"
	_ "embed"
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
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/limulidae/AnyOwl/adapters"
	"github.com/limulidae/AnyOwl/internal/ai"
	"github.com/limulidae/AnyOwl/internal/boot"
	"github.com/limulidae/AnyOwl/internal/desk"
	"github.com/limulidae/AnyOwl/internal/keep"
	"github.com/limulidae/AnyOwl/internal/line"
	"github.com/limulidae/AnyOwl/internal/phone"
	"github.com/limulidae/AnyOwl/internal/tray"
	"github.com/limulidae/AnyOwl/internal/update"
	"github.com/limulidae/AnyOwl/internal/web"
	"github.com/limulidae/AnyOwl/spec"
)

// whatIsNew says what this version brought, for its page.
//
//go:embed pack/new.json
var whatIsNew []byte

const help = `AnyOwl lets your apps use the AI you already have. You decide what each app may do.

  anyowl                    open the AnyOwl page (and start AnyOwl if it is not running)
  anyowl link <site> <code> connect a website with the code it shows you
  anyowl status             show if AnyOwl runs, which AIs it found and which apps are connected
  anyowl check <ai>         test an AI with three short questions; the report contains nothing private
  anyowl check-site <address> <code>
                            for developers of a website: run the protocol's test cases against it
  anyowl page               print an address that opens the AnyOwl page, for another browser or an SSH tunnel
  anyowl start | restart | stop
  anyowl install            start AnyOwl whenever you sign in, only for your user account
  anyowl uninstall [--all]  remove AnyOwl; --all also deletes your connections, API keys, history and the apps it installed
  anyowl version | licences
`

func main() {
	boot.Console()
	if quiet := len(os.Args) == 2 && os.Args[1] == "--quiet"; (quiet || len(os.Args) == 1) && boot.Downloaded() {
		if err := setUp(quiet); err != nil {
			if fmt.Fprintln(os.Stderr, "AnyOwl:", err); !quiet {
				boot.Tell("AnyOwl could not be installed.\n\n" + err.Error())
			}
			os.Exit(1)
		}
		return
	}
	if err := command(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "AnyOwl: "+strings.TrimPrefix(err.Error(), "AnyOwl: "))
		os.Exit(1)
	}
}

func command(args []string) error {
	name := ""
	if len(args) > 0 {
		name, args = args[0], args[1:]
	}
	if len(args) > 0 && slices.Contains([]string{"", "open", "run", "start", "page", "status", "stop", "restart", "install", "version", "licences", "licenses"}, name) {
		return errors.New("anyowl " + name + " takes no arguments; see: anyowl help")
	}
	switch name {
	case "run":
		return run()
	case "", "open":
		return show("", "")
	case "link":
		// The button of a website gives the whole address: anyowl://link?site=…&code=…
		if len(args) == 0 { // From the list of programs on Linux, which has one entry for both.
			return show("", "")
		}
		pressed := len(args) == 1
		if pressed {
			u, err := url.Parse(args[0])
			if err == nil && u.Scheme == keep.Name && u.Host == "open" {
				return show("", "") // The page's own button, for when nothing runs any more.
			}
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
			fmt.Println("Please allow the connection on the AnyOwl page.")
			return show("", "")
		}
		return show(args[0], args[1])
	case "start":
		if alive() {
			fmt.Println("AnyOwl is already running.")
			return nil
		}
		if err := ensure(); err != nil {
			return err
		}
		fmt.Println("AnyOwl is running. Open the AnyOwl page with: " + myself())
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
		fmt.Println("\nThis address works once, within five minutes. To open it on another computer instead, do this there:\n\n" + there(at))
		return nil
	case "check":
		if len(args) != 1 {
			return errors.New("use: anyowl check <ai>, for example: anyowl check claude")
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
		fmt.Println("AnyOwl has stopped.")
		return nil
	case "restart":
		if err := stop(); err != nil {
			return err
		}
		if err := ensure(); err != nil {
			return err
		}
		fmt.Println("AnyOwl is running again.")
		return nil
	case "install":
		return install()
	case "owl": // On a Mac, a second AnyOwl shows the owl in the menu bar. The first one starts it.
		return tray.Child()
	case "renew": // The page starts this, from a copy that lies elsewhere. See hand in internal/web/renew.go.
		if len(args) < 5 {
			return errors.New("open the AnyOwl page to update AnyOwl")
		}
		return renew(args[0], args[1], args[2], args[3], args[4:])
	case "uninstall":
		all := len(args) == 1 && args[0] == "--all"
		if len(args) == 1 && args[0] == "--ask" { // From the list of apps in Windows, by the setup that AnyOwl had before the .msi.
			if boot.Packaged() { // That setup's AnyOwl is gone, and this one has its own place in the list.
				boot.Alone()
				return nil
			}
			yes, known := boot.Ask("Also delete your connections, API keys and history?\n\nIf you press No, they are here again when you install AnyOwl again.")
			if !known {
				return nil
			}
			all = yes
		} else if len(args) > 0 && !all {
			return errors.New("use: anyowl uninstall [--all]")
		}
		return uninstall(all)
	case "version", "--version", "-v":
		fmt.Println(keep.Name, keep.Version)
		return nil
	case "licences", "licenses":
		fmt.Print(licences)
		return nil
	case "help", "--help", "-h":
		fmt.Print(help)
		return nil
	}
	return errors.New("unknown command: " + name + "; see: anyowl help")
}

//go:embed THIRD-PARTY.txt
var licences string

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
		if h, _ := found(); !boot.Yields(h.PID) && !passes() {
			return nil
		}
		if err := stop(); err != nil {
			return err
		}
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

// passes tells whether the AnyOwl that runs is an older one than this. On Windows there can be two: for everyone on this computer, and from
// the Microsoft Store. Windows starts both when a person signs in, and the newer one goes on.
func passes() bool {
	h, _ := found()
	return boot.Packaged() && update.After(keep.Version, h.Version)
}

func settle() error {
	for range 100 {
		if alive() {
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return errors.New("AnyOwl did not start. To see the reason, run: anyowl run")
}

// meant are the page's codes in words, for a terminal.
var meant = map[string]string{
	"ai_unknown":       "there is no AI with this name. `anyowl status` shows your AIs, and the AnyOwl page shows all AIs",
	"links_many":       "other requests to connect are already waiting. Open the AnyOwl page to answer them: anyowl",
	"site_address":     "this is not the address of a website",
	"site_code":        "the website does not accept this code. Each code works once and for a short time. Get a new one on the website",
	"site_insecure":    "the website must use https",
	"site_no_door":     "this website does not support AnyOwl",
	"site_odd":         "AnyOwl does not understand the answer of this website",
	"site_unreachable": "AnyOwl cannot reach this website",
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
		return errors.New("AnyOwl is not running")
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
		return fmt.Errorf("AnyOwl answered with an error: %d %s", a.StatusCode, v.Code)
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
	// A package is installed for the whole computer. What belongs to this person is put into place when they open it. The same is true of
	// Homebrew on Linux: its formula puts the program here, and opening it first has it start at sign-in.
	if _, err := os.Stat(filepath.Join(home(), "installed")); boot.Managed() && (err != nil || !boot.Starts("/usr/bin/"+keep.Name)) ||
		runtime.GOOS == "linux" && boot.Way() == boot.ByBrew && err != nil {
		if err := install(); err != nil {
			return err
		}
	}
	if err := ensure(); err != nil {
		return err
	}
	at, err := page(site, code)
	if err != nil {
		return err
	}
	if boot.Afar() {
		fmt.Println("\nThe AnyOwl page opens on the computer where you sit. Do this there:\n\n" + there(at) + "\n\nFor a new address, type here: " + myself())
		return nil
	}
	if boot.Open(at) != nil {
		fmt.Println("Open this address in a browser on this computer. It works once, within five minutes:\n  " + at)
		fmt.Println("\nTo open it on another computer instead, do this there:\n\n" + there(at))
		return nil
	}
	fmt.Println("The AnyOwl page is open in your browser: http://127.0.0.1:" + port())
	return nil
}

// there says how the page of this computer opens on another one. It takes another port there, because that computer may have an AnyOwl too.
func there(at string) string {
	far := port()
	if n, err := strconv.Atoi(far); err == nil && n+10000 < 1<<16 {
		far = strconv.Itoa(n + 10000)
	}
	who, note := boot.Here()
	return fmt.Sprintf("1. Open a new terminal, and type this. It shows nothing: leave it open.\n     ssh -N -L %s:127.0.0.1:%s %s%s\n2. Open this address in the browser. It works once, within five minutes.\n     %s",
		far, port(), who, note, strings.Replace(at, ":"+port()+"/", ":"+far+"/", 1))
}

func status() error {
	if !alive() {
		return errors.New("AnyOwl is not running. Start it with: " + myself())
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
		Renew    *struct{ Version string }
		Settings struct{ Paused bool }
		Version  string
	}
	if err := call("GET", "/command/status", nil, &s); err != nil {
		return err
	}
	fmt.Printf("AnyOwl %s runs at http://127.0.0.1:%s\n", s.Version, port())
	if s.Renew != nil {
		fmt.Printf("AnyOwl %s is out. To update, open the AnyOwl page.\n", s.Renew.Version)
	}
	if s.Settings.Paused {
		fmt.Println("Everything is paused. To continue, press Resume on the AnyOwl page.")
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
			say = "turned off"
		case a.State.Trouble != nil:
			say = a.State.Trouble.Words
		case !a.State.SignedIn:
			say = "not signed in"
		}
		adapter := ""
		if a.State.Version != "" && a.State.Fit != ai.FitNone {
			adapter = ", " + fitting(a.State.Adapter, a.State.Fit)
		}
		fmt.Printf("  %-14s %-10s %s%s\n", a.Name, a.State.Version, say, adapter)
	}
	fmt.Println("\nApps")
	if len(s.Apps) == 0 {
		fmt.Println("  none yet")
	}
	for _, a := range s.Apps {
		how := "on this computer"
		if a.Kind == keep.Phone {
			how = "on your phone"
		} else if a.Line != nil {
			how = "connected"
			if !a.Line.On {
				how = "not connected"
				if a.Line.Trouble == "site_cut" {
					how = "disconnected by the website"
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

// fitting says how well this version of a program is known.
func fitting(since, fit string) string {
	if fit == ai.FitTested {
		return "adapter for " + since + " and newer"
	}
	return "a very new version, adapter for " + since + " and newer"
}

// check prints what an AI does with a real account, fit to be pasted where everyone can read it.
func check(id string) error {
	if err := ensure(); err != nil {
		return err
	}
	var v struct {
		Adapter string
		Checked []desk.Checked
		Fit     string
		Version string
	}
	fmt.Fprintln(os.Stderr, "Asking three short questions…")
	if err := call("POST", "/command/check/"+url.PathEscape(id), nil, &v); err != nil {
		return err
	}
	adapter := "an API"
	if v.Version != "" {
		adapter = "version " + v.Version + ", " + fitting(v.Adapter, v.Fit)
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
		return errors.New("some of the tests failed")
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
		return errors.New("this is not the WebSocket address of a website; " + use)
	}
	person := spec.Person{
		Ask:  func() { fmt.Println("     Now ask a question on your site.") },
		Stop: func() { fmt.Println("     Now stop the question.") },
		Shows: func(words string) error {
			if words != "" {
				fmt.Printf("     Your site should show: %s\n", words)
			}
			return nil
		},
	}
	if asks == "" {
		fmt.Println("You are the user of your site. When this test tells you to, ask a question on your site, or stop it. You have two minutes for each.")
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
			if words == "" || strings.Contains(words, "stopped") {
				return nil // It was ended to stop it, and shows nothing any more.
			}
			if strings.Contains(said.String(), "NOT THIS") || !strings.Contains(strings.Join(strings.Fields(said.String()), " "), words) {
				return fmt.Errorf("it should show %q, but it showed %q", words, said.String())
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
		return errors.New("some cases failed. The folder spec/cases contains all cases")
	}
	return nil
}

func stop() error {
	h, ok := found()
	if !ok || !alive() {
		return nil
	}
	if call("POST", "/command/stop", nil, nil) != nil {
		// It may have ended by itself just now: then there is nothing left to stop.
		if err := boot.End(h.PID); err != nil && alive() {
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
	return errors.New("AnyOwl does not stop")
}

func install() error {
	self, err := boot.Self()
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
	k, err := keep.Open(home())
	if err != nil {
		return err
	}
	if err := k.SetPaths(paths); err != nil {
		return err
	}
	// The application comes first: a Mac shows its name beside what starts at sign-in.
	wrong := boot.Register(self)
	note, err := boot.Install(self)
	if err != nil {
		return err
	}
	if err := settle(); err != nil {
		return err
	}
	if wrong != nil {
		note += "\nThe AnyOwl button on websites may not work: " + wrong.Error()
	} else {
		_ = keep.WriteFile(filepath.Join(home(), "installed"), []byte(boot.Placed()))
	}
	fmt.Println("AnyOwl " + note)
	fmt.Println("Open the AnyOwl page with: " + myself())
	if boot.Afar() {
		fmt.Println("Remove AnyOwl with: " + myself() + " uninstall")
	}
	if _, err := exec.LookPath(keep.Name); err != nil && runtime.GOOS != "windows" {
		if exe, err := os.Executable(); err == nil {
			fmt.Printf("To use the command %s everywhere, add this line to the profile of your shell:\n  export PATH=\"%s:$PATH\"\n", keep.Name, filepath.Dir(exe))
		}
	}
	return nil
}

// setUp is what happens when a person opens the file that they downloaded: it puts AnyOwl into its place, starts it and opens the page.
// Quiet is for WinGet, which shows by itself how far it is.
func setUp(quiet bool) error {
	if err := stop(); err != nil {
		return err
	}
	at, err := boot.Settle(update.After)
	if err != nil {
		return err
	}
	for _, do := range []string{"install", "open"} {
		if quiet && do == "open" {
			break
		}
		if out, err := boot.Quiet(at, do).CombinedOutput(); err != nil {
			return errors.New(keep.Clip(strings.TrimSpace(string(out)), 600))
		}
	}
	return nil
}

func uninstall(all bool) error {
	way := boot.Way() // Asked now: afterwards the program itself may be gone, and with it the answer.
	boot.Uninstall(false)
	if err := stop(); err != nil {
		return err
	}
	if err := takeOut(all); err != nil {
		return err
	}
	if runtime.GOOS == "linux" && way == boot.ByBrew {
		boot.ForgetBrew() // The program itself lay in Homebrew's folder. Its list goes too, so that nothing is left half removed.
	} else if more := boot.StillBrewed(); more != "" {
		fmt.Println(more)
	}
	return nil
}

// takeOut deletes the program itself. Nothing of it runs any more, or it is the last thing that it does.
func takeOut(all bool) error {
	_ = os.Remove(filepath.Join(home(), "installed"))
	if all {
		web.ClearApps(home())
		if err := os.RemoveAll(home()); err != nil {
			return err
		}
	}
	gone := "AnyOwl was removed."
	self, err := boot.Self()
	if err != nil && !(boot.Managed() && boot.Gone()) {
		return err
	}
	if err != nil {
		self = "" // The system has removed the program before.
	} else if boot.Managed() {
		gone = "AnyOwl has stopped and no longer starts by itself. To remove the program too: " + boot.RemoveSaid()
	} else if _, err := os.Stat(filepath.Join(filepath.Dir(self), "go.mod")); err == nil {
		gone += " The program you built is still there: " + self
	} else if err := boot.RemoveSelf(self); err != nil {
		return err
	}
	fmt.Println(gone)
	if !all {
		fmt.Println("Your connections, API keys, conversations and history are still in " + home() + ". To delete them too, delete that folder.")
	}
	fmt.Println("AnyOwl did not change any data of Claude Code, Codex or the other AI programs.")
	return nil
}

// renew has the system or Homebrew install a newer version, and stays until AnyOwl runs again: the newer one or, if that did not work, the
// one that was here. The page shows what it writes down.
func renew(way, program, version, file string, by []string) error {
	p := update.Program{Dir: home()}
	runs := func() string {
		if h, ok := found(); ok && alive() {
			return h.Version
		}
		return ""
	}
	var out []byte
	var err error
	var users []string
	failed := (*exec.ExitError)(nil)
	for range 3 {
		if way == boot.ByMSI {
			// Windows cannot replace a program that runs, and one that has just ended is in use for a moment longer.
			_ = stop()
			free := false
			for i := 0; i < 40 && !free; i++ {
				if free = boot.Free(program); !free {
					time.Sleep(250 * time.Millisecond)
				}
			}
			if users = boot.Users(program); !free && len(users) > 0 {
				err = errors.New("another program uses the files") // Then nothing is touched.
				break
			}
		}
		out, err = exec.Command(by[0], by[1:]...).CombinedOutput()
		// 1618: Windows is installing something else. 1603: something held a file, as a program that looks for viruses does.
		if way != boot.ByMSI || !errors.As(err, &failed) || failed.ExitCode() != 1603 && failed.ExitCode() != 1618 {
			break
		}
		users = boot.Users(program)
		time.Sleep(4 * time.Second)
	}
	for i := range 60 {
		now := runs()
		if now == version {
			return nil
		}
		if now != "" && (err != nil || i > 20) {
			break // The old one goes on.
		}
		if err != nil && i == 4 || i == 20 { // Nothing runs, and nothing started it.
			if _, e := os.Stat(program); e != nil && way == boot.ByBrew {
				b, _ := os.ReadFile(os.Args[0])
				_ = os.WriteFile(program, b, 0o755)
			}
			_ = boot.Detach(program, "run")
		}
		time.Sleep(500 * time.Millisecond)
	}
	number, wrote := 0, strings.TrimSpace(string(out))
	if errors.As(err, &failed) {
		number = failed.ExitCode()
	}
	if way == boot.ByMSI {
		wrote = boot.Wrote(file)
	}
	r := update.Renewed{To: version, Code: update.WhyNot(number, wrote, users), By: strings.Join(users, ", ")}
	if err == nil && way == boot.ByBrew {
		r.Code = update.Same
	}
	if way == boot.ByMSI && number != 0 {
		r.Said = fmt.Sprintf("Windows Installer %d", number)
	}
	p.WriteLog(version, r.Code, r.Said, "Uses a file of AnyOwl: "+r.By, wrote)
	return p.Note(r)
}

// look asks once a day whether there is a newer AnyOwl or newer adapters, unless the person does not want it. Who went back to the old
// adapters keeps those.
func look(ctx context.Context, k *keep.Keeper, s *web.Server) {
	for wait := 2 * time.Minute; ; wait = 24 * time.Hour {
		select {
		case <-time.After(wait):
		case <-ctx.Done():
			return
		}
		s.LookForNewer(ctx)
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
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	boot.Alone()
	boot.List(keep.Version)
	// Opening the folder tidies it, so only the one that runs may.
	free, ok := boot.Lock(dir)
	if !ok && boot.Packaged() && settle() == nil && passes() && stop() == nil {
		free, ok = boot.Lock(dir)
	}
	if !ok {
		return errors.New("AnyOwl is already running")
	}
	free = sync.OnceFunc(free)
	defer free()
	k, err := keep.Open(dir)
	if err != nil {
		return err
	}
	k.Debug().Log("start", "version", keep.Version, "system", runtime.GOOS+"/"+runtime.GOARCH, "pid", os.Getpid())
	specs, wrong := ai.Load(adapters.Files)
	for _, w := range wrong {
		k.Debug().Log("adapter_not_loaded", "error", w)
		fmt.Fprintln(os.Stderr, "AnyOwl: an adapter was not loaded:", w)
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
	s.New(whatIsNew)
	s.TidyApps()
	s.Samples(ctx)
	s.Newer = newer
	s.Program = update.Program{Dir: dir}
	left := make(chan bool, 1)
	s.Leave = func(all bool) {
		select {
		case left <- all:
		default:
		}
		end()
	}
	go thrown(ctx, s.Leave)
	var again atomic.Bool
	s.Again = func() {
		again.Store(true)
		end()
	}
	go func() {
		for !again.Load() {
			select {
			case <-time.After(10 * time.Second):
			case <-ctx.Done():
				return
			}
			if boot.Newer() && len(d.Going()) == 0 {
				s.Again()
			}
		}
	}()
	go s.FollowRenewal()
	go look(ctx, k, s)
	if err := web.Key(k); err != nil {
		return err
	}
	s.Proof = keep.Random(32)
	s.DropSmallTalk()
	b, _ := json.Marshal(here{PID: os.Getpid(), Port: at, Secret: s.Proof, Version: keep.Version})
	if err := keep.WriteFile(filepath.Join(dir, "daemon.json"), b); err != nil {
		return err
	}
	defer os.Remove(filepath.Join(dir, "daemon.json"))
	server := &http.Server{Handler: s.Handler(), ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute}
	go d.Shelf.LookAll(ctx)
	go d.Shelf.Watch(ctx, s.Seen)
	go s.WatchApps(ctx)
	lines.OpenAll()
	if p, err := phone.New(ctx, k, d, lines); err == nil {
		s.UsePhones(p)
	} else {
		k.Debug().Log("phone_unavailable", "error", err.Error())
		fmt.Fprintln(os.Stderr, "AnyOwl: phones cannot connect:", err)
	}
	owl := make(chan struct{})
	go func() { s.Owl(ctx); close(owl) }()
	fmt.Printf("AnyOwl %s at http://127.0.0.1:%d\n", keep.Version, at)
	failed := make(chan error, 1)
	go func() { failed <- server.Serve(l) }()
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	k.Debug().Log("stop")
	d.Halt()
	k.Close()
	last, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = server.Shutdown(last)
	select {
	case <-owl: // It must not stay beside the clock when nothing runs any more.
	case <-last.Done():
	}
	select {
	case all := <-left:
		_ = os.Remove(filepath.Join(dir, "daemon.json"))
		free()
		if boot.Packaged() && boot.Gone() {
			boot.Next()
			return nil
		}
		boot.Uninstall(true)
		err := takeOut(all)
		boot.ForgetBrew()
		return err
	default:
	}
	if again.Load() {
		_ = os.Remove(filepath.Join(dir, "daemon.json"))
		free()
		boot.Next()
	}
	return nil
}

// thrown ends AnyOwl once the system has removed it: on a Mac by the person's putting it into the Bin, and as a package on Windows and Linux.
func thrown(ctx context.Context, leave func(all bool)) {
	for missed := 0; missed < 6; missed++ {
		select {
		case <-time.After(10 * time.Second):
		case <-ctx.Done():
			return
		}
		if _, err := os.Stat(filepath.Join(home(), "installed")); err != nil && !boot.Packaged() && !boot.Managed() || !boot.Gone() {
			missed = -1
		}
	}
	leave(false)
}
