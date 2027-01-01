package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/limulidae/AnyOwl/internal/ai"
	"github.com/limulidae/AnyOwl/internal/desk"
	"github.com/limulidae/AnyOwl/internal/keep"
)

// This door speaks the format OpenAI made, for programs that know it already: they change the address and the key. The key is the
// app's own token from here, and the app is held to the same rights as through the other door. It gives words and nothing else.

type chatMessage struct {
	Content json.RawMessage `json:"content"`
	Role    string          `json:"role"`
}

type chatRequest struct {
	Messages       []chatMessage `json:"messages"`
	Model          string        `json:"model"`
	N              int           `json:"n"`
	ResponseFormat *struct {
		JSONSchema *struct {
			Schema json.RawMessage `json:"schema"`
		} `json:"json_schema"`
		Type string `json:"type"`
	} `json:"response_format"`
	Stream        bool `json:"stream"`
	StreamOptions *struct {
		IncludeUsage bool `json:"include_usage"`
	} `json:"stream_options"`
	Tools           []json.RawMessage `json:"tools"`
	Functions       []json.RawMessage `json:"functions"`
	ReasoningEffort string            `json:"reasoning_effort"`
	WebSearch       *struct{}         `json:"web_search_options"`
}

func openaiSays(code, words string) map[string]any {
	return map[string]any{"error": map[string]any{"message": words, "type": code, "code": code, "param": nil}}
}

func openaiError(w http.ResponseWriter, e desk.Event) {
	words := e.Message
	if e.Said != "" {
		words += " (" + e.Said + ")"
	}
	give(w, desk.Mean(e.Code).Status, openaiSays(e.Code, words+" "+e.Fix))
}

func (s *Server) models(w http.ResponseWriter, _ *http.Request, a keep.App) {
	list := []any{map[string]any{"id": "default", "object": "model", "created": 0, "owned_by": keep.Name}}
	for _, one := range s.d.Shelf.For(a) {
		if !one.Ready || one.Direct {
			continue
		}
		list = append(list, map[string]any{"id": one.ID, "object": "model", "created": 0, "owned_by": one.Name})
		for _, m := range one.Models {
			list = append(list, map[string]any{"id": one.ID + "/" + m.ID, "object": "model", "created": 0, "owned_by": one.Name})
		}
	}
	give(w, 200, map[string]any{"object": "list", "data": list})
}

func (s *Server) chat(w http.ResponseWriter, r *http.Request, a keep.App) {
	var in chatRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, bodyMost)).Decode(&in); err != nil {
		openaiError(w, desk.Say(desk.BadRequest, err.Error()))
		return
	}
	// What cannot be kept is refused, not left out in silence.
	if len(in.Tools)+len(in.Functions) > 0 {
		give(w, desk.Mean(ai.Cannot).Status, openaiSays(ai.Cannot, "This address gives only text answers. Ask without `tools`."))
		return
	}
	if in.N > 1 {
		give(w, desk.Mean(ai.Cannot).Status, openaiSays(ai.Cannot, "This address gives one answer to a request. Ask without `n`."))
		return
	}
	q := desk.Question{Door: true, Web: in.WebSearch != nil}
	if e := in.ReasoningEffort; slices.Contains(ai.EffortLevels, e) {
		q.Effort = e
	}
	if f := in.ResponseFormat; f != nil {
		switch {
		case f.Type == "json_schema" && f.JSONSchema != nil:
			q.Schema = f.JSONSchema.Schema
		case f.Type == "json_object":
			q.Schema = json.RawMessage(`{"type":"object"}`)
		}
	}
	// "claude/opus" names an AI and its model, "claude" the AI, anything else is left to the person's choice.
	for _, id := range s.d.Shelf.IDs() {
		if in.Model == id {
			q.AI = id
		} else if m, ok := strings.CutPrefix(in.Model, id+"/"); ok {
			q.AI, q.Model = id, m
		}
	}
	if bad := fold(in.Messages, &q); bad != "" {
		openaiError(w, desk.Say(desk.BadRequest, bad))
		return
	}
	run, bad := s.d.Ask(a, q)
	if bad != nil {
		openaiError(w, *bad)
		return
	}
	id, now := "chatcmpl-"+keep.Random(12), time.Now().Unix()
	model := in.Model
	if model == "" {
		model = "default"
	}
	if !in.Stream {
		e, ok := run.Wait(r.Context())
		if !ok {
			// This format has no way to come back for an answer, so nobody will.
			go s.d.Stop(a.ID, run.Q.ID)
			return
		}
		if e.Type == "error" {
			openaiError(w, e)
			return
		}
		give(w, 200, map[string]any{
			"id": id, "object": "chat.completion", "created": now, "model": e.AI + "/" + e.Model,
			"choices": []any{map[string]any{"index": 0, "finish_reason": "stop", "logprobs": nil, "message": map[string]any{"role": "assistant", "content": e.Text, "refusal": nil, "annotations": cited(e)}}},
			"usage":   usage(e),
		})
		return
	}
	started := false
	out := http.NewResponseController(w)
	send := func(v any) bool {
		b, _ := json.Marshal(v)
		_, err := fmt.Fprintf(w, "data: %s\n\n", b)
		_ = out.Flush()
		return err == nil
	}
	chunk := func(delta map[string]any, end any) map[string]any {
		return map[string]any{"id": id, "object": "chat.completion.chunk", "created": now, "model": model, "choices": []any{map[string]any{"index": 0, "delta": delta, "finish_reason": end}}}
	}
	n, sent := 0, 0
	for {
		got := run.After(r.Context(), n)
		if got == nil {
			go s.d.Stop(a.ID, run.Q.ID)
			return
		}
		for _, e := range got {
			n = e.N
			if e.Type == "error" && !started {
				openaiError(w, e)
				return
			}
			if e.Type != "text" && e.Type != "done" && e.Type != "error" {
				continue
			}
			if !started {
				started = true
				w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
				send(chunk(map[string]any{"role": "assistant", "content": ""}, nil))
			}
			switch e.Type {
			case "text":
				// With a schema the words on the way are not yet what was asked for.
				if len(q.Schema) == 0 {
					sent += len(e.Text)
					send(chunk(map[string]any{"content": e.Text}, nil))
				}
			case "error":
				send(map[string]any{"error": map[string]any{"message": e.Message, "type": e.Code, "code": e.Code}})
				return
			case "done":
				if sent == 0 {
					send(chunk(map[string]any{"content": e.Text}, nil))
				}
				if c := cited(e); len(c) > 0 {
					send(chunk(map[string]any{"annotations": c}, nil))
				}
				send(chunk(map[string]any{}, "stop"))
				if in.StreamOptions != nil && in.StreamOptions.IncludeUsage {
					send(map[string]any{"id": id, "object": "chat.completion.chunk", "created": now, "model": model, "choices": []any{}, "usage": usage(e)})
				}
				_, _ = fmt.Fprint(w, "data: [DONE]\n\n")
				_ = out.Flush()
				return
			}
		}
	}
}

