package desk

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/limulidae/AnyOwl/spec"
)

func TestAnswerIsHeldToItsSchema(t *testing.T) {
	mood := `{"type":"object","properties":{"mood":{"type":"string","enum":["calm","glad"]},"score":{"type":"integer","minimum":0,"maximum":10},"tags":{"type":"array","maxItems":2,"items":{"$ref":"#/$defs/tag"}}},"required":["mood","score"],"additionalProperties":false,"$defs":{"tag":{"type":"string","minLength":2}}}`
	for answer, want := range map[string]string{
		`{"mood":"calm","score":7}`:                    "",
		`{"mood":"calm","score":7,"tags":["ab","cd"]}`: "",
		`{"score":7}`:                                     `the answer has no "mood"`,
		`{"mood":"calm","score":77}`:                      "the answer.score is more than 10",
		`{"mood":"calm","score":7.5}`:                     "the answer.score must be of type integer",
		`{"mood":"grim","score":7}`:                       "the answer.mood is not one of the allowed values",
		`{"mood":"calm","score":7,"why":"x"}`:             `the answer has "why", which the schema does not allow`,
		`{"mood":"calm","score":7,"tags":["a"]}`:          "the answer.tags[0] is shorter than 2 characters",
		`{"mood":"calm","score":7,"tags":["ab","b","c"]}`: "the answer.tags has more than 2 items",
		`[1]`: "the answer must be of type object",
	} {
		if got := fits([]byte(mood), []byte(answer)); got != want {
			t.Errorf("%s: %q, not %q", answer, got, want)
		}
	}
	for schema, answer := range map[string]string{
		`true`: `1`, `{}`: `null`, `{"type":["string","null"]}`: `null`, `{"$ref":"#"}`: `1`, `{"$ref":"#/no"}`: `1`, `{"$ref":"https://x.example/a"}`: `1`,
		`{"anyOf":[{"type":"string"},{"type":"number"}]}`: `2`, `{"$ref":"#nope"}`: `1`, `{"$ref":"other"}`: `1`,
	} {
		if got := fits([]byte(schema), []byte(answer)); got != "" {
			t.Errorf("%s %s: %q", schema, answer, got)
		}
	}
	if fits([]byte(`{"anyOf":[{"type":"string"},{"type":"number"}]}`), []byte(`true`)) == "" {
		t.Error("true is neither")
	}
}

func TestASchemaCannotKeepTheProcessorBusy(t *testing.T) {
	for _, s := range []string{
		`{"allOf":[{"$ref":"#"},{"$ref":"#"}]}`,
		`{"allOf":[{"$ref":"#"},{"$ref":"#"},{"$ref":"#"}],"enum":[` + strings.Repeat("1,", 50_000) + `{"a":1}]}`,
	} {
		began := time.Now()
		fits([]byte(s), []byte(`{"a":1}`))
		if took := time.Since(began); took > 3*time.Second {
			t.Errorf("%.40s took %v", s, took)
		}
	}
}

func TestASlipInASchemaIsToldBeforeAsking(t *testing.T) {
	for schema, want := range map[string]string{
		`{"type":"objekt"}`:                         `schema: there is no type "objekt"`,
		`{"properties":{"a":{"$ref":"#/$defs/b"}}}`: `schema.properties.a: $ref "#/$defs/b" is not in this schema`,
		`{"anyOf":[{"type":["string","nil"]}]}`:     `schema.anyOf[0]: there is no type "nil"`,
		`{"properties":{"a":"string"}}`:             `schema.properties.a must be a schema`,
		`{"properties":{"type":{"type":"string"}},"items":[true],"additionalProperties":false}`:   "",
		`{"$ref":"#/$defs/a","$defs":{"a":{"type":"object","properties":{"next":{"$ref":"#"}}}}}`: "",
	} {
		q := Question{Text: "x", Schema: []byte(schema)}
		if got := q.check(); got != want {
			t.Errorf("%s: %q, not %q", schema, got, want)
		}
	}
}

// Whatever schema an app sends and whatever an AI answers, the check ends soon and without a crash.
func FuzzSchema(f *testing.F) {
	f.Add(`{"type":"object","properties":{"a":{"$ref":"#/$defs/b"}},"$defs":{"b":{"enum":[1,null]}},"required":["a"]}`, `Sure: {"a":1}`)
	f.Add(`{"anyOf":[{"$ref":"#"},{"items":{"pattern":"(a*)*b"}}],"minItems":-1}`, `[[["aaaa"]]]`)
	f.Fuzz(func(t *testing.T, schema, said string) {
		var root any
		if json.Unmarshal([]byte(schema), &root) != nil {
			return
		}
		begun := time.Now()
		_ = sound(root, root, "schema")
		if answer, _ := object(said); answer != nil {
			_ = fits([]byte(schema), []byte(answer))
		}
		if d := time.Since(begun); d > 5*time.Second {
			t.Fatal(d)
		}
	})
}

// What a site is given for a question with a schema, when it is checked, fits that schema.
func TestSample(t *testing.T) {
	for _, s := range []string{
		`{"type":"object","properties":{"title":{"type":"string"},"n":{"type":"integer","minimum":3},"tags":{"type":"array","minItems":2,"items":{"enum":["a","b"]}}},"required":["title","n","tags"],"additionalProperties":false}`,
		`{"$defs":{"node":{"type":"object","properties":{"name":{"type":"string","maxLength":5},"kids":{"type":"array","items":{"$ref":"#/$defs/node"}}},"required":["name","kids"]}},"$ref":"#/$defs/node"}`,
		`{"type":["string","null"],"minLength":60}`, `{"anyOf":[{"type":"number","exclusiveMinimum":1},{"type":"null"}]}`, `{"type":"array","maxItems":0}`, `{"const":{"a":1}}`, `{"type":"boolean"}`, `{"allOf":[{"type":"object","properties":{"a":{"type":"null"}},"required":["a"]},{"type":"object","required":["b"]}]}`, `true`,
	} {
		var v any
		if err := json.Unmarshal([]byte(s), &v); err != nil {
			t.Fatal(err)
		}
		b, _ := json.Marshal(spec.Sample(v, "One two three four."))
		if bad := fits(json.RawMessage(s), b); bad != "" || len(b) > 100_000 {
			t.Errorf("%s: %s: %.200s", s, bad, b)
		}
	}
}
