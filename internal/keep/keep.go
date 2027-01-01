// Package keep holds what AnyOwl remembers: which apps are linked, what each may do, and what was done.
// Everything is in one folder that only the person can read.
package keep

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
)

const (
	// Name is what the program is called everywhere: its folder, its command, its place in the start list. Title is how people read it.
	Name  = "anyowl"
	Title = "AnyOwl"
	// Port is where the page and the local door are. It is fixed so that a site can send the person to it.
	Port = 7717
	// Protocol is raised when something an app relies on changes.
	Protocol = 1
)

// Version is set when a release is built.
var Version = "0.1.0-dev"

// Made is the day of the newest change in this program, as 2026-12-31. A build puts it in; without one it is empty.
var Made string

// Folder is a place an app may have an AI work in.
type Folder struct {
	Path  string `json:"path"`
	Write bool   `json:"write"`
}

// What an app may do beyond reading and writing in its folders: run commands and use the tools the person connected to their AI.
const (
	CommandsNo     = "no"
	CommandsAsk    = "ask"        // Every command waits for the person.
	CommandsEither = "ask_or_box" // As ask; an AI that cannot ask runs them in its sandbox.
	CommandsBox    = "box"        // Commands run unasked, shut in the folder by the system's own sandbox.
	CommandsYes    = "yes"        // As when the person uses the AI themself: nothing is asked.
)

// Commands are the ways, the least first.
var Commands = []string{CommandsNo, CommandsAsk, CommandsEither, CommandsBox, CommandsYes}

// Less gives the one of two ways that allows less. A way that is not known allows nothing.
func Less(a, b string) string {
	return Commands[max(0, min(slices.Index(Commands, a), slices.Index(Commands, b)))]
}

// Rights is all an app may do. The zero value is questions and answers in words, and nothing else.
type Rights struct {
	Commands    string            `json:"commands"`
	CommandsFor map[string]string `json:"commandsFor,omitempty"` // For the AIs named here, instead of Commands.
	Folders     []Folder          `json:"folders"`
	Most        int               `json:"most"`
	Share       int               `json:"share,omitempty"`  // Percent of the plan after which this app is not answered; 0 for all of it.
	Tokens      int64             `json:"tokens,omitempty"` // Tokens a day; 0 for no limit.
	Web         bool              `json:"web"`
	Choose      bool              `json:"choose,omitempty"` // The app itself may say, for each question, which AI and model answer.
	AIs         []string          `json:"ais,omitempty"`    // The AIs it may choose from; empty for every one that is not paid for by the question.
}

// For is how the app may have one AI run commands.
func (r Rights) For(ai string) string {
	if way, ok := r.CommandsFor[ai]; ok {
		return Less(way, CommandsYes)
	}
	return Less(r.Commands, CommandsYes)
}

const (
	Local = "local"
	Site  = "site"
	Phone = "phone" // An app on the person's phone. It may do no more than a site.
)

// Acts tells whether the app may run commands with any AI.
func (r Rights) Acts() bool {
	for id := range r.CommandsFor {
		if r.For(id) != CommandsNo {
			return true
		}
	}
	return Less(r.Commands, CommandsYes) != CommandsNo
}

// App is something the person linked: a program on this computer, or a site.
type App struct {
	About   string    `json:"about,omitempty"`
	Account string    `json:"account,omitempty"` // Whose account it is at the site, as the site says. For a phone, which phone.
	AI      string    `json:"ai,omitempty"`      // The AI the person chose for it; empty for the first that can.
	Came    time.Time `json:"came,omitzero"`     // When it last came from the phone.
	ID      string    `json:"id"`
	Kind    string    `json:"kind"`
	Model   string    `json:"model,omitempty"`
	Effort  string    `json:"effort,omitempty"` // How hard it thinks for this app, where the question did not say.
	Name    string    `json:"name"`
	Paused  bool      `json:"paused"`
	Rights  Rights    `json:"rights"`
	Since   time.Time `json:"since"`
	Site    string    `json:"site,omitempty"`   // The address of the site's door. For a phone, where it finds this computer.
	Secret  string    `json:"secret,omitempty"` // What the site gave us to come back with, or what a phone and we share.
	Shade   int       `json:"shade,omitempty"`  // Which colour it has on the person's page while it asks, from 1 to Shades.
	Token   string    `json:"token,omitempty"`  // Digest of the token we gave; local apps only.
	Used    Used      `json:"used"`
}

