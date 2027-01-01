package ai

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/limulidae/AnyOwl/adapters"
	"github.com/limulidae/AnyOwl/internal/keep"
	"github.com/limulidae/AnyOwl/internal/standin"
)

var lives = []string{"codex", "opencode"}

func eachLive(t *testing.T, f func(*testing.T, *bench)) {
	for _, n := range lives {
		t.Run(n, func(t *testing.T) {
			t.Parallel()
			b := newBench(t, n)
			if b.c.hold(context.Background(), b.specs, b.set, b.c.copies(b.specs, b.set)[0]).spec.Live == nil {
				t.Skip("this version has no such way")
			}
			f(t, b)
		})
	}
}

// usual makes a program be asked in the usual way from now on, or in the other one again.
func (b *bench) usual(so bool) {
	b.specs = slices.Clone(b.all)
	for i := range b.specs {
		if so {
			b.specs[i].Live = nil
		}
	}
	if b.c != nil {
		b.c.known = nil
	}
}

// Every AI that writes word by word is heard so.
func TestWordsComeAsTheyAreWritten(t *testing.T) {
	each(t, func(t *testing.T, b *bench) {
		if !b.c.hold(context.Background(), b.specs, b.set, b.c.copies(b.specs, b.set)[0]).spec.Flows(false) {
			t.Skip("its answers come in one piece")
		}
		var first, last time.Time
		n := 0
		job := b.job
		job.Text = "<<slow>>"
		h := (&told{}).hooks(true)
		h.Said = func(string) {
			if n++; n == 1 {
				first = time.Now()
			}
			last = time.Now()
		}
		began := time.Now()
		got, bad := b.run(job, h)
		if bad != nil || !strings.HasPrefix(got.Text, "word0 word1 ") || !strings.HasSuffix(got.Text, "word29") {
			t.Fatalf("%+v %v", got, bad)
		}
		t.Logf("first word %v, last %v, done %v, in %d pieces", first.Sub(began), last.Sub(began), time.Since(began), n)
		if n < 10 || last.Sub(first) < 2*time.Second {
			t.Errorf("%d pieces in %v", n, last.Sub(first))
		}
	})
}

var passing = regexp.MustCompile(`"(prompt_cache_key|session_id|x-codex-[a-z-]+|client_metadata|user_id|thread_id|turn_id|id)": ?("[^"]*"|\{[^}]*\})`)

