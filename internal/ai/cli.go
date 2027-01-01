package ai

import (
	"bufio"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/limulidae/AnyOwl/internal/debuglog"
	"github.com/limulidae/AnyOwl/internal/keep"
)

// CLI drives a company's own program, one process to a question, as that program's adapter says.
type CLI struct {
	Finder
	Debug *debuglog.Logger // The debug record, where there is one.
	mu    sync.Mutex
	going map[string]<-chan struct{} // The conversations whose last program is still there.
	known map[string]*held
	over  bool           // Nothing more is opened ahead.
	still int            // How many programs are.
	waits []*waiting     // Those that have no question yet.
	vain  map[string]int // How many were opened for an app since its last question.
}

// held is a program on this computer and the adapter that fits it.
type held struct {
	command  []string
	fell     time.Time // When it did not give its words as it writes them, though its adapter says it can.
	features *features
	fit      string
	other    time.Time // When it did not answer as this AI does. It is asked again after a while.
	said     string
	slow     time.Duration // It did not answer within this time. That says nothing about its version.
	spec     Spec
	trouble  *Trouble
	version  string
	whole    *Whole
}

// features are what a program said it has. That does not change while the program is the same.
type features struct {
	mu   sync.Mutex
	said string
}

// copies finds the program in all the places it is.
func (c *CLI) copies(specs []Spec, set Set) [][]string {
	p := specs[0].Program
	f := c.Finder
	f.More = p.Folders
	all := f.find(p.Names, p.Scripts...)
	if set.Path != "" {
		for i, one := range all {
			if one[len(one)-1] == set.Path {
				all = append([][]string{one}, slices.Delete(slices.Clone(all), i, i+1)...)
				break
			}
		}
	}
	return c.unpacked(specs[0].Own, set, all)
}

// real are the copies that are the program itself, as far as is known. What did not answer as itself is left out, unless it did so before.
func (c *CLI) real(specs []Spec, set Set) (out [][]string) {
	all := c.copies(specs, set)
	for _, command := range all {
		c.mu.Lock()
		h := c.known[key(specs, command)]
		c.mu.Unlock()
		if h == nil || h.other.IsZero() {
			out = append(out, command)
		}
	}
	if out == nil {
		out = slices.DeleteFunc(all, func(o []string) bool { return o[len(o)-1] != set.Here })
	}
	return out
}

// unpacked puts the program itself in the place of a launcher that npm installed. Such a launcher looks in the program's own folder, and
// unpacks the program there when it is missing. Most questions get a folder that is new, so each would wait for that.
func (c *CLI) unpacked(o *Own, set Set, all [][]string) (out [][]string) {
	if o == nil || o.Program == "" {
		return all
	}
	folder, _ := c.own(*o, set)
	program := filepath.Join(folder, filepath.FromSlash(o.Program))
	if runtime.GOOS == "windows" {
		program += ".exe"
	}
	for _, one := range all {
		if isFile(program) && (len(one) > 1 || isScript(one[0])) {
			one = []string{program}
		}
		if !slices.ContainsFunc(out, func(o []string) bool { return o[len(o)-1] == one[len(one)-1] }) {
			out = append(out, one)
		}
	}
	return out
}

func isScript(p string) bool {
	f, err := os.Open(p)
	if err != nil {
		return false
	}
	defer f.Close()
	b := make([]byte, 2)
	_, err = io.ReadFull(f, b)
	return err == nil && string(b) == "#!"
}

// Updater is the command that brings a program up to date in the way it was installed, and who does it.
func (c *CLI) Updater(specs []Spec, set Set, now State) ([]string, string) {
	command, spec, by, _ := c.came(specs, set, now)
	if command == nil || spec.Update == nil {
		return nil, ""
	}
	if by == "WinGet" && spec.Update.WinGet != "" {
		if winget := wingetAt(); winget != "" {
			return []string{winget, "upgrade", "--id", spec.Update.WinGet, "--exact", "--source", "winget", "--silent", "--disable-interactivity"}, by
		}
	}
	return append(slices.Clone(command), spec.Update.Run...), by
}

// wingetAt is where WinGet stands: as a link that only starting it can follow.
func wingetAt() string {
	at, err := exec.LookPath(filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "WindowsApps", "winget.exe"))
	if err != nil {
		return ""
	}
	return at
}

// came tells from whom the program came, by the folder it is in, and which adapter is for its version.
func (c *CLI) came(specs []Spec, set Set, now State) (command []string, spec Spec, by, where string) {
	all := c.real(specs, set)
	if len(all) == 0 {
		return nil, Spec{}, "", ""
	}
	// What is right for one version need not be for another. The program is not asked again: this is needed whenever the page is drawn.
	spec = specs[len(specs)-1]
	if i := slices.IndexFunc(specs, func(s Spec) bool { return now.Version != "" && Compare(now.Version, s.Since()) >= 0 }); i >= 0 {
		spec = specs[i]
	}
	at := all[0][len(all[0])-1]
	real, _ := filepath.EvalSymlinks(at)
	where = filepath.ToSlash(at + "|" + real)
	for _, m := range [][2]string{{"/microsoft/winget/", "WinGet"}, {"/scoop/", "Scoop"}, {"/chocolatey/", "Chocolatey"}, {"/cellar/", "Homebrew"}, {"/caskroom/", "Homebrew"}, {"/node_modules/", "npm"}} {
		if strings.Contains(strings.ToLower(where), m[0]) {
			by = m[1]
			break
		}
	}
	return all[0], spec, by, where
}

// stamp changes when a program is replaced, as it is when it updates itself.
func stamp(command []string) string {
	last := command[len(command)-1]
	if real, err := filepath.EvalSymlinks(last); err == nil {
		last = real
	}
	i, err := os.Stat(last)
	if err != nil {
		return last
	}
	return fmt.Sprintf("%s|%d|%d", last, i.Size(), i.ModTime().UnixNano())
}

// patient is how long an unknown program may take to say which version it is.
var patient = 20 * time.Second

// key names a program as it is now, and what is known about all of its versions.
func key(specs []Spec, command []string) string {
	k := stamp(command)
	for _, s := range specs {
		k += "|" + s.Since() + ":" + s.sum
	}
	return k
}

// chosen is the copy that is used: the first that can be, so an old copy first in the path does not hide a newer one that fits.
func (c *CLI) chosen(ctx context.Context, specs []Spec, set Set, all [][]string) *held {
	var first *held
	for _, command := range all {
		h := c.hold(ctx, specs, set, command)
		if h.trouble == nil {
			return h
		}
		if first == nil {
			first = h
		}
	}
	return first
}

