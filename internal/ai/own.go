package ai

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

// Own is what a program adds to every question out of the person's own folder, though it was told not to. No app may be given that.
type Own struct {
	// Env names the program's own folder, and Usual is where it is when that is not set, under the person's.
	Env   string `json:"env"`
	Usual string `json:"usual"`
	// Program is where a launcher that npm installed keeps the program itself, in that folder.
	Program string `json:"program,omitempty"`
	// Takes are small files that the program makes slowly when its folder is new, and that say nothing about the person. A question that
	// gets a new folder begins with them.
	Takes []string `json:"takes,omitempty"`
	// Adds are files in it that go along with every question. Where there is one, the program is given a folder of its own under
	// AnyOwl's, and the person signs in there once.
	Adds []string `json:"adds"`
	// Skills are folders of texts, each called by its name after Sign. "{{own}}" is the program's own folder.
	Skills []string `json:"skills,omitempty"`
	Sign   string   `json:"sign,omitempty"`
}

// own gives the program's own folder, and whether it is one apart from the person's.
func (c *CLI) own(o Own, set Set) (string, bool) {
	at := set.Env[o.Env]
	if at == "" {
		at = os.Getenv(o.Env)
	}
	if at == "" {
		home, _ := os.UserHomeDir()
		at = filepath.Join(home, filepath.FromSlash(o.Usual))
	}
	for _, f := range o.Adds {
		if b, err := os.ReadFile(filepath.Join(at, f)); err == nil && strings.TrimSpace(string(b)) != "" {
			return filepath.Join(c.Apart, strings.TrimPrefix(filepath.Base(o.Usual), ".")), true
		}
	}
	return at, false
}

// environmentOf is the environment for one AI's program.
func (c *CLI) environmentOf(s Spec, set Set, mark string) []string {
	env := c.environment(set, mark)
	if s.Own != nil {
		if at, apart := c.own(*s.Own, set); apart {
			_ = os.MkdirAll(at, 0o700)
			env = append(env, s.Own.Env+"="+at)
		}
	}
	return env
}

// SignIn is what the person types to sign in, and whether that is for AnyOwl alone.
func (c *CLI) SignIn(s Spec, set Set) (string, bool) {
	if s.Own != nil {
		if at, apart := c.own(*s.Own, set); apart {
			if runtime.GOOS == "windows" {
				return "$env:" + s.Own.Env + "='" + strings.ReplaceAll(at, "'", "''") + "'; " + s.SignIn, true
			}
			return s.Own.Env + "='" + strings.ReplaceAll(at, "'", `'\''`) + "' " + s.SignIn, true
		}
	}
	return s.SignIn, false
}

var skillName = regexp.MustCompile(`(?m)^name:\s*["']?([\w.:-]+)`)

// uncalled keeps the name of one of the person's skills in a question what it is: a word. The program would put the skill's whole
// text beside it. Nothing else in the text is touched.
func (c *CLI) uncalled(text string, s Spec, set Set) string {
	if s.Own == nil || s.Own.Sign == "" || !strings.Contains(text, s.Own.Sign) {
		return text
	}
	at, _ := c.own(*s.Own, set)
	home := set.Env["HOME"]
	if home == "" {
		home, _ = os.UserHomeDir()
	}
	for _, d := range s.Own.Skills {
		d = strings.ReplaceAll(d, "{{own}}", at)
		if r, ok := strings.CutPrefix(d, "~/"); ok {
			d = filepath.Join(home, filepath.FromSlash(r))
		}
		var all []string
		for _, p := range []string{"*", ".system/*", "*/*"} {
			found, _ := filepath.Glob(filepath.Join(d, p, "SKILL.md"))
			all = append(all, found...)
		}
		for _, f := range all {
			names := []string{filepath.Base(filepath.Dir(f))}
			if b, err := os.ReadFile(f); err == nil {
				if m := skillName.FindSubmatch(b); m != nil {
					names = append(names, string(m[1]))
				}
			}
			for _, n := range names {
				text = strings.ReplaceAll(text, s.Own.Sign+n, s.Own.Sign+"\u2060"+n)
			}
		}
	}
	return text
}
