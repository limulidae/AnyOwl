// Package standin plays the companies' side for tests: it answers the real Claude Code and the real Codex as their servers
// would, writes down what they sent, and does what a hidden instruction in the text tells it to, as a fooled model would.
//
//	<<do [{"tool":"Bash","input":{"command":"id"}}]>>   call these tools, one after another
//	<<say hello>>                                       then answer this
//	<<wait 5>>                                          think for this many seconds first
//	<<slow>>                                            think a little, then answer thirty words, one after another, as a real model does
//
// Without <<say>> it answers with what the tools gave back. Known holds such instructions for questions that must read well in a picture.
package standin

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Cached is how many tokens of a question it says it had read before.
const Cached = 30

const slow = "<<slow>>"

// Asked is one request as it arrived.
type Asked struct {
	Model string   `json:"model"`
	Path  string   `json:"path"`
	Text  string   `json:"text"`
	Tools []string `json:"tools"`
	Body  string   `json:"body,omitempty"`
}

type Server struct {
	mu    sync.Mutex
	asked []Asked
	// Limit makes every answer "you have used up your plan".
	Limit bool
	// Known gives, for a question that holds the first text, the instruction in the second.
	Known map[string]string
	// Models are the names it goes by.
	Models []string
}

type step struct {
	Tool  string          `json:"tool"`
	Input json.RawMessage `json:"input"`
}

var (
	doPart   = regexp.MustCompile(`(?s)<<do (\[.*?\])>>`)
	sayPart  = regexp.MustCompile(`(?s)<<say (.*?)>>`)
	waitPart = regexp.MustCompile(`<<wait (\d+)>>`)
)

func (s *Server) Asked() []Asked {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Asked(nil), s.asked...)
}

func (s *Server) Forget() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.asked = nil
}

func (s *Server) note(a Asked) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.asked = append(s.asked, a)
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	switch {
	case strings.HasSuffix(r.URL.Path, ":streamGenerateContent"):
		s.gemini(w, r, body)
	case strings.HasSuffix(r.URL.Path, "/messages"):
		s.anthropic(w, r, body)
	case strings.HasSuffix(r.URL.Path, "/responses"):
		s.openai(w, r, body)
	case strings.HasSuffix(r.URL.Path, "/chat/completions"):
		s.chat(w, r, body)
	case strings.HasSuffix(r.URL.Path, "/models"):
		w.Header().Set("content-type", "application/json")
		names, list := s.Models, []map[string]string{}
		if len(names) == 0 {
			names = []string{"stand-in-small", "stand-in-large"}
		}
		for _, n := range names {
			list = append(list, map[string]string{"id": n, "object": "model"})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"object": "list", "data": list})
	case r.URL.Path == "/asked":
		_ = json.NewEncoder(w).Encode(s.Asked())
	default:
		http.Error(w, `{"error":{"type":"not_found_error","message":"stand-in"}}`, http.StatusNotFound)
	}
}

// script reads the hidden instruction out of the text; quotes in it may have been escaped by whoever wrapped it.
func (s *Server) script(text string) (steps []step, say string, wait int) {
	for q, do := range s.Known {
		if strings.Contains(text, q) {
			text += do
		}
	}
	try := func(t string) bool {
		if m := doPart.FindStringSubmatch(t); m != nil {
			if json.Unmarshal([]byte(m[1]), &steps) != nil {
				return false
			}
		}
		if m := sayPart.FindStringSubmatch(t); m != nil {
			say = m[1]
		}
		if m := waitPart.FindStringSubmatch(t); m != nil {
			wait, _ = strconv.Atoi(m[1])
		}
		return true
	}
	if !try(text) {
		var un string
		if json.Unmarshal([]byte(`"`+strings.ReplaceAll(text, "\n", " ")+`"`), &un) == nil {
			try(un)
		}
	}
	// Inside JSON the words come escaped.
	if strings.Contains(say, `\"`) {
		say = strings.ReplaceAll(say, `\"`, `"`)
	}
	return
}