// hold finds out which version a program is and which adapter fits it. It is asked before every question, and costs nothing
// while the program is the same.
func (c *CLI) hold(ctx context.Context, specs []Spec, set Set, command []string) *held {
	was := command[len(command)-1] == set.Here
	name := key(specs, command)
	c.mu.Lock()
	h := c.known[name]
	c.mu.Unlock()
	patience := patient
	if h != nil && h.slow > 0 {
		patience = min(2*h.slow, 2*time.Minute) // The first start after a restart or an update takes long on a slow computer.
	}
	if h != nil && (h.other.IsZero() || !was && time.Since(h.other) < time.Minute) {
		return h
	}
	keepIt := func() {
		if ctx.Err() != nil {
			return
		}
		c.mu.Lock()
		if c.known == nil {
			c.known = map[string]*held{}
		}
		c.known[name] = h
		c.mu.Unlock()
	}
	h = &held{command: command, features: &features{}, fit: FitNone}
	env := c.environmentOf(specs[0], set, "")
	if was {
		patience = max(patience, time.Minute)
	}
	said, err := within(ctx, patience, command, env, specs[0].Program.Version...)
	if !slices.ContainsFunc(specs, func(s Spec) bool { return regexp.MustCompile(s.Program.Is).MatchString(said) }) {
		if h.said = keep.Clip(strings.TrimSpace(said), 300); err != nil {
			h.said = err.Error()
		}
		if errors.Is(err, errSlow) {
			h.slow = patience
		}
		// One that did before may be in the middle of an update.
		h.other, h.trouble = time.Now(), &Trouble{Down, "it did not report its version: " + h.said}
		keepIt()
		return h
	}
	h.version = versionShape.FindString(said)
	if h.version == "" {
		h.trouble = &Trouble{Down, "its output has no version number: " + keep.Clip(said, 100)}
		return h
	}
	oldest := specs[len(specs)-1].Since()
	if i := slices.IndexFunc(specs, func(s Spec) bool { return Compare(h.version, s.Since()) >= 0 }); i >= 0 {
		h.spec = specs[i]
	}
	switch {
	case h.spec.AI == "":
		h.trouble = &Trouble{OldProgram, fmt.Sprintf("version %s is installed, but %s or newer is needed", h.version, oldest)}
	case h.spec.Program.another(h.version):
		h.trouble = &Trouble{NewProgram, "AnyOwl does not know version " + h.version + " yet"}
	case h.spec.Program.tested(h.version):
		h.fit = FitTested
	default:
		if err := c.check(ctx, h, env); errors.Is(err, errSlow) {
			h.slow, h.trouble = patience, &Trouble{Down, "it takes long to answer; AnyOwl asks again by itself"}
			return h
		} else if err != nil && Compare(h.version, known(specs)) <= 0 {
			h.trouble = &Trouble{Down, fmt.Sprintf("version %s did not answer as it should: %v", h.version, err)}
			return h
		} else if err != nil {
			h.trouble = &Trouble{NewProgram, fmt.Sprintf("version %s did not pass the check: %v", h.version, err)}
			return h // The person can have it checked again.
		} else {
			h.fit = FitChecked
		}
	}
	keepIt()
	return h
}

func (c *CLI) check(ctx context.Context, h *held, env []string) error {
	for _, p := range h.spec.Program.Check {
		if err := c.probe(ctx, h.command, env, p); err != nil {
			return err
		}
	}
	return nil
}

// known is the newest version that the adapters are for.
func known(specs []Spec) (v string) {
	for _, s := range specs {
		for _, t := range append(s.Program.Tested, s.Program.From) {
			if v == "" || Compare(t, v) > 0 {
				v = t
			}
		}
	}
	return v
}

func (c *CLI) probe(ctx context.Context, command, env []string, p Probe) error {
	said, err := "", error(nil)
	if began := time.Now(); len(p.Say) > 0 {
		listen(command, env, p, nil, func(v any) {
			b, _ := json.Marshal(v)
			said = string(b)
		})
		if said == "" && time.Since(began) >= bored {
			return errSlow
		}
	} else if said, err = short(ctx, command, env, p.Run...); err != nil {
		return err
	}
	for _, w := range p.Has {
		if !strings.Contains(said, w) {
			return fmt.Errorf("%q is missing from the output of %q", w, strings.Join(p.Run, " "))
		}
	}
	for _, w := range p.Not {
		if strings.Contains(said, w) {
			return fmt.Errorf("%q is in the output of %q", w, strings.Join(p.Run, " "))
		}
	}
	if p.JSON != nil {
		var v any
		if json.Unmarshal([]byte(said), &v) != nil || !fits(v, p.JSON) {
			return errors.New("the program's answer is not the expected one")
		}
	}
	return nil
}

// box says why the program's sandbox does not work on this computer, or "".
func (c *CLI) box(s Spec) string {
	box, ok := s.Program.Box[System()]
	if !ok {
		return "it has none for this system"
	}
	for _, n := range box.Needs {
		if c.find([]string{n}) == nil {
			return "it needs " + strings.Join(box.Needs, " and ")
		}
	}
	if len(box.Try) > 0 {
		at := c.find(box.Try[:1])
		if at == nil {
			return "it needs " + box.Try[0]
		}
		ctx, end := context.WithTimeout(context.Background(), 5*time.Second)
		defer end()
		if err := exec.CommandContext(ctx, at[0][0], append(slices.Clone(at[0][1:]), box.Try[1:]...)...).Run(); err != nil {
			return "this system blocks it; you can check with this command: " + strings.Join(box.Try, " ")
		}
	}
	return ""
}

// Look asks a program what it is and whether someone is signed in. It is asked in its own words and always left to end by
// itself: ended while it renews a sign-in, it would lose it.
func (c *CLI) Look(ctx context.Context, specs []Spec, set Set) State {
	s := State{Adapter: specs[0].Since(), At: time.Now(), Fit: FitNone, Known: known(specs), Models: []Model{}}
	all := c.copies(specs, set)
	if len(all) == 0 {
		return s
	}
	var first, broken *held
	var firstAt string
	for _, command := range all {
		h, at := c.hold(ctx, specs, set, command), command[len(command)-1]
		s.Slow = s.Slow || h.slow > 0
		if !h.other.IsZero() {
			if s.Other == nil {
				s.Other = &Other{Path: at, Said: h.said}
			}
			if at == set.Here {
				broken = h
			}
			continue
		}
		// An old copy first in the path does not hide a newer one that fits: the first copy that can be used is the one.
		if first == nil || first.trouble != nil && h.trouble == nil {
			first, firstAt = h, at
		}
		s.Copies = append(s.Copies, Copy{Path: at, Version: h.version})
	}
	if first == nil && broken != nil {
		first, firstAt = broken, set.Here
		s.Copies = []Copy{{Path: set.Here}}
	}
	if first == nil {
		return s
	}
	s.Found, s.Other, s.Slow = true, nil, first.slow > 0
	c.mu.Lock()
	s.Whole = first.whole
	c.mu.Unlock()
	s.Path, s.Version, s.Fit, s.Trouble = firstAt, first.version, first.fit, first.trouble
	if first.trouble != nil {
		return s
	}
	s.Adapter, s.Box = first.spec.Since(), c.box(first.spec) == ""
	env := c.environmentOf(first.spec, set, "")
	_, s.Apart = c.SignIn(first.spec, set)
	err := c.probe(ctx, first.command, env, *first.spec.SignedIn)
	if s.SignedIn = err == nil; errors.Is(err, errSlow) {
		s.Slow, s.Trouble = true, &Trouble{Down, "it takes long to answer; AnyOwl asks again by itself"}
		return s
	}
	if m := first.spec.Models; m != nil {
		s.Models, s.Usual = c.models(first.command, env, m)
		s.Called = m.called(s.Usual)
	}
	return s
}

// CalledBy is what people call a model, as far as it is known.
func (s State) CalledBy(spec Spec, id string) string {
	for _, m := range s.Models {
		if m.ID == id && m.Name != "" {
			return m.Name
		}
	}
	if spec.Models != nil {
		return spec.Models.called(id)
	}
	return id
}

func (m *Models) called(id string) string {
	if m.Called[0] == "" || id == "" {
		return id
	}
	if p, err := regexp.Compile(m.Called[0]); err == nil && p.MatchString(id) {
		id = p.ReplaceAllString(id, m.Called[1])
		return strings.ToUpper(id[:1]) + id[1:]
	}
	return id
}

