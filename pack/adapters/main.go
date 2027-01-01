// Command adapters makes the bundle of adapters that every AnyOwl fetches. See .github/workflows/adapters.yml.
//
//	go run ./pack/adapters changed <had> <out…>          what is new since the last bundle, for GitHub
//	go run ./pack/adapters older <folder>                puts them there without the words that only a newer AnyOwl knows
//	go run ./pack/adapters make <had> <unread> <out…>    the bundle, which is then signed: go run ./pack/sign adapters < bundle
//
// <had> is the last bundle as it is given out, or a file that is not there. <out…> are the folders of the AnyOwls that are out, the newest
// first. LAST is the highest number that was ever given out. <unread> holds a line for each
// adapter that one of them cannot read even so, as pack/adapters/reads prints it.
package main

import (
	"bytes"
	"cmp"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/limulidae/AnyOwl/adapters"
	"github.com/limulidae/AnyOwl/internal/ai"
	"github.com/limulidae/AnyOwl/internal/update"
)

func main() {
	if k := os.Getenv("PUBLIC_KEY"); k != "" { // When it is only tried out, with a key that is made up.
		update.PublicKey = k
	}
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// Words that AnyOwl 0.1.1 does not know, and can do without: it then does what it always did. Never put a word here that keeps an app from something.
var extra = [][]string{{"account"}, {"ahead"}, {"catalogs"}, {"efforts"}, {"is"}, {"live"}, {"manage"}, {"program", "is"}, {"search"}, {"together"}, {"update", "newest"}}

// AnyOwl 0.1.1 asks how much of a plan is used in a form of its own. It gets what it had.
//
//go:embed usage-0.1.1.json
var usage []byte

// one is an adapter as its file is. It may be made for another AnyOwl than this one.
type one struct {
	path string
	raw  []byte
	spec struct {
		AI      string
		Program *struct {
			From   string
			Tested []string
		}
	}
}

func parse(raw []byte) (o one, err error) {
	if o.raw = raw; json.Unmarshal(raw, &o.spec) != nil || o.spec.AI == "" {
		return o, errors.New("this is no adapter")
	}
	o.path = o.spec.AI + "/api.json"
	if p := o.spec.Program; p != nil {
		if o.path = o.spec.AI + "/v" + p.From + ".json"; len(p.Tested) == 0 {
			return o, errors.New(o.path + " names no version")
		}
	}
	return o, nil
}

// older is the same adapter without the words in extra.
func older(o one) one {
	var take func(raw json.RawMessage, word []string) json.RawMessage
	take = func(raw json.RawMessage, word []string) json.RawMessage {
		var m map[string]json.RawMessage
		if json.Unmarshal(raw, &m) != nil || m[word[0]] == nil {
			return raw
		}
		if len(word) == 1 {
			delete(m, word[0])
		} else if in := take(m[word[0]], word[1:]); bytes.Equal(in, m[word[0]]) {
			return raw
		} else {
			m[word[0]] = in
		}
		var b bytes.Buffer
		e := json.NewEncoder(&b)
		e.SetEscapeHTML(false)
		_ = e.Encode(m)
		return bytes.TrimSpace(b.Bytes())
	}
	for _, w := range extra {
		o.raw = take(o.raw, w)
	}
	var had, m map[string]json.RawMessage
	if json.Unmarshal(o.raw, &m) == nil && bytes.HasPrefix(m["usage"], []byte("[")) {
		_ = json.Unmarshal(usage, &had)
		if o.raw = take(o.raw, []string{"usage"}); had[o.spec.AI] != nil {
			o.raw = append(append(bytes.TrimSuffix(o.raw, []byte("}")), `,"usage":`...), append(had[o.spec.AI], '}')...)
		}
	}
	return o
}

func run(args []string) error {
	if len(args) == 2 && args[0] == "older" {
		now, err := read(adapters.Files)
		for p, o := range now {
			at := filepath.Join(args[1], filepath.FromSlash(p))
			err = errors.Join(err, os.MkdirAll(filepath.Dir(at), 0o755), os.WriteFile(at, older(o).raw, 0o644))
		}
		return err
	}
	if len(args) < 3 || args[0] != "changed" && (args[0] != "make" || len(args) < 4) {
		return errors.New("use: adapters changed <had> <out…> | adapters older <folder> | adapters make <had> <unread> <out…>")
	}
	had, first, b, err := given(args[1])
	if err != nil {
		return err
	}
	if last, _ := strconv.Atoi(os.Getenv("LAST")); last > b.Serial {
		b.Serial = last
	}
	now, err := read(adapters.Files)
	if err != nil {
		return err
	}
	trees := args[2:]
	if args[0] == "make" {
		trees = args[3:]
	}
	var out []map[string]one
	for _, t := range trees {
		all, err := read(os.DirFS(t + "/adapters"))
		if err != nil {
			return fmt.Errorf("%s: %w", t, err)
		}
		out = append(out, all)
	}
	if args[0] == "changed" {
		// What a computer with the newest AnyOwl has.
		has := map[string]one{}
		for p, o := range out[0] {
			has[p] = o
		}
		for p, o := range had {
			has[p] = o
		}
		try, worth := changed(now, has)
		j, _ := json.Marshal(try)
		fmt.Printf("try=%s\nworth=%s\n", j, map[bool]string{true: "yes"}[worth])
		return nil
	}
	unread, err := os.ReadFile(args[2])
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(bundle(now, append(out, first), strings.Fields(string(unread)), b.Serial+1, time.Now()))
}

// given opens the last bundle: its adapters as the newest AnyOwl has them, and as AnyOwl 0.1.1 has them.
func given(file string) (all, first map[string]one, b update.Bundle, err error) {
	all, first = map[string]one{}, map[string]one{}
	raw, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		return all, first, b, nil
	} else if err != nil {
		return
	}
	if b, _, err = update.Open(raw); err != nil {
		return
	}
	for i, r := range slices.Concat(b.Adapters, b.Newer) {
		o, err := parse(r)
		if err != nil {
			return nil, nil, b, err
		}
		if all[o.path] = o; i < len(b.Adapters) {
			first[o.path] = o
		}
	}
	return
}