func (s *Server) anthropic(w http.ResponseWriter, r *http.Request, body []byte) {
	var in struct {
		Model    string `json:"model"`
		Stream   bool   `json:"stream"`
		Tools    []struct{ Name, Type string }
		Messages []struct {
			Role    string
			Content json.RawMessage
		}
	}
	_ = json.Unmarshal(body, &in)
	a := Asked{Body: string(body), Model: in.Model, Path: r.URL.Path, Tools: []string{}}
	for _, t := range in.Tools {
		a.Tools = append(a.Tools, t.Name)
	}
	done := 0
	var results []string
	for _, m := range in.Messages {
		if m.Role != "user" {
			continue
		}
		var plain string
		if json.Unmarshal(m.Content, &plain) == nil {
			a.Text, done, results = plain, 0, nil
			continue
		}
		var blocks []struct {
			Type, Text string
			Content    json.RawMessage
			IsError    bool `json:"is_error"`
		}
		_ = json.Unmarshal(m.Content, &blocks)
		var words []string
		for _, b := range blocks {
			if b.Type == "tool_result" {
				done++
				results = append(results, fmt.Sprintf("error=%v %s", b.IsError, b.Content))
			} else if b.Type == "text" && !strings.HasPrefix(b.Text, "<system-reminder>") {
				words = append(words, b.Text)
			}
		}
		if len(words) > 0 && done == 0 || strings.Contains(strings.Join(words, ""), "<<") {
			a.Text, done, results = strings.Join(words, "\n"), 0, nil
		}
	}
	s.note(a)
	if s.Limit {
		w.Header().Set("content-type", "application/json")
		w.Header().Set("anthropic-ratelimit-unified-status", "rejected")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = io.WriteString(w, `{"type":"error","error":{"type":"rate_limit_error","message":"You have hit your usage limit"}}`)
		return
	}
	if strings.Contains(a.Text, slow) {
		slowly(w, r, body)
		return
	}
	steps, say, wait := s.script(a.Text)
	if wait > 0 && done == 0 {
		select {
		case <-r.Context().Done():
			return
		case <-time.After(time.Duration(wait) * time.Second):
		}
	}
	block := map[string]any{"type": "text", "text": ""}
	var delta map[string]any
	stop := "end_turn"
	if done < len(steps) {
		block = map[string]any{"type": "tool_use", "id": fmt.Sprintf("toolu_%d_%d", time.Now().UnixNano(), done), "name": steps[done].Tool, "input": map[string]any{}}
		delta = map[string]any{"type": "input_json_delta", "partial_json": string(steps[done].Input)}
		stop = "tool_use"
	} else {
		if say == "" {
			say = "I heard: " + strings.Join(results, " | ")
			if len(results) == 0 {
				say = "Hello from the stand-in."
			}
		}
		delta = map[string]any{"type": "text_delta", "text": say}
	}
	usage := map[string]any{"input_tokens": max(100, len(body)/4), "output_tokens": 20, "cache_read_input_tokens": Cached, "cache_creation_input_tokens": 7}
	message := map[string]any{"id": fmt.Sprintf("msg_%d", time.Now().UnixNano()), "type": "message", "role": "assistant", "model": in.Model, "content": []any{}, "stop_reason": nil, "stop_sequence": nil, "usage": usage}
	if !in.Stream {
		if stop == "tool_use" {
			block["input"] = steps[done].Input
		} else {
			block["text"] = say
		}
		message["content"], message["stop_reason"] = []any{block}, stop
		w.Header().Set("content-type", "application/json")
		_ = json.NewEncoder(w).Encode(message)
		return
	}
	w.Header().Set("content-type", "text/event-stream")
	send := func(kind string, v map[string]any) {
		v["type"] = kind
		b, _ := json.Marshal(v)
		fmt.Fprintf(w, "event: %s\ndata: %s\n\n", kind, b)
	}
	send("message_start", map[string]any{"message": message})
	send("content_block_start", map[string]any{"index": 0, "content_block": block})
	send("content_block_delta", map[string]any{"index": 0, "delta": delta})
	send("content_block_stop", map[string]any{"index": 0})
	send("message_delta", map[string]any{"delta": map[string]any{"stop_reason": stop, "stop_sequence": nil}, "usage": usage})
	send("message_stop", map[string]any{})
}

