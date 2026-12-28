package desk

import "testing"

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