// Used counts one day's questions.
type Used struct {
	Count  int    `json:"count"`
	Tokens int64  `json:"tokens,omitempty"`
	Day    string `json:"day"`
}

// AI is what the person set for one AI.
type AI struct {
	Address  string            `json:"address,omitempty"`
	Env      map[string]string `json:"env,omitempty"`
	Extra    []string          `json:"extra,omitempty"`
	Here     string            `json:"here,omitempty"`  // Where its program was when it last worked.
	Model    string            `json:"model,omitempty"` // The one it uses when neither the app nor the person chose one for it.
	Name     string            `json:"name,omitempty"`  // What the person calls it, where it is a service of their own.
	Off      bool              `json:"off,omitempty"`
	Effort   string            `json:"effort,omitempty"`   // How hard it thinks when neither the app nor the question said: one of the efforts that AI offers.
	ToolsOff []string          `json:"toolsOff,omitempty"` // Tool kinds the person switched off for this AI, for every app. Empty: all on.
	Path     string            `json:"path,omitempty"`
	Search   bool              `json:"search,omitempty"` // Whether it may search the web where its company takes money for each search, or another company searches.
}

type state struct {
	AIs   map[string]AI `json:"ais"`
	Apps  []*App        `json:"apps"`
	Paths []string      `json:"paths"` // Where the person's own terminal finds programs.
	Settings
}

// Done is a line of the log.
type Done struct {
	Answer string    `json:"answer,omitempty"`
	App    string    `json:"app"`
	At     time.Time `json:"at"`
	Code   string    `json:"code,omitempty"`
	Did    []Did     `json:"did,omitempty"`
	AI     string    `json:"ai,omitempty"`
	Folder string    `json:"folder,omitempty"`
	ID     string    `json:"id"`
	In     int64     `json:"in,omitempty"`     // The tokens it took, where the AI says.
	Cached int64     `json:"cached,omitempty"` // Those among In that came from the AI's cache.
	Model  string    `json:"model,omitempty"`
	Ms     int64     `json:"ms"`
	Out    int64     `json:"out,omitempty"`
	Name   string    `json:"name"`
	Text   string    `json:"text,omitempty"`
	Said   string    `json:"said,omitempty"`  // What went wrong, in the AI's own words.
	Times  int       `json:"times,omitempty"` // How often the same was refused, when that was more than once.
	Title  string    `json:"title"`
}

// Did is one thing an AI did while it answered.
type Did struct {
	OK   bool   `json:"ok"`
	Tool string `json:"tool"`
	What string `json:"what"`
}

const (
	logLines = 400
	logDays  = 14
)

// Keeper is the folder and what is in it.
type Keeper struct {
	Dir string
	// Mended names the file that could not be read, when there was one.
	Mended string
	mu     sync.Mutex
	now    state
	log    []Done
	file   *os.File
	usage  usage
}

// Home is the folder, unless the environment names another (tests, or two people sharing an account).
func Home() (string, error) {
	if d := os.Getenv("ANYOWL_HOME"); d != "" {
		return filepath.Abs(d)
	}
	h, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(h, "."+Name), nil
}