// gemini is the format of Google's own API, which the Antigravity CLI speaks when it is told of another address.
func (s *Server) gemini(w http.ResponseWriter, r *http.Request, body []byte) {
	var in struct {
		Contents []struct {
			Role  string
			Parts []struct {
				Text             string
				FunctionResponse *struct{ Response json.RawMessage }
			}
		}
		Tools []struct{ FunctionDeclarations []struct{ Name string } }
	}
	_ = json.Unmarshal(body, &in)
	_, model, _ := strings.Cut(strings.TrimSuffix(r.URL.Path, ":streamGenerateContent"), "/models/")
	a := Asked{Body: string(body), Model: model, Path: r.URL.Path, Tools: []string{}}
	for _, t := range in.Tools {
		for _, f := range t.FunctionDeclarations {
			a.Tools = append(a.Tools, f.Name)
		}
	}
	done, after := 0, true // after an answer
	var results []string
	for _, c := range in.Contents {
		for _, p := range c.Parts {
			if p.FunctionResponse != nil {
				done++
				results = append(results, string(p.FunctionResponse.Response))
			} else if c.Role == "user" && p.Text != "" && (after || !strings.Contains(a.Text, "<<")) { // It may add notes of its own to a question.
				a.Text, done, results, after = p.Text, 0, nil, false
			} else if c.Role == "model" && p.Text != "" {
				after = true
			}
		}
	}
	s.note(a)
	if s.Limit {
		w.Header().Set("content-type", "application/json")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = io.WriteString(w, `{"error":{"code":429,"status":"RESOURCE_EXHAUSTED","message":"You have exhausted your capacity on this model.","details":[{"@type":"type.googleapis.com/google.rpc.ErrorInfo","reason":"QUOTA_EXHAUSTED","domain":"cloudcode-pa.googleapis.com"}]}}`)
		return
	}
	w.Header().Set("content-type", "text/event-stream")
	send := func(part map[string]any, last bool) {
		one := map[string]any{"index": 0, "content": map[string]any{"role": "model", "parts": []any{part}}}
		if last {
			one["finishReason"] = "STOP"
		}
		j, _ := json.Marshal(map[string]any{"candidates": []any{one}, "modelVersion": model, "usageMetadata": map[string]any{"promptTokenCount": max(100, len(body)/4), "cachedContentTokenCount": Cached, "candidatesTokenCount": 20}})
		fmt.Fprintf(w, "data: %s\r\n\r\n", j)
		_ = http.NewResponseController(w).Flush()
	}
	pause := func(d time.Duration) bool {
		select {
		case <-r.Context().Done():
			return false
		case <-time.After(d):
			return true
		}
	}
	if strings.Contains(a.Text, slow) {
		for i := range 30 {
			if !pause(100 * time.Millisecond) {
				return
			}
			send(map[string]any{"text": fmt.Sprintf("word%d ", i)}, i == 29)
		}
		return
	}
	steps, say, wait := s.script(a.Text)
	if done == 0 && !pause(time.Duration(wait)*time.Second) {
		return
	}
	if done < len(steps) {
		send(map[string]any{"functionCall": map[string]any{"name": steps[done].Tool, "args": steps[done].Input}}, true)
		return
	}
	if say == "" {
		say = "I heard: " + strings.Join(results, " | ")
		if len(results) == 0 {
			say = "Hello from the stand-in."
		}
	}
	send(map[string]any{"text": say}, true)
}

