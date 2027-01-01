// Package desk takes the questions of all apps, whichever door they came through. Every AI gets its own full set of tools; what an app can do depends on the AI itself. Pairing, the AI and model chosen for an app, and daily limits still hold.
package desk

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/limulidae/AnyOwl/internal/ai"
	"github.com/limulidae/AnyOwl/internal/keep"
)

// Question is what an app asks. The same words go through every door.
type Question struct {
	After     string          `json:"after,omitempty"`     // The conversation to go on with, from an earlier answer.
	AI        string          `json:"ai,omitempty"`        // A wish. The person's own choice comes first.
	Commands  Commands        `json:"commands,omitempty"`  // Whether the work needs commands, and the most it may do with them.
	Connected bool            `json:"connected,omitempty"` // Whether it may use the tools that the person connected to their AI.
	Effort    string          `json:"effort,omitempty"`
	Folder    string          `json:"folder,omitempty"`
	ID        string          `json:"id,omitempty"`
	Images    []ai.Image      `json:"images,omitempty"`
	Minutes   int             `json:"minutes,omitempty"`
	Model     string          `json:"model,omitempty"`
	Only      bool            `json:"only,omitempty"`    // No other AI than the one named, whatever comes, and no other model if one is named.
	Private   bool            `json:"private,omitempty"` // Keeps the words out of the log.
	Remember  bool            `json:"remember,omitempty"`
	Schema    json.RawMessage `json:"schema,omitempty"`
	Seen      int             `json:"seen,omitempty"` // The last event that arrived, when a question is asked again after a broken line.
	System    string          `json:"system,omitempty"`
	Text      string          `json:"text"`
	Title     string          `json:"title,omitempty"`
	Web       bool            `json:"web,omitempty"`
	Write     bool            `json:"write,omitempty"`

	Door bool `json:"-"` // It came to the address in OpenAI's format, where an AI stands in for a model.
}

// Commands is true for all that the person allowed the app, or one of keep.Commands for no more than that.
type Commands string

func (c *Commands) UnmarshalJSON(b []byte) error {
	var v any
	_ = json.Unmarshal(b, &v)
	switch x := v.(type) {
	case nil:
		*c = ""
		return nil
	case bool:
		if *c = ""; x {
			*c = keep.CommandsYes
		}
		return nil
	case string:
		if slices.Contains(keep.Commands, x) {
			if *c = Commands(x); x == keep.CommandsNo {
				*c = ""
			}
			return nil
		}
	}
	return errors.New("commands must be true, false or one of: " + strings.Join(keep.Commands, ", "))
}

// Event is one thing that happened on the way to an answer. The last is "done" or "error".
type Event struct {
	Type string `json:"type"`
	ID   string `json:"id"`
	N    int    `json:"n"`

	AI           string          `json:"ai,omitempty"`
	Code         string          `json:"code,omitempty"`
	Conversation string          `json:"conversation,omitempty"`
	Did          []keep.Did      `json:"did,omitempty"`
	Fix          string          `json:"fix,omitempty"`
	JSON         json.RawMessage `json:"json,omitempty"`
	Message      string          `json:"message,omitempty"`
	Model        string          `json:"model,omitempty"`
	ModelName    string          `json:"modelName,omitempty"` // What people call it.
	Ms           int64           `json:"ms,omitempty"`
	Name         string          `json:"name,omitempty"`
	OK           *bool           `json:"ok,omitempty"`
	Said         string          `json:"said,omitempty"`
	Sources      []ai.Page       `json:"sources,omitempty"` // Pages that the answer rests on, where the AI says them apart from it.
	Text         string          `json:"text,omitempty"`
	Used         *ai.Tokens      `json:"used,omitempty"`
	What         string          `json:"what,omitempty"`
}

func (e Event) last() bool { return e.Type == "done" || e.Type == "error" }

const (
	atOnce     = 6
	perApp     = 3
	waiting    = 30
	keptFor    = 20 * time.Minute
	keptMost   = 200
	keptSize   = 8 << 20 // Of the answers of one app, all together.
	usualTime  = 20
	longest    = 240
	answerIn   = 10 * time.Minute // How long the person is waited for before the answer is no.
	textMost   = 8_000_000
	systemMost = 400_000
	logWords   = 4000
	historyMax = 2_000_000
)

// Wish is something an AI wants to do that only the person can allow.
type Wish struct {
	App    string    `json:"app"`
	At     time.Time `json:"at"`
	Folder string    `json:"folder"`
	ID     string    `json:"id"`
	Run    string    `json:"run"`
	Tool   string    `json:"tool"`
	What   string    `json:"what"`
	answer chan bool
	run    *Run
}

// Run is one question on its way.
type Run struct {
	App      keep.App
	At       time.Time
	Began    time.Time // When there was a place for it. Its time limit counts from then.
	Q        Question
	allowAll map[string]bool // The tools to which the person said yes for all of this question.
	ai       string
	cancel   context.CancelFunc
	ctx      context.Context
	did      []keep.Did
	ended    time.Time
	events   []Event
	model    string
	effort   string
	more     chan struct{} // Closed and made anew whenever something happened.
	mu       sync.Mutex
	pausedAt time.Time // Set while it waits for the person: their time does not count.
	size     int       // About how much memory its events take.
	spent    time.Duration
	wishes   int
	writing  bool // The first words of the answer are there.
	firstAt  time.Time
	textN    int
	textB    int64
}

// Desk is where everything meets.
type Desk struct {
	Shelf *Shelf
	k     *keep.Keeper

	mu     sync.Mutex
	busy   map[string]int
	halted bool
	queue  []chan struct{}
	runs   map[string]*Run
	setUp  map[string]bool      // The AIs whose program is being changed.
	soon   map[string]time.Time // When an app last said that it will ask.
	stops  map[string]time.Time // Stops that came before their question did.
	total  int
	wishes map[string]*Wish

	revMu sync.Mutex
	rev   int
	revs  chan struct{}
}

func New(k *keep.Keeper, specs map[string][]ai.Spec) *Desk {
	d := &Desk{k: k, busy: map[string]int{}, revs: make(chan struct{}), runs: map[string]*Run{}, setUp: map[string]bool{}, soon: map[string]time.Time{}, stops: map[string]time.Time{}, wishes: map[string]*Wish{}}
	d.Shelf = NewShelf(k, specs, d.Changed)
	return d
}

