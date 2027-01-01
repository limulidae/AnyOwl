package ai

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/limulidae/AnyOwl/adapters"
)

// What the programs for models on one's own computer say of their models: shortened from what they really said. See test/local.mjs.
var (
	lmV1 = `{"models":[
		{"type":"llm","key":"qwen/qwen3-vl-30b","display_name":"Qwen3 VL 30B","size_bytes":17500000000,"loaded_instances":[],"capabilities":{"vision":true}},
		{"type":"llm","key":"google/gemma-3-4b","display_name":"Gemma 3 4B","size_bytes":3340000000,"loaded_instances":[%s]},
		{"type":"embedding","key":"text-embedding-nomic-embed-text-v1.5","display_name":"Nomic Embed Text v1.5","size_bytes":84106624,"loaded_instances":[{"id":"n"}]}]}`
	lmV0 = `{"data":[{"id":"qwen/qwen3-vl-30b","type":"vlm","state":"not-loaded"},{"id":"google/gemma-3-4b","type":"llm","state":"loaded"},{"id":"text-embedding-nomic-embed-text-v1.5","type":"embeddings","state":"not-loaded"}]}`
	lmV  = `{"data":[{"id":"gone-3b"},{"id":"qwen/qwen3-vl-30b"},{"id":"google/gemma-3-4b"},{"id":"text-embedding-nomic-embed-text-v1.5"}]}`
	tags = `{"models":[{"name":"all-minilm:latest","model":"all-minilm:latest","size":45960996,"capabilities":["embedding"]},{"name":"qwen3:8b","model":"qwen3:8b","size":5200000000,"capabilities":["completion","tools"]},{"name":"gemma3:1b","model":"gemma3:1b","size":815000000,"capabilities":["completion"]}]}`
	tag  = `{"data":[{"id":"all-minilm:latest"},{"id":"qwen3:8b"},{"id":"gemma3:1b"}]}`
)

func TestCatalog(t *testing.T) {
	all, _ := Load(adapters.Files)
	for name, one := range map[string]struct {
		ai     string
		says   map[string]string
		models []Model
	}{
		"LM Studio, one is loaded": {"lmstudio", map[string]string{"/v1/models": lmV, "/api/v0/models": lmV0, "/api/v1/models": fmt.Sprintf(lmV1, `{"id":"google/gemma-3-4b"}`)},
			[]Model{{ID: "qwen/qwen3-vl-30b", Name: "Qwen3 VL 30B", Size: 17500000000, Use: AtRest}, {ID: "google/gemma-3-4b", Name: "Gemma 3 4B", Size: 3340000000, Use: InUse, Usual: true}}},
		"LM Studio, none is loaded: the smaller one": {"lmstudio", map[string]string{"/v1/models": lmV, "/api/v1/models": fmt.Sprintf(lmV1, "")},
			[]Model{{ID: "qwen/qwen3-vl-30b", Name: "Qwen3 VL 30B", Size: 17500000000, Use: AtRest}, {ID: "google/gemma-3-4b", Name: "Gemma 3 4B", Size: 3340000000, Use: AtRest, Usual: true}}},
		"an older LM Studio": {"lmstudio", map[string]string{"/v1/models": lmV, "/api/v0/models": lmV0},
			[]Model{{ID: "qwen/qwen3-vl-30b", Name: "qwen/qwen3-vl-30b", Use: AtRest}, {ID: "google/gemma-3-4b", Name: "google/gemma-3-4b", Use: InUse, Usual: true}}},
		"a much older LM Studio": {"lmstudio", map[string]string{"/v1/models": lmV},
			[]Model{{ID: "gone-3b", Name: "gone-3b", Usual: true}, {ID: "qwen/qwen3-vl-30b", Name: "qwen/qwen3-vl-30b"}, {ID: "google/gemma-3-4b", Name: "google/gemma-3-4b"}}},
		"Ollama, a big one is loaded": {"ollama", map[string]string{"/v1/models": tag, "/api/tags": tags, "/api/ps": `{"models":[{"model":"qwen3:8b"}]}`},
			[]Model{{ID: "qwen3:8b", Name: "qwen3:8b", Size: 5200000000, Use: InUse, Usual: true}, {ID: "gemma3:1b", Name: "gemma3:1b", Size: 815000000, Use: AtRest}}},
		"llama.cpp with several": {"llamacpp", map[string]string{"/v1/models": `{"data":[{"id":"a","status":{"value":"unloaded"}},{"id":"b","status":{"value":"loaded"}},{"id":"embeddinggemma","status":{"value":"loaded"}}]}`},
			[]Model{{ID: "a", Name: "a", Use: AtRest}, {ID: "b", Name: "b", Use: InUse, Usual: true}}},
		"llama.cpp with one":        {"llamacpp", map[string]string{"/v1/models": `{"data":[{"id":"a"}]}`}, []Model{{ID: "a", Name: "a", Use: InUse, Usual: true}}},
		"Lemonade":                  {"lemonade", map[string]string{"/v1/models": `{"data":[{"id":"nomic-v1","labels":["embeddings"]},{"id":"Qwen3","labels":["reasoning"]}]}`}, []Model{{ID: "Qwen3", Name: "Qwen3", Usual: true}}},
		"only one that cannot chat": {"ollama", map[string]string{"/v1/models": tag, "/api/tags": `{"models":[{"model":"all-minilm:latest","capabilities":["embedding"]}]}`}, []Model{}},
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if s := one.says[r.URL.Path]; s != "" {
				fmt.Fprint(w, s)
				return
			}
			http.NotFound(w, r)
		}))
		st := OpenAI().Look(context.Background(), all[one.ai], Set{Address: srv.URL + "/v1"})
		srv.Close()
		if !slices.EqualFunc(st.Models, one.models, func(a, b Model) bool {
			return a.ID == b.ID && a.Name == b.Name && a.Size == b.Size && a.Usual == b.Usual && a.Use == b.Use && slices.Equal(a.Efforts, b.Efforts)
		}) || st.SignedIn != (len(one.models) > 0) || !st.Found {
			t.Errorf("%s:\n%+v\nnot\n%+v (%v)", name, st.Models, one.models, st.SignedIn)
		}
	}
}

// A key that the company does not know is the person's to put right, however the company says so.
func TestRefusal(t *testing.T) {
	for said, want := range map[string]string{
		`400 [{"error":{"message":"API key not valid. Please pass a valid API key."}}]`: SignedOut,
		`400 [{"error":{"message":"Missing or invalid Authorization header."}}]`:        SignedOut,
		`400 {"error":{"message":"The model does not exist."}}`:                         Down,
		`401 <!doctype html><title>No</title>`:                                          SignedOut,
		`402 {"message":"Your credit is used up."}`:                                     Limit,
		`500 {"detail":"Something went wrong."}`:                                        Down,
	} {
		status, body, _ := strings.Cut(said, " ")
		n, _ := strconv.Atoi(status)
		if got := refusal(Spec{}, &http.Response{StatusCode: n, Body: io.NopCloser(strings.NewReader(body))}); got.Code != want {
			t.Errorf("%s is %s, not %s", said, got.Code, want)
		}
	}
}