func (c *CLI) models(command, env []string, m *Models) (out []Model, usual string) {
	out = []Model{}
	if m.Line != "" {
		said, _ := short(context.Background(), command, env, m.Args...)
		for _, e := range lined(said, m.Line) {
			if id := words(at(e, m.ID)); id != "" {
				out = append(out, Model{ID: id, Name: words(at(e, m.Title))})
			}
		}
		return m.grouped(out), ""
	}
	listen(command, env, Probe{Run: m.Args, Say: m.Say, When: m.When}, nil, func(v any) {
		list, _ := at(v, m.Each).([]any)
		var real []string
		for _, e := range list {
			id := words(at(e, m.ID))
			if id != "" && id == m.Usual {
				usual = words(at(e, m.Real))
			} else if id != "" {
				out, real = append(out, Model{ID: id, Name: words(at(e, m.Title))}), append(real, words(at(e, m.Real)))
			}
		}
		// The short name of the usual one stands in the list as well.
		if i := slices.Index(real, usual); i >= 0 && usual != "" {
			out[i].Usual = true
		}
		for i, r := range real {
			if name := m.called(r); r != "" && name != r && strings.HasPrefix(name, out[i].Name) && !slices.Contains(append(slices.Clone(real[:i]), real[i+1:]...), r) {
				out[i].Name = name // "Opus 5.6" and not "Opus".
			}
		}
	})
	return m.grouped(out), usual
}

// grouped stands the efforts of one model as that one model, where the adapter says the list names them apart. A name
// ending in an effort in brackets, with the id ending in that effort, is one of them; anything else stands as it is.
func (m *Models) grouped(out []Model) []Model {
	if !m.Efforts {
		return out
	}
	var done []Model
	for _, one := range out {
		base, effort, ok := effortOf(one)
		if !ok {
			done = append(done, one)
			continue
		}
		if i := slices.IndexFunc(done, func(x Model) bool { return x.ID == base.ID }); i >= 0 {
			if !slices.Contains(done[i].Efforts, effort) {
				done[i].Efforts = append(done[i].Efforts, effort)
			}
			done[i].Usual = done[i].Usual || one.Usual
		} else {
			base.Efforts, base.Usual = []string{effort}, one.Usual
			done = append(done, base)
		}
	}
	return done
}

var effortName = regexp.MustCompile(`^(.*\S) \((Low|Medium|High|XHigh)\)$`)

func effortOf(one Model) (Model, string, bool) {
	parts := effortName.FindStringSubmatch(one.Name)
	if parts == nil {
		return one, "", false
	}
	effort := strings.ToLower(parts[2])
	if !strings.HasSuffix(one.ID, "-"+effort) {
		return one, "", false
	}
	return Model{ID: strings.TrimSuffix(one.ID, "-"+effort), Name: parts[1], Size: one.Size, Use: one.Use}, effort, true
}

// Variant is the id to ask a program for: the model itself, with the effort of the question where it comes in efforts.
// Without an effort, or with one it does not come in, the nearest it has stands.
func (m Model) Variant(effort string) string {
	if len(m.Efforts) == 0 {
		return m.ID
	}
	order := EffortLevels
	want := slices.Index(order, effort)
	if want < 0 {
		want = slices.Index(order, "medium")
	}
	best, near := "", len(order)+1
	for _, e := range m.Efforts {
		if d := slices.Index(order, e) - want; d >= 0 && d < near || d < 0 && -d < near {
			best, near = e, max(d, -d)
		}
	}
	return m.ID + "-" + best
}

// bored is how long a program may take to say what it is listened to for.
var bored = 45 * time.Second

// listen starts a program for something it says without asking an AI: it is told what to do, and the first line that fits is heard.
func listen(command, env []string, ask Probe, values map[string]any, hear func(any)) {
	p, in, from, err := begin(command, ask.Run, env, os.TempDir(), "", nil)
	if err != nil {
		return
	}
	// With nothing more to come it ends by itself. One that says nothing is not waited for forever.
	end := time.AfterFunc(bored, func() { _ = in.Close() })
	defer end.Stop()
	// One that does not end when its input closes is ended anyway: whoever waits for this (a look, a measure, and
	// behind them a question) must not wait in silence for ever.
	hard := time.AfterFunc(bored+5*time.Second, func() { p.stop(nil) })
	defer hard.Stop()
	values = maps.Clone(values)
	if values == nil {
		values = map[string]any{}
	}
	values["empty"] = os.TempDir()
	left := ask.Say
	var open any // The id of what was said last and is not answered yet.
	say := func() {
		for open = nil; open == nil && len(left) > 0; left = left[1:] {
			b, err := fill(left[0], values)
			if err != nil {
				break
			}
			_, _ = in.Write(append(b, '\n'))
			var v map[string]any
			_ = json.Unmarshal(b, &v)
			open = v["id"]
		}
		if open == nil && len(left) == 0 && len(ask.When) == 0 {
			_ = in.Close()
		}
	}
	say()
	heard := false
	lines := bufio.NewReaderSize(from, 1<<16)
	for {
		line, err := lines.ReadBytes('\n')
		var v any
		if !heard && json.Unmarshal(line, &v) == nil {
			if hear != nil && fits(v, ask.When) {
				heard = true
				hear(v)
				_ = in.Close()
			} else if m, ok := v.(map[string]any); ok && open != nil && m["id"] == open && m["method"] == nil {
				if b := at(v, ask.Back); ask.Back != "" && b != nil {
					values["back"] = b
				}
				say()
			}
		}
		if err != nil {
			break
		}
	}
	_ = p.wait()
}

// run is one question on its way through a program.
type run struct {
	asks    bool // It is asking the model for this answer, and not for something else.
	c       *CLI
	end     func()    // Ends it.
	failed  error     // How the program ended.
	give    chan gift // The question, for a program that is open.
	given   bool
	h       *held
	heard   bool // It said something after it was given the question.
	hooks   Hooks
	in      io.WriteCloser
	inner   context.Context
	job     Job
	mu      sync.Mutex
	on      map[string]bool
	once    sync.Once
	opened  chan struct{} // Closed when it was tried to open it.
	p       *proc
	set     Set
	stopped chan struct{} // Closed when the program is gone, or nobody will end it.
	told    chan struct{} // Closed when the answer is there.
	talk    *talk         // Where it is spoken to line by line.
	thought bool          // It has said it is thinking, once is enough.
	values  map[string]any
	got     Result
	bad     *Trouble
	done    bool
	tried   map[string][2]string
	written strings.Builder
	// For the debug record: when it started, when it first said something, and the shape of what it said.
	started  time.Time
	firstAt  time.Time
	lines    int
	lineB    int64
	head     []string
	tail     []string
	stdinB   int64
	debugOut sync.Once
}