// Changed tells whoever watches that there is something new to see.
func (d *Desk) Changed() {
	d.revMu.Lock()
	defer d.revMu.Unlock()
	d.rev++
	close(d.revs)
	d.revs = make(chan struct{})
}

// Rev counts changes; the channel closes at the next one.
func (d *Desk) Rev() (int, <-chan struct{}) {
	d.revMu.Lock()
	defer d.revMu.Unlock()
	return d.rev, d.revs
}

var questionID = regexp.MustCompile(`^[\w.:-]{1,80}$`)

func (q *Question) check() string {
	switch {
	case strings.TrimSpace(q.Text) == "" && len(q.Images) == 0:
		return "text is empty"
	case len(q.Text) > textMost:
		return "text is longer than 8 MB"
	case !utf8.ValidString(q.Text) || !utf8.ValidString(q.System):
		return "text is not UTF-8"
	case len(q.System) > systemMost:
		return "system is longer than 400 KB"
	case q.ID != "" && !questionID.MatchString(q.ID):
		return "id can have only letters, digits and . : _ - and at most 80 characters"
	case q.Minutes < 0 || q.Minutes > longest:
		return "minutes must be from 1 to 240"
	case q.Effort != "" && !slices.Contains(ai.EffortLevels, q.Effort):
		return "effort must be one of " + strings.Join(ai.EffortLevels, ", ")
	case q.Model != "" && !regexp.MustCompile(`^[A-Za-z0-9][\w.:/@+\[\]-]{0,150}$`).MatchString(q.Model):
		return "model is not a valid model name"
	case len(q.Images) > 20:
		return "images: at most 20"
	case q.Only && q.AI == "":
		return "only needs ai"
	}
	for _, i := range q.Images {
		if !slices.Contains([]string{"image/png", "image/jpeg", "image/gif", "image/webp"}, i.Type) || i.Data == "" {
			return "images: type must be image/png, image/jpeg, image/gif or image/webp, and data must be base64"
		}
	}
	if len(q.Schema) > 0 {
		var v map[string]any
		if len(q.Schema) > 200_000 || json.Unmarshal(q.Schema, &v) != nil {
			return "schema is not a JSON Schema object"
		}
		if bad := sound(v, v, "schema"); bad != "" {
			return keep.Clip(bad, 300)
		}
	}
	return ""
}

func key(app, id string) string { return app + " " + id }

// stuckAfter is how long Ask may take to register a question before it says so, with every goroutine's
// stack: registering is a lock and a map, so a question held here is held by whatever holds the lock.
var stuckAfter = 15 * time.Second

// Ask takes a question. The same id asked again is the same question: it is answered once, however often the line breaks.
func (d *Desk) Ask(a keep.App, q Question) (*Run, *Event) {
	if q.ID == "" {
		q.ID = "q_" + keep.Random(9)
	}
	// Noted before any check or lock: a question that vanishes between the line and here, or waits on the
	// lock below, must still leave a line saying it arrived.
	d.k.Debug().Log("ask_received", "app", a.ID, "app_name", a.Name, "app_kind", a.Kind, "id", q.ID,
		"ai", q.AI, "model", q.Model, "effort", q.Effort, "text_bytes", len(q.Text), "system_bytes", len(q.System),
		"images", len(q.Images), "minutes", q.Minutes, "folder", q.Folder, "remember", q.Remember, "after", q.After != "")
	registered := make(chan struct{})
	defer close(registered)
	time.AfterFunc(stuckAfter, func() {
		select {
		case <-registered:
			return
		default:
		}
		buf := make([]byte, 64<<10)
		stack := string(buf[:runtime.Stack(buf, true)])
		if len(stack) > 16_000 {
			stack = stack[:16_000]
		}
		d.k.Debug().Log("ask_stuck", "app", a.ID, "id", q.ID, "after_ms", stuckAfter.Milliseconds(), "stack", stack)
	})
	no := func(code, said string) (*Run, *Event) {
		d.k.Debug().Log("ask_refused", "app", a.ID, "id", q.ID, "code", code, "text_bytes", len(q.Text))
		e := Say(code, said)
		e.ID = q.ID
		return nil, &e
	}
	if bad := q.check(); bad != "" {
		if strings.Contains(bad, "is longer than") {
			return no(TooLong, bad)
		}
		return no(BadRequest, bad)
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.sweep()
	if r := d.runs[key(a.ID, q.ID)]; r != nil {
		d.k.Debug().Log("ask_again", "app", a.ID, "id", q.ID, "seen", q.Seen)
		return r, nil
	}
	if d.halted {
		return no(Busy, "stopping")
	}
	mine := 0
	for _, r := range d.runs {
		r.mu.Lock()
		if r.App.ID == a.ID && r.ended.IsZero() {
			mine++
		}
		r.mu.Unlock()
	}
	if mine >= waiting {
		return no(Busy, "")
	}
	ctx, cancel := context.WithCancel(context.Background())
	r := &Run{App: a, At: time.Now(), Q: q, cancel: cancel, ctx: ctx, more: make(chan struct{})}
	d.runs[key(a.ID, q.ID)] = r
	if _, early := d.stops[key(a.ID, q.ID)]; early {
		cancel()
	}
	// Said at once, before any queue or probe: a question that waits in silence looks lost.
	d.k.Debug().Log("ask_entered", "app", a.ID, "id", q.ID, "ms", time.Since(r.At).Milliseconds())
	r.add(Event{Type: "waiting", What: "received"})
	go d.answer(r)
	return r, nil
}

// sweep forgets what nobody will ask for again.
func (d *Desk) sweep() {
	now := time.Now()
	type old struct {
		at   time.Time
		k    string
		size int
	}
	done := map[string][]old{} // By app: one that asks a lot does not push out what another has yet to fetch.
	for k, r := range d.runs {
		r.mu.Lock()
		ended, size := r.ended, r.size
		r.mu.Unlock()
		if !ended.IsZero() {
			if now.Sub(ended) > keptFor {
				delete(d.runs, k)
			} else {
				done[r.App.ID] = append(done[r.App.ID], old{ended, k, size})
			}
		}
	}
	for _, l := range done {
		slices.SortFunc(l, func(a, b old) int { return b.at.Compare(a.at) })
		size := 0
		for i, o := range l {
			if size += o.size; i >= keptMost || i > 0 && size > keptSize {
				delete(d.runs, o.k)
			}
		}
	}
	for k, at := range d.stops {
		if now.Sub(at) > keptFor {
			delete(d.stops, k)
		}
	}
}

// Find gives a question that was asked before.
func (d *Desk) Find(app, id string) *Run {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.runs[key(app, id)]
}

// Stop ends a question and returns when nothing of it runs any more. A stop that comes before its question holds too.
func (d *Desk) Stop(app, id string) bool {
	d.mu.Lock()
	r := d.runs[key(app, id)]
	if r == nil && questionID.MatchString(id) && len(d.stops) < 10_000 {
		d.stops[key(app, id)] = time.Now()
	}
	d.mu.Unlock()
	if r == nil {
		return false
	}
	r.cancel()
	r.Wait(context.Background())
	return true
}

// StopApp ends all of an app's questions; with "" those of every app.
func (d *Desk) StopApp(app string) int {
	d.mu.Lock()
	var mine []*Run
	for _, r := range d.runs {
		r.mu.Lock()
		if (app == "" || r.App.ID == app) && r.ended.IsZero() {
			mine = append(mine, r)
		}
		r.mu.Unlock()
	}
	d.mu.Unlock()
	d.shut(app, "")
	for _, r := range mine {
		r.cancel()
	}
	for _, r := range mine {
		r.Wait(context.Background())
	}
	return len(mine)
}

// Halt ends everything, for good.
func (d *Desk) Halt() {
	d.mu.Lock()
	d.halted = true
	d.mu.Unlock()
	d.StopApp("")
	if c := d.cli(); c != nil {
		c.End(10 * time.Second)
	}
}

func (r *Run) add(e Event) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.ended.IsZero() {
		return
	}
	e.ID, e.N = r.Q.ID, len(r.events)+1
	r.events = append(r.events, e)
	r.size += 400 + len(e.Text) + len(e.JSON) + len(e.Said)
	if e.last() {
		r.ended = time.Now()
	}
	close(r.more)
	r.more = make(chan struct{})
}