func read(from fs.FS) (map[string]one, error) {
	out := map[string]one{}
	files, _ := fs.Glob(from, "*/*.json")
	for _, f := range files {
		raw, err := fs.ReadFile(from, f)
		if err != nil {
			return nil, err
		}
		o, err := parse(raw)
		if err != nil || o.path != f {
			return nil, fmt.Errorf("%s: %s %w", f, o.path, err)
		}
		out[f] = o
	}
	if len(out) == 0 {
		return nil, errors.New("there are no adapters")
	}
	return out, nil
}

// Try is a program whose adapter changed, and versions of it to try that adapter with.
type Try struct {
	AI       string `json:"ai"`
	Versions string `json:"versions"`
}

// changed gives the programs to try, and whether people would notice that they do not have the new adapters. A version that was only tested
// since runs anyway, after its check, unless its first number is new.
func changed(now, has map[string]one) (try []Try, worth bool) {
	try = []Try{}
	for _, p := range slices.Sorted(keys(now)) {
		n, h := now[p], has[p]
		if h.raw != nil && same(n, h) {
			if n.spec.Program != nil && first(n) > first(h) {
				worth = true
			}
			continue
		}
		worth = true
		if t := n.spec.Program; t != nil {
			v := []string{t.From, t.Tested[len(t.Tested)-1]}
			try = append(try, Try{n.spec.AI, strings.Join(slices.Compact(v), " ")})
		}
	}
	for p := range has {
		if _, still := now[p]; !still {
			worth = true
		}
	}
	return try, worth
}

func keys(m map[string]one) func(func(string) bool) {
	return func(yield func(string) bool) {
		for k := range m {
			if !yield(k) {
				return
			}
		}
	}
}

// first is the highest first number of the versions that were tested.
func first(o one) string {
	v := slices.MaxFunc(append([]string{o.spec.Program.From}, o.spec.Program.Tested...), ai.Compare)
	n, _, _ := strings.Cut(v, ".")
	return fmt.Sprintf("%9s", n)
}

// same tells whether two adapters differ in nothing but the versions they were tested with, and words that one of them does not know yet.
func same(a, b one) bool {
	bare := func(o one) (out map[string]any) {
		_ = json.Unmarshal(o.raw, &out)
		if p, ok := out["program"].(map[string]any); ok {
			delete(p, "tested")
		}
		return out
	}
	x, y := bare(a), bare(b)
	for _, w := range extra {
		m, n, last := x, y, len(w)-1
		for _, k := range w[:last] {
			m, _ = m[k].(map[string]any)
			n, _ = n[k].(map[string]any)
		}
		if m[w[last]] == nil || n[w[last]] == nil {
			delete(m, w[last])
			delete(n, w[last])
		}
	}
	if x["usage"] != nil && y["usage"] != nil && reflect.TypeOf(x["usage"]) != reflect.TypeOf(y["usage"]) {
		delete(x, "usage") // One of them has it in the form of AnyOwl 0.1.1.
		delete(y, "usage")
	}
	return reflect.DeepEqual(x, y)
}

var tested = regexp.MustCompile(`"tested": *\[([^\]]*)\]`)

// bundle puts all adapters together. had are those that computers may have now, in each AnyOwl that is out and in the last bundle.
func bundle(now map[string]one, had []map[string]one, unread []string, serial int, at time.Time) update.Bundle {
	b := update.Bundle{Serial: serial, Made: at.UTC().Format(time.DateOnly)}
	for _, p := range slices.SortedFunc(keys(now), cmp.Compare[string]) {
		n := now[p]
		if slices.Contains(unread, p) {
			b.Newer = append(b.Newer, n.raw)
			continue
		}
		if o := older(n); !bytes.Equal(o.raw, n.raw) {
			b.Newer = append(b.Newer, n.raw)
			n = o
		}
		// AnyOwl 0.1.1 goes on with the adapter it had until it starts again, unless the new one names more versions. So the last is named
		// once more when it does not.
		if t := n.spec.Program; t != nil {
			most := 0
			for _, h := range had {
				if h, ok := h[p]; ok && !same(n, h) {
					most = max(most, len(h.spec.Program.Tested))
				}
			}
			if last := t.Tested[len(t.Tested)-1]; most >= len(t.Tested) {
				n.raw = tested.ReplaceAll(n.raw, []byte(`"tested": [$1`+strings.Repeat(`, "`+last+`"`, most+1-len(t.Tested))+`]`))
			}
		}
		b.Adapters = append(b.Adapters, n.raw)
	}
	return b
}