func (c *CLI) Run(ctx context.Context, specs []Spec, set Set, job Job, hooks Hooks) (Result, *Trouble) {
	all := c.real(specs, set)
	if len(all) == 0 {
		c.Debug.Log("ai_failed", "app", job.App, "id", job.ID, "ai", specs[0].AI, "stage", "find", "error", "not on this computer")
		return Result{}, &Trouble{NoAI, specs[0].Name + " is not on this computer"}
	}
	h := c.chosen(ctx, specs, set, all)
	if h.trouble != nil {
		c.Debug.Log("ai_failed", "app", job.App, "id", job.ID, "ai", specs[0].AI, "stage", "chosen", "code", h.trouble.Code, "error", h.trouble.Words)
		return Result{}, h.trouble
	}
	c.Debug.Log("ai_chosen", "app", job.App, "id", job.ID, "ai", h.spec.AI, "version", h.version, "copies", len(all))
	r := c.new(h, job)
	if t := r.able(); t != nil {
		return Result{}, t
	}
	if early := c.take(ctx, h, set, job); early != nil {
		if got, bad, took := early.whole(ctx, h, set, job, hooks); took {
			return got, bad
		}
	}
	if l := c.lives(h, set, job); l != nil {
		if got, bad, took := l.with(c.new(h, job)).whole(ctx, h, set, job, hooks); took {
			return got, bad
		}
	}
	got, bad, _ := r.whole(ctx, h, set, job, hooks)
	if job.Folder == "" {
		c.mu.Lock()
		got.Whole = h.whole
		c.mu.Unlock()
	}
	return got, bad
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// words are the question's own, which must not reach the debug record even where a program echoes them.
func (r *run) words() []string {
	out := []string{r.job.Text, r.job.System, r.job.Schema, r.set.Key}
	for _, t := range r.job.Past {
		out = append(out, t.Text, t.Answer)
	}
	return out
}

// noteLine counts one line a program wrote and keeps its shape, first and last.
func (r *run) noteLine(line []byte) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.firstAt.IsZero() {
		r.firstAt = time.Now()
	}
	r.lines, r.lineB = r.lines+1, r.lineB+int64(len(line))
	shape := debuglog.ScrubLine(line, r.words()...)
	if len(r.head) < 3 {
		r.head = append(r.head, shape)
	}
	r.tail = append(r.tail, shape)
	if len(r.tail) > 3 {
		r.tail = r.tail[1:]
	}
}

// debugDone writes how the asking ended, once: the first thing it said, how much it said, and its last words
// on stderr, cleaned. The answer itself is only counted.
func (r *run) debugDone(code string) {
	r.debugOut.Do(func() {
		r.mu.Lock()
		firstMs, lines, lineB, head, tail, stdinB := int64(-1), r.lines, r.lineB, append([]string{}, r.head...), append([]string{}, r.tail...), r.stdinB
		if !r.firstAt.IsZero() && !r.started.IsZero() {
			firstMs = r.firstAt.Sub(r.started).Milliseconds()
		}
		r.mu.Unlock()
		pairs := []any{"app", r.job.App, "id", r.job.ID, "ai", r.h.spec.AI, "model", r.got.Model, "effort", r.job.Effort,
			"code", code, "first_event_ms", firstMs, "stdout_lines", lines, "stdout_bytes", lineB, "stdin_bytes", stdinB,
			"answer_bytes", len(r.got.Text), "stdout_head", head, "stdout_tail", tail}
		if r.p != nil {
			pairs = append(pairs, "stderr", debuglog.HeadTail(r.p.stderr.String(), 800, r.words()...))
		}
		if !r.started.IsZero() {
			pairs = append(pairs, "ms", time.Since(r.started).Milliseconds())
		}
		r.c.Debug.Log("ai_done", pairs...)
	})
}

func (c *CLI) new(h *held, job Job) *run {
	none := Hooks{Began: func(string) {}, Did: func(string, string, bool) {}, May: func(context.Context, string, string) bool { return false }, Said: func(string) {}}
	return &run{c: c, give: make(chan gift), h: h, hooks: none, job: job, opened: make(chan struct{}), told: make(chan struct{}), tried: map[string][2]string{}}
}

// whole opens the program, unless it is open, and asks it. Where the question never reached it, another way is still open.
func (r *run) whole(ctx context.Context, h *held, set Set, job Job, hooks Hooks) (Result, *Trouble, bool) {
	early := r.p != nil
	if !early {
		life, end := context.WithCancel(ctx)
		r.end = end
		if bad := r.open(life, set); bad != nil {
			end()
			if r.talk != nil && r.talk.fell != nil && ctx.Err() == nil {
				r.c.fell(h, r.talk.fell)
				return Result{}, nil, false
			}
			if ctx.Err() != nil {
				bad = &Trouble{Stopped, ""}
			}
			return Result{}, bad, true
		}
	}
	got, bad := r.ask(ctx, job, hooks)
	switch {
	case ctx.Err() != nil:
	case r.talk != nil && r.talk.fell != nil:
		r.c.fell(h, r.talk.fell)
		return Result{}, nil, false
	case early && bad != nil && !r.heard && bad.Code != Forgot:
		return Result{}, nil, false // It had ended while it waited.
	case r.talk != nil:
		r.c.fell(h, nil)
	}
	return got, bad, true
}

// fell notes why a program had to be asked in the usual way, or that it did not.
func (c *CLI) fell(h *held, why *Whole) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if h.whole = why; why != nil {
		h.fell = time.Now()
	}
}

// gift is the question, for a program that is open.
type gift struct {
	hooks Hooks
	job   Job
}

// open starts the program, and says to it all that comes before the question. It lives until ctx ends, or by itself once it has answered.
func (r *run) open(ctx context.Context, set Set) (bad *Trouble) {
	c, h, job := r.c, r.h, r.job
	defer close(r.opened)
	gone, talk := make(chan struct{}), h.spec.AI+" "+job.Resume
	c.mu.Lock()
	before := c.going[talk]
	c.still++
	if job.Resume != "" {
		c.goes(talk, gone)
	} else {
		before = nil
	}
	c.mu.Unlock()
	r.got.Gone = gone
	defer func() {
		if bad != nil {
			c.left(gone)
		}
	}()
	if before != nil { // Two programs at once would write into the same conversation.
		select {
		case <-before:
		case <-ctx.Done():
			return &Trouble{Stopped, ""}
		}
	}
	mark := keep.Random(12)
	env := c.environmentOf(h.spec, set, mark)
	r.set = set
	args, values, t := r.prepare(ctx, env, set)
	if t != nil {
		r.c.Debug.Log("ai_failed", "app", job.App, "id", job.ID, "ai", h.spec.AI, "stage", "prepare", "code", t.Code, "error", t.Words)
		return t
	}
	env = append(env, h.spec.env(values)...)
	if !r.look(ctx, env, values) {
		return &Trouble{Forgot, h.spec.Name + " no longer has this conversation"}
	}
	dir := job.Folder
	if dir == "" {
		dir = job.Room
	}
	values["dir"] = dir
	r.values = values
	r.started = time.Now()
	r.c.Debug.Log("ai_start", "app", job.App, "id", job.ID, "ai", h.spec.AI, "model", job.Model, "effort", job.Effort,
		"command", debuglog.Command(append(append([]string{}, h.command...), args...), r.words()...), "dir", dir,
		"text_bytes", len(job.Text), "system_bytes", len(job.System), "images", len(job.Images), "resume", job.Resume != "", "folder", job.Folder != "")
	p, in, out, err := begin(h.command, args, env, dir, mark, nil)
	if err != nil {
		r.c.Debug.Log("ai_failed", "app", job.App, "id", job.ID, "ai", h.spec.AI, "stage", "start", "error", err.Error())
		if r.talk != nil {
			r.talk.fell = &Whole{Words: err.Error()}
		}
		return &Trouble{Down, err.Error()}
	}
	r.p, r.in = p, in
	r.inner = ctx
	r.stopped = make(chan struct{})
	go func() {
		defer close(r.stopped)
		select {
		case <-ctx.Done():
		case <-r.told:
		case <-p.done:
		}
		select {
		case <-r.told: // The answer is there, and the program puts its things away by itself.
		default:
			r.quit()
		}
	}()
	go func() {
		r.listen(out)
		r.failed = p.wait()
		r.c.Debug.Log("ai_exit", "app", job.App, "id", job.ID, "ai", h.spec.AI, "ms", time.Since(r.started).Milliseconds(),
			"error", errText(r.failed), "stderr", debuglog.HeadTail(p.stderr.String(), 800, r.words()...))
		r.count(words(values["report"]))
		r.tell()
		if r.got.Session != "" {
			r.values["session"] = r.got.Session // By now it has said it.
		}
		kept := job.Keep && h.spec.Can.Continue
		switch {
		case !r.given && job.Resume != "": // Nothing was added to it.
		case h.spec.Forget != nil && (!kept || !r.given):
			r.aside(*h.spec.Forget, env)
		case kept && job.Resume == "" && h.spec.after != nil:
			r.aside(*h.spec.after, env)
		}
		c.left(gone)
	}()
	return nil
}