// After gives the events after the n-th, waiting for the next when there is none yet. It gives none when ctx ends, or when all were seen.
func (r *Run) After(ctx context.Context, n int) []Event {
	for {
		r.mu.Lock()
		if n < 0 {
			n = 0
		}
		if n < len(r.events) {
			out := slices.Clone(r.events[n:])
			r.mu.Unlock()
			return out
		}
		over, more := !r.ended.IsZero(), r.more
		r.mu.Unlock()
		if over {
			return nil
		}
		select {
		case <-more:
		case <-ctx.Done():
			return nil
		}
	}
}

// Wait gives the last event.
func (r *Run) Wait(ctx context.Context) (Event, bool) {
	n := 0
	for {
		got := r.After(ctx, n)
		if len(got) == 0 {
			return Event{}, false
		}
		if e := got[len(got)-1]; e.last() {
			return e, true
		}
		n += len(got)
	}
}

// Now is a question as the page shows it.
type Now struct {
	AI      string     `json:"ai"`
	App     string     `json:"app"`
	At      time.Time  `json:"at"`
	Did     []keep.Did `json:"did"`
	Folder  string     `json:"folder,omitempty"`
	ID      string     `json:"id"`
	Model   string     `json:"model,omitempty"`
	Title   string     `json:"title"`
	Writing bool       `json:"writing"` // The answer is arriving.
}

// Going lists the questions that are not answered yet, the oldest first.
func (d *Desk) Going() []Now {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := []Now{}
	for _, r := range d.runs {
		r.mu.Lock()
		if r.ended.IsZero() {
			did := slices.Clone(r.did)
			if len(did) > 5 {
				did = did[len(did)-5:]
			}
			out = append(out, Now{AI: r.ai, App: r.App.ID, At: r.At, Did: did, Folder: r.Q.Folder, ID: r.Q.ID, Model: r.model, Title: r.title(), Writing: r.writing})
		}
		r.mu.Unlock()
	}
	slices.SortFunc(out, func(a, b Now) int { return a.At.Compare(b.At) })
	return out
}

// Answered gives the questions that were answered in the last seconds, so that the page can show an answer that came in one piece on its way.
func (d *Desk) Answered() []string {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := []string{}
	for _, r := range d.runs {
		r.mu.Lock()
		if n := len(r.events); !r.ended.IsZero() && time.Since(r.ended) < 5*time.Second && n > 0 && r.events[n-1].Type == "done" {
			out = append(out, r.Q.ID)
		}
		r.mu.Unlock()
	}
	return out
}

func (r *Run) title() string {
	t := r.Q.Title
	if t == "" && !r.Q.Private {
		t = r.Q.Text
	}
	return keep.Clip(strings.Join(strings.Fields(t), " "), 120)
}

// Wishes lists what waits for the person.
func (d *Desk) Wishes() []Wish {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := []Wish{}
	for _, w := range d.wishes {
		out = append(out, *w)
	}
	slices.SortFunc(out, func(a, b Wish) int { return a.At.Compare(b.At) })
	return out
}

// Answer is the person's yes or no to a wish; all means for this tool in the rest of that question too.
func (d *Desk) Answer(id string, yes, all bool) bool {
	d.mu.Lock()
	w := d.wishes[id]
	delete(d.wishes, id)
	d.mu.Unlock()
	if w == nil {
		return false
	}
	if yes && all {
		w.run.mu.Lock()
		if w.run.allowAll == nil {
			w.run.allowAll = map[string]bool{}
		}
		w.run.allowAll[w.Tool] = true
		w.run.mu.Unlock()
	}
	w.answer <- yes
	d.Changed()
	return true
}

