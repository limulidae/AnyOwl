package ai

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/limulidae/AnyOwl/adapters"
)

// What each program says of who is signed in: the shape is the program's own, the people are made up.
func TestAccount(t *testing.T) {
	none := t.TempDir()
	for _, n := range []string{"HOME", "USERPROFILE", "APPDATA", "LOCALAPPDATA", "PATH"} {
		t.Setenv(n, none)
	}
	all, _ := Load(adapters.Files)
	for _, one := range []struct {
		ai, of string
		role   role
		is     Account
	}{
		{"claude", "someone alone", role{Says: map[string]string{"auth status": `{"loggedIn":true,"email":"kim@example.com","orgName":"kim@example.com's Organization","subscriptionType":"max"}`}}, Account{"kim@example.com", "", "Max"}},
		{"claude", "a team", role{Says: map[string]string{"auth status": `{"loggedIn":true,"email":"kim@example.com","orgName":"Garden Ltd","subscriptionType":"team"}`}}, Account{"kim@example.com", "Garden Ltd", "Team"}},
		{"claude", "a key", role{Says: map[string]string{"auth status": `{"loggedIn":true,"authMethod":"api_key","subscriptionType":null}`}}, Account{}},
		{"codex", "Plus", role{By: map[string]string{"initialize": `{}`, "account/read": `{"account":{"type":"chatgpt","email":"kim@example.com","planType":"plus","workspaceName":null}}`}}, Account{"kim@example.com", "", "Plus"}},
		{"codex", "a plan without a name of its own", role{By: map[string]string{"initialize": `{}`, "account/read": `{"account":{"type":"chatgpt","email":"kim@example.com","planType":"hc_consumption","workspaceName":"Garden"}}`}}, Account{"kim@example.com", "Garden", ""}},
		{"copilot", "a company", role{Framed: true, By: map[string]string{"account.getCurrentAuth": `{"authInfo":{"type":"user","login":"kim","copilotUser":{"copilot_plan":"business","organization_list":[{"login":"garden","name":null}]}}}`}}, Account{"kim", "garden", "Business"}},
		{"copilot", "nobody", role{Framed: true, By: map[string]string{"account.getCurrentAuth": `{}`}}, Account{}},
		{"grok-build", "SuperGrok", role{By: map[string]string{"initialize": `{}`, "_x.ai/auth/info": `{"email":"kim@example.com","organizationName":null,"teamName":null}`, "_x.ai/billing": `{"subscription_tier":"SuperGrok"}`}}, Account{"kim@example.com", "", "SuperGrok"}},
		{"grok-build", "a name for programs", role{By: map[string]string{"initialize": `{}`, "_x.ai/auth/info": `{"email":"kim@example.com"}`, "_x.ai/billing": `{"subscription_tier":"SUBSCRIPTION_TIER_9"}`}}, Account{"kim@example.com", "", ""}},
	} {
		s := all[one.ai][0]
		r := one.role
		if r.Says == nil {
			r.Says = map[string]string{}
		}
		version := strings.Join(s.Program.Version, " ")
		r.Says[version] = strings.Replace(lines[one.ai], "%s", s.Program.From, 1)
		for _, p := range s.Program.Check {
			r.Says[strings.Join(p.Run, " ")] = strings.Join(p.Has, "\n")
		}
		folder, _ := plays(t, s.Program.Names[0], r)
		c := &CLI{Finder: Finder{Apart: t.TempDir(), Paths: func() []string { return []string{folder} }}}
		began := time.Now()
		if got := c.Account(context.Background(), all[one.ai], Set{}); got != one.is {
			t.Errorf("%s, %s: %+v", one.ai, one.of, got)
		}
		if took := time.Since(began); took > 10*time.Second {
			t.Errorf("%s, %s: it took %v", one.ai, one.of, took)
		}
	}
}