// Open reads the folder, making it when it is not there.
func Open(dir string) (*Keeper, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	// It may have been there with wider doors.
	_ = os.Chmod(dir, 0o700)
	k := &Keeper{Dir: dir}
	b, err := os.ReadFile(filepath.Join(dir, "state.json"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if err == nil {
		if err := json.Unmarshal(b, &k.now); err != nil {
			k.mend(err)
		} else {
			_ = WriteFile(filepath.Join(dir, "state.last-good.json"), b)
		}
		// The sample apps come with a first start only. One that was here before them is not given any.
		if k.now.Samples == nil {
			k.now.Samples = []string{}
		}
	}
	if k.now.AIs == nil {
		k.now.AIs = map[string]AI{}
	}
	// What was being written when the computer went off.
	left, _ := filepath.Glob(filepath.Join(dir, ".new-*"))
	for _, f := range left {
		_ = os.Remove(f)
	}
	k.now.WebSeen = k.now.WebSeen || !slices.ContainsFunc(k.now.Apps, func(a *App) bool { return !a.Rights.Web })
	for _, a := range k.now.Apps {
		if a.Shade == 0 {
			a.Shade = k.shade() // It was connected before apps had one.
		}
	}
	k.readLog()
	k.readUsage()
	old := time.Now().AddDate(0, 0, -talkDays)
	k.dropTalks(func(t Talk) bool { return t.At.Before(old) })
	return k, nil
}

// mend is for a file that cannot be read: it is put aside, never written over, the last good one is taken, and nothing is
// answered until the person has looked.
func (k *Keeper) mend(why error) {
	at := filepath.Join(k.Dir, "state.json")
	aside := fmt.Sprintf("state.broken-%d.json", time.Now().Unix())
	_ = os.Rename(at, filepath.Join(k.Dir, aside))
	k.now = state{}
	if b, err := os.ReadFile(filepath.Join(k.Dir, "state.last-good.json")); err == nil {
		if json.Unmarshal(b, &k.now) != nil {
			k.now = state{}
		}
	}
	k.now.Paused = true
	k.Mended = aside
	fmt.Fprintf(os.Stderr, "%s: state.json could not be read (%v). The file was saved as %s. Everything is paused.\n", Name, why, aside)
}

func (k *Keeper) save() error {
	b, err := json.MarshalIndent(k.now, "", " ")
	if err != nil {
		return err
	}
	return WriteFile(filepath.Join(k.Dir, "state.json"), b)
}

// WriteFile replaces a file whole, readable by the person alone.
func WriteFile(path string, b []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".new-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_ = f.Chmod(0o600) // CreateTemp does so already; Windows keeps the folder's own rule.
	if _, err = f.Write(b); err == nil {
		err = f.Sync()
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	// On Windows a scanner may hold the old file for a moment.
	for i := 0; ; i++ {
		if err = os.Rename(f.Name(), path); err == nil || i == 20 {
			return err
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// Code is a secret for people: n letters and digits, none of which is taken for another.
func Code(n int) string {
	const letters = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"
	b := make([]byte, n)
	for i := range b {
		k, err := rand.Int(rand.Reader, big.NewInt(int64(len(letters))))
		if err != nil {
			panic(err)
		}
		b[i] = letters[k.Int64()]
	}
	return string(b)
}

// Random gives n random bytes as text that fits in an address.
func Random(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

// UUID is a random one, for programs that take no other name.
func UUID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	b[6], b[8] = b[6]&0x0f|0x40, b[8]&0x3f|0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
}

func digest(s string) string {
	d := sha256.Sum256([]byte(s))
	return hex.EncodeToString(d[:])
}

// Apps

func (a *App) copy() App {
	c := *a
	c.Rights.Folders = append([]Folder{}, a.Rights.Folders...)
	return c
}

// Apps lists what is linked, oldest first.
func (k *Keeper) Apps() []App {
	k.mu.Lock()
	defer k.mu.Unlock()
	out := make([]App, 0, len(k.now.Apps))
	for _, a := range k.now.Apps {
		out = append(out, a.copy())
	}
	return out
}

func (k *Keeper) find(id string) *App {
	for _, a := range k.now.Apps {
		if a.ID == id {
			return a
		}
	}
	return nil
}

// App gives one app as it stands now.
func (k *Keeper) App(id string) (App, bool) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if a := k.find(id); a != nil {
		return a.copy(), true
	}
	return App{}, false
}

// ByToken finds the local app a token was given to.
func (k *Keeper) ByToken(token string) (App, bool) {
	d := []byte(digest(token))
	k.mu.Lock()
	defer k.mu.Unlock()
	for _, a := range k.now.Apps {
		if a.Token != "" && subtle.ConstantTimeCompare([]byte(a.Token), d) == 1 {
			return a.copy(), true
		}
	}
	return App{}, false
}

// Shades is how many colours the page has for apps.
const Shades = 10

// shade is the colour that the fewest apps have, so that an app keeps its own and the first ten all differ.
func (k *Keeper) shade() int {
	has := make([]int, Shades)
	for _, a := range k.now.Apps {
		if a.Shade > 0 {
			has[(a.Shade-1)%Shades]++
		}
	}
	return slices.Index(has, slices.Min(has)) + 1
}

// Add links an app and, for one on this computer, gives the token that is shown once.
func (k *Keeper) Add(a App) (App, string, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	a.ID, a.Since, a.Shade = Random(9), time.Now(), k.shade()
	token := ""
	if a.Kind == Local {
		token = "owl_" + Random(32)
		a.Token = digest(token)
	}
	k.now.Apps = append(k.now.Apps, &a)
	if err := k.save(); err != nil {
		k.now.Apps = k.now.Apps[:len(k.now.Apps)-1]
		return App{}, "", err
	}
	return a.copy(), token, nil
}

// Change alters one app and writes it down.
func (k *Keeper) Change(id string, f func(*App)) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	a := k.find(id)
	if a == nil {
		return os.ErrNotExist
	}
	f(a)
	return k.save()
}

// Drop forgets an app and its conversations.
func (k *Keeper) Drop(id string) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	kept := k.now.Apps[:0]
	for _, a := range k.now.Apps {
		if a.ID != id {
			kept = append(kept, a)
		}
	}
	k.now.Apps = kept
	k.dropTalks(func(t Talk) bool { return t.App == id })
	if err := k.save(); err != nil {
		return err
	}
	// The copy that is taken when this file breaks must not bring the app back.
	if b, err := os.ReadFile(filepath.Join(k.Dir, "state.json")); err == nil {
		return WriteFile(filepath.Join(k.Dir, "state.last-good.json"), b)
	}
	return nil
}

func today() string { return time.Now().Format("2006-01-02") }

// UsedToday is how many questions an app asked since midnight.
func (a App) UsedToday() int {
	if a.Used.Day == today() {
		return a.Used.Count
	}
	return 0
}

// TokensToday is how much an app used since midnight, as far as its AIs said.
func (a App) TokensToday() int64 {
	if a.Used.Day == today() {
		return a.Used.Tokens
	}
	return 0
}

// CountToday is how many questions it asked since then.
func (a App) CountToday() int {
	if a.Used.Day == today() {
		return a.Used.Count
	}
	return 0
}

// Spend adds what an answer took.
func (k *Keeper) Spend(id string, tokens int64) {
	if tokens <= 0 {
		return
	}
	_ = k.Change(id, func(a *App) {
		if d := today(); a.Used.Day != d {
			a.Used = Used{Day: d}
		}
		a.Used.Tokens += tokens
	})
}

// Count takes one of today's questions. False when there is none left.
func (k *Keeper) Count(id string) bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	a := k.find(id)
	if a == nil {
		return false
	}
	if d := today(); a.Used.Day != d {
		a.Used = Used{Day: d}
	}
	if a.Used.Count >= a.Rights.Most {
		return false
	}
	a.Used.Count++
	_ = k.save() // On a full disk it still counts, for as long as this runs.
	return true
}

// Settings

// Settings is what the person set for all apps together.
type Settings struct {
	NoFetch bool     `json:"noFetch"` // Do not look for newer adapters by itself.
	MoveOn  bool     `json:"moveOn"`  // Take the next AI in Order when one's limit is used up. Off unless the person turns it on: another company sees the words.
	NoWords bool     `json:"noWords"` // Leave the words themselves out of the log.
	NoOwl   bool     `json:"noOwl"`   // Show no owl beside the clock.
	Meet    string   `json:"meet"`    // Where phones find this computer, when it is not the usual place.
	Relay   string   `json:"relay"`   // The person's own TURN server, for networks that let no direct line through. Its password is with the keys.
	RelayAs string   `json:"relayAs"` // The user name there.
	OwlSeen bool     `json:"owlSeen"` // The person has been told where it is.
	WebSeen bool     `json:"webSeen"` // The person was asked whether the apps from before may search the web. New ones are asked about when they come.
	Order   []string `json:"order"`   // Which AI is taken first where the person chose none for an app.
	Paused  bool     `json:"paused"`
	Samples []string `json:"samples"` // The sample apps the person still has. Nil only before the first start has decided; one taken away is struck out and never brought back.
}

func (k *Keeper) Settings() Settings {
	k.mu.Lock()
	defer k.mu.Unlock()
	s := k.now.Settings
	s.Order = append([]string{}, s.Order...)
	if s.Samples != nil {
		s.Samples = append([]string{}, s.Samples...)
	}
	return s
}

func (k *Keeper) Set(s Settings) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.now.Settings = s
	return k.save()
}

// Paths are the folders of the person's own PATH, noted when it was installed: what starts at sign-in is given a shorter one.
func (k *Keeper) Paths() []string {
	k.mu.Lock()
	defer k.mu.Unlock()
	return append([]string(nil), k.now.Paths...)
}

func (k *Keeper) SetPaths(p []string) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.now.Paths = p
	return k.save()
}