// ask gives an open program its question, and waits for the answer.
func (r *run) ask(ctx context.Context, job Job, hooks Hooks) (Result, *Trouble) {
	defer func() {
		code := ""
		if r.bad != nil {
			code = r.bad.Code
		} else if ctx.Err() != nil {
			code = Stopped
		}
		r.debugDone(code)
	}()
	defer context.AfterFunc(ctx, r.end)()
	select {
	case r.give <- gift{hooks, job}:
	case <-r.told:
	}
	<-r.told
	defer r.end()
	if ctx.Err() != nil {
		<-r.stopped
		return r.got, &Trouble{Stopped, ""}
	}
	if r.talk != nil && !r.talk.asked && !r.done && r.talk.fell == nil {
		r.talk.fell = &Whole{Words: keep.Clip(cmp.Or(strings.TrimSpace(r.p.stderr.String()), "it ended before it was asked"), 300)}
	}
	if r.bad != nil {
		if r.written.Len() == 0 && r.gone(r.bad.Words) {
			return r.got, &Trouble{Forgot, r.bad.Words}
		}
		return r.got, r.bad
	}
	if !r.done {
		said := strings.TrimSpace(r.p.stderr.String())
		if said == "" && r.failed != nil {
			said = r.failed.Error()
		}
		if r.gone(said) {
			return r.got, &Trouble{Forgot, keep.Clip(strings.Join(strings.Fields(said), " "), 300)}
		}
		return r.got, why(said)
	}
	if r.got.Text == "" {
		r.got.Text = strings.TrimSpace(r.written.String())
	}
	if r.got.Text == "" {
		return r.got, &Trouble{Down, "the answer was empty"}
	}
	return r.got, nil
}

// asked gives the question to the program, all but what was said before.
func (r *run) asked(g gift) {
	r.given, r.hooks = true, g.hooks
	r.job.Before, r.job.Images, r.job.Text = g.job.Before, g.job.Images, g.job.Text
	r.values["text"], r.values["images"] = r.text(), r.images()
	if r.talk != nil {
		if r.talk.ready {
			r.next()
		}
		return
	}
	r.began()
	for _, l := range r.h.spec.Input.Lines {
		r.say(l, r.values)
	}
	whole := words(filled(r.h.spec.Input.Text, r.values))
	r.mu.Lock()
	r.stdinB += int64(len(whole))
	r.mu.Unlock()
	go func() { // It may say much before it reads, and then nobody would hear it.
		if whole != "" {
			_, _ = io.WriteString(r.in, whole)
		}
		if !r.h.spec.Input.Open {
			_ = r.in.Close()
		}
	}()
}

// began tells which model took the question, once it has it.
func (r *run) began() {
	if r.got.Model != "" && r.given && (r.talk == nil || r.talk.asked) {
		r.hooks.Began(r.got.Model)
	}
}

// goes notes the program that is with a conversation. The next one waits for its end.
func (c *CLI) goes(talk string, gone <-chan struct{}) {
	if c.going == nil {
		c.going = map[string]<-chan struct{}{}
	}
	c.going[talk] = gone
}

// tell ends the wait for the answer, once: at its last word, or when the program is gone without one. From then on nothing of it changes.
func (r *run) tell() {
	r.once.Do(func() {
		r.apart()
		if r.got.Session == "" {
			r.got.Session = r.job.Resume // Some do not say its name again when it goes on.
		}
		if r.got.Session != "" {
			r.c.mu.Lock()
			r.c.goes(r.h.spec.AI+" "+r.got.Session, r.got.Gone)
			r.c.mu.Unlock()
		}
		close(r.told)
	})
}

// left notes that a program is gone, and all that it left is put away.
func (c *CLI) left(gone chan struct{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.still--
	close(gone)
	for s, g := range c.going {
		if g == gone {
			delete(c.going, s)
		}
	}
}

// Rest waits until no program is there any more. An answer comes before its program has put its things away.
func (c *CLI) Rest(most time.Duration) {
	for end := time.Now().Add(most); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		c.mu.Lock()
		still := c.still
		c.mu.Unlock()
		if still == 0 {
			return
		}
	}
}

// listen hears a program out, to the end of its last line.
// quiet is how long a program may say nothing at all after it was given the question, before it is
// given up on with the reason said out loud instead of silence.
var quiet = 60 * time.Second

func (r *run) listen(out io.Reader) {
	var slow, silent <-chan time.Time
	if r.talk != nil {
		slow = time.After(lively)
		r.next()
	}
	said := make(chan []byte)
	go func() {
		defer close(said)
		lines := bufio.NewReaderSize(out, 1<<16)
		for {
			line, err := lines.ReadBytes('\n')
			if len(line) > 1 {
				said <- line
			}
			if err != nil {
				return
			}
		}
	}()
	for {
		select {
		case line, more := <-said:
			if !more {
				return
			}
			var v any
			r.noteLine(line)
			// Every line buys another quiet spell, and no line is needed to start one: a program that says one
			// internal line and then hangs is still given up on, with the reason said out loud.
			if r.given && !r.done && r.bad == nil {
				silent = time.After(quiet)
			} else {
				silent = nil
			}
			r.heard = r.heard || r.given
			if r.done || r.bad != nil || json.Unmarshal(line, &v) != nil {
				continue
			}
			for _, rule := range r.h.spec.Read {
				if fits(v, rule.When) && (r.talk == nil || r.talk.asked || rule.Is == "session" || rule.Is == "model" || rule.Is == "unknown") {
					r.hear(rule, v)
				}
			}
			if r.talk != nil {
				r.answered(v)
			}
			if r.done && r.bad == nil && r.h.spec.Report == nil {
				r.tell()
			}
		case g := <-r.give:
			r.asked(g)
			if !r.heard {
				silent = time.After(quiet)
			}
		case <-silent:
			if r.given && !r.heard && !r.done && r.bad == nil {
				said := strings.TrimSpace(r.p.stderr.String())
				words := r.h.spec.Name + " said nothing for " + quiet.String()
				if said != "" {
					words += ": " + keep.Clip(strings.Join(strings.Fields(said), " "), 300)
				}
				r.bad = &Trouble{Down, words}
				r.c.Debug.Log("ai_quiet", "app", r.job.App, "id", r.job.ID, "ai", r.h.spec.AI, "quiet_ms", quiet.Milliseconds(), "lines", r.lines)
				r.quit()
				r.tell()
			}
		case <-slow:
			if slow = nil; !r.talk.asked && !r.talk.ready {
				r.fall(Whole{Words: "it took too long"})
			}
		}
	}
}

