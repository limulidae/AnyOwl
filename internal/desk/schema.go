package desk

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"slices"
	"strings"
	"unicode/utf8"
)

// fits holds an answer to the schema the app gave, since not every AI does. It knows the words that say what an answer looks like; what
// it does not know it leaves alone. The answer is empty when all is well, and otherwise says where it is not.
func fits(schema, answer json.RawMessage) string {
	var s, v any
	if json.Unmarshal(schema, &s) != nil || json.Unmarshal(answer, &v) != nil {
		return ""
	}
	return hold(s, s, v, "the answer", 0)
}

func hold(root, schema, v any, at string, deep int) string {
	s, ok := schema.(map[string]any)
	if !ok || deep > 64 {
		if schema == false {
			return at + " is not allowed by the schema"
		}
		return ""
	}
	if to, ok := s["$ref"].(string); ok {
		if there, ok := find(root, to); ok {
			if bad := hold(root, there, v, at, deep+1); bad != "" {
				return bad
			}
		}
	}
	if want, ok := s["type"]; ok && !is(want, v) {
		b, _ := json.Marshal(want)
		return fmt.Sprintf("%s must be of type %s", at, strings.Trim(string(b), `"`))
	}
	if one, ok := s["const"]; ok && !reflect.DeepEqual(one, v) {
		return at + " is not the value that the schema requires"
	}
	if some, ok := s["enum"].([]any); ok && !slices.ContainsFunc(some, func(o any) bool { return reflect.DeepEqual(o, v) }) {
		return at + " is not one of the allowed values"
	}
	for _, word := range []string{"anyOf", "oneOf"} {
		if some, ok := s[word].([]any); ok && len(some) > 0 && !slices.ContainsFunc(some, func(o any) bool { return hold(root, o, v, at, deep+1) == "" }) {
			return at + " does not match any of the allowed forms"
		}
	}
	if all, ok := s["allOf"].([]any); ok {
		for _, one := range all {
			if bad := hold(root, one, v, at, deep+1); bad != "" {
				return bad
			}
		}
	}
	number := func(word string) (float64, bool) { n, ok := s[word].(float64); return n, ok }
	switch v := v.(type) {
	case float64:
		if n, ok := number("minimum"); ok && v < n {
			return fmt.Sprintf("%s is less than %v", at, n)
		}
		if n, ok := number("maximum"); ok && v > n {
			return fmt.Sprintf("%s is more than %v", at, n)
		}
		if n, ok := number("exclusiveMinimum"); ok && v <= n {
			return fmt.Sprintf("%s must be more than %v", at, n)
		}
		if n, ok := number("exclusiveMaximum"); ok && v >= n {
			return fmt.Sprintf("%s must be less than %v", at, n)
		}
	case string:
		long := float64(utf8.RuneCountInString(v))
		if n, ok := number("minLength"); ok && long < n {
			return fmt.Sprintf("%s is shorter than %v characters", at, n)
		}
		if n, ok := number("maxLength"); ok && long > n {
			return fmt.Sprintf("%s is longer than %v characters", at, n)
		}
	case []any:
		if n, ok := number("minItems"); ok && float64(len(v)) < n {
			return fmt.Sprintf("%s has fewer than %v items", at, n)
		}
		if n, ok := number("maxItems"); ok && float64(len(v)) > n {
			return fmt.Sprintf("%s has more than %v items", at, n)
		}
		if items, ok := s["items"]; ok {
			for i, one := range v {
				if bad := hold(root, items, one, fmt.Sprintf("%s[%d]", at, i), deep+1); bad != "" {
					return bad
				}
			}
		}
	case map[string]any:
		must, _ := s["required"].([]any)
		for _, name := range must {
			if name, ok := name.(string); ok {
				if _, there := v[name]; !there {
					return fmt.Sprintf("%s has no %q", at, name)
				}
			}
		}
		known, _ := s["properties"].(map[string]any)
		for _, name := range sorted(v) {
			if one, ok := known[name]; ok {
				if bad := hold(root, one, v[name], at+"."+name, deep+1); bad != "" {
					return bad
				}
			} else if rest, ok := s["additionalProperties"]; ok && s["patternProperties"] == nil {
				if rest == false {
					return fmt.Sprintf("%s has %q, which the schema does not allow", at, name)
				}
				if bad := hold(root, rest, v[name], at+"."+name, deep+1); bad != "" {
					return bad
				}
			}
		}
	}
	return ""
}

func is(want, v any) bool {
	if some, ok := want.([]any); ok {
		return slices.ContainsFunc(some, func(one any) bool { return is(one, v) })
	}
	switch want {
	case "null":
		return v == nil
	case "integer":
		n, ok := v.(float64)
		return ok && n == math.Trunc(n)
	case "number":
		_, ok := v.(float64)
		return ok
	case "string":
		_, ok := v.(string)
		return ok
	case "boolean":
		_, ok := v.(bool)
		return ok
	case "array":
		_, ok := v.([]any)
		return ok
	case "object":
		_, ok := v.(map[string]any)
		return ok
	}
	return true
}

// find follows a "#/…" inside the schema itself. Others are left alone: nothing is fetched.
func find(root any, to string) (any, bool) {
	path, ok := strings.CutPrefix(to, "#")
	if !ok {
		return nil, false
	}
	for _, step := range strings.Split(path, "/")[1:] {
		here, ok := root.(map[string]any)
		if !ok {
			return nil, false
		}
		if root, ok = here[strings.NewReplacer("~1", "/", "~0", "~").Replace(step)]; !ok {
			return nil, false
		}
	}
	return root, true
}

func sorted(m map[string]any) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}