// AI gives what was set for one AI.
func (k *Keeper) AI(id string) AI {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.now.AIs[id]
}

func (k *Keeper) SetAI(id string, a AI) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.now.AIs[id] = a
	return k.save()
}

// NoteHere remembers where the program of an AI was when it worked.
func (k *Keeper) NoteHere(id, path string) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if a := k.now.AIs[id]; a.Here != path {
		a.Here = path
		k.now.AIs[id] = a
		_ = k.save()
	}
}

// Keys are kept apart from everything else, and are never shown again once they are typed.

func (k *Keeper) keysPath() string { return filepath.Join(k.Dir, "keys.json") }

func (k *Keeper) keys() (map[string]string, error) {
	out := map[string]string{}
	b, err := os.ReadFile(k.keysPath())
	if errors.Is(err, os.ErrNotExist) {
		return out, nil
	}
	if err == nil && json.Unmarshal(b, &out) != nil {
		out = map[string]string{} // Nothing in it can be used any more.
	}
	return out, err
}

func (k *Keeper) Key(ai string) string {
	k.mu.Lock()
	defer k.mu.Unlock()
	all, _ := k.keys()
	return all[ai]
}

// SetKey keeps a key, or forgets it when it is empty.
func (k *Keeper) SetKey(ai, key string) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	all, err := k.keys()
	if err != nil {
		return err // Writing now would lose the other keys.
	}
	if key == "" {
		delete(all, ai)
	} else {
		all[ai] = key
	}
	b, err := json.Marshal(all)
	if err != nil {
		return err
	}
	return WriteFile(k.keysPath(), b)
}