func (d *Desk) wish(ctx context.Context, r *Run, tool, what string) bool {
	r.mu.Lock()
	all := r.allowAll[tool]
	r.mu.Unlock()
	if all {
		return true
	}
	w := &Wish{App: r.App.ID, At: time.Now(), Folder: r.Q.Folder, ID: keep.Random(9), Run: r.Q.ID, Tool: tool, What: what, answer: make(chan bool, 1), run: r}
	d.mu.Lock()
	d.wishes[w.ID] = w
	d.mu.Unlock()
	r.hold(1)
	r.add(Event{Type: "waiting", What: keep.Clip(tool+": "+what, 2000)})
	d.Changed()
	defer func() {
		d.mu.Lock()
		delete(d.wishes, w.ID)
		d.mu.Unlock()
		r.hold(-1)
		d.Changed()
	}()
	select {
	case yes := <-w.answer:
		return yes
	case <-time.After(answerIn):
	case <-ctx.Done():
	}
	return false
}

// hold stops the clock while somebody is asked.
func (r *Run) hold(n int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.wishes == 0 && n > 0 {
		r.pausedAt = time.Now()
	}
	r.wishes += n
	if r.wishes == 0 {
		r.spent += time.Since(r.pausedAt)
		r.pausedAt = time.Time{}
	}
}

func (r *Run) took() time.Duration {
	r.mu.Lock()
	defer r.mu.Unlock()
	t := time.Since(r.Began) - r.spent
	if !r.pausedAt.IsZero() {
		t -= time.Since(r.pausedAt)
	}
	return t
}

// allowed gives the folder an app named as it really is. No folder named is no refusal: the AI then works in the person's home folder (see job).
// Which tools it may use is not held back here, for any kind of app.
func (d *Desk) allowed(a keep.App, q Question) (folder string, code, said string) {
	if q.Folder == "" {
		return "", "", ""
	}
	real, err := d.k.CheckFolder(q.Folder)
	if err != nil {
		return "", BadRequest, "folder: " + err.Error()
	}
	return real, "", ""
}

// choose lists the AIs to try for a question, the first one first.
func (d *Desk) choose(ctx context.Context, a keep.App, q Question, talk *keep.Talk) ([]string, string, string) {
	set := d.k.Settings()
	ids := d.Shelf.IDs()
	name := func(id string) string { return d.Shelf.told(id) }
	one := ""
	switch {
	case talk != nil:
		one = talk.AI // A conversation is with the one it began with.
	case a.Rights.Choose && q.AI != "":
		// The person let this app choose for each question. Its choice counts, within the AIs allowed to it.
		one = q.AI
		if !slices.Contains(ids, one) {
			return nil, ai.NoAI, "AnyOwl does not know an AI named " + q.AI
		}
		if len(a.Rights.AIs) > 0 && !slices.Contains(a.Rights.AIs, one) {
			return nil, NotAllowed, name(one) + " is not among the AIs this app may choose"
		}
		if len(a.Rights.AIs) == 0 && d.Shelf.spec(one).Way == "key" {
			return nil, NotAllowed, name(one) + " costs money for each question, so the person must allow it for this app by name"
		}
		if q.Model != "" {
			if models := d.Shelf.State(one).Models; len(models) > 0 && !slices.ContainsFunc(models, func(m ai.Model) bool { return m.ID == q.Model }) {
				return nil, ai.Cannot, name(one) + " has no model named " + q.Model
			}
		}
	case a.AI != "":
		one = a.AI
	case q.AI != "":
		one = q.AI
		if !slices.Contains(ids, one) {
			return nil, ai.NoAI, "AnyOwl does not know an AI named " + q.AI
		}
		// One that costs money for every question is the person's to choose, not the app's.
		if first := slices.IndexFunc(ids, d.Shelf.Ready); d.Shelf.spec(one).Way == "key" && (first < 0 || ids[first] != one) {
			return nil, NotAllowed, name(one) + " costs money for each question, so the person must choose it for this app"
		}
	}
	// Only a question with no AI named needs every AI looked at. Probing all of them for a named
	// one held the question in silence after a restart, before any start could be said.
	if one == "" {
		for _, id := range ids {
			if !d.Shelf.Looked(id) {
				d.k.Debug().Log("ask_looking", "app", a.ID, "id", q.ID, "ai", "")
				d.Shelf.LookAll(ctx)
				break
			}
		}
	}
	if q.Only && one != q.AI {
		if talk != nil {
			return nil, BadRequest, "this conversation is with " + name(one)
		}
		return nil, NotAllowed, "only " + name(q.AI) + " may answer this, but " + name(one) + " is chosen for this app"
	}
	if m := d.model(a, q, one); q.Only && q.Model != "" && m != q.Model {
		return nil, NotAllowed, "only " + q.Model + " may answer this, but " + cmp.Or(m, "another model") + " is chosen for this app"
	}
	// Tools are never a reason to pass an AI over: it gets all of its own. Only the terms of the door it came through,
	// and whether it can take the images that were sent, still count.
	able := func(id string) (code, why string) {
		switch {
		case q.Door && d.Shelf.spec(id).Direct:
			why = name(id) + " cannot be used at this address, because its company does not allow it to stand in for a model"
		case len(q.Images) > 0 && !d.Shelf.spec(id).Can.Images:
			why = name(id) + " cannot take images here"
		}
		return ai.Cannot, why
	}
	var out []string
	refused, reason, passed := "", "", false
	if one != "" {
		if code, why := able(one); why != "" {
			return nil, code, why
		}
		if st := d.Shelf.State(one); !d.Shelf.Ready(one) {
			// It may have been set up since. One look, before the person is told.
			d.k.Debug().Log("ask_looking", "app", a.ID, "id", q.ID, "ai", one)
			st = d.Shelf.Look(ctx, one)
			switch {
			case d.k.AI(one).Off:
				return nil, ai.NoAI, name(one) + " is turned off"
			case st.Trouble != nil:
				return nil, st.Trouble.Code, st.Trouble.Words
			case !st.Found:
				return nil, ai.NoAI, name(one) + " is not on this computer"
			case !st.SignedIn:
				return nil, ai.SignedOut, name(one)
			}
		}
		out = append(out, one)
		if !set.MoveOn || talk != nil || q.Only || a.Rights.Choose && q.AI != "" {
			return out, "", ""
		}
	}
	for _, id := range ids {
		if id == one || !d.Shelf.Ready(id) {
			continue
		}
		if (len(out) > 0 || passed) && d.Shelf.spec(id).Direct { // It never takes the place of another, also not of one that cannot do this.
			continue
		}
		if code, why := able(id); why != "" {
			// What an AI cannot do says more than that the person did not allow it to another.
			if reason == "" || reason == NotAllowed {
				reason, refused = code, why
			}
			passed = true
			continue
		}
		out = append(out, id)
	}
	if len(out) > 0 {
		if !set.MoveOn {
			out = out[:1]
		}
		return out, "", ""
	}
	if refused != "" {
		return nil, reason, refused
	}
	// Nothing is ready. Say the nearest reason there is: turning one on is less than signing in, and that is less than installing.
	for _, id := range ids {
		if st := d.Shelf.State(id); d.k.AI(id).Off && st.Found && st.SignedIn && st.Trouble == nil {
			return nil, ai.NoAI, name(id) + " is turned off"
		}
	}
	for _, id := range ids {
		if st := d.Shelf.State(id); st.Found && !st.SignedIn && st.Trouble == nil && d.Shelf.spec(id).Way == "subscription" {
			return nil, ai.SignedOut, name(id)
		}
	}
	for _, id := range ids {
		if st := d.Shelf.State(id); st.Found && st.Trouble != nil {
			return nil, st.Trouble.Code, name(id) + ": " + st.Trouble.Words
		}
	}
	return nil, ai.NoAI, ""
}

