package ai

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// Spec is an adapter: everything AnyOwl knows about one AI, for one range of its versions. It is data and no code, so the
// core knows no AI by name, a new version of a program is a new small file beside the old one, and adapters can be sent out
// apart from AnyOwl itself. The contract is written down in adapters/README.md.
type Spec struct {
	AI      string `json:"ai"`
	Name    string `json:"name"`
	Company string `json:"company"`
	// Way is how the person has this AI: "subscription", "key" or "local".
	Way string `json:"way"`
	// Speaks is one of the few languages the core has: "cli", "openai" or "anthropic".
	Speaks   string `json:"speaks"`
	Official string `json:"official"`
	Terms    Terms  `json:"terms"`
	Can      Can    `json:"can"`
	// Efforts are the reasoning efforts this AI itself offers, in its own order, as its program or its owner names
	// them. Empty where it has no such setting that AnyOwl knows of: no effort is offered for it then.
	Efforts []string `json:"efforts,omitempty"`
	// Direct is for an owner whose rules allow questions and forbid passing a program on as a model for others. Then it is asked only where a
	// question comes to it as a question: never through the door in OpenAI's format, and never in the place of another AI.
	Direct bool `json:"direct,omitempty"`

	Program   *Program          `json:"program,omitempty"`
	SignIn    string            `json:"signIn,omitempty"` // What the person types to sign in.
	SignedIn  *Probe            `json:"signedIn,omitempty"`
	Install   map[string]string `json:"install,omitempty"`
	Asks      []string          `json:"asks,omitempty"` // Which of install, signin and update ask something in a terminal.
	Update    *Update           `json:"update,omitempty"`
	Plan      string            `json:"plan,omitempty"` // What the person calls the plan that it uses.
	Own       *Own              `json:"own,omitempty"`
	Connected *Connected        `json:"connected,omitempty"`
	Lists     map[string][]Part `json:"lists,omitempty"`
	Switches  *Switches         `json:"switches,omitempty"`
	Env       map[string]string `json:"env,omitempty"` // Given to the program with every question.
	Files     map[string]File   `json:"files,omitempty"`
	Keys      string            `json:"keys,omitempty"` // How one name of a file that nobody may read is written for this program.
	Args      []Part            `json:"args,omitempty"`
	Input     *Input            `json:"input,omitempty"`
	Read      []Rule            `json:"read,omitempty"`
	Live      *Live             `json:"live,omitempty"`     // A second way to ask it, taken where it can be: words come as they are written.
	Ahead     *Ahead            `json:"ahead,omitempty"`    // It is worth opening before there is a question.
	Report    *Report           `json:"report,omitempty"`   // Where a program writes how many tokens an answer took, when its lines do not say.
	Mentions  bool              `json:"mentions,omitempty"` // It puts a file in the place of "@name" anywhere in a question, so no @ reaches it as one.
	Forget    *Probe            `json:"forget,omitempty"`   // Run after a question whose conversation is not kept, where the program keeps it anyway.
	Gone      *Gone             `json:"gone,omitempty"`
	Reply     *Reply            `json:"reply,omitempty"`
	Kinds     map[string]string `json:"kinds,omitempty"`
	Models    *Models           `json:"models,omitempty"`
	Usage     []Tell            `json:"usage,omitempty"`    // How much is used and left, asked again while the page is open.
	Account   []Tell            `json:"account,omitempty"`  // Who is signed in and with which plan, asked once an hour.
	Manage    string            `json:"manage,omitempty"`   // The company's own page on the plan, or on what a key has spent.
	Together  bool              `json:"together,omitempty"` // It tells one number for what the company's page shows for each kind of model.

	Address string `json:"address,omitempty"`
	// Is is a pattern for the list of models as it is given at that address, where other programs are known to use the same port. It is not
	// held against an address that the person gave.
	Is      string   `json:"is,omitempty"`
	KeyPage string   `json:"keyPage,omitempty"`
	Place   string   `json:"place,omitempty"`  // How the address looks where each person has their own: they type it in.
	Offers  []string `json:"offers,omitempty"` // Models to offer when the AI keeps no list.
	Most    int      `json:"most,omitempty"`   // The longest answer asked for, where a number must be given.
	// Lists are where a program on this computer says more of its models than at /models. The first that answers is taken.
	Catalogs []Catalog `json:"catalogs,omitempty"`
	Count    bool      `json:"count,omitempty"` // It is asked to say how many tokens an answer took. Some refuse to be asked.
	Search   *Search   `json:"search,omitempty"`

	sum   string // Of the bytes it was read from: another one for the same versions is another adapter.
	after *Probe // Of its live way, while that is taken.
}