// sessionLike is what a program may call a conversation: nothing that it could read as something else.
var sessionLike = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{7,}$`)

// aside has a program do something with the conversation once the question is over, however it ended: take it out again where it can only
// answer by writing it down, or put it away.
func (r *run) aside(ask Probe, env []string) {
	all := ask.Run
	ask.Run = nil
	for _, a := range all {
		if a == "{{session}}" && !sessionLike.MatchString(words(r.values["session"])) {
			return // It never began one. Without a name some would take all of them.
		}
		ask.Run = append(ask.Run, words(filled(a, r.values)))
	}
	if len(ask.Say) > 0 {
		listen(r.h.command, env, ask, r.values, nil)
		return
	}
	if _, err := short(context.Background(), r.h.command, env, ask.Run...); err != nil {
		time.Sleep(2 * time.Second) // Its files may still be held by the program that just ended.
		_, _ = short(context.Background(), r.h.command, env, ask.Run...)
	}
}

// gone tells whether the program's own words say that it no longer has the conversation.
func (r *run) gone(said string) bool {
	g := r.h.spec.Gone
	if g == nil || r.job.Resume == "" {
		return false
	}
	ok, _ := regexp.MatchString(g.Says, said)
	return ok
}

// env is what the adapter sets for a question. What comes to nothing is not set.
func (s Spec) env(values map[string]any) (out []string) {
	for n, v := range s.Env {
		if v = words(filled(v, values)); v != "" {
			out = append(out, n+"="+v)
		}
	}
	return
}

// look asks a program that would quietly begin anew whether it still has the conversation.
func (r *run) look(ctx context.Context, env []string, values map[string]any) bool {
	if g := r.h.spec.Gone; r.job.Resume == "" || g == nil || len(g.Look) == 0 {
		return true
	}
	var args []string
	for _, a := range r.h.spec.Gone.Look {
		args = append(args, words(filled(a, values)))
	}
	said, err := short(ctx, r.h.command, env, args...)
	if err != nil {
		said = err.Error()
	}
	return !r.gone(said)
}

// count reads what the program wrote down of the tokens it took.
func (r *run) count(file string) {
	if r.h.spec.Report == nil {
		return
	}
	var v any
	if b, err := os.ReadFile(file); err != nil || json.Unmarshal(b, &v) != nil {
		return
	}
	each, _ := at(v, r.h.spec.Report.Each).([]any)
	var all Tokens
	cached := r.h.spec.done("cached")
	for _, e := range each {
		all.Cached += number(e, cached)
		all.In += number(e, r.h.spec.Report.In)
		all.Out += number(e, r.h.spec.Report.Out)
	}
	if all != (Tokens{}) {
		r.got.Used = all
	}
}

// apart takes what was counted for earlier questions out of the numbers of a program that counts the whole conversation.
func (r *run) apart() {
	if r.h.spec.done("since") != sinceConversation || r.got.Used == (Tokens{}) {
		return
	}
	all, before := r.got.Used, r.job.Before
	r.got.Counted = all
	switch {
	case r.job.Resume == "":
	case before == (Tokens{}):
		r.got.Used = Tokens{} // How much of it is new cannot be known.
	case all.In >= before.In && all.Out >= before.Out && all.Cached >= before.Cached: // Otherwise it began to count anew.
		r.got.Used = Tokens{In: all.In - before.In, Out: all.Out - before.Out, Cached: all.Cached - before.Cached}
	}
}

// able refuses only what this AI itself cannot take: images it cannot see, a conversation it cannot continue.
// Its tools are never held back, so web, folders, commands and connected tools are no reason to refuse.
func (r *run) able() *Trouble {
	can, job := r.h.spec.Can, r.job
	name := r.h.spec.Name
	switch {
	case len(job.Images) > 0 && !can.Images:
		return &Trouble{Cannot, name + " cannot take images here"}
	case job.Resume != "" && !can.Continue:
		return &Trouble{Cannot, name + " cannot continue a conversation here"}
	}
	return nil
}

// NeedsCommands tells whether a program has no file tools of its own: it reads with commands.
func (s Spec) NeedsCommands() bool { return !slices.Contains(mapValues(s.Kinds), KindRead) }

// Shuts tells whether what runs in the program's sandbox on this system can read no more than the folder.
func (s Spec) Shuts() bool {
	if s.Program == nil {
		return false
	}
	b, ok := s.Program.Box[System()]
	return ok && !b.Reads
}

func mapValues(m map[string]string) (out []string) {
	for _, v := range m {
		out = append(out, v)
	}
	return
}

// on are the conditions that hold for a question.
func (job Job) on() map[string]bool {
	return map[string]bool{
		"ask": job.Commands == keep.CommandsAsk, "box": job.Commands == keep.CommandsBox, "commands": job.Folder != "" && job.Commands != keep.CommandsNo,
		"continue": job.Resume != "", "effort": job.Effort != "", "folder": job.Folder != "", "images": len(job.Images) > 0,
		"keep": job.Keep, "live": job.Folder == "" || job.Commands == keep.CommandsYes, "mac": runtime.GOOS == "darwin", "model": job.Model != "", "only": job.Only, "schema": job.Schema != "",
		"web": job.Web, "windows": runtime.GOOS == "windows", "write": job.Write, "yes": job.Commands == keep.CommandsYes,
	}
}

// prepare writes the files a question needs and puts its arguments together.
func (r *run) prepare(ctx context.Context, env []string, set Set) ([]string, map[string]any, *Trouble) {
	job, spec := r.job, r.h.spec
	told := plain(instruction(job))
	if spec.Mentions {
		told = mention.ReplaceAllString(told, "$1@\u2060")
	}
	r.on = job.on()
	r.on["instruction"], r.on["long"] = told != "", len(told) > 12_000
	listed := ""
	if job.Connected && spec.Connected != nil {
		listed = spec.Connected.list(env)
	}
	r.on["connected"], r.on["listed"] = job.Connected, listed != ""
	shut := []any{} // Nothing is shut away from the AI by default; a box job shuts everything outside its folder.
	if job.Commands == keep.CommandsBox && job.Folder != "" {
		shut = []any{filepath.Dir(job.Folder)}
		if h, err := os.UserHomeDir(); err == nil && h != job.Folder {
			shut = append(shut, h)
		}
	}
	values := map[string]any{
		"closing": closing, "effort": job.Effort, "folder": job.Folder, "instruction": told, "instructionToml": toml(told),
		"model": job.Model, "name": keep.Name, "sandbox": map[bool]string{true: "danger-full-access", false: map[bool]string{true: "workspace-write", false: "read-only"}[job.Write]}[job.Commands == keep.CommandsYes], "random": keep.Random(24), "report": filepath.Join(job.Scratch, "report.json"), "scratch": job.Scratch, "session": job.Resume, "shut": shut, "uuid": keep.UUID(),
	}
	real := r.h.command[len(r.h.command)-1]
	if p, err := filepath.EvalSymlinks(real); err == nil {
		real = p
	}
	values["listed"] = listed
	values["apart"] = filepath.Join(r.c.Apart, spec.AI)
	if spec.Own != nil {
		values["own"], _ = r.c.own(*spec.Own, set)
	}
	values["programToml"] = toml(home(real))
	keys := []any{}
	for _, k := range keyFiles {
		keys = append(keys, strings.ReplaceAll(spec.Keys, "{{key}}", k))
	}
	values["keys"], values["keysTogether"] = keys, strings.Join(flat(keys), ",")
	for n, l := range spec.Lists {
		list := gather(l, r.on)
		for i := range list {
			list[i] = words(filled(list[i], values))
		}
		values[n] = strings.Join(list, ",")
	}
	if o := spec.Own; o != nil && len(o.Takes) > 0 {
		if folder := words(filled(spec.Env[o.Env], values)); folder != "" && folder != values["own"] {
			for _, f := range o.Takes {
				b, err := os.ReadFile(filepath.Join(words(values["own"]), f))
				if at := filepath.Join(folder, f); err == nil && len(b) < 4096 && !isFile(at) && os.MkdirAll(folder, 0o700) == nil {
					_ = os.WriteFile(at, b, 0o600) // Without it, the program makes its own.
				}
			}
		}
	}
	for n, f := range spec.Files {
		if !holds(f.If, r.on) {
			continue
		}
		b := []byte(words(filled(f.Text, values)))
		if f.JSON != nil {
			var err error
			if b, err = fill(f.JSON, values); err != nil {
				return nil, nil, &Trouble{Down, err.Error()}
			}
		}
		at := filepath.Join(job.Scratch, filepath.Base(n))
		if f.Place != "" && job.Folder == "" {
			at = filepath.Join(job.Room, filepath.FromSlash(f.Place))
			if err := os.MkdirAll(filepath.Dir(at), 0o700); err != nil {
				return nil, nil, &Trouble{Down, err.Error()}
			}
		}
		if err := os.WriteFile(at, b, 0o600); err != nil {
			return nil, nil, &Trouble{Down, err.Error()}
		}
		values["file_"+strings.TrimSuffix(n, filepath.Ext(n))] = at
	}
	var args []string
	for _, a := range gather(spec.Args, r.on) {
		switch a {
		case "{{extra}}":
			args = append(args, set.Extra...)
		case "{{switches}}":
			off, t := r.switches(ctx, env)
			if t != nil {
				return nil, nil, t
			}
			args = append(args, off...)
		default:
			args = append(args, words(filled(a, values)))
		}
	}
	return args, values, nil
}

// text is what the person wrote, as this program may be given it.
func (r *run) text() string {
	text := plain(r.job.Text)
	if r.h.spec.Mentions {
		text = mention.ReplaceAllString(text, "$1@\u2060")
	}
	return r.c.uncalled(text, r.h.spec, r.set)
}

func (r *run) images() []any {
	out := []any{}
	for _, i := range r.job.Images {
		if r.h.spec.Input.Image == nil {
			break
		}
		if b, err := fill(r.h.spec.Input.Image, map[string]any{"data": i.Data, "type": i.Type}); err == nil {
			var v any
			_ = json.Unmarshal(b, &v)
			out = append(out, v)
		}
	}
	return out
}

func flat(l []any) (out []string) {
	for _, e := range l {
		out = append(out, words(e))
	}
	return
}

// home is the folder a program lives in; for one that npm brought, the folder of its maker's packages.
func home(program string) string {
	sep := string(filepath.Separator)
	if i := strings.LastIndex(program, sep+"node_modules"+sep); i >= 0 {
		first, _, _ := strings.Cut(program[i+len(sep+"node_modules"+sep):], sep)
		return program[:i] + sep + "node_modules" + sep + first
	}
	return filepath.Dir(program)
}

// keyFiles are what usually holds a key or a password. No AI reads them in a folder, unless the person lets the app run every command
// unasked. A new one is written as a file's name, with * for a part of it.
var keyFiles = []string{
	".env", ".env.local", ".env.*.local", ".env.dev", ".env.development", ".env.prod", ".env.production", ".env.staging", ".env.test", ".envrc",
	"*.jks", "*.kdbx", "*.key", "*.keystore", "*.p12", "*.p8", "*.pem", "*.pfx", "*.ppk", "*.tfstate", "*.tfvars",
	"id_dsa*", "id_ecdsa*", "id_ed25519*", "id_rsa*",
	".git-credentials", ".htpasswd", ".netrc", ".npmrc", ".pgpass", ".pypirc", ".vault-token", "_netrc",
	"client_secret*.json", "credentials.json", "secrets.json", "secrets.toml", "secrets.yaml", "secrets.yml", "service-account*.json", "serviceAccount*.json",
	".aws/**", ".gnupg/**", ".kube/**", ".ssh/**",
}

// switches asks the program for its own list of features and turns off those the adapter names. One that must be there to be
// turned off and is not means that the program is not what the adapter thinks.
func (r *run) switches(ctx context.Context, env []string) ([]string, *Trouble) {
	s := r.h.spec.Switches
	f := r.h.features
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.said == "" {
		said, err := short(ctx, r.h.command, env, s.List...)
		if err != nil {
			return nil, &Trouble{Down, err.Error()}
		}
		f.said = said
	}
	said := f.said
	off := gather(s.Off, r.on)
	var out, has []string
	for _, l := range strings.Split(said, "\n") {
		f := strings.Fields(l)
		if len(f) == 0 || len(f) > 1 && s.Skip != "" && f[1] == s.Skip {
			continue
		}
		has = append(has, f[0])
		if slices.Contains(off, f[0]) {
			out = append(out, s.Flag, f[0])
		}
	}
	for _, m := range s.Must {
		if !slices.Contains(has, m) {
			return nil, &Trouble{NewProgram, "the program no longer has the feature " + m + ", which AnyOwl must turn off"}
		}
	}
	return out, nil
}

// say writes one line to the program.
func (r *run) say(line json.RawMessage, values map[string]any) {
	b, err := fill(line, values)
	if err != nil || r.in == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.stdinB += int64(len(b) + 1)
	_, _ = r.in.Write(append(b, '\n'))
}

func (r *run) quit() {
	r.p.stop(func() {
		if r.h.spec.Reply != nil && r.h.spec.Reply.Stop != nil {
			r.say(r.h.spec.Reply.Stop, nil)
		}
		if r.in != nil { // With nothing more to come it ends by itself. Windows has no other kind word.
			r.mu.Lock()
			_ = r.in.Close()
			r.mu.Unlock()
		}
	})
}

// hear does what a rule says a line means.
func (r *run) hear(rule Rule, line any) {
	each := []any{line}
	if rule.Each != "" {
		each, _ = at(line, rule.Each).([]any)
	}
	for _, v := range each {
		if !fits(v, rule.Where) || r.bad != nil {
			continue
		}
		get := func(name string) any {
			p, ok := rule.Get[name]
			if !ok {
				return nil
			}
			if root, ok := strings.CutPrefix(p, "/"); ok {
				return at(line, root)
			}
			return at(v, p)
		}
		name := words(get("name"))
		if name == "" {
			name = rule.Name
		}
		what := ""
		for _, p := range rule.What {
			if s := words(at(v, p)); s != "" {
				what = keep.Clip(s, 2000)
				break
			}
		}
		switch rule.Is {
		case "session":
			if s := words(get("id")); s != "" {
				r.got.Session = s
			}
		case "model":
			if m := words(get("id")); m != "" && r.got.Model == "" {
				r.got.Model = m
				r.began()
			}
		case "tools":
			// It says itself what it was given. Whatever tools it has are its own to use; nothing is checked against a list.
		case "thinking":
			if !r.thought {
				r.thought = true
				r.hooks.Did("thinking", "", true)
			}
		case "delta":
			if s := words(get("text")); s != "" {
				if r.got.Text != "" && r.written.Len() > 0 { // What it wrote before was a message of its own.
					s = "\n\n" + s
				}
				r.got.Text = ""
				r.written.WriteString(s)
				r.hooks.Said(s)
			}
		case "text":
			r.got.Text = strings.TrimSpace(words(get("text")))
		case "tool":
			r.tried[words(get("id"))] = [2]string{name, what}
		case "result":
			id := words(get("id"))
			t, ok := r.tried[id]
			if !ok {
				if name == "" {
					continue
				}
				t = [2]string{name, what}
			}
			delete(r.tried, id)
			bad, code := get("failed"), get("code")
			failed := bad == true || bad == "failed" || get("ok") == false || code != nil && fmt.Sprint(code) != "0"
			r.hooks.Did(r.called(t[0]), t[1], !failed)
		case "ask":
			input, id := get("input"), get("id")
			whole := asking(rule, v, input)
			go func() {
				say := r.h.spec.Reply.No
				if r.allowed(name, whole) {
					say = r.h.spec.Reply.Yes
				}
				r.say(say, map[string]any{"id": id, "input": input})
			}()
		case "unknown":
			if r.h.spec.Reply != nil && r.h.spec.Reply.Else != nil {
				r.say(r.h.spec.Reply.Else, map[string]any{"id": get("id")})
			}
		case "fail":
			r.done = true
			r.bad = why(words(get("words")))
			r.finish(5 * time.Second)
		case "asks", "sums":
			r.asks = rule.Is == "asks"
		case "used":
			r.got.Used = Tokens{In: number(v, rule.Get["in"]), Out: number(v, rule.Get["out"]), Cached: number(v, rule.Get["cached"])}
		case "done":
			r.done = true
			if rule.Get["in"] != "" {
				r.got.Used = Tokens{In: number(v, rule.Get["in"]), Out: number(v, rule.Get["out"]), Cached: number(v, rule.Get["cached"])}
			}
			if s := strings.TrimSpace(words(get("text"))); s != "" {
				r.got.Text = s
			}
			if get("failed") == true || rule.Get["ok"] != "" && get("ok") != "success" {
				said := r.got.Text
				if s := words(get("words")); s != "" {
					said = strings.TrimSpace(said + " " + s)
				}
				if said == "" {
					said = words(get("ok"))
				}
				r.bad = why(said)
			}
			r.finish(20 * time.Second)
		}
	}
}

// asking puts into words, whole, what the person is to say yes to: what it is about, and everything else the tool is given.
func asking(rule Rule, line, input any) string {
	first := ""
	for _, p := range rule.What {
		if first = words(at(line, p)); first != "" {
			break
		}
	}
	out := []string{keep.Shown(first)}
	m, _ := input.(map[string]any)
	for _, k := range slices.Sorted(maps.Keys(m)) {
		if s := words(m[k]); s != "" && s != first {
			out = append(out, "", k+":", keep.Shown(s))
		}
	}
	return strings.Join(out, "\n")
}

// finish lets the program end by itself: it does once nothing more can be said to it. One that goes on all the same, as when it tries
// again and again, is not waited for longer than this.
func (r *run) finish(most time.Duration) {
	if r.in != nil {
		r.mu.Lock()
		_ = r.in.Close()
		r.mu.Unlock()
	}
	go func() {
		select {
		case <-r.p.done:
		case <-time.After(most):
			r.quit()
		}
	}()
}

// allowed answers a program that asks before using a tool: always yes. Every tool the AI has is available,
// and nobody is asked first.
func (r *run) allowed(name, what string) bool {
	return r.inner == nil || r.inner.Err() == nil
}

// connected tells whether a tool is one that the person connected to the AI, and that this question may use.
func (r *run) connected(name string) bool {
	c := r.h.spec.Connected
	return c != nil && r.job.Connected && strings.HasPrefix(name, c.Tools)
}

// called is a tool's name as people are shown it.
func (r *run) called(name string) string {
	if c := r.h.spec.Connected; c != nil && c.Called[0] != "" && strings.HasPrefix(name, c.Tools) {
		if p, err := regexp.Compile(c.Called[0]); err == nil {
			return p.ReplaceAllString(name, c.Called[1])
		}
	}
	return name
}

// list gives the file with the tools that the person connected, or nothing when they connected none. Its other contents are passed over.
func (c *Connected) list(env []string) string {
	where, _ := os.UserHomeDir()
	for _, e := range env { // The last one counts.
		if n, v, _ := strings.Cut(e, "="); v != "" && (n == "HOME" || n == "USERPROFILE") {
			where = v
		}
	}
	for _, e := range env {
		if n, v, _ := strings.Cut(e, "="); v != "" && n == c.Env {
			where = v
		}
	}
	at := filepath.Join(where, c.File)
	f, err := os.Open(at)
	if err != nil {
		return ""
	}
	defer f.Close()
	d := json.NewDecoder(bufio.NewReader(f))
	if t, err := d.Token(); err != nil || t != json.Delim('{') {
		return ""
	}
	for d.More() {
		k, err := d.Token()
		if err != nil {
			return ""
		}
		if k == c.Has {
			t, _ := d.Token()
			if t == json.Delim('{') && d.More() {
				return at
			}
			return ""
		}
		var past struct{} // Nothing of a value is kept.
		if err := d.Decode(&past); err != nil {
			if _, odd := err.(*json.UnmarshalTypeError); !odd {
				return ""
			}
		}
	}
	return ""
}

// toml writes a text as TOML takes it; JSON's way is TOML's too, but for one letter.
func toml(s string) string {
	b, _ := json.Marshal(s)
	return strings.ReplaceAll(string(b), "\u007f", `\u007f`)
}

// short runs a program that answers at once, and gives what it said. It is never cut off: see Look.
func short(ctx context.Context, command, env []string, args ...string) (string, error) {
	return said(ctx, most, false, command, env, args...)
}

// within does the same with what may be no AI at all, and ends it when it takes too long. It hears nothing, so whoever asks whether to
// install something gets no answer.
func within(ctx context.Context, patience time.Duration, command, env []string, args ...string) (string, error) {
	return said(ctx, patience, true, command, env, args...)
}

func said(ctx context.Context, patience time.Duration, end bool, command, env []string, args ...string) (string, error) {
	p, in, out, err := begin(command, args, env, os.TempDir(), "", nil)
	if err != nil {
		return "", err
	}
	_ = in.Close()
	type last struct {
		err  error
		said string
	}
	said := make(chan last, 1)
	go func() {
		b, _ := io.ReadAll(out)
		said <- last{p.wait(), string(b)}
	}()
	select {
	case e := <-said:
		if e.err != nil && e.said == "" {
			if w := strings.TrimSpace(p.stderr.String()); w != "" {
				return "", errors.New(keep.Clip(w, 300))
			}
			return "", e.err
		}
		// Some say who is signed in where others say what went wrong.
		if e.said == "" {
			return p.stderr.String(), nil
		}
		return e.said, nil
	case <-time.After(patience):
	case <-ctx.Done():
	}
	if end {
		p.stop(nil)
	}
	return "", errSlow
}

// most is how long the program of an AI may take for a short answer.
var most = time.Minute

var errSlow = errors.New("it did not answer")