// Conversations

// Turn is a question and its answer.
type Turn struct {
	Answer string `json:"answer"`
	Text   string `json:"text"`
}

// Count is a number of tokens: read, written, and those among the read that came from a cache.
type Count struct {
	In     int64 `json:"in"`
	Out    int64 `json:"out"`
	Cached int64 `json:"cached"`
}

// Talk is a conversation an app may go on with. The AI's own name for it never leaves this computer.
type Talk struct {
	AI     string    `json:"ai"`
	App    string    `json:"app"`
	At     time.Time `json:"at"`
	Count  Count     `json:"count,omitzero"` // What its program had counted by then, where it counts the whole conversation.
	Folder string    `json:"folder"`
	Real   string    `json:"real,omitempty"`
	System string    `json:"system,omitempty"`
	Turns  []Turn    `json:"turns,omitempty"` // For an AI that keeps nothing itself.
}

const (
	talkDays = 60
	talkID   = "c_"
)

var talkShape = regexp.MustCompile(`^c_[\w-]{16}$`)

func (k *Keeper) talkPath(id string) string { return filepath.Join(k.Dir, "talks", id+".json") }

func (k *Keeper) readTalk(id string) (Talk, bool) {
	var t Talk
	// The name comes from an app: it must be one of ours, and never a path.
	if !talkShape.MatchString(id) {
		return t, false
	}
	b, err := os.ReadFile(k.talkPath(id))
	return t, err == nil && json.Unmarshal(b, &t) == nil
}

