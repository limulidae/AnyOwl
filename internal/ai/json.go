package ai

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// at walks into JSON by a path like "message.content.0.text".
func at(v any, path string) any {
	if path == "" {
		return v
	}
	for _, k := range strings.Split(path, ".") {
		switch x := v.(type) {
		case map[string]any:
			v = x[k]
		case []any:
			i, err := strconv.Atoi(k)
			if err != nil || i < 0 || i >= len(x) {
				return nil
			}
			v = x[i]
		default:
			return nil
		}
	}
	return v
}

// number adds up what stands at one or more paths: "usage.input_tokens+usage.cache_read_input_tokens".
func number(v any, paths string) int64 {
	var n float64
	for _, p := range strings.Split(paths, "+") {
		if p != "" {
			f, _ := at(v, p).(float64)
			n += f
		}
	}
	return int64(n)
}

func words(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case nil:
		return ""
	case []any:
		var all []string
		for _, e := range x {
			if s := words(e); s != "" {
				all = append(all, s)
			}
		}
		return strings.Join(all, " ")
	}
	b, _ := json.Marshal(v)
	return string(b)
}

// fits tells whether JSON is as a rule wants it: a path to a value, to one of several, to "*" for "is there", to null for "is not", or to {"not": […]}.
func fits(v any, want map[string]any) bool {
	for p, w := range want {
		got := at(v, p)
		switch x := w.(type) {
		case []any:
			found := false
			for _, one := range x {
				found = found || fmt.Sprint(one) == fmt.Sprint(got) && got != nil
			}
			if !found {
				return false
			}
		case map[string]any:
			// {"not": [...]}: anything else, so long as it is there.
			for _, one := range x["not"].([]any) {
				if got == nil || fmt.Sprint(one) == fmt.Sprint(got) {
					return false
				}
			}
		case nil:
			if got != nil {
				return false
			}
		case string:
			if x == "*" && got != nil {
				continue
			}
			if got != w {
				return false
			}
		default:
			if got != w {
				return false
			}
		}
	}
	return true
}

var hole = regexp.MustCompile(`\{\{(\w+)\}\}`)

// fill puts values where a template says {{name}}. One that is the whole of a text becomes the value itself, whatever it is; so what an
// app sends can never end a text early and add to the JSON around it.
func fill(raw json.RawMessage, values map[string]any) ([]byte, error) {
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, err
	}
	return json.Marshal(filled(v, values))
}

func filled(v any, values map[string]any) any {
	switch x := v.(type) {
	case map[string]any:
		out := map[string]any{}
		for k, e := range x {
			out[k] = filled(e, values)
		}
		return out
	case []any:
		out := []any{}
		for _, e := range x {
			if m := hole.FindStringSubmatch(words(e)); m != nil && m[0] == e {
				// A list in the place of one member is put in among the others.
				if many, ok := values[m[1]].([]any); ok {
					out = append(out, many...)
					continue
				}
			}
			out = append(out, filled(e, values))
		}
		return out
	case string:
		if m := hole.FindStringSubmatch(x); m != nil && m[0] == x {
			return values[m[1]]
		}
		return hole.ReplaceAllStringFunc(x, func(h string) string { return words(values[h[2:len(h)-2]]) })
	}
	return v
}