// Search is how an API is asked to search the web, or whose search a program uses. An AI with it can search, without a word in can:
// an AnyOwl that does not know Search must not think so.
type Search struct {
	// Path is another way in at the same API, where only that one searches: "/responses", in the format OpenAI gave it.
	Path string `json:"path,omitempty"`
	// Add is put into the request: the company's own tool, which runs at the company.
	Add json.RawMessage `json:"add,omitempty"`
	// Sources is where the pages it found stand in what it sends, if the format has no usual place for them.
	Sources *Source `json:"sources,omitempty"`
	// Costs is what a thousand searches cost in US dollars, on top of the answers. Such a search waits until the person allowed it.
	Costs float64 `json:"costs,omitempty"`
	About bool    `json:"about,omitempty"` // It differs by model; Costs is what most take.
	URL   string  `json:"url,omitempty"`   // Where the company says so.
	Read  string  `json:"read,omitempty"`  // The day it was read.
	// Service is another company, which a program searches with. What is searched for goes there, so it waits until the person allowed it.
	Service string `json:"service,omitempty"`
}

// Source says where a list of pages stands, and in each of them its address and title.
type Source struct {
	Each  string `json:"each"`
	URL   string `json:"url"`
	Title string `json:"title"`
}

// Catalog is a program's own list of its models.
type Catalog struct {
	At     string         `json:"at"` // After the host of the address.
	Each   string         `json:"each"`
	ID     string         `json:"id"`
	Name   string         `json:"name,omitempty"`
	Size   string         `json:"size,omitempty"` // In bytes.
	Kind   *Kind          `json:"kind,omitempty"`
	InUse  map[string]any `json:"inUse,omitempty"`  // What a model that is in the memory says.
	AtRest map[string]any `json:"atRest,omitempty"` // Or what one says that is not. The others are.
	Used   *Catalog       `json:"used,omitempty"`   // Or a list of those that are.
}

// Kind is where a list says what a model is for: a word, or some. One that says nothing is judged by its name.
type Kind struct {
	At  string   `json:"at"`
	Is  []string `json:"is,omitempty"`
	Not []string `json:"not,omitempty"`
}

// Terms is what the owner of the AI says about its use through another program, in one line, and where it says so.
type Terms struct {
	Says  string `json:"says"`
	URL   string `json:"url"`
	Clear bool   `json:"clear"`
	Read  string `json:"read"` // The day it was read.
}

// Can is what an app may ask of an AI. What is not said here is refused in plain words, never quietly left out.
type Can struct {
	Commands  []string `json:"commands,omitempty"`  // Those of keep.Commands it can be held to in a folder. Without "no" it works in none where commands are not allowed.
	Connected bool     `json:"connected,omitempty"` // Whether the tools that the person connected to it can be used, each use asked for.
	Continue  bool     `json:"continue,omitempty"`
	Folders   bool     `json:"folders,omitempty"`
	Images    bool     `json:"images,omitempty"`
	Stream    bool     `json:"stream,omitempty"` // Whether words come as they are written.
	Web       bool     `json:"web,omitempty"`
}

