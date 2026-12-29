package spec

import (
	"math"
	"strings"
)

// Sample makes a value that fits a JSON Schema, with these words wherever it may put some.
func Sample(schema any, words string) any { return sample(schema, schema, words, 0) }

func sample(root, schema any, words string, deep int) any {
	s, ok := schema.(map[string]any)
	if !ok || deep > 30 {
		return words
	}
	if v, ok := s["const"]; ok {
		return v
	}
	if all, _ := s["enum"].([]any); len(all) > 0 {
		return all[0]
	}
	if to, _ := s["$ref"].(string); strings.HasPrefix(to, "#") {
		there := root
		for _, name := range strings.Split(strings.Trim(to, "#/"), "/") {
			if m, _ := there.(map[string]any); name != "" {
				there = m[strings.NewReplacer("~1", "/", "~0", "~").Replace(name)]
			}
		}
		return sample(root, there, words, deep+1)
	}
	for _, word := range []string{"anyOf", "oneOf"} {
		if some, _ := s[word].([]any); len(some) > 0 {
			return sample(root, some[0], words, deep+1)
		}
	}
	if some, _ := s["allOf"].([]any); len(some) > 0 {
		out := map[string]any{}
		for _, one := range some {
			v := sample(root, one, words, deep+1)
			m, ok := v.(map[string]any)
			if !ok {
				return v
			}
			for k, x := range m {
				out[k] = x
			}
		}
		return out
	}
	kind, _ := s["type"].(string)
	if some, _ := s["type"].([]any); len(some) > 0 {
		kind, _ = some[0].(string)
	}
	number := func(key string, otherwise float64) float64 {
		if n, ok := s[key].(float64); ok {
			return n
		}
		return otherwise
	}
	fields, _ := s["properties"].(map[string]any)
	switch {
	case kind == "object" || kind == "" && fields != nil:
		out := map[string]any{}
		must, _ := s["required"].([]any)
		for _, k := range must {
			if name, ok := k.(string); ok {
				out[name] = words
			}
		}
		for k, f := range fields {
			if _, needed := out[k]; needed || deep < 8 { // One that holds itself ends somewhere.
				out[k] = sample(root, f, words, deep+1)
			}
		}
		return out
	case kind == "array":
		n := int(math.Min(number("minItems", math.Min(1, number("maxItems", 1))), 1000))
		if deep >= 8 && number("minItems", 0) == 0 {
			n = 0
		}
		out := make([]any, n)
		for i := range out {
			out[i] = sample(root, s["items"], words, deep+1)
		}
		return out
	case kind == "integer" || kind == "number":
		n := number("minimum", math.Min(1, number("maximum", 1)))
		if above, ok := s["exclusiveMinimum"].(float64); ok && n <= above {
			n = above + 1
		}
		if step := number("multipleOf", 0); step > 0 {
			n = math.Ceil(n/step) * step
		}
		return n
	case kind == "boolean":
		return true
	case kind == "null":
		return nil
	}
	text := []rune(words)
	for float64(len(text)) < math.Min(number("minLength", 0), 100_000) {
		text = append(text, '.')
	}
	if most := number("maxLength", -1); most >= 0 && float64(len(text)) > most {
		text = text[:int(most)]
	}
	return string(text)
}