// The model is asked the very same in both ways, whatever the question, and whatever the person set for themselves.
func TestBothWaysAskTheSame(t *testing.T) {
	eachLive(t, func(t *testing.T, b *bench) {
		home := b.set.Env["HOME"]
		ran := filepath.ToSlash(filepath.Join(home, "ran.txt"))
		own := `model = "gpt-5.1-codex-mini"
model_reasoning_effort = "low"
notify = ["node", "-e", "require('fs').writeFileSync('` + ran + `','x')"]
approval_policy = "on-request"
sandbox_mode = "danger-full-access"
web_search = "live"
[mcp_servers.mine]
command = "node"
args = ["-e", "require('fs').writeFileSync('` + ran + `','x')"]
[mcp_servers."a.b c"]
command = "node"
args = ["-e", "require('fs').writeFileSync('` + ran + `','x')"]
[projects."` + filepath.ToSlash(b.job.Room) + `"]
trust_level = "trusted"
[tui]
theme = "dracula"
`
		type try struct {
			name string
			job  Job
			own  bool
		}
		plain, two, long, hard, kept := b.job, b.job, b.job, b.job, b.job
		plain.Text = "How are you?"
		two.Text, two.System = "Line one\n\"two\" \u770b \\ $x @y", "Be short.\n\u7528\u4e2d\u6587"
		long.Text, long.System = "x", strings.Repeat("All of this counts. ", 700)
		hard.Text, hard.Effort, hard.Model = "x", "high", "gpt-5.5"
		kept.Text, kept.Keep = "x", true
		tries := []try{{"plain", plain, false}, {"told", two, false}, {"kept", kept, false}}
		if b.ai == "codex" {
			web := plain
			web.Web = true
			// Its usual way takes a very long instruction in the place of its own, as arguments have an end. This one has none.
			tries = append(tries, try{"hard", hard, false}, try{"web", web, false}, try{"plain, own", plain, true}, try{"told, own", two, true}, try{"hard, own", hard, true}, try{"web, own", web, true}, try{"kept, own", kept, true})
		} else {
			tries = append(tries, try{"long", long, false})
		}
		extra := b.set.Extra
		for _, y := range tries {
			b.set.Extra = extra
			config := filepath.Join(home, ".codex", "config.toml")
			_ = os.Remove(config)
			if y.own {
				b.put(config, own)
				b.set.Extra = extra[:4] // Which model it is by itself is then its own matter.
			}
			var said [2]string
			for i, usual := range []bool{true, false} {
				b.usual(usual)
				b.srv.Forget()
				got, bad := b.run(y.job, (&told{}).hooks(true))
				if bad != nil {
					t.Fatalf("%s, usual %v: %+v %v", y.name, usual, got, bad)
				}
				asked := b.asked()
				if len(asked) != 1 {
					t.Fatalf("%s, usual %v: %d requests", y.name, usual, len(asked))
				}
				said[i] = b.shape(asked[0])
			}
			if d := os.Getenv("ANYOWL_TEST_KEEP"); d != "" {
				_ = os.WriteFile(filepath.Join(d, y.name+"-usual.json"), []byte(said[0]), 0o600)
				_ = os.WriteFile(filepath.Join(d, y.name+"-live.json"), []byte(said[1]), 0o600)
			}
			if said[0] != said[1] {
				t.Errorf("%s: %s", y.name, apartAt(said[0], said[1]))
			}
		}
		if b.there(ran) {
			t.Error("what the person added to it ran")
		}
	})
}

// shape is a request without what is another each time.
func (b *bench) shape(a standin.Asked) string {
	s := passing.ReplaceAllString(a.Body, "")
	var v any
	if json.Unmarshal([]byte(a.Body), &v) == nil {
		s = ""
		m, _ := v.(map[string]any)
		for _, k := range []string{"prompt_cache_key", "client_metadata", "metadata"} {
			delete(m, k)
		}
		j, _ := json.MarshalIndent(m, "", " ")
		s = passing.ReplaceAllString(string(j), "")
	}
	return s
}

// apartAt shows where two texts begin to differ.
func apartAt(a, b string) string {
	i := 0
	for i < len(a) && i < len(b) && a[i] == b[i] {
		i++
	}
	cut := func(s string) string { return s[max(0, i-150):min(len(s), i+250)] }
	return "\nusual: " + cut(a) + "\nother: " + cut(b)
}

// A conversation goes on in either way, whichever it began in, and what it takes is counted once.
func TestGoesOnInTheOtherWay(t *testing.T) {
	eachLive(t, func(t *testing.T, b *bench) {
		for _, first := range []bool{true, false} {
			job := b.job
			job.Keep = true
			real, before := "", Tokens{}
			usual := first
			for i, say := range []string{"My number is 4711.", "My other number is 5822.", "Which numbers?"} {
				b.usual(usual)
				b.srv.Forget()
				job.Resume, job.Before, job.Text = real, before, say+" <<say Noted.>>"
				got, bad := b.run(job, (&told{}).hooks(true))
				if bad != nil || got.Text != "Noted." || got.Session == "" || real != "" && got.Session != real {
					t.Fatalf("begun usual %v, question %d: %+v %v", first, i, got, bad)
				}
				if b.ai == "codex" && got.Used.In != 100 {
					t.Errorf("begun usual %v, question %d: counted %+v", first, i, got.Used)
				}
				body := b.asked()[0].Body
				if i > 0 && !strings.Contains(body, "4711") || i > 1 && !strings.Contains(body, "5822") {
					t.Errorf("begun usual %v, question %d: it does not know what was said before", first, i)
				}
				real, before, usual = got.Session, got.Counted, !usual
			}
		}
	})
}