// Program is a CLI: how it is found and which versions of it this adapter is for: From, and those after it until another adapter
// begins.
type Program struct {
	Names   []string `json:"names"`
	Scripts []string `json:"scripts,omitempty"` // Where npm puts it on Windows, under node_modules.
	Folders []string `json:"folders,omitempty"` // Where its own installer puts it, when that is not where programs usually are.
	Version []string `json:"version"`
	// Is is a pattern for what it answers to that. Another program may have the same name: one that offers to install the real one, or one of
	// another company. Such a one does not count as this AI.
	Is   string `json:"is"`
	From string `json:"from"`
	// Tested are the versions the whole test passed with. A newer one is used only after Check.
	Tested []string `json:"tested"`
	Check  []Probe  `json:"check"`
	// Box says, by system, what the program's own sandbox needs there. A system not named has no sandbox.
	Box map[string]Box `json:"box,omitempty"`
}

// Box is what a sandbox needs of the system: programs, and a command that works only where the system lets the sandbox work.
type Box struct {
	Needs []string `json:"needs,omitempty"`
	Try   []string `json:"try,omitempty"`
	Reads bool     `json:"reads,omitempty"` // Commands in it can still read everything the person can.
}

// Probe runs the program for something it can say without asking an AI, and looks at what it said.
type Probe struct {
	Run []string `json:"run"`
	// Say are the lines a program is told that takes lines of JSON. One with an id is answered before the next is said; Back is where
	// that answer holds what the next lines need, as {{back}}. When is the line that is looked at.
	Say  []json.RawMessage `json:"say,omitempty"`
	Back string            `json:"back,omitempty"`
	When map[string]any    `json:"when,omitempty"`
	Has  []string          `json:"has,omitempty"`
	Not  []string          `json:"not,omitempty"`
	JSON map[string]any    `json:"json,omitempty"`
}

// Report is a file of JSON that a program writes at its end, at {{report}}: what it took, for each model.
type Report struct {
	Each string `json:"each"`
	In   string `json:"in"`
	Out  string `json:"out"`
}

// Gone is how a program shows that it no longer has a conversation, which it may forget long before AnyOwl does.
type Gone struct {
	Says string   `json:"says"`           // A pattern for its words.
	Look []string `json:"look,omitempty"` // Run before a question goes on, for a program that would quietly begin anew.
}

// Part is added when all its conditions hold: "folder !write web".
type Part struct {
	If  string   `json:"if,omitempty"`
	Add []string `json:"add"`
}

// Connected is where a program keeps the list of tools that its person connected to it, such as their mail. AnyOwl looks only whether
// there is such a list, and gives the program its place.
type Connected struct {
	Env    string    `json:"env,omitempty"` // The variable that names the folder of the file, where it is not the person's home.
	File   string    `json:"file"`
	Has    string    `json:"has"`    // The name of the list in the file.
	Tools  string    `json:"tools"`  // How the names of such tools begin.
	Called [2]string `json:"called"` // A pattern for a name, and what people are shown for it.
}

// Switches turns off what a program lists as its own features.
type Switches struct {
	List []string `json:"list"`
	Skip string   `json:"skip,omitempty"` // A word in the second column that means "gone already".
	Must []string `json:"must"`
	Off  []Part   `json:"off"`
	Flag string   `json:"flag"`
}

// File is written for one question alone, where nobody else can read it.
type File struct {
	If   string          `json:"if,omitempty"`
	JSON json.RawMessage `json:"json,omitempty"`
	Text string          `json:"text,omitempty"`
	// Place is where in the folder that the program works in a file must be, for a program that looks for it there and nowhere else. It is never
	// the folder that a person gave to an app.
	Place string `json:"place,omitempty"`
}

// Input is how the question is given: as plain text, or as lines of JSON.
type Input struct {
	Text  string            `json:"text,omitempty"`
	Lines []json.RawMessage `json:"lines,omitempty"`
	Image json.RawMessage   `json:"image,omitempty"` // How one image is written where {{images}} stands.
	Open  bool              `json:"open,omitempty"`  // Stays open, for answers to what the program asks.
}

