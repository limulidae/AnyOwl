package ai

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/limulidae/AnyOwl/adapters"
	"github.com/limulidae/AnyOwl/internal/keep"
)

// What an API is sent so that it searches the web, and what is heard of that: each company's own way, as its documentation writes it down.
// Without the right to search, nothing of it is sent.
func TestSearchAtAnAPI(t *testing.T) {
	const (
		page  = `{"url":"https://frost.example/week","title":"Frost this week"}`
		cited = `{"type":"url_citation","url":"https://frost.example/week","title":"Frost this week","start_index":0,"end_index":4}`
	)
	responses := []string{
		`{"type":"response.created","response":{"model":"m-1"}}`,
		`{"type":"response.output_item.done","item":{"type":"web_search_call","status":"completed","action":{"type":"search","query":"frost week"}}}`,
		`{"type":"response.output_item.added","item":{"type":"message"}}`,
		`{"type":"response.output_text.delta","delta":"No "}`, `{"type":"response.output_text.delta","delta":"frost."}`,
		`{"type":"response.output_text.annotation.added","annotation":` + cited + `}`,
		`{"type":"response.output_item.done","item":{"type":"message","content":[{"annotations":[` + cited + `]}]}}`,
		`{"type":"response.completed","response":{"usage":{"input_tokens":90,"input_tokens_details":{"cached_tokens":40},"output_tokens":10}}}`}
	chat := func(first string) []string {
		return []string{first, `{"model":"m-1","choices":[{"delta":{"content":"No "}}]}`, `{"model":"m-1","choices":[{"delta":{"content":"frost."},"finish_reason":"stop"}]}`, `[DONE]`}
	}
	all, _ := Load(adapters.Files)
	for id, c := range map[string]struct {
		path, sent string
		says       []string
		did        []string
	}{
		"openai": {"/responses", `[{"type":"web_search"}]`, responses, []string{"+WebSearch frost week"}},
		"xai":    {"/responses", `[{"type":"web_search"}]`, responses, []string{"+WebSearch frost week"}},
		"anthropic": {"/messages", `[{"max_uses":5,"name":"web_search","type":"web_search_20250305"}]`, []string{
			`{"type":"message_start","message":{"model":"m-1","usage":{"input_tokens":50,"cache_read_input_tokens":40}}}`,
			`{"type":"content_block_start","index":0,"content_block":{"type":"server_tool_use","name":"web_search","input":{}}}`,
			`{"type":"content_block_delta","index":0,"delta":{"type":"input_json_delta","partial_json":"{\"query\": \"fro"}}`,
			`{"type":"content_block_delta","index":0,"delta":{"type":"input_json_delta","partial_json":"st week\"}"}}`,
			`{"type":"content_block_start","index":1,"content_block":{"type":"web_search_tool_result","content":[` + page + `]}}`,
			`{"type":"content_block_delta","index":2,"delta":{"type":"citations_delta","citation":` + page + `}}`,
			`{"type":"content_block_delta","index":2,"delta":{"type":"text_delta","text":"No frost."}}`,
			`{"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"output_tokens":10}}`, `{"type":"message_stop"}`}, []string{"+WebSearch frost week"}},
		"openrouter": {"/chat/completions", `[{"parameters":{"max_uses":5},"type":"openrouter:web_search"}]`, chat(`{"model":"m-1","choices":[{"delta":{"annotations":[{"type":"url_citation","url_citation":` + page + `}]}}]}`), nil},
		"zai":        {"/chat/completions", `[{"type":"web_search","web_search":{"enable":true,"search_engine":"search_pro_jina","search_result":true}}]`, chat(`{"model":"m-1","choices":[],"web_search":[{"link":"https://frost.example/week","title":"Frost this week"}]}`), nil},
		"venice":     {"/chat/completions", `{"enable_web_search":"auto"}`, chat(`{"model":"m-1","choices":[],"venice_parameters":{"web_search_citations":[` + page + `]}}`), nil},
	} {
		t.Run(id, func(t *testing.T) {
			var path string
			var body map[string]any
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				path, body = r.URL.Path, nil
				b, _ := io.ReadAll(r.Body)
				_ = json.Unmarshal(b, &body)
				w.Header().Set("Content-Type", "text/event-stream")
				for _, s := range c.says {
					_, _ = io.WriteString(w, "data: "+s+"\n\n")
				}
			}))
			defer srv.Close()
			spec := all[id][0]
			if spec.Address = srv.URL; !spec.Can.Web || spec.Search.Costs == 0 {
				t.Fatal("it is not said that it searches, or what that costs")
			}
			drive := map[string]func() Driver{"openai": OpenAI, "anthropic": Anthropic}[spec.Speaks]()
			ask := func(web bool) (Result, *told) {
				t.Helper()
				heard := &told{}
				got, bad := drive.Run(context.Background(), []Spec{spec}, Set{Key: "k"}, Job{Model: "m-1", System: "Be short.", Text: "Is there frost?", Past: []keep.Turn{{Text: "Hello", Answer: "Hi"}}, Web: web}, heard.hooks(false))
				if web && bad != nil {
					t.Fatal(bad)
				}
				return got, heard
			}
			got, heard := ask(true)
			sent, _ := json.Marshal(body["tools"])
			if id == "venice" {
				sent, _ = json.Marshal(body["venice_parameters"])
			}
			if path != c.path || string(sent) != c.sent {
				t.Errorf("asked at %s with %s", path, sent)
			}
			all, _ := json.Marshal(body)
			for _, w := range []string{"Be short.", "Is there frost?", "Hello", "Hi"} {
				if !strings.Contains(string(all), w) {
					t.Errorf("%q was not sent: %s", w, all)
				}
			}
			if got.Text != "No frost." || strings.Join(heard.said, "") != "No frost." || got.Model != "m-1" || !reflect.DeepEqual(heard.did, c.did) {
				t.Errorf("%+v %+v", got, heard)
			}
			if !reflect.DeepEqual(got.Sources, []Page{{Title: "Frost this week", URL: "https://frost.example/week"}}) {
				t.Errorf("the pages it rests on: %+v", got.Sources)
			}
			ask(false)
			if body["tools"] != nil || body["venice_parameters"] != nil || path == "/responses" {
				t.Errorf("it could search without the right to: %s %v", path, body)
			}
		})
	}
}

// Only addresses on the web become links, each once.
func TestSourcesAreWebAddresses(t *testing.T) {
	var got Result
	for _, u := range []string{"https://a.example", "javascript:alert(1)", "file:///etc/passwd", "", "https://a.example", "http://b.example"} {
		got.rests(u, " A \n page ")
	}
	if len(got.Sources) != 2 || got.Sources[0].Title != "A page" {
		t.Error(got.Sources)
	}
}