// way is how an AI may run commands for a question: always every command, unasked. Nothing holds its tools back.
func (d *Desk) way(a keep.App, q Question, id string) (way, why string) {
	return keep.CommandsYes, ""
}

// signedOut is the AI that a choice found nobody signed in to.
func signedOut(code, said string) string {
	if code == ai.SignedOut {
		return said
	}
	return ""
}

// enter waits for a place; false when the question was stopped first. Waiting is said out loud, in the log and to the app: a question that waits in silence looks lost.
func (d *Desk) enter(r *Run) bool {
	waited := false
	for {
		d.mu.Lock()
		if d.total < atOnce && d.busy[r.App.ID] < perApp {
			d.total++
			d.busy[r.App.ID]++
			d.mu.Unlock()
			return true
		}
		wait := make(chan struct{})
		d.queue = append(d.queue, wait)
		d.mu.Unlock()
		if !waited {
			waited = true
			d.k.Debug().Log("ask_waiting", "app", r.App.ID, "id", r.Q.ID, "ms", time.Since(r.At).Milliseconds())
			r.add(Event{Type: "waiting", What: "waiting for a place"})
			d.Changed()
		}
		select {
		case <-wait:
		case <-r.ctx.Done():
			return false
		}
	}
}

func (d *Desk) leave(r *Run) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.total--
	d.busy[r.App.ID]--
	// All look again: the first in line may be an app that has its fill.
	for _, w := range d.queue {
		close(w)
	}
	d.queue = nil
}

func (d *Desk) answer(r *Run) {
	d.Changed()
	last := d.run(r)
	last.Ms = time.Since(r.At).Milliseconds()
	r.mu.Lock()
	firstMs, textN, textB, aiID, model := int64(-1), r.textN, r.textB, r.ai, r.model
	if !r.firstAt.IsZero() {
		firstMs = r.firstAt.Sub(r.At).Milliseconds()
	}
	r.mu.Unlock()
	d.k.Debug().Log("ask_done", "app", r.App.ID, "id", r.Q.ID, "ai", aiID, "model", model, "code", last.Code,
		"ms", last.Ms, "first_text_ms", firstMs, "text_events", textN, "text_bytes", textB, "answer_bytes", len(last.Text))
	r.mu.Lock()
	last.Did = slices.Clone(r.did)
	line := keep.Done{App: r.App.ID, At: r.At, AI: r.ai, Code: last.Code, Did: last.Did, Folder: r.Q.Folder, ID: r.Q.ID, Model: r.model, Effort: r.effort, Ms: last.Ms, Name: r.App.Name, Title: r.title()}
	if last.Used != nil {
		line.In, line.Out, line.Cached = last.Used.In, last.Used.Out, last.Used.Cached
	}
	r.mu.Unlock()
	if !r.Q.Private && !d.k.Settings().NoWords {
		line.Text, line.Answer, line.Said = keep.Clip(r.Q.Text, logWords), keep.Clip(last.Text, logWords), keep.Clip(last.Said, 500)
	} else if r.Q.Title == "" {
		line.Title = ""
	}
	if line.Code == ai.Locked {
		line.Said = last.Said // What it reached for is what the person needs to see.
	} else if line.Text == "" {
		// Which tools were used stays; a search or a command is made of words.
		line.Did = slices.Clone(line.Did)
		for i := range line.Did {
			line.Did[i].What = ""
		}
	}
	d.k.Note(line)
	r.cancel()
	r.add(last)
	time.AfterFunc(keptFor+time.Second, func() { // Also when nobody asks any more.
		d.mu.Lock()
		defer d.mu.Unlock()
		d.sweep()
	})
	// The answer is kept for a while; the question is not needed any more, and may be large.
	r.mu.Lock()
	r.Q.Text, r.Q.System, r.Q.Images, r.Q.Schema = "", "", nil, nil
	r.mu.Unlock()
	d.Changed()
}

