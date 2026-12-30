package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/limulidae/AnyOwl/adapters"
)

// This test plays the programs: nobody has an account where it runs.
func TestMain(m *testing.M) {
	if !playing() {
		os.Exit(m.Run())
	}
}

func day(d int) time.Time { return time.Date(2027, 1, d, 0, 0, 0, 0, time.UTC) }

// What each program says of the plan, the account and the money. The shapes are the programs' own, from their help, their documents and
// their public types; the people and the numbers are made up.
func TestTell(t *testing.T) {
	none := t.TempDir()
	for _, n := range []string{"HOME", "USERPROFILE", "APPDATA", "LOCALAPPDATA", "PATH"} {
		t.Setenv(n, none)
	}
	all, _ := Load(adapters.Files)
	account, usage := func(s Spec) []Tell { return s.Account }, func(s Spec) []Tell { return s.Usage }
	says := func(args, words string) role { return role{Says: map[string]string{args: words}} }
	by := func(method, words string) role {
		return role{By: map[string]string{"initialize": `{}`, method: words}}
	}
	claude := func(report string) role {
		return says("-p /usage --output-format stream-json --verbose --tools  --strict-mcp-config --setting-sources  --no-session-persistence", "a line that is no JSON\n"+`{"type":"assistant",`+report+`}`)
	}
	framed := func(method, words string) role {
		r := by(method, words)
		r.Framed = true
		return r
	}
	for _, one := range []struct {
		ai, version, of string
		asks            func(Spec) []Tell
		role            role
		is              Told
	}{
		{"claude", "", "someone alone", account, says("auth status", `{"loggedIn":true,"email":"kim@example.com","orgName":"kim@example.com's Organization","subscriptionType":"max"}`), Told{Account: Account{Who: "kim@example.com", Plan: "Max"}}},
		{"claude", "", "a team", account, says("auth status", `{"loggedIn":true,"email":"kim@example.com","orgName":"Garden Ltd","subscriptionType":"team"}`), Told{Account: Account{Who: "kim@example.com", Of: "Garden Ltd", Plan: "Team"}}},
		{"claude", "", "a key", account, says("auth status", `{"loggedIn":true,"authMethod":"api_key","subscriptionType":null}`), Told{}},
		{"claude", "", "limits, and more than the plan", usage, claude(`"usage_report":{"session":{},"rate_limits":{"limits":[{"kind":"session","percent":12,"resets_at":"2027-01-01T00:00:00Z","scope":null},{"kind":"weekly_all","percent":41.5,"resets_at":null},{"kind":"weekly_scoped","percent":90,"resets_at":null,"scope":{"model":{"display_name":"One"}}},{"kind":"monthly_scoped","percent":3,"resets_at":null,"scope":{"model":null,"surface":{"display_name":"Cowork"}}}],"extra_usage":{"is_enabled":true,"monthly_limit":5000,"used_credits":1234,"utilization":24.7,"currency":"EUR"}}}`),
			Told{Plans: []Plan{{Kind: "five_hour", Used: .12, Resets: day(1)}, {Kind: "seven_day", Used: .415}, {Kind: "seven_day", Model: "One", Used: .9}, {Kind: "month", Name: "Cowork", Used: .03}}, Money: []Money{{Kind: "beyond", Last: "month", Amount: 12.34, Whole: 50, In: "EUR"}}}},
		{"claude", "", "no more than the plan", usage, claude(`"usage_report":{"rate_limits":{"limits":[{"kind":"session","percent":0,"resets_at":null}],"extra_usage":{"is_enabled":false,"monthly_limit":null,"used_credits":null}}}`), Told{Plans: []Plan{{Kind: "five_hour"}}}},
		{"claude", "", "a key", usage, claude(`"message":{"content":[]}`), Told{}},
		{"claude", "", "no report", usage, claude(`"usage_report":{"session":{},"rate_limits":null}`), Told{}},

		{"antigravity", "", "who", account, says("login --status", "\u2713 Logged in as kim@example.com\n"), Told{Account: Account{Who: "kim@example.com"}}},
		{"antigravity", "", "who, at the end of a sentence", account, says("login --status", "Signed in as kim@example.com."), Told{Account: Account{Who: "kim@example.com"}}},
		{"antigravity", "", "somebody without an address", account, says("login --status", "You are signed in."), Told{}},
		{"antigravity", "", "two limits for each kind of model, and one that does not count now", usage, says("usage --json", fmt.Sprintf(`{"status":"SUCCESS","response":"Gemini Models\tWeekly Limit Remaining\t56%%","usage":{"input_tokens":0},"command":{"name":"usage","data":{"description":"Within each group","groups":[{"name":"Gemini Models","description":"x","buckets":[{"id":"gemini-weekly","name":"Weekly Limit Remaining","window":"weekly","remaining_fraction":0.56,"reset_time":%q},{"id":"gemini-5h","name":"Five Hour Limit Remaining","window":"5h","remaining_fraction":1,"reset_time":%q}]},{"name":"Claude and GPT models","buckets":[{"id":"3p-weekly","window":"weekly","remaining_fraction":0,"reset_time":%q},{"id":"3p-5h","window":"5h","disabled":true,"remaining_fraction":1},{"id":"new","window":"5h"}]}]}}}`, day(3).Format(time.RFC3339), day(1).Format(time.RFC3339), day(6).Format(time.RFC3339))),
			Told{Plans: []Plan{{Kind: "seven_day", Model: "Gemini Models", Used: .44, Resets: day(3)}, {Kind: "five_hour", Model: "Gemini Models", Resets: day(1)}, {Kind: "seven_day", Model: "Claude and GPT models", Used: 1, Resets: day(6)}, {Kind: "five_hour", Model: "Claude and GPT models"}}}},
		{"antigravity", "", "not signed in", usage, says("usage --json", "Error: Please sign in to view account usage."), Told{}},

		{"codex", "", "Plus", account, by("account/read", `{"account":{"type":"chatgpt","email":"kim@example.com","planType":"plus","workspaceName":null}}`), Told{Account: Account{Who: "kim@example.com", Plan: "Plus"}}},
		{"codex", "", "a plan without a name of its own", account, by("account/read", `{"account":{"type":"chatgpt","email":"kim@example.com","planType":"hc_consumption","workspaceName":"Garden"}}`), Told{Account: Account{Who: "kim@example.com", Of: "Garden"}}},
		{"codex", "", "tokens", account, by("account/usage/read", `{"summary":{"lifetimeTokens":1200000,"peakDailyTokens":null},"dailyUsageBuckets":null}`), Told{Money: []Money{{Kind: "tokens", Amount: 1200000}}}},
		{"codex", "", "one limit after the other", usage, by("account/rateLimits/read", fmt.Sprintf(`{"rateLimits":{"primary":{"usedPercent":7,"windowDurationMins":300,"resetsAt":%d},"secondary":{"usedPercent":130,"windowDurationMins":10080,"resetsAt":null},"credits":null}}`, day(1).Unix())),
			Told{Plans: []Plan{{Kind: "five_hour", Used: .07, Resets: day(1)}, {Kind: "seven_day", Used: 1}}}},
		{"codex", "", "several, credits and a limit of one's own", usage, by("account/rateLimits/read", fmt.Sprintf(`{"rateLimits":{"limitId":"codex","primary":{"usedPercent":7},"credits":{"hasCredits":true,"unlimited":false,"balance":"12.50"},"individualLimit":{"limit":"200","used":"50","remainingPercent":75,"resetsAt":%d,"unit":"credit"}},"rateLimitsByLimitId":{"codex":{"limitName":null,"primary":{"usedPercent":7,"windowDurationMins":300,"resetsAt":null},"secondary":null},"codex_other":{"limitName":"GPT-9 Fast","primary":{"usedPercent":60,"windowDurationMins":43200,"resetsAt":null},"secondary":null}},"rateLimitResetCredits":{"availableCount":2,"credits":null}}`, day(2).Unix())),
			Told{Plans: []Plan{{Kind: "five_hour", Used: .07}, {Kind: "month", Model: "GPT-9 Fast", Used: .6}, {Kind: "month", Used: .25, Part: 50, Whole: 200, In: "credits", Resets: day(2)}}, Money: []Money{{Kind: "balance", Amount: 12.5, In: "credits"}, {Kind: "resets", Amount: 2}}}},

		{"copilot", "", "a company", account, framed("account.getCurrentAuth", `{"authInfo":{"type":"user","login":"kim","copilotUser":{"copilot_plan":"business","organization_list":[{"login":"garden","name":null}]}}}`), Told{Account: Account{Who: "kim", Of: "garden", Plan: "Business"}}},
		{"copilot", "", "nobody", account, framed("account.getCurrentAuth", `{}`), Told{}},
		{"copilot", "", "a quota, and more", usage, framed("account.getQuota", `{"quotaSnapshots":{"chat":{"isUnlimitedEntitlement":true,"entitlementRequests":-1,"usedRequests":0,"remainingPercentage":100,"overage":0},"premium_interactions":{"isUnlimitedEntitlement":false,"entitlementRequests":300,"usedRequests":120,"remainingPercentage":60,"overage":4,"overageAllowedWithExhaustedQuota":true,"resetDate":"2027-01-01T00:00:00.000Z"},"something_new":{"isUnlimitedEntitlement":false,"entitlementRequests":10,"usedRequests":1,"remainingPercentage":90,"overage":0}}}`),
			Told{Plans: []Plan{{Kind: "month", Name: "Premium requests", Used: .4, Part: 120, Whole: 300, Resets: day(1)}, {Kind: "month", Used: .1, Part: 1, Whole: 10}}, Money: []Money{{Kind: "beyond", Last: "month", Amount: 4, In: "requests"}}}},

		{"grok-build", "1.0.122", "who", account, by("_x.ai/auth/info", `{"email":"kim@example.com","organizationName":null,"teamName":null}`), Told{Account: Account{Who: "kim@example.com"}}},
		{"grok-build", "1.0.122", "a month in percent", usage, by("_x.ai/billing", `{"config":{"creditUsagePercent":69,"currentPeriod":{"type":"USAGE_PERIOD_TYPE_MONTHLY","start":"2026-12-02T00:00:00Z","end":"2027-01-02T00:00:00Z"},"prepaidBalance":{"val":1250},"onDemandCap":{"val":0},"onDemandUsed":{"val":0}},"subscription_tier":"SuperGrok"}`),
			Told{Account: Account{Plan: "SuperGrok"}, Plans: []Plan{{Kind: "month", Used: .69, Resets: day(2)}}, Money: []Money{{Kind: "balance", Amount: 12.5, In: "USD"}}}},
		{"grok-build", "1.0.122", "by kinds of model", usage, by("_x.ai/billing", `{"config":{"creditUsagePercent":70,"productUsage":[{"product":"Grok Models","usagePercent":69},{"product":"Other Models","usagePercent":71}],"prepaidBalance":{"val":0}},"subscription_tier":"SUBSCRIPTION_TIER_9"}`),
			Told{Plans: []Plan{{Kind: "month", Name: "Grok Models", Used: .69}, {Kind: "month", Name: "Other Models", Used: .71}}}},
		{"grok-build", "1.0.100", "an older one, in cents", usage, by("_x.ai/billing", `{"config":{"monthlyLimit":{"val":15000},"used":{"val":3000},"billingPeriodEnd":"2027-01-03T00:00:00Z"}}`),
			Told{Plans: []Plan{{Kind: "month", Used: .2, Part: 30, Whole: 150, In: "USD", Resets: day(3)}}}},
		{"grok-build", "2.0.31", "who and what", account, role{Says: map[string]string{"whoami --format json": `{"status":"authenticated","isAuthenticated":true,"userInfo":{"email":"kim@example.com","firstName":"Kim"}}`, "about --json": `{"cliVersion":"2.0.31","subscriptionTier":"Pro","userEmail":"kim@example.com"}`}}, Told{Account: Account{Who: "kim@example.com", Plan: "Pro"}}},
		{"grok-build", "2.0.31", "only one of the two says it", account, says("about --json", `{"cliVersion":"2.0.31","subscriptionTier":null,"userEmail":"kim@example.com"}`), Told{Account: Account{Who: "kim@example.com"}}},
		{"grok-build", "2.0.31", "a month, and pay as you go", usage, says("usage --json", "{\n  \"status\": \"ok\",\n  \"plan\": \"Pro\",\n  \"period\": \"monthly\",\n  \"usedPercent\": 70.5,\n  \"resetsAt\": \"2027-01-21T00:00:00Z\",\n  \"payAsYouGo\": { \"mode\": \"limited\", \"usedCents\": 350, \"limitCents\": 2000 },\n  \"partialFailure\": null\n}"),
			Told{Account: Account{Plan: "Pro"}, Plans: []Plan{{Kind: "month", Used: .705, Resets: day(21)}}, Money: []Money{{Kind: "beyond", Last: "month", Amount: 3.5, Whole: 20, In: "USD"}}}},
		{"grok-build", "2.0.5", "a week", usage, says("usage --json", `{"status":"ok","plan":null,"period":"weekly","usedPercent":42.5,"resetsAt":null,"payAsYouGo":{"mode":"disabled"},"partialFailure":null}`), Told{Plans: []Plan{{Kind: "seven_day", Used: .425}}}},
		{"grok-build", "2.0.31", "the team sees to it", usage, says("usage --json", `{"status":"managedByTeam"}`), Told{}},
		{"grok-build", "2.0.31", "not signed in", usage, says("usage --json", "Error: Not signed in."), Told{}},

		{"opencode", "2.7.0", "Go and a budget", usage, says("api --standalone experimental.usage.limits", fmt.Sprintf(`{"location":{"directory":"/tmp"},"data":{"workspace":{"id":"w","name":"Garden","usageURL":"https://example.com"},"go":{"rolling":{"percent":10,"limited":false,"resetsAt":%d},"weekly":{"percent":20,"limited":false,"resetsAt":%d},"monthly":{"percent":30,"limited":false,"resetsAt":%d}},"budgets":[{"id":"b","limit":40,"spent":10,"scope":"each","resetsAt":%d}]}}`, day(1).UnixMilli(), day(2).UnixMilli(), day(3).UnixMilli(), day(4).UnixMilli())),
			Told{Account: Account{Of: "Garden", Plan: "Go"}, Plans: []Plan{{Kind: "five_hour", Name: "Go", Used: .1, Resets: day(1)}, {Kind: "seven_day", Name: "Go", Used: .2, Resets: day(2)}, {Kind: "month", Name: "Go", Used: .3, Resets: day(3)}, {Kind: "month", Name: "Budget", Used: .25, Part: 10, Whole: 40, In: "USD", Resets: day(4)}}}},
		{"opencode", "2.7.0", "nothing of its own", usage, says("api --standalone experimental.usage.limits", `{"location":{"directory":"/tmp"},"data":null}`), Told{}},
	} {
		specs := all[one.ai]
		s := specs[slices.IndexFunc(specs, func(s Spec) bool { return one.version == "" || Compare(one.version, s.Since()) >= 0 })]
		if one.version == "" {
			one.version = s.Since()
			for _, a := range s.Usage {
				if a.From != "" {
					one.version = s.Program.Tested[0]
				}
			}
		}
		r := one.role
		if r.Says == nil {
			r.Says = map[string]string{}
		}
		r.Says[strings.Join(s.Program.Version, " ")] = fmt.Sprintf(lines[one.ai], one.version)
		for _, p := range s.Program.Check {
			r.Says[strings.Join(p.Run, " ")] = strings.Join(p.Has, "\n")
		}
		folder, _ := plays(t, s.Program.Names[0], r)
		c := &CLI{Finder: Finder{Apart: t.TempDir(), Paths: func() []string { return []string{folder} }}}
		began := time.Now()
		got := c.Tell(context.Background(), specs, Set{}, one.asks)
		if got.Fields = nil; !reflect.DeepEqual(got, one.is) {
			t.Errorf("%s, %s:\n%+v, not\n%+v", one.ai, one.of, got, one.is)
		}
		if took := time.Since(began); took > 15*time.Second {
			t.Errorf("%s, %s: it took %v", one.ai, one.of, took)
		}
	}
}

