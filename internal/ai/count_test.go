package ai

import "testing"

// A program that counts the whole conversation is asked for the last question alone.
func TestCountedApart(t *testing.T) {
	spec := Spec{Read: []Rule{{Is: "done", Get: map[string]string{"since": sinceConversation}}}}
	for name, c := range map[string]struct {
		resume             string
		said, before, want Tokens
	}{
		"first":          {"", Tokens{100, 20, 30}, Tokens{}, Tokens{100, 20, 30}},
		"second":         {"s", Tokens{250, 45, 90}, Tokens{100, 20, 30}, Tokens{150, 25, 60}},
		"counted anew":   {"s", Tokens{80, 5, 0}, Tokens{100, 20, 30}, Tokens{80, 5, 0}},
		"nothing known":  {"s", Tokens{250, 45, 90}, Tokens{}, Tokens{}},
		"it did not say": {"s", Tokens{}, Tokens{100, 20, 30}, Tokens{}},
	} {
		r := &run{h: &held{spec: spec}, job: Job{Resume: c.resume, Before: c.before}, got: Result{Used: c.said}}
		if r.apart(); r.got.Used != c.want || r.got.Counted != c.said {
			t.Errorf("%s: %+v, and %+v in all", name, r.got.Used, r.got.Counted)
		}
	}
	other := &run{h: &held{}, job: Job{Resume: "s"}, got: Result{Used: Tokens{100, 20, 30}}}
	if other.apart(); other.got.Used != (Tokens{100, 20, 30}) {
		t.Error("numbers of the question alone were changed", other.got.Used)
	}
}
