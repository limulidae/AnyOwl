package ai

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/limulidae/AnyOwl/adapters"
)

// This test plays the program: a stand-in cannot make the real one say how much of a plan is used, because nobody has a plan there.
func TestMain(m *testing.M) {
	if playing() {
		return
	}
	says := os.Getenv("LANG")
	if !strings.HasPrefix(says, "plays ") {
		os.Exit(m.Run())
	}
	if len(os.Args) == 2 && os.Args[1] == "--version" {
		fmt.Println("9.9.9")
		return
	}
	if slices.Contains(os.Args, "/usage") {
		fmt.Println("a line that is no JSON")
		fmt.Println(strings.TrimPrefix(says, "plays "))
		return
	}
	in := bufio.NewScanner(os.Stdin)
	for in.Scan() {
		if strings.Contains(in.Text(), `"initialize"`) {
			fmt.Println(`{"id":0,"result":{}}`)
		}
		if strings.Contains(in.Text(), "account/rateLimits/read") {
			fmt.Println("a line that is no JSON")
			fmt.Println(strings.TrimPrefix(says, "plays "))
		}
	}
}

func TestUsage(t *testing.T) {
	all, _ := Load(adapters.Files)
	at := time.Now().Add(time.Hour).Truncate(time.Second)
	for name, c := range map[string]struct {
		ai, says string
		want     []Plan
	}{
		"claude": {"claude", `{"type":"assistant","usage_report":{"session":{},"rate_limits":{"limits":[{"kind":"session","percent":12,"resets_at":"` + at.UTC().Format(time.RFC3339) + `","scope":null},{"kind":"weekly_all","percent":41.5,"resets_at":null},{"kind":"weekly_scoped","percent":90,"resets_at":null,"scope":{"model":{"display_name":"One"}}}]}}}`,
			[]Plan{{"five_hour", "", at, .12}, {"seven_day", "", time.Time{}, .415}, {"seven_day", "One", time.Time{}, .9}}},
		"claude with a key": {"claude", `{"type":"assistant","message":{"content":[]}}`, nil},
		"claude, no report": {"claude", `{"type":"assistant","usage_report":{"session":{},"rate_limits":null}}`, nil},
		"codex":             {"codex", fmt.Sprintf(`{"id":1,"result":{"rateLimits":{"primary":{"usedPercent":7,"windowDurationMins":300,"resetsAt":%d},"secondary":{"usedPercent":130,"windowDurationMins":10080,"resetsAt":null}}}}`, at.Unix()), []Plan{{"five_hour", "", at, .07}, {"seven_day", "", time.Time{}, 1}}},
		"codex with a key":  {"codex", `{"id":1,"error":{"code":-32600,"message":"account authentication required"}}`, nil},
	} {
		s := all[c.ai][0]
		self, _ := os.Executable()
		s.Program = &Program{Names: []string{strings.TrimSuffix(filepath.Base(self), ".exe")}, Version: []string{"--version"}, From: "9.9.9", Tested: []string{"9.9.9"}}
		cli := &CLI{Finder: Finder{Apart: t.TempDir(), Paths: func() []string { return []string{filepath.Dir(self)} }}}
		got := cli.Usage(context.Background(), []Spec{s}, Set{Env: map[string]string{"LANG": "plays " + c.says}})
		if len(got) != len(c.want) {
			t.Errorf("%s: %v", name, got)
			continue
		}
		for i, p := range got {
			if w := c.want[i]; p.Kind != w.Kind || p.Model != w.Model || p.Used != w.Used || !p.Resets.Equal(w.Resets) {
				t.Errorf("%s: %v, not %v", name, p, w)
			}
		}
	}
}