// What the companies' addresses say. Each is a page of its documents with other numbers.
func TestTellByKey(t *testing.T) {
	all, _ := Load(adapters.Files)
	at := func(d int) string { return day(d).Format(time.RFC3339) }
	for _, one := range []struct {
		ai   string
		says map[string]string // By the path.
		is   Told
	}{
		{"openrouter", map[string]string{
			"/api/v1/key":     `{"data":{"label":"x","limit":100,"limit_remaining":74.5,"limit_reset":"monthly","usage":25.5,"usage_daily":1.5,"usage_weekly":4,"usage_monthly":25.5,"expires_at":"` + at(20) + `","budgets":[{"scope":"member","limit_usd":50,"spend_usd":32.5,"reset_interval":"weekly","resets_at":"` + at(4) + `"}],"free_model_daily_requests":{"used":12,"limit":50,"remaining":38}}}`,
			"/api/v1/credits": `{"data":{"total_credits":100.5,"total_usage":25.75}}`,
		}, Told{Account: Account{Ends: day(20)}, Plans: []Plan{{Kind: "month", Name: "API key", Used: .255, Part: 25.5, Whole: 100, In: "USD"}, {Kind: "seven_day", Name: "Budget", Used: .65, Part: 32.5, Whole: 50, In: "USD", Resets: day(4)}, {Kind: "day", Name: "Free models", Used: .24, Part: 12, Whole: 50, In: "requests"}}, Money: []Money{{Kind: "spent", Last: "day", Amount: 1.5, In: "USD"}, {Kind: "spent", Last: "week", Amount: 4, In: "USD"}, {Kind: "spent", Last: "month", Amount: 25.5, In: "USD"}, {Kind: "balance", Amount: 74.75, In: "USD"}}}},
		{"openrouter", map[string]string{"/api/v1/key": `{"data":{"limit":null,"limit_remaining":null,"limit_reset":null,"usage_daily":0,"usage_weekly":0,"usage_monthly":0}}`}, Told{Money: []Money{{Kind: "spent", Last: "day", In: "USD"}, {Kind: "spent", Last: "week", In: "USD"}, {Kind: "spent", Last: "month", In: "USD"}}}},
		{"deepseek", map[string]string{"/user/balance": `{"is_available":true,"balance_infos":[{"currency":"CNY","total_balance":"110.00"},{"currency":"USD","total_balance":"2.50"}]}`}, Told{Money: []Money{{Kind: "balance", Amount: 110, In: "CNY"}, {Kind: "balance", Amount: 2.5, In: "USD"}}}},
		{"moonshot", map[string]string{"/v1/users/me/balance": `{"code":0,"data":{"available_balance":49.5,"voucher_balance":46.5,"cash_balance":3}}`}, Told{Money: []Money{{Kind: "balance", Amount: 49.5, In: "USD"}}}},
		{"siliconflow", map[string]string{"/v1/user/info": `{"code":20000,"data":{"id":"x","balance":"0.88","chargeBalance":"88.00","totalBalance":"88.88"}}`}, Told{Money: []Money{{Kind: "balance", Amount: 88.88}}}},
		{"novita", map[string]string{"/openapi/v1/billing/balance/detail": `{"availableBalance":"1000000"}`, "/openapi/v1/billing/bill/list": `{"bills":[{"amountDecimal":"1.25"},{"amountDecimal":"0.75"}]}`}, Told{Money: []Money{{Kind: "balance", Amount: 100, In: "USD"}, {Kind: "spent", Last: "month", Amount: 2, In: "USD"}}}},
		{"vercel", map[string]string{"/v1/credits": `{"balance":"95.50","token_pass":{"remaining":"12.5","resets_at":"` + at(2) + `","window":{"limit":"4.00","used":"1.00","resets_at":"` + at(1) + `"}},"total_used":"4.50"}`}, Told{Plans: []Plan{{Kind: "five_hour", Name: "Token Pass", Used: .25, Part: 1, Whole: 4, In: "USD", Resets: day(1)}}, Money: []Money{{Kind: "balance", Amount: 95.5, In: "USD"}, {Kind: "included", Amount: 12.5, In: "USD", Resets: day(2)}, {Kind: "spent", Amount: 4.5, In: "USD"}}}},
		{"vercel", map[string]string{"/v1/credits": `{"balance":"0","token_pass":null,"total_used":"0"}`}, Told{Money: []Money{{Kind: "balance", In: "USD"}, {Kind: "spent", In: "USD"}}}},
		{"venice", map[string]string{"/api/v1/api_keys/rate_limits": `{"data":{"balances":{"USD":50.25,"DIEM":100,"BUNDLED_CREDITS":0},"nextEpochBegins":"` + at(3) + `","keyExpiration":"` + at(8) + `"}}`}, Told{Account: Account{Ends: day(8)}, Money: []Money{{Kind: "balance", Amount: 50.25, In: "USD"}, {Kind: "included", Amount: 100, In: "DIEM", Resets: day(3)}}}},
		{"ollama-cloud", map[string]string{"/api/balance": `{"included":{"balance_usd":72.5,"allowance_usd":100,"period":{"until":"` + at(15) + `"}},"purchased":{"balance_usd":25}}`, "/api/usage": `{"totals":{"usage_usd":0.5}}`}, Told{Plans: []Plan{{Kind: "month", Used: .275, Part: 27.5, Whole: 100, In: "USD", Resets: day(15)}}, Money: []Money{{Kind: "balance", Amount: 25, In: "USD"}, {Kind: "worth", Last: "30 days", Amount: .5, In: "USD"}}}},
		{"ollama", map[string]string{"/api/balance": `{"included":{"session":{"remaining_percent":75,"resets_at":"` + at(1) + `"},"weekly":{"remaining_percent":40,"resets_at":"` + at(5) + `"}},"purchased":{"balance_usd":0}}`}, Told{Plans: []Plan{{Kind: "five_hour", Used: .25, Resets: day(1)}, {Kind: "seven_day", Used: .6, Resets: day(5)}}}},
		{"minimax", map[string]string{"/backend/account/token_plan/remains_percent": fmt.Sprintf(`{"model_remains":[{"model_name":"general","current_interval_used_percent":"8%%","current_interval_status":3,"end_time":1,"current_weekly_used_percent":"19%%","current_weekly_status":1,"weekly_end_time":%d}]}`, day(7).UnixMilli())}, Told{Plans: []Plan{{Kind: "seven_day", Used: .19, Resets: day(7)}}}},
		{"together", map[string]string{"/v1/billing/usage": `{"data":[{"line_items":[{"cost":"0.25"},{"cost":"0.50"}]},{"line_items":[{"cost":"1.25"}]}],"next_cursor":null}`}, Told{Money: []Money{{Kind: "spent", Last: "month", Amount: 2, In: "USD"}}}},
		{"together", map[string]string{"/v1/billing/usage": `{"data":[{"line_items":[{"cost":"0.25"}]}],"next_cursor":"more"}`}, Told{}},
		{"deepinfra", map[string]string{"/payment/usage": `{"months":[{"period":"2026.12","total_cost":250}]}`}, Told{Money: []Money{{Kind: "spent", Last: "month", Amount: 2.5, In: "USD"}}}},
	} {
		s := all[one.ai][0]
		house := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			said, ok := one.says[r.URL.Path]
			if !ok {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			if r.Header.Get("Authorization") != "Bearer sk-x" || strings.Contains(r.URL.RawQuery, "{{") {
				t.Errorf("%s: asked with %q and %q", one.ai, r.Header.Get("Authorization"), r.URL.RawQuery)
			}
			fmt.Fprint(w, said)
		}))
		got := OpenAI().(Teller).Tell(context.Background(), []Spec{s}, Set{Address: house.URL + "/v1", Key: "sk-x"}, func(s Spec) []Tell { return s.Usage })
		house.Close()
		if got.Fields = nil; !reflect.DeepEqual(got, one.is) {
			t.Errorf("%s:\n%+v, not\n%+v", one.ai, got, one.is)
		}
	}
	// Two are asked at another host of the same company.
	for id, one := range map[string]struct {
		tell Tell
		says string
		is   Told
	}{
		"huggingface": {all["huggingface"][0].Account[0], fmt.Sprintf(`{"name":"kim","isPro":true,"periodEnd":%d}`, day(9).Unix()), Told{Account: Account{Who: "kim", Plan: "PRO", Ends: day(9)}}},
		"baseten":     {all["baseten"][0].Usage[0], `{"dedicated_usage":null,"model_apis_usage":{"total":"1.50"},"loops_usage":{"total":2}}`, Told{Money: []Money{{Kind: "spent", Last: "month", Amount: 3.5, In: "USD"}}}},
	} {
		var v any
		_ = json.Unmarshal([]byte(one.says), &v)
		var got Told
		one.tell.read(v, &got)
		if got.Fields = nil; !reflect.DeepEqual(got, one.is) {
			t.Errorf("%s:\n%+v, not\n%+v", id, got, one.is)
		}
	}
	a := Tell{Get: "/x?from={{since}}&month={{month}}&day={{since_day}}"}
	if to := a.address("https://api.example.com/v1", time.Date(2026, 12, 30, 8, 0, 0, 0, time.UTC)); to != "https://api.example.com/x?from=1796083200&month=2026-12&day=2026-12-01T00:00:00Z" {
		t.Error(to)
	}
	if sameCompany("https://api.example.org/x", "https://api.example.com/v1") || !sameCompany("https://example.com/x", "https://api.example.com/v1") {
		t.Error("a key could go to another company")
	}
}

// What is written down of an answer are names, and never what stands there.
func TestNames(t *testing.T) {
	var v any
	_ = json.Unmarshal([]byte(`{"email":"kim@example.com","limits":[{"percent":5,"kind":"week"},{"percent":6}],"kim@example.com":1,"team_4711":{"x":null},"none":[]}`), &v)
	if got := strings.Join(names(v), " "); got != "? ?.x (nothing) email limits[].kind limits[].percent none[]" {
		t.Error(got)
	}
}