// Talk finds a conversation of this app's. Another app's is not found.
func (k *Keeper) Talk(app, id string) (Talk, bool) {
	k.mu.Lock()
	defer k.mu.Unlock()
	t, ok := k.readTalk(id)
	return t, ok && t.App == app
}

// KeepTalk writes a conversation down, under the name it had or a new one.
func (k *Keeper) KeepTalk(id string, t Talk) (string, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if id == "" {
		id = talkID + Random(12)
	}
	t.At = time.Now()
	if err := os.MkdirAll(filepath.Join(k.Dir, "talks"), 0o700); err != nil {
		return "", err
	}
	b, err := json.Marshal(t)
	if err != nil {
		return "", err
	}
	return id, WriteFile(k.talkPath(id), b)
}

// DropTalk forgets one conversation of an app's.
func (k *Keeper) DropTalk(app, id string) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	if t, ok := k.readTalk(id); !ok || t.App != app {
		return os.ErrNotExist
	}
	return os.Remove(k.talkPath(id))
}

func (k *Keeper) dropTalks(which func(Talk) bool) {
	files, _ := filepath.Glob(filepath.Join(k.Dir, "talks", "c_*.json"))
	for _, f := range files {
		if t, ok := k.readTalk(strings.TrimSuffix(filepath.Base(f), ".json")); !ok || which(t) {
			_ = os.Remove(f)
		}
	}
}

// The log

func (k *Keeper) logPath() string { return filepath.Join(k.Dir, "log.jsonl") }

func (k *Keeper) readLog() {
	b, err := os.ReadFile(k.logPath())
	if err != nil {
		return
	}
	old := time.Now().AddDate(0, 0, -logDays)
	s := bufio.NewScanner(bytes.NewReader(b))
	s.Buffer(nil, 4<<20)
	for s.Scan() {
		var d Done
		if json.Unmarshal(s.Bytes(), &d) == nil && d.At.After(old) {
			k.log = append(k.log, d)
		}
	}
	k.trim()
	k.rewrite()
}

// trim takes the oldest lines out, always from the app that has the most: no app can push out what another did.
func (k *Keeper) trim() {
	lines := map[string]int{}
	for _, d := range k.log {
		lines[d.App]++
	}
	gone := map[string]int{}
	for n := len(k.log) - logLines; n > 0; n-- {
		most := ""
		for a := range lines {
			if lines[a] > lines[most] || lines[a] == lines[most] && a > most {
				most = a
			}
		}
		lines[most]--
		gone[most]++
	}
	kept := make([]Done, 0, logLines)
	for _, d := range k.log {
		if gone[d.App] > 0 {
			gone[d.App]--
			continue
		}
		kept = append(kept, d)
	}
	k.log = kept
}

func (k *Keeper) rewrite() {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	for _, d := range k.log {
		_ = e.Encode(d)
	}
	if k.file != nil {
		_ = k.file.Close()
		k.file = nil
	}
	_ = WriteFile(k.logPath(), b.Bytes())
}

// Clip shortens a text for the log without cutting a letter in half.
func Clip(s string, most int) string {
	if len(s) <= most {
		return s
	}
	return strings.ToValidUTF8(s[:most], "") + "…"
}