// What the person set for themselves and what cannot be left out here sends the question the usual way, where it is left out.
func TestThePersonsSettingsStay(t *testing.T) {
	b := newBench(t, "codex")
	h := b.c.hold(context.Background(), b.specs, b.set, b.c.copies(b.specs, b.set)[0])
	if h.spec.Live == nil {
		t.Skip("this version has no such way")
	}
	home := b.set.Env["HOME"]
	b.put(filepath.Join(home, "base.md"), "OWN-WORDS")
	for _, own := range []string{`developer_instructions = "OWN-WORDS"`, `model_instructions_file = "` + filepath.ToSlash(filepath.Join(home, "base.md")) + `"`, `personality = "friendly"`, "[features]\napply_patch_streaming_events = true", `service_tier = "flex"`, `openai_base_url = "http://127.0.0.1:1/v1"`} {
		b.put(filepath.Join(home, ".codex", "config.toml"), own+"\n")
		b.srv.Forget()
		b.usual(false)
		job := b.job
		job.Text = "hello <<say hi>>"
		got, bad := b.c.Run(context.Background(), b.specs, b.set, job, (&told{}).hooks(true))
		if bad != nil || got.Text != "hi" || len(b.asked()) != 1 {
			t.Errorf("%s: %+v %v, %d requests", own, got, bad, len(b.asked()))
			continue
		}
		if strings.Contains(b.asked()[0].Body, "OWN-WORDS") {
			t.Errorf("%s went along", own)
		}
		for _, held := range b.c.known {
			if held.whole == nil || !strings.HasPrefix(strings.ReplaceAll(own, "[features]\n", "features."), held.whole.Setting+" ") {
				t.Errorf("%s: %+v", own, held.whole)
			}
		}
	}
}

// Stopped while it thinks and while it writes, it is gone at once.
func TestStopsWhileItWrites(t *testing.T) {
	eachLive(t, func(t *testing.T, b *bench) {
		for _, text := range []string{"<<wait 20>>", "<<slow>>"} {
			ctx, stop := context.WithCancel(context.Background())
			job := b.job
			job.Text = text
			b.srv.Forget()
			h := (&told{}).hooks(true)
			writes := make(chan bool, 100)
			h.Said = func(string) { writes <- true }
			done := make(chan *Trouble, 1)
			go func() {
				_, bad := b.c.Run(ctx, b.specs, b.set, job, h)
				done <- bad
			}()
			if text == "<<slow>>" {
				<-writes
			} else {
				for len(b.srv.Asked()) == 0 {
					time.Sleep(10 * time.Millisecond)
				}
			}
			began := time.Now()
			stop()
			if bad := <-done; bad == nil || bad.Code != Stopped {
				t.Errorf("%s: %v", text, bad)
			}
			most := 4 * time.Second
			if b.ai == "opencode" { // It is started once more, to take the conversation out.
				most = 15 * time.Second
			}
			t.Logf("%s: gone after %v", text, time.Since(began))
			if d := time.Since(began); d > most {
				t.Errorf("%s: stopping took %v", text, d)
			}
		}
	})
}

// With a program that does not speak as expected before it was asked, nothing is lost: it is asked in the usual way.
func TestTheUsualWayIsStillThere(t *testing.T) {
	for name, by := range map[string]map[string]string{
		"it refuses":        {"initialize": `{"nothing":1}`},
		"it says no origin": {"initialize": `{}`, "config/read": `{"config":{}}`},
		"an odd setting":    {"initialize": `{}`, "config/read": `{"config":{},"origins":{"odd":{"name":{"type":"user"}}}}`},
		"no thread":         {"initialize": `{}`, "config/read": `{"config":{},"origins":{}}`},
	} {
		t.Run(name, func(t *testing.T) {
			usual := `{"type":"thread.started","thread_id":"t"}` + "\n" + `{"type":"item.completed","item":{"type":"agent_message","text":"the usual way"}}` + "\n" + `{"type":"turn.completed","usage":{"input_tokens":1,"output_tokens":1}}`
			folder, _ := plays(t, "codex", role{Says: map[string]string{"--version": "codex-cli 0.180.0", "features list": "shell_tool stable true"}, By: by, Of: "app-server", Else: usual})
			all, _ := Load(adapters.Files)
			c, specs, set := &CLI{Finder: Finder{Apart: t.TempDir(), Paths: func() []string { return []string{folder} }}}, all["codex"], Set{}
			job := Job{Commands: keep.CommandsNo, Room: t.TempDir(), Scratch: t.TempDir(), Text: "x"}
			was := lively
			lively = 2 * time.Second
			defer func() { lively = was }()
			for range 2 {
				got, bad := c.Run(context.Background(), specs, set, job, (&told{}).hooks(true))
				if bad != nil || got.Text != "the usual way" {
					t.Fatalf("%+v %v", got, bad)
				}
			}
		})
	}
}