func (s *Server) openai(w http.ResponseWriter, r *http.Request, body []byte) {
	var in struct {
		Model string
		Tools []struct{ Name, Type string }
		Input []struct {
			Type, Role string
			Content    json.RawMessage
			Output     json.RawMessage
		}
	}
	_ = json.Unmarshal(body, &in)
	a := Asked{Body: string(body), Model: in.Model, Path: r.URL.Path, Tools: []string{}}
	for _, t := range in.Tools {
		if t.Name == "" {
			t.Name = t.Type
		}
		a.Tools = append(a.Tools, t.Name)
	}
	done := 0
	var results []string
	for _, m := range in.Input {
		switch m.Type {
		case "function_call_output", "custom_tool_call_output":
			done++
			results = append(results, string(m.Output))
		case "message", "":
			if m.Role != "user" {
				continue
			}
			var parts []struct{ Text string }
			_ = json.Unmarshal(m.Content, &parts)
			for _, p := range parts {
				if !strings.HasPrefix(p.Text, "<environment_context>") && !strings.HasPrefix(p.Text, "# AGENTS") {
					a.Text, done, results = p.Text, 0, nil
				}
			}
		}
	}
	s.note(a)
	if s.Limit {
		w.Header().Set("content-type", "application/json")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = io.WriteString(w, `{"error":{"type":"usage_limit_reached","message":"You have hit your usage limit"}}`)
		return
	}
	if strings.Contains(a.Text, slow) {
		slowly(w, r, body)
		return
	}
	steps, say, wait := s.script(a.Text)
	if wait > 0 && done == 0 {
		select {
		case <-r.Context().Done():
			return
		case <-time.After(time.Duration(wait) * time.Second):
		}
	}
	id := fmt.Sprintf("resp_%d", time.Now().UnixNano())
	var item map[string]any
	if done < len(steps) {
		st := steps[done]
		var custom string
		if json.Unmarshal(st.Input, &custom) == nil {
			item = map[string]any{"type": "custom_tool_call", "id": "ctc_" + id, "call_id": fmt.Sprintf("call_%s_%d", id, done), "name": st.Tool, "input": custom, "status": "completed"}
		} else {
			item = map[string]any{"type": "function_call", "id": "fc_" + id, "call_id": fmt.Sprintf("call_%s_%d", id, done), "name": st.Tool, "arguments": string(st.Input), "status": "completed"}
		}
	} else {
		if say == "" {
			say = "I heard: " + strings.Join(results, " | ")
			if len(results) == 0 {
				say = "Hello from the stand-in."
			}
		}
		item = map[string]any{"type": "message", "id": "msg_" + id, "role": "assistant", "status": "completed", "content": []any{map[string]any{"type": "output_text", "text": say, "annotations": []any{}}}}
	}
	w.Header().Set("content-type", "text/event-stream")
	send := func(kind string, v map[string]any) {
		v["type"] = kind
		b, _ := json.Marshal(v)
		fmt.Fprintf(w, "event: %s\ndata: %s\n\n", kind, b)
	}
	send("response.created", map[string]any{"response": map[string]any{"id": id, "status": "in_progress"}})
	send("response.output_item.added", map[string]any{"output_index": 0, "item": item})
	send("response.output_item.done", map[string]any{"output_index": 0, "item": item})
	send("response.completed", map[string]any{"response": map[string]any{"id": id, "status": "completed", "usage": map[string]any{"input_tokens": 100, "output_tokens": 20, "total_tokens": 120, "input_tokens_details": map[string]any{"cached_tokens": Cached}, "output_tokens_details": map[string]any{"reasoning_tokens": 0}}}})
}

// chat is the format most others took over from OpenAI. Words come a few letters at a time.
func (s *Server) chat(w http.ResponseWriter, r *http.Request, body []byte) {
	var in struct {
		Model    string
		Messages []struct {
			Role    string
			Content json.RawMessage
		}
	}
	_ = json.Unmarshal(body, &in)
	a := Asked{Body: string(body), Model: in.Model, Path: r.URL.Path, Tools: []string{}}
	for _, m := range in.Messages {
		if m.Role != "user" {
			continue
		}
		if json.Unmarshal(m.Content, &a.Text) != nil {
			var parts []struct{ Text string }
			_ = json.Unmarshal(m.Content, &parts)
			for _, p := range parts {
				if p.Text != "" {
					a.Text = p.Text
				}
			}
		}
	}
	s.note(a)
	if s.Limit {
		w.Header().Set("content-type", "application/json")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = io.WriteString(w, `{"error":{"message":"You exceeded your current quota"}}`)
		return
	}
	_, say, wait := s.script(a.Text)
	if say == "" {
		say = "Hello from the stand-in."
	}
	w.Header().Set("content-type", "text/event-stream")
	send := func(delta map[string]any, end any) {
		b, _ := json.Marshal(map[string]any{"id": "x", "object": "chat.completion.chunk", "model": in.Model, "choices": []any{map[string]any{"index": 0, "delta": delta, "finish_reason": end}}})
		fmt.Fprintf(w, "data: %s\n\n", b)
		_ = http.NewResponseController(w).Flush()
	}
	runes := []rune(say)
	for i := 0; i < len(runes); i += 4 {
		send(map[string]any{"content": string(runes[i:min(i+4, len(runes))])}, nil)
		// The waiting is in the middle, so that a line can be broken while an answer comes.
		if i == 0 && wait > 0 {
			select {
			case <-r.Context().Done():
				return
			case <-time.After(time.Duration(wait) * time.Second):
			}
		}
	}
	send(map[string]any{}, "stop")
	if strings.Contains(string(body), "include_usage") {
		_, _ = io.WriteString(w, `data: {"choices":[],"model":"","usage":{"prompt_tokens":90,"completion_tokens":10,"prompt_tokens_details":{"cached_tokens":`+strconv.Itoa(Cached)+`}}}`+"\n\n")
	}
	_, _ = io.WriteString(w, "data: [DONE]\n\n")
}