// Live is another way that the same program offers, in which it is spoken to in lines of JSON-RPC and gives its words as it writes them.
// Until the question itself was said nothing is lost: when anything is not as expected by then, the question goes the usual way. An AnyOwl
// that does not know this word goes the usual way always.
type Live struct {
	Official string   `json:"official"` // Where the owner documents it.
	If       string   `json:"if,omitempty"`
	Args     []Part   `json:"args"`
	Extra    []string `json:"extra,omitempty"` // Which of the person's own arguments it takes, each with a value after it. With another one it is not taken.
	Talk     []Line   `json:"talk"`
	Read     []Rule   `json:"read"`
	Reply    *Reply   `json:"reply,omitempty"`
	// Forget and After are run when the question is over: the first where nothing is kept, the second where the conversation began and is.
	Forget *Probe `json:"forget,omitempty"`
	After  *Probe `json:"after,omitempty"`
}

// Line is said to the program. One with an id is answered before the next is said. What comes to nothing in it is left out.
type Line struct {
	If   string          `json:"if,omitempty"`
	Say  json.RawMessage `json:"say"`
	Ask  bool            `json:"ask,omitempty"` // This is the question.
	Look *Look           `json:"look,omitempty"`
	Find []Find          `json:"find,omitempty"`
}

// Look is held against what the program says of its own settings. Only their names are looked at. Where the person set one that is not in
// May, their settings would count for an app's question, and the question goes the usual way.
type Look struct {
	At     string              `json:"at"`              // Where each setting stands by its name.
	From   string              `json:"from"`            // Where one says who set it.
	Not    []string            `json:"not"`             // Those who are not the person.
	May    []string            `json:"may"`             // Names, with * for the rest of one.
	Marks  map[string][]string `json:"marks,omitempty"` // A condition for the lines after this one, true when one of these is set.
	Closed map[string]Closed   `json:"closed,omitempty"`
}

// Closed makes a value that says the same of each member of a list the person keeps: that it is off.
type Closed struct {
	Each string          `json:"each"`
	As   json.RawMessage `json:"as"`
}

// Find takes values out of an answer, for the lines after it. One that is there already stays. When nothing fits, the question goes the usual way.
type Find struct {
	Each  string            `json:"each"`
	Where map[string]any    `json:"where,omitempty"`
	Get   map[string]string `json:"get"`
}

// Rule says what a line of the program's output means.
type Rule struct {
	When  map[string]any    `json:"when,omitempty"`
	Each  string            `json:"each,omitempty"`
	Where map[string]any    `json:"where,omitempty"`
	Is    string            `json:"is"`
	Get   map[string]string `json:"get,omitempty"`
	What  []string          `json:"what,omitempty"` // Where the words that say what a tool did are, the first that is there.
	Name  string            `json:"name,omitempty"`
}

// Reply is how a program that asks is answered, and how it is told to stop.
type Reply struct {
	Yes  json.RawMessage `json:"yes,omitempty"`
	No   json.RawMessage `json:"no,omitempty"`
	Else json.RawMessage `json:"else,omitempty"`
	Stop json.RawMessage `json:"stop,omitempty"`
}

// Models is how a program lists its models without asking one.
type Models struct {
	Args  []string          `json:"args"`
	Say   []json.RawMessage `json:"say,omitempty"`
	When  map[string]any    `json:"when,omitempty"`
	Line  string            `json:"line,omitempty"` // For a program that writes its list for people: see Tell.
	Each  string            `json:"each"`
	ID    string            `json:"id"`
	Title string            `json:"title"`
	Real  string            `json:"real,omitempty"`  // Where the full name of the model is, when id is a short one.
	Usual string            `json:"usual,omitempty"` // The id that stands for the model it takes when none is named.
	// Called turns a full name into what people call that model: a pattern, and what is written for it.
	Called [2]string `json:"called,omitzero"`
	// Efforts says the list names each effort of a model as a model of its own, like "Gemini Neon (High)" with the id
	// ending "-high". They stand as one model with its efforts, and a question's effort picks the one that is asked.
	Efforts bool `json:"efforts,omitempty"`
}

// Update is how a program is brought up to date: by itself, or by WinGet when it came from there and does not see to that.
type Update struct {
	Run    []string `json:"run"`
	WinGet string   `json:"winget,omitempty"`
	Newest *Newest  `json:"newest,omitempty"`
}