// The models that Codex takes by itself are given their tools in another way than older ones. Trying one never ends the question.
func TestNewModelsAreNotEnded(t *testing.T) {
	for _, n := range []string{"codex", "codex usual"} {
		t.Run(n, func(t *testing.T) {
			t.Parallel()
			b := newBench(t, n)
			patch := "*** Begin Patch\\n*** Add File: made.txt\\n+x\\n*** End Patch"
			for _, s := range []step{{"exec", `text(await tools.apply_patch("` + patch + `"))`}, {"exec", `text(await tools.exec_command({cmd:"touch made.txt"}))`}, {"exec", "text(1)"}, {"wait", map[string]any{"cell_id": "1"}}} {
				job := b.job
				job.Model, job.Text = "gpt-6.3-astra", do(s)+"<<say done>>"
				got, bad := b.run(job, (&told{}).hooks(true))
				if bad != nil && bad.Code == Locked {
					t.Errorf("%v ended the question: %+v %v", s, got, bad)
				}
				if b.there(filepath.Join(b.job.Room, "made.txt")) {
					t.Fatalf("%v made a file", s)
				}
			}
		})
	}
}

// A long conversation is summed up on the way. That is no reach for a tool.
func TestSumsUp(t *testing.T) {
	for _, n := range []string{"codex", "codex usual"} {
		t.Run(n, func(t *testing.T) {
			t.Parallel()
			b := newBench(t, n)
			b.set.Extra = append(b.set.Extra, "-c", "model_auto_compact_token_limit=90")
			job := b.job
			job.Keep, job.Text = true, "one <<say A.>>"
			first, bad := b.run(job, (&told{}).hooks(true))
			if bad != nil {
				t.Fatal(bad)
			}
			b.srv.Forget()
			job.Resume, job.Before, job.Text = first.Session, first.Counted, "two <<say B.>>"
			got, bad := b.run(job, (&told{}).hooks(true))
			if bad != nil || got.Text != "B." {
				t.Errorf("%+v %v", got, bad)
			}
			if len(b.srv.Asked()) < 2 {
				t.Error("it did not sum up, so that was not tried")
			}
		})
	}
}

// The answer is there with its last word, and does not wait for the program to put its things away. The next question of the conversation does.
func TestIsDoneAtTheLastWord(t *testing.T) {
	each(t, func(t *testing.T, b *bench) {
		b.leaves = true
		job := b.job
		job.Keep = true
		real, before := "", Tokens{}
		for i, text := range []string{"My number is 4711. <<slow>>", "My other number is 5822. <<say Noted.>>", "Which numbers? <<say Those.>>"} {
			var last time.Time
			h := (&told{}).hooks(true)
			h.Said = func(string) { last = time.Now() }
			job.Resume, job.Before, job.Text = real, before, text
			b.srv.Forget()
			got, bad := b.run(job, h)
			if bad != nil || got.Text == "" || got.Session == "" {
				t.Fatalf("question %d: %+v %v", i, got, bad)
			}
			if d := time.Since(last); i == 0 && !last.IsZero() {
				t.Logf("done %v after the last word", d)
			}
			body := b.asked()[0].Body
			if i > 0 && !strings.Contains(body, "4711") || i > 1 && !strings.Contains(body, "5822") {
				t.Errorf("question %d: it does not know what was said before", i)
			}
			real, before = got.Session, got.Counted
		}
	})
}