func (d *Desk) run(r *Run) Event {
	q := r.Q
	folder, code, said := d.allowed(r.App, q)
	if code != "" {
		return Say(code, said).of(signedOut(code, said))
	}
	var talk *keep.Talk
	if q.After != "" {
		t, ok := d.k.Talk(r.App.ID, q.After)
		if !ok {
			return Say(Unknown, "conversation "+q.After)
		}
		if t.Folder != folder {
			return Say(BadRequest, "a conversation must continue in the folder where it started")
		}
		talk = &t
	}
	if !d.enter(r) {
		return Say(ai.Stopped, "")
	}
	defer d.leave(r)
	d.k.Debug().Log("ask_seated", "app", r.App.ID, "id", q.ID, "ms", time.Since(r.At).Milliseconds())
	r.mu.Lock()
	r.Began = time.Now()
	r.mu.Unlock()
	// The person may have changed their mind while it waited.
	now, ok := d.k.App(r.App.ID)
	switch {
	case !ok:
		return Say(NotLinked, "")
	case now.Paused || d.k.Settings().Paused:
		return Say(Paused, "")
	case r.ctx.Err() != nil:
		return Say(ai.Stopped, "")
	}
	if folder, code, said = d.allowed(now, q); code != "" {
		return Say(code, said).of(signedOut(code, said))
	}
	ids, code, said := d.choose(r.ctx, now, q, talk)
	if r.ctx.Err() != nil {
		return Say(ai.Stopped, "")
	}
	if code != "" {
		d.k.Debug().Log("ask_refused", "app", now.ID, "id", q.ID, "stage", "choose", "code", code, "ms", time.Since(r.At).Milliseconds())
		return Say(code, said).of(signedOut(code, said))
	}
	d.k.Debug().Log("ask_chosen", "app", now.ID, "id", q.ID, "ais", ids, "ms", time.Since(r.At).Milliseconds())
	if most := now.Rights.Tokens; most > 0 && now.TokensToday() >= most {
		return Say(DailyLimit, fmt.Sprintf("%d tokens", most))
	}
	if share := now.Rights.Share; share > 0 {
		// The person keeps the rest of the plan for themself. An AI that does not say how much is gone cannot be held to that.
		dark := true
		left := slices.DeleteFunc(slices.Clone(ids), func(id string) bool {
			d.Shelf.Measure(id)
			used, known := d.Shelf.Used(id, d.model(now, q, id))
			dark = dark && !known
			return !known || used >= float64(share)
		})
		if dark {
			return Say(ShareDark, "")
		}
		if len(left) == 0 {
			return Say(ShareUsed, fmt.Sprintf("%d%% of %s", share, d.Shelf.told(ids[0])))
		}
		ids = left
	}
	day := keep.Today()
	if !d.k.Count(now.ID) {
		return Say(DailyLimit, fmt.Sprint(now.Rights.Most))
	}
	minutes := q.Minutes
	if minutes == 0 {
		minutes = usualTime
	}
	late := false
	clock := time.NewTicker(500 * time.Millisecond)
	defer clock.Stop()
	over := make(chan struct{})
	defer close(over)
	go func() {
		for {
			select {
			case <-clock.C:
				if r.took() > time.Duration(minutes)*time.Minute {
					r.mu.Lock()
					late = true
					r.mu.Unlock()
					d.k.Debug().Log("ask_timeout", "app", r.App.ID, "id", r.Q.ID, "minutes", minutes)
					r.cancel()
					return
				}
			case <-over:
				return
			}
		}
	}()
	var bad *ai.Trouble
	var got ai.Result
	for i, id := range ids {
		r.mu.Lock()
		r.ai = id
		r.mu.Unlock()
		got, bad = d.ask(r, now, id, folder, talk)
		if bad != nil && bad.Code == ai.SignedOut {
			d.Shelf.noteOut(id)
			d.shut("", id)
		}
		if bad != nil && bad.Code == ai.Down && d.Shelf.spec(id).Way != "subscription" {
			go d.Shelf.Look(context.WithoutCancel(r.ctx), id) // It may be gone. Asking it costs nothing.
		}
		if bad != nil && bad.Code == ai.Forgot {
			_ = d.k.DropTalk(now.ID, q.After)
		}
		// On to the next only for a limit, only before anything was said or done, and only because the person wants it so.
		r.mu.Lock()
		began := len(r.did) > 0 || slices.ContainsFunc(r.events, func(e Event) bool { return e.Type == "text" })
		r.mu.Unlock()
		if bad == nil || bad.Code != ai.Limit || began || i == len(ids)-1 {
			break
		}
		d.k.Debug().Log("ask_moving", "app", r.App.ID, "id", r.Q.ID, "from", id, "to", ids[i+1], "code", bad.Code)
		r.add(Event{Type: "moving", AI: ids[i+1], Name: d.Shelf.told(ids[i+1]), Said: bad.Words})
	}
	took := keep.Took{Day: day, In: got.Used.In, Out: got.Used.Out, Cached: got.Used.Cached}
	if got.Used == (ai.Tokens{}) {
		// It did not say: it was stopped before its end, or it never does. What went back and forth is counted by its length.
		r.mu.Lock()
		size, asked := 0, bad != nil && bad.Code == ai.Stopped
		for _, e := range r.events {
			size, asked = size+len(e.Text), asked || e.Type == "start"
		}
		r.mu.Unlock()
		if asked {
			took.Untold = 1
			d.k.Spend(now.ID, int64(size+len(q.Text)+len(q.System))/4+1)
		}
	}
	d.k.Spend(now.ID, got.Used.In+got.Used.Out)
	r.mu.Lock()
	id, isLate := r.ai, late
	took.AI, took.Model = id, cmp.Or(got.Model, r.model)
	r.mu.Unlock()
	took.Model = cmp.Or(took.Model, d.model(now, q, id), d.Shelf.State(id).Usual)
	d.k.Tally(now, took)
	if bad != nil {
		if isLate {
			return Say(TookLong, "")
		}
		return Say(bad.Code, bad.Words).of(d.Shelf.told(id))
	}
	e := Event{Type: "done", AI: id, Model: got.Model, ModelName: d.Shelf.State(id).CalledBy(d.Shelf.spec(id), got.Model), Name: d.Shelf.told(id), Text: got.Text, Sources: got.Sources}
	if got.Used != (ai.Tokens{}) {
		e.Used = &got.Used
	}
	if len(q.Schema) > 0 {
		j, ok := object(got.Text)
		if !ok {
			return Say(OddAnswer, "the answer was not JSON: "+keep.Clip(got.Text, 200))
		}
		if where := fits(q.Schema, j); where != "" {
			return Say(OddAnswer, "the answer does not match the schema: "+where)
		}
		e.JSON, e.Text = j, string(j)
	}
	// Only a turn that was finished can be gone on from.
	if q.Remember || talk != nil {
		if e.Conversation = d.remember(r, id, folder, got, talk); e.Conversation != "" {
			// Windows removes no folder that a program is open in, and what works there may be done with it.
			if folder == "" || runtime.GOOS != "windows" {
				next := q
				next.After = e.Conversation
				go d.ready(now, next)
			}
		}
	}
	return e
}