// The kinds of thing a tool can be, in Kinds. One that is not named there is "other".
const (
	KindCommand  = "command"
	KindFile     = "file"
	KindRead     = "read"
	KindWeb      = "web"
	KindBrowser  = "browser"
	KindSubagent = "subagent"
	KindMCP      = "mcp"
	KindImage    = "image"
	KindOther    = "other"
)

// ToolKinds is every kind a tool can be, in the order the person sees the switches.
var ToolKinds = []string{KindWeb, KindRead, KindFile, KindCommand, KindBrowser, KindSubagent, KindMCP, KindImage, KindOther}

// The meanings a Rule can have.
var meanings = []string{"ask", "asks", "delta", "done", "fail", "model", "result", "session", "sums", "text", "thinking", "tool", "tools", "unknown", "used"}

// EffortLevels is every effort any AI is known to offer, weakest first. Each adapter names the ones its own AI has.
var EffortLevels = []string{"none", "minimal", "low", "medium", "high", "xhigh", "max", "ultra", "persistent"}

var (
	idShape    = regexp.MustCompile(`^[a-z][a-z0-9-]{1,30}$`)
	conditions = []string{"ask", "box", "commands", "connected", "continue", "effort", "folder", "images", "instruction", "keep", "listed", "live", "long", "mac", "model", "only", "schema", "web", "windows", "write", "yes"}
)

