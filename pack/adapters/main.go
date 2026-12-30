// Command adapters makes the bundle of adapters that every AnyOwl fetches. See .github/workflows/adapters.yml.
//
//	go run ./pack/adapters changed <had> <out…>          what is new since the last bundle, for GitHub
//	go run ./pack/adapters make <had> <unread> <out…>    the bundle, which is then signed: go run ./pack/sign adapters < bundle
//
// <had> is the last bundle as it is given out, or a file that is not there. <out…> are the folders of the AnyOwls that are out, the newest
// first. LAST is the highest number that was ever given out. <unread> holds a line for each adapter that one of them cannot read, as pack/adapters/reads prints it.
package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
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

// one is an adapter as its file is.
type one struct {
	path string
	raw  []byte
	spec ai.Spec
}

func run(args []string) error {
	if len(args) < 3 || args[0] != "changed" && (args[0] != "make" || len(args) < 4) {
		return errors.New("use: adapters changed <had> <out…> | adapters make <had> <unread> <out…>")
	}
	had, b, err := given(args[1])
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
	return json.NewEncoder(os.Stdout).Encode(bundle(now, append(out, had), strings.Fields(string(unread)), b.Serial+1, time.Now()))
}

func given(file string) (map[string]one, update.Bundle, error) {
	out := map[string]one{}
	b, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		return out, update.Bundle{}, nil
	} else if err != nil {
		return nil, update.Bundle{}, err
	}
	bundle, _, err := update.Open(b)
	if err != nil {
		return nil, bundle, err
	}
	for _, raw := range append(slices.Clone(bundle.Adapters), bundle.Newer...) {
		spec, err := ai.Parse(raw)
		if err != nil {
			return nil, bundle, err
		}
		out[spec.Path()] = one{spec.Path(), raw, spec}
	}
	return out, bundle, nil
}

func read(from fs.FS) (map[string]one, error) {
	out := map[string]one{}
	files, _ := fs.Glob(from, "*/*.json")
	for _, f := range files {
		raw, err := fs.ReadFile(from, f)
		if err != nil {
			return nil, err
		}
		spec, err := ai.Parse(raw)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
		out[f] = one{f, raw, spec}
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

// same tells whether two adapters differ in nothing but the versions they were tested with.
func same(a, b one) bool {
	bare := func(o one) (out map[string]any) {
		_ = json.Unmarshal(o.raw, &out)
		if p, ok := out["program"].(map[string]any); ok {
			delete(p, "tested")
		}
		return out
	}
	return reflect.DeepEqual(bare(a), bare(b))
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
		// AnyOwl 0.1 goes on with the adapter it had until it starts again, unless the new one names more versions. So the last is named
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