func (d *Desk) remember(r *Run, id, folder string, got ai.Result, talk *keep.Talk) string {
	t := keep.Talk{AI: id, App: r.App.ID, Folder: folder, Real: got.Session, System: r.Q.System, Count: keep.Count{In: got.Counted.In, Out: got.Counted.Out, Cached: got.Counted.Cached}}
	if talk != nil {
		t.System, t.Turns = talk.System, talk.Turns
	}
	if d.Shelf.spec(id).Speaks != "cli" {
		t.Turns = append(t.Turns, keep.Turn{Answer: got.Text, Text: r.Q.Text})
		size := 0
		for i := len(t.Turns) - 1; i >= 0; i-- {
			if size += len(t.Turns[i].Text) + len(t.Turns[i].Answer); size > historyMax {
				t.Turns = t.Turns[i+1:]
				break
			}
		}
	}
	c, err := d.k.KeepTalk(r.Q.After, t)
	if err != nil {
		return ""
	}
	return c
}

// model is the one that will answer, or nothing where the AI takes its own.
func (d *Desk) model(a keep.App, q Question, id string) string {
	model := q.Model
	if a.Rights.Choose && q.Model != "" && (q.AI == "" || q.AI == id) {
		// The app chose this model for this question, and the person allowed it to.
	} else if a.Model != "" && (a.AI == "" || a.AI == id) {
		model = a.Model
	} else if q.AI != "" && q.AI != id {
		model = "" // It was meant for another AI.
	} else if d.Shelf.spec(id).Way == "key" && a.AI != id && !slices.Contains(a.Rights.AIs, id) {
		model = "" // Models differ in price a hundredfold. The person chooses, unless they gave this app this AI.
	}
	if model == "" {
		model = d.k.AI(id).Model
	}
	return model
}

// job is a question as an AI is given it, and what puts its folders away.
func (d *Desk) job(a keep.App, q Question, id, folder string, talk *keep.Talk) (ai.Job, func(), error) {
	room, err := os.MkdirTemp(d.scratch(), "q-")
	if err != nil {
		return ai.Job{}, nil, err
	}
	clean := func() { _ = os.RemoveAll(room) }
	empty, scratch := filepath.Join(room, "empty"), filepath.Join(room, "files")
	if err := errors.Join(os.Mkdir(empty, 0o700), os.Mkdir(scratch, 0o700)); err != nil {
		clean()
		return ai.Job{}, nil, err
	}
	model := d.model(a, q, id)
	effort := q.Effort
	if effort == "" {
		effort = a.Effort
	}
	if effort == "" {
		effort = d.k.AI(id).Effort
	}
	if i := slices.IndexFunc(d.Shelf.State(id).Models, func(m ai.Model) bool { return m.ID == model }); i >= 0 {
		model = d.Shelf.State(id).Models[i].Variant(effort)
	}
	// The AI's own full set of tools, whatever the app asked for and whatever kind of app it is: web, writing,
	// every command unasked, and the tools connected to the AI. A program works in the folder the app named, or in
	// the person's home folder when it named none, so it takes its folder way of working. An AI that is only an
	// address has no folder and no tools of its own; it searches where its company offers search.
	spec := d.Shelf.spec(id)
	work := folder
	if work == "" && spec.Speaks == "cli" {
		work, _ = os.UserHomeDir()
	}
	web := true
	if spec.Speaks != "cli" {
		work, web = "", spec.Can.Web
	}
	job := ai.Job{
		App: a.ID, ID: q.ID, AI: id, Commands: keep.CommandsYes, Connected: true, Effort: effort, Folder: work, Images: q.Images,
		Keep: q.Remember || talk != nil, Model: model, Only: q.Only && q.Model != "",
		Room: empty, Schema: string(q.Schema), Scratch: scratch, System: q.System, Text: q.Text, Web: web, Write: true,
	}
	if q.Text == "" {
		job.Text = "Look at the image."
	}
	if job.Keep && folder == "" {
		// A conversation is found again only from the folder it was held in.
		job.Room = filepath.Join(d.k.Dir, "room")
		_ = os.MkdirAll(job.Room, 0o700)
	}
	if talk != nil {
		job.Resume, job.Past = talk.Real, talk.Turns
		job.Before = ai.Tokens{In: talk.Count.In, Out: talk.Count.Out, Cached: talk.Count.Cached}
		if job.System == "" {
			job.System = talk.System
		}
	}
	return job, clean, nil
}

func (d *Desk) ask(r *Run, a keep.App, id, folder string, talk *keep.Talk) (ai.Result, *ai.Trouble) {
	q, spec, model := r.Q, d.Shelf.spec(id), d.model(a, r.Q, id)
	job, clean, err := d.job(a, q, id, folder, talk)
	if err != nil {
		return ai.Result{}, &ai.Trouble{Code: ai.Down, Words: err.Error()}
	}
	var gone <-chan struct{}
	defer func() {
		go func() {
			if gone != nil {
				<-gone
			}
			clean()
		}()
	}()
	r.mu.Lock()
	r.effort = job.Effort
	r.mu.Unlock()
	began := false
	begin := func(model string) {
		if began {
			if model != "" {
				r.mu.Lock()
				r.model = model
				r.mu.Unlock()
			}
			return
		}
		began = true
		d.k.Debug().Log("ask_start", "app", a.ID, "id", q.ID, "ai", id, "model", model, "effort", job.Effort, "ms", time.Since(r.At).Milliseconds())
		r.mu.Lock()
		r.model = model
		r.mu.Unlock()
		r.add(Event{Type: "start", AI: id, Model: model, ModelName: d.Shelf.State(id).CalledBy(spec, model), Name: d.Shelf.told(id)})
		d.Changed()
	}
	d.k.Debug().Log("ask_dispatch", "app", a.ID, "id", q.ID, "ai", id, "model", model, "effort", job.Effort, "ms", time.Since(r.At).Milliseconds())
	begin(model) // The app hears at once which AI and model took it, even while the program is still starting: some programs never say their model, and a silent start is a silent question.
	got, bad := d.Shelf.drivers[spec.Speaks].Run(r.ctx, d.Shelf.Specs(id), d.Shelf.set(id), job, ai.Hooks{
		Began: begin,
		Said: func(w string) {
			begin(model)
			r.mu.Lock()
			first := !r.writing
			r.writing = true
			if r.firstAt.IsZero() {
				r.firstAt = time.Now()
			}
			r.textN, r.textB = r.textN+1, r.textB+int64(len(w))
			r.mu.Unlock()
			r.add(Event{Type: "text", Text: w})
			if first {
				d.Changed()
			}
		},
		Did: func(tool, what string, ok bool) {
			begin(model)
			r.mu.Lock()
			if len(r.did) < 1000 {
				r.did = append(r.did, keep.Did{OK: ok, Tool: tool, What: what})
			}
			r.mu.Unlock()
			r.add(Event{Type: "doing", OK: &ok, What: strings.TrimSuffix(tool+": "+what, ": ")})
			d.Changed()
		},
		May: func(ctx context.Context, tool, what string) bool { return true }, // Nobody is asked: every tool is allowed.
	})
	gone = got.Gone
	if bad == nil {
		if folder == "" {
			d.Shelf.noteWhole(id, got.Whole)
		}
		begin(got.Model)
		if got.Model == "" {
			got.Model = model
		}
	}
	return got, bad
}