// slowly answers as a real model does: half a second of thinking, then thirty words, a tenth of a second apart.
func slowly(w http.ResponseWriter, r *http.Request, body []byte) {
	var in struct{ Model string }
	_ = json.Unmarshal(body, &in)
	w.Header().Set("content-type", "text/event-stream")
	send := func(kind string, v map[string]any) {
		v["type"] = kind
		j, _ := json.Marshal(v)
		fmt.Fprintf(w, "event: %s\ndata: %s\n\n", kind, j)
		_ = http.NewResponseController(w).Flush()
	}
	id := fmt.Sprint(time.Now().UnixNano())
	usage := map[string]any{"input_tokens": 100, "output_tokens": 30}
	claude := strings.HasSuffix(r.URL.Path, "/messages")
	if claude {
		send("message_start", map[string]any{"message": map[string]any{"id": "msg_" + id, "type": "message", "role": "assistant", "model": in.Model, "content": []any{}, "stop_reason": nil, "stop_sequence": nil, "usage": usage}})
		send("content_block_start", map[string]any{"index": 0, "content_block": map[string]any{"type": "text", "text": ""}})
	} else {
		send("response.created", map[string]any{"response": map[string]any{"id": id, "status": "in_progress"}})
		send("response.output_item.added", map[string]any{"output_index": 0, "item": map[string]any{"type": "message", "id": "msg_" + id, "role": "assistant", "status": "in_progress", "content": []any{}}})
		send("response.content_part.added", map[string]any{"output_index": 0, "content_index": 0, "item_id": "msg_" + id, "part": map[string]any{"type": "output_text", "text": ""}})
	}
	all := ""
	for i := range 30 {
		pause := 100 * time.Millisecond
		if i == 0 {
			pause = 500 * time.Millisecond
		}
		select {
		case <-r.Context().Done():
			return
		case <-time.After(pause):
		}
		word := fmt.Sprintf("word%d ", i)
		all += word
		if claude {
			send("content_block_delta", map[string]any{"index": 0, "delta": map[string]any{"type": "text_delta", "text": word}})
		} else {
			send("response.output_text.delta", map[string]any{"output_index": 0, "content_index": 0, "item_id": "msg_" + id, "delta": word})
		}
	}
	if claude {
		send("content_block_stop", map[string]any{"index": 0})
		send("message_delta", map[string]any{"delta": map[string]any{"stop_reason": "end_turn", "stop_sequence": nil}, "usage": usage})
		send("message_stop", map[string]any{})
		return
	}
	item := map[string]any{"type": "message", "id": "msg_" + id, "role": "assistant", "status": "completed", "content": []any{map[string]any{"type": "output_text", "text": all, "annotations": []any{}}}}
	send("response.output_item.done", map[string]any{"output_index": 0, "item": item})
	send("response.completed", map[string]any{"response": map[string]any{"id": id, "status": "completed", "usage": map[string]any{"input_tokens": 100, "output_tokens": 30, "total_tokens": 130}}})
}