// cited are the pages that an answer rests on, as this format has them.
func cited(e desk.Event) []any {
	out := []any{}
	for _, p := range e.Sources {
		out = append(out, map[string]any{"type": "url_citation", "url_citation": map[string]any{"url": p.URL, "title": p.Title, "start_index": 0, "end_index": 0}})
	}
	return out
}

// usage is what the AI said it took; most programs do without when it is not known.
func usage(e desk.Event) any {
	if e.Used == nil {
		return nil
	}
	return map[string]any{"prompt_tokens": e.Used.In, "completion_tokens": e.Used.Out, "total_tokens": e.Used.In + e.Used.Out}
}

// fold makes one question of a list of messages. What was said before goes along as a record: the AI behind may be a program that
// takes one question at a time.
func fold(messages []chatMessage, q *desk.Question) string {
	var system []string
	type turn struct{ role, text string }
	var turns []turn
	for i, m := range messages {
		text, images, bad := content(m.Content)
		if bad != "" {
			return fmt.Sprintf("messages[%d]: %s", i, bad)
		}
		switch m.Role {
		case "system", "developer":
			system = append(system, text)
		case "user", "assistant":
			turns = append(turns, turn{m.Role, text})
			q.Images = append(q.Images, images...)
		default:
			return fmt.Sprintf("messages[%d]: role %q", i, m.Role)
		}
	}
	if len(turns) == 0 || turns[len(turns)-1].role != "user" {
		return "the last message must be the user's"
	}
	q.System = strings.Join(system, "\n\n")
	last := turns[len(turns)-1].text
	if len(turns) == 1 {
		q.Text = last
		return ""
	}
	past := []map[string]string{}
	for _, t := range turns[:len(turns)-1] {
		past = append(past, map[string]string{"role": t.role, "content": t.text})
	}
	b, _ := json.Marshal(past)
	q.Text = "The conversation so far, as JSON:\n" + string(b) + "\n\nThe user's newest message, which you answer now:\n" + last
	return ""
}

func content(raw json.RawMessage) (string, []ai.Image, string) {
	var text string
	if len(raw) == 0 || string(raw) == "null" {
		return "", nil, ""
	}
	if json.Unmarshal(raw, &text) == nil {
		return text, nil, ""
	}
	var parts []struct {
		ImageURL struct {
			URL string `json:"url"`
		} `json:"image_url"`
		Text string `json:"text"`
		Type string `json:"type"`
	}
	if json.Unmarshal(raw, &parts) != nil {
		return "", nil, "content must be text or a list of parts"
	}
	var words []string
	var images []ai.Image
	for _, p := range parts {
		switch p.Type {
		case "text":
			words = append(words, p.Text)
		case "image_url":
			kind, data, ok := strings.Cut(strings.TrimPrefix(p.ImageURL.URL, "data:"), ";base64,")
			if !ok || !strings.HasPrefix(p.ImageURL.URL, "data:") {
				return "", nil, "an image must be inside the message (data:...;base64,...)"
			}
			images = append(images, ai.Image{Data: data, Type: kind})
		default:
			return "", nil, "parts of type " + p.Type + " are not supported"
		}
	}
	return strings.Join(words, "\n"), images, ""
}