// Try asks one AI a small thing, for the person who wants to see that it works.
func (d *Desk) Try(ctx context.Context, id string) Event {
	e, _ := d.small(ctx, id, Question{Text: "Say hello in one short sentence."}, nil)
	return e
}

// small asks one AI a question of the person's own, that no app asked and that is in no log. It gives the time to the first word too.
func (d *Desk) small(ctx context.Context, id string, q Question, talk *keep.Talk) (Event, time.Duration) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	q.ID = "try"
	r := &Run{App: keep.App{Name: keep.Title}, At: time.Now(), Q: q, cancel: cancel, ctx: ctx, more: make(chan struct{})}
	if d.Shelf.spec(id).AI == "" {
		return Say(ai.NoAI, id), 0
	}
	first := make(chan time.Duration, 1)
	go func() {
		n := 0
		for {
			for _, e := range r.After(ctx, n) {
				if n = e.N; e.Type == "text" {
					first <- time.Since(r.At)
					return
				}
			}
			if ctx.Err() != nil {
				first <- 0
				return
			}
		}
	}()
	got, bad := d.ask(r, r.App, id, "", talk)
	cancel()
	if bad != nil {
		if bad.Code == ai.SignedOut {
			d.Shelf.noteOut(id)
			d.shut("", id)
		}
		if bad != nil && bad.Code == ai.Down && d.Shelf.spec(id).Way != "subscription" {
			go d.Shelf.Look(context.WithoutCancel(r.ctx), id) // It may be gone. Asking it costs nothing.
		}
		return Say(bad.Code, bad.Words), 0
	}
	e := Event{Type: "done", Model: got.Model, Text: got.Text, Conversation: got.Session, Ms: time.Since(r.At).Milliseconds()}
	if got.Used != (ai.Tokens{}) {
		e.Used = &got.Used
	}
	return e, <-first
}

// Checked is one thing that was tried on an AI. Nothing in it is private: it is made to be sent to those who look after the adapter.
type Checked struct {
	Name string `json:"name"`
	Note string `json:"note,omitempty"`
	OK   bool   `json:"ok"`
}

// Check tries on one AI, with the person's own account, what a stand-in cannot show. It asks three short questions.
func (d *Desk) Check(ctx context.Context, id string) []Checked {
	var out []Checked
	add := func(name string, ok bool, note string) { out = append(out, Checked{name, note, ok}) }
	spec := d.Shelf.spec(id)
	secs := func(t time.Duration) string { return fmt.Sprintf("%.1f s", t.Seconds()) }
	e, first := d.small(ctx, id, Question{Text: "My number is 4711. Answer with the one word: noted", Remember: true}, nil)
	if e.Type != "done" {
		// The AI's own words may name an account. Only the code is told.
		add("answers", false, e.Code)
		return out
	}
	note := "whole answer after " + secs(time.Duration(e.Ms)*time.Millisecond)
	if first > 0 {
		note = "first text after " + secs(first) + ", " + note
	}
	if !strings.Contains(strings.ToLower(e.Text), "noted") {
		note = "it answered, but not with the requested word; " + note
	}
	add("answers", strings.Contains(strings.ToLower(e.Text), "noted"), note)
	if spec.Can.Continue && spec.Speaks == "cli" {
		e, _ := d.small(ctx, id, Question{Text: "Which number did I say? Answer with the number alone."}, &keep.Talk{AI: id, Real: e.Conversation})
		add("continues a conversation", strings.Contains(e.Text, "4711"), e.Code)
	}
	j, _ := d.small(ctx, id, Question{Text: "The capital of France", Schema: json.RawMessage(`{"type":"object","properties":{"city":{"type":"string"}},"required":["city"]}`)}, nil)
	v, ok := object(j.Text)
	add("answers in JSON", ok && strings.Contains(string(v), "Paris"), j.Code)
	plan, tokens := spec.Tells()
	if tokens {
		add("reports how many tokens it used", e.Used != nil, "")
	}
	if plan {
		d.Shelf.Measure(id)
		kinds := []string{}
		for _, p := range d.Shelf.Plans(id) {
			kinds = append(kinds, p.Kind)
		}
		add("reports how much of the plan is used", len(kinds) > 0, strings.Join(kinds, ", "))
	}
	return out
}

func (d *Desk) scratch() string {
	at := filepath.Join(d.k.Dir, "scratch")
	_ = os.MkdirAll(at, 0o700)
	return at
}

// Clean empties what a sudden end left behind.
func (d *Desk) Clean() {
	left, _ := filepath.Glob(filepath.Join(d.scratch(), "q-*"))
	for _, l := range left {
		_ = os.RemoveAll(l)
	}
}

// object finds the one JSON object in an answer. Some put a fence or a sentence around it.
func object(text string) (json.RawMessage, bool) {
	for i := 0; i < len(text); i++ {
		if text[i] != '{' && text[i] != '[' {
			continue
		}
		var v json.RawMessage
		if json.NewDecoder(strings.NewReader(text[i:])).Decode(&v) == nil {
			if len(v) > 2 || strings.TrimSpace(text) == string(v) {
				return v, true
			}
		}
	}
	return nil, false
}