// Valid finds what would make an adapter fail, or hold less than it says, before it is ever used.
func (s Spec) Valid() error {
	var bad []string
	no := func(f string, a ...any) { bad = append(bad, fmt.Sprintf(f, a...)) }
	if !idShape.MatchString(s.AI) {
		no("ai %q must be a short name in lower case", s.AI)
	}
	if s.Name == "" || s.Company == "" {
		no("name and company are missing")
	}
	if !slices.Contains([]string{"subscription", "key", "local"}, s.Way) {
		no("way %q must be subscription, key or local", s.Way)
	}
	for _, e := range s.Efforts {
		if !slices.Contains(EffortLevels, e) {
			no("efforts: %q is not an effort AnyOwl knows", e)
		}
	}
	if s.Manage != "" && !strings.HasPrefix(s.Manage, "https://") {
		no("manage must be an https address")
	}
	if !strings.HasPrefix(s.Official, "https://") {
		no("official must be the address where the owner documents this way")
	}
	if s.Way != "local" && (s.Terms.Says == "" || !strings.HasPrefix(s.Terms.URL, "https://") || s.Terms.Read == "") {
		no("terms must have says (what the owner's rules mean), url and read (the date)")
	}
	check := func(where, cond string) {
		for _, c := range strings.Fields(cond) {
			if !slices.Contains(conditions, strings.TrimPrefix(c, "!")) {
				no("%s: %q is not a condition", where, c)
			}
		}
	}
	if q := s.Search; q != nil {
		api := s.Speaks != "cli"
		switch {
		case api && (len(q.Add) == 0 || q.Add[0] != '{' || q.Service != ""):
			no("search.add is what an API is sent so that it searches")
		case !api && (q.Service == "" || len(q.Add) > 0 || q.Costs > 0 || !strings.HasPrefix(q.URL, "https://")):
			no("search is for a program that searches with the service of another company, and url is where it says so")
		case q.Path != "" && (q.Path != "/responses" || s.Speaks != "openai"):
			no("search.path %q is no way that AnyOwl knows", q.Path)
		case s.Way == "key" && (q.Costs <= 0 || !strings.HasPrefix(q.URL, "https://") || q.Read == ""):
			no("search needs costs, and url and read: where its company says what a search costs, and the day it was read")
		}
	}
	if s.Speaks != "cli" && s.Can.Web && s.Search == nil {
		no("an API searches only with search: how it is asked to")
	}
	switch s.Speaks {
	case "openai", "anthropic":
		if s.Can.Folders || len(s.Can.Commands) > 0 {
			no("only a program can work in folders")
		}
		for _, c := range s.Catalogs {
			if s.Way != "local" || !strings.HasPrefix(c.At, "/") || c.Each == "" || c.ID == "" {
				no("catalogs are for programs on this computer, and need at, each and id")
			}
		}
		if _, err := regexp.Compile(s.Is); err != nil {
			no("is is not a pattern")
		}
		if (s.Address == "") == (s.Place == "") {
			no("it needs address, or place if each person has their own address")
		}
		if s.Way == "key" && s.Address != "" && !strings.HasPrefix(s.Address, "https://") {
			no("address must use https, because a key is sent to it")
		}
	case "cli":
		p := s.Program
		if p == nil || len(p.Names) == 0 || len(p.Version) == 0 || !isVersion(p.From) || len(p.Check) == 0 {
			no("a program needs names, version, from and check")
			break
		}
		for _, v := range p.Tested {
			if !isVersion(v) || Compare(v, p.From) < 0 {
				no("tested version %q is older than from", v)
			}
		}
		if s.Input == nil || (s.Input.Text == "") == (len(s.Input.Lines) == 0) {
			no("input needs text or lines")
		}
		if s.Update != nil && s.Update.Newest != nil {
			n := s.Update.Newest
			if (n.From == "") == (len(n.Run) == 0) || n.From != "" && !strings.HasPrefix(n.From, "https://") {
				no("update.newest needs either from, an https address, or run")
			}
			if strings.Contains(n.From+n.At, "{channel}") && (n.Channel == nil || n.Channel.Names[""] == "") {
				no("update.newest names a channel and does not say which is the usual one")
			}
			if n.Channel != nil && (strings.Contains(n.Channel.File, "auth") || strings.Contains(n.Channel.File, "credential") || !filepath.IsLocal(filepath.FromSlash(n.Channel.File))) {
				no("update.newest.channel is read from the program's settings in the person's home, and never from a sign-in")
			}
		}
		if s.Own != nil && (s.Own.Env == "" || s.Own.Usual == "" || !passed.MatchString(s.Own.Env)) {
			no("own needs usual, and an env variable that is passed on to the program")
		}
		if s.Own != nil && slices.ContainsFunc(s.Own.Takes, func(f string) bool { return strings.ContainsAny(f, `/\`) || strings.Contains(f, "auth") }) {
			no("own takes files that lie in its folder, and never a sign-in")
		}
		if _, err := regexp.Compile(s.Program.Is); err != nil || s.Program.Is == "" {
			no("program.is is missing or is not a pattern: what the program answers when it is asked for its version")
		}
		if s.SignedIn == nil || s.SignIn == "" {
			no("signedIn and signIn are missing")
		}
		done := false
		for _, r := range s.Read {
			for _, m := range []map[string]any{r.When, r.Where} {
				for _, w := range m {
					if n, ok := w.(map[string]any); ok {
						if _, list := n["not"].([]any); !list || len(n) != 1 {
							no("read: an object in when must be {\"not\": [...]}")
						}
					}
				}
			}
			if !slices.Contains(meanings, r.Is) {
				no("read: %q is not a valid value for is", r.Is)
			}
			done = done || r.Is == "done"
			if r.Is == "ask" && (s.Reply == nil || s.Reply.Yes == nil || s.Reply.No == nil || !s.Input.Open) {
				no("a program that asks for permission needs reply.yes, reply.no and an open input")
			}
		}
		if !done {
			no("read has no rule with is: done")
		}
		for _, a := range s.Args {
			check("args", a.If)
		}
		if s.Live != nil {
			s.Live.valid(no, check)
		}
		if s.Ahead != nil && slices.ContainsFunc(s.Ahead.Read, func(k Kept) bool { return k.Env == "" || k.File == "" }) {
			no("ahead.read needs env and file")
		}
		for n, l := range s.Lists {
			for _, a := range l {
				check("lists."+n, a.If)
			}
		}
		for n, f := range s.Files {
			check("files."+n, f.If)
			if f.Place != "" && (!filepath.IsLocal(filepath.FromSlash(f.Place)) || !slices.Contains(strings.Fields(f.If), "!folder")) {
				no("files.%s: place is inside the folder that the program works in, and only where the person gave none", n)
			}
		}
		if g := s.Gone; s.Can.Continue && g == nil {
			no("a program that continues conversations needs gone: how it says that it no longer has one")
		} else if g != nil {
			if _, err := regexp.Compile(g.Says); err != nil || g.Says == "" {
				no("gone.says is not a pattern")
			}
		}
		if s.Update != nil && len(s.Update.Run) == 0 {
			no("update needs run")
		}
		if s.Can.Folders && !slices.Equal(s.Can.Commands, []string{"yes"}) && !strings.Contains(s.Keys, "{{key}}") {
			no("a program that works in folders needs keys: how it is told which files it must not read")
		}
		if c := s.Connected; s.Can.Connected != (c != nil) || c != nil && (c.File == "" || c.Has == "" || c.Tools == "" || !slices.Contains(s.Can.Commands, "ask")) {
			no("can.connected needs connected with file, has and tools, and a program that asks")
		}
		if s.Can.Folders && len(s.Can.Commands) == 0 {
			no("a program that works in folders must list can.commands")
		}
		for _, c := range s.Can.Commands {
			if !slices.Contains([]string{"no", "ask", "box", "yes"}, c) {
				no("can.commands: %q", c)
			}
		}
		for _, k := range s.Kinds {
			if !slices.Contains(ToolKinds, k) {
				no("kinds: %q", k)
			}
		}
	default:
		no("speaks %q must be cli, openai or anthropic", s.Speaks)
	}
	if s.Models != nil && !lineLike(s.Models.Line) {
		no("models: line is not a pattern with names in it")
	}
	for _, t := range slices.Concat(s.Usage, s.Account) {
		if !lineLike(t.Line) || t.Line != "" && (len(t.Say) > 0 || t.Get != "") {
			no("usage and account: line is a pattern with names in it, for what a program writes when it is run")
		}
		switch {
		case s.Speaks == "cli" && (len(t.Run) == 0 || t.Get != ""):
			no("usage and account need run")
		case s.Speaks != "cli" && (len(t.Run) > 0 || !strings.HasPrefix(t.Get, "/") && !(strings.HasPrefix(t.Get, "https://") && sameCompany(t.Get, s.Address))):
			no("usage and account need get: a path, or an https address of the same company")
		case len(t.Say) > 0 && len(t.When) == 0:
			no("usage and account need when beside say")
		}
		for _, m := range t.Limits {
			if m.Used == "" && m.Left == "" && (m.Whole == "" || m.Part == "" && m.Rest == "") {
				no("a limit needs used, left, or part or rest with whole")
			}
		}
		for _, m := range t.Money {
			if !slices.Contains(purses, m.Kind) || m.Amount == "" {
				no("money needs an amount and a kind: one of %s", strings.Join(purses, ", "))
			}
		}
	}
	if len(bad) > 0 {
		return fmt.Errorf("adapter %s: %s", s.Path(), strings.Join(bad, "; "))
	}
	return nil
}

// Since is the first version of the program that this adapter is for. An API has none: its address says which it is.
func (s Spec) Since() string {
	if s.Program == nil {
		return ""
	}
	return s.Program.From
}

// Path is where an adapter stands.
func (s Spec) Path() string {
	if s.Program == nil {
		return s.AI + "/api.json"
	}
	return s.AI + "/v" + s.Since() + ".json"
}

// another tells whether a version begins with a higher number than any that was tested. Then its makers say themselves that it is not
// what it was.
func (p Program) another(v string) bool {
	first := func(v string) string { n, _, _ := strings.Cut(v, "."); return n }
	return !slices.ContainsFunc(append([]string{p.From}, p.Tested...), func(t string) bool { return Compare(first(v), first(t)) <= 0 })
}

func (p Program) tested(v string) bool { return slices.Contains(p.Tested, v) }

var versionShape = regexp.MustCompile(`\d+(\.\d+)+`)

func isVersion(v string) bool { return versionShape.FindString(v) == v && v != "" }

// Compare orders two versions number by number.
// Compare tells which of two versions comes first, by their numbers. What stands after a hyphen counts only for Later.
func Compare(a, b string) int {
	a, _, _ = strings.Cut(a, "-")
	b, _, _ = strings.Cut(b, "-")
	x, y := strings.Split(a, "."), strings.Split(b, ".")
	for i := range max(len(x), len(y)) {
		var m, n int
		if i < len(x) {
			m, _ = strconv.Atoi(x[i])
		}
		if i < len(y) {
			n, _ = strconv.Atoi(y[i])
		}
		if m != n {
			if m < n {
				return -1
			}
			return 1
		}
	}
	return 0
}

// Load reads adapters out of a folder of folders: <ai>/v<first version>.json for a program, <ai>/api.json for an API. One that is not right is left out and named.
func Load(from fs.FS) (map[string][]Spec, []error) {
	out := map[string][]Spec{}
	var bad []error
	files, err := fs.Glob(from, "*/*.json")
	if err != nil {
		return out, []error{err}
	}
	for _, f := range files {
		b, err := fs.ReadFile(from, f)
		if err != nil {
			bad = append(bad, err)
			continue
		}
		s, err := Parse(b)
		if err == nil && s.Path() != f {
			err = errors.New("by what it says its name must be " + s.Path())
		}
		if err != nil {
			bad = append(bad, fmt.Errorf("%s: %w", f, err))
			continue
		}
		out[s.AI] = append(out[s.AI], s)
	}
	for _, l := range out {
		Order(l)
	}
	return out, bad
}

// Order puts an AI's adapters in the order they are taken: the one for the newest versions first.
func Order(l []Spec) {
	sort.Slice(l, func(i, j int) bool { return Compare(l[i].Since(), l[j].Since()) > 0 })
}

// Parse reads one adapter. A word it does not know is an error: it may have been the one that holds something back.
func Parse(b []byte) (Spec, error) {
	var s Spec
	d := json.NewDecoder(strings.NewReader(string(b)))
	d.DisallowUnknownFields()
	if err := d.Decode(&s); err != nil {
		return s, err
	}
	s.sum = fmt.Sprintf("%x", sha256.Sum256(b))
	s.Can.Web = s.Can.Web || s.Search != nil
	return s, s.Valid()
}

// Flows tells whether its words come as they are written, when all is well.
func (s Spec) Flows(folder bool) bool {
	return s.Can.Stream || s.Live != nil && holds(s.Live.If, map[string]bool{"folder": folder, "live": true})
}

func holds(cond string, on map[string]bool) bool {
	for _, c := range strings.Fields(cond) {
		if n, not := strings.CutPrefix(c, "!"); on[n] == not {
			return false
		}
	}
	return true
}

func gather(parts []Part, on map[string]bool) []string {
	var out []string
	for _, p := range parts {
		if holds(p.If, on) {
			out = append(out, p.Add...)
		}
	}
	return out
}

// System is the name adapters use for the system this runs on.
func System() string {
	switch runtime.GOOS {
	case "darwin":
		return "mac"
	}
	return runtime.GOOS
}

// sinceConversation is what a rule for "done" says of a program whose numbers are for all of the conversation, and not for the last
// question alone. It is a word in "get" and no field of its own, so that an AnyOwl which does not know it can still read the adapter.
const sinceConversation = "conversation"

// done gives what the rule for the end of an answer, or for what it took, says under a name.
func (s Spec) done(name string) string {
	for _, r := range s.Read {
		if v := r.Get[name]; (r.Is == "done" || r.Is == "used") && v != "" {
			return v
		}
	}
	return ""
}

// Tells says what an AI tells about its own use: how much of the plan is gone, and how many tokens an answer took. A limit can only
// be held where the AI tells.
func (s Spec) Tells() (plan, tokens bool) {
	for _, r := range s.Read {
		tokens = tokens || r.Is == "done" && r.Get["in"] != ""
	}
	return slices.ContainsFunc(s.Usage, func(t Tell) bool { return len(t.Limits) > 0 }), tokens || s.Speaks != "cli"
}