// Shown makes a stranger's text show everything that is in it: what cannot be seen, and what turns the direction of writing round, is
// written out.
func Shown(s string) string {
	var b strings.Builder
	for _, r := range strings.ToValidUTF8(s, "\ufffd") {
		if r != '\n' && r != '\t' && (unicode.IsControl(r) || unicode.In(r, unicode.Cf, unicode.Zl, unicode.Zp, unicode.Co)) {
			fmt.Fprintf(&b, "⟨U+%04X⟩", r)
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// Note adds a line to the log.
func (k *Keeper) Note(d Done) {
	k.mu.Lock()
	defer k.mu.Unlock()
	// One that is refused over and over is one line.
	if d.AI == "" && d.Code != "" {
		for i := len(k.log) - 1; i >= 0 && d.At.Sub(k.log[i].At) < time.Hour; i-- {
			if o := &k.log[i]; o.App == d.App && o.AI == "" && o.Code == d.Code {
				o.Times = max(1, o.Times) + 1
				return
			}
		}
	}
	k.log = append(k.log, d)
	if len(k.log) > logLines+100 {
		k.trim()
		k.rewrite()
		return
	}
	if k.file == nil {
		f, err := os.OpenFile(k.logPath(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
		if err != nil {
			return
		}
		k.file = f
	}
	if b, err := json.Marshal(d); err == nil {
		_, _ = k.file.Write(append(b, '\n'))
	}
}

// Last is when an app was last answered, as far as the log goes back.
func (k *Keeper) Last(app string) time.Time {
	k.mu.Lock()
	defer k.mu.Unlock()
	for i := len(k.log) - 1; i >= 0; i-- {
		if k.log[i].App == app && k.log[i].AI != "" {
			return k.log[i].At
		}
	}
	return time.Time{}
}

// Log gives the newest lines first.
func (k *Keeper) Log(most int) []Done {
	k.mu.Lock()
	defer k.mu.Unlock()
	out := []Done{}
	for i := len(k.log) - 1; i >= 0 && len(out) < most; i-- {
		out = append(out, k.log[i])
	}
	return out
}

// Close lets go of the log's file. What is noted after it opens it again.
func (k *Keeper) Close() {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.rewrite()
}

// ClearLog empties the log, on the disk too.
func (k *Keeper) ClearLog() {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.log = nil
	k.rewrite()
}

// Folders

// CheckFolder makes a folder's path whole, and refuses those that hold everything: the disk, the home, and anyowl's own.
func (k *Keeper) CheckFolder(path string) (string, error) {
	if !filepath.IsAbs(path) {
		return "", errors.New("folder_relative")
	}
	if strings.HasPrefix(path, `\\`) || strings.HasPrefix(path, "//") {
		return "", errors.New("folder_network") // A share, or another way to write a folder of this computer.
	}
	real, err := filepath.EvalSymlinks(filepath.Clean(path))
	if err != nil {
		return "", errors.New("folder_missing")
	}
	if i, err := os.Stat(real); err != nil || !i.IsDir() {
		return "", errors.New("folder_missing")
	}
	own, err := filepath.EvalSymlinks(k.Dir)
	if err != nil {
		own = k.Dir
	}
	holds := []string{own}
	if h, err := os.UserHomeDir(); err == nil {
		if r, err := filepath.EvalSymlinks(h); err == nil {
			h = r
		}
		holds = append(holds, h)
		for _, d := range secretFolders {
			p := filepath.Join(h, filepath.FromSlash(d))
			if within(real, p) {
				return "", errors.New("folder_secret")
			}
			holds = append(holds, p)
		}
	}
	for _, h := range holds {
		if within(h, real) {
			return "", errors.New("folder_wide")
		}
	}
	if within(real, own) {
		return "", errors.New("folder_secret")
	}
	return real, nil
}

// secretFolders are where other programs keep what lets them in, under the person's own folder.
var secretFolders = []string{
	".ssh", ".aws", ".azure", ".claude", ".codex", ".config", ".copilot", ".docker", ".gemini", ".gnupg", ".kube", ".mozilla", ".password-store", ".thunderbird",
	".local/share/keyrings", "snap", "Library/Application Support", "Library/Containers", "Library/Keychains",
	"AppData/Roaming", "AppData/Local/Google", "AppData/Local/Microsoft", "AppData/Local/Packages",
}

// within tells whether path is folder or under it, by what they are and not by how they are written: some systems take capital and
// small letters for the same, and have more than one name for a folder.
func within(path, folder string) bool {
	if Inside(path, folder) {
		return true
	}
	want, err := os.Stat(folder)
	if err != nil {
		return false
	}
	for {
		if i, err := os.Stat(path); err == nil && os.SameFile(i, want) {
			return true
		}
		up := filepath.Dir(path)
		if up == path {
			return false
		}
		path = up
	}
}

// Inside tells whether path is folder or under it. Both must be whole and without links.
func Inside(path, folder string) bool {
	r, err := filepath.Rel(folder, path)
	return err == nil && r != ".." && !strings.HasPrefix(r, ".."+string(filepath.Separator)) && !filepath.IsAbs(r)
}
