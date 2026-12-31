package ai

import (
	"encoding/json"
	"strings"
)

// seeking is the request of a question that may search the web: the company's own search is put into it. It runs at the company, so nothing on
// this computer opens a page.
func seeking(s Spec, job Job, body any) any {
	in, ok := body.(map[string]any)
	if !job.Web || s.Search == nil || !ok {
		return body
	}
	var add map[string]any
	_ = json.Unmarshal(s.Search.Add, &add)
	for k, v := range add {
		in[k] = v
	}
	return in
}

// found notes the pages that stand in what an API sent, where its adapter says they are.
func found(s Spec, v any, got *Result) {
	if s.Search == nil || s.Search.Sources == nil {
		return
	}
	list, _ := at(v, s.Search.Sources.Each).([]any)
	for _, p := range list {
		got.rests(words(at(p, s.Search.Sources.URL)), words(at(p, s.Search.Sources.Title)))
	}
}

// searched is the name under which a search is told of, whoever ran it.
const searched = "WebSearch"

// responses is the newer format of OpenAI's API, which others took over too. It is spoken only where a company's search needs it.
func responses(c remote) remote {
	c.path = "/responses"
	c.body = func(s Spec, job Job) any {
		var input []any
		for _, p := range job.Past {
			input = append(input, map[string]any{"role": "user", "content": p.Text}, map[string]any{"role": "assistant", "content": p.Answer})
		}
		parts := []any{}
		for _, i := range job.Images {
			parts = append(parts, map[string]any{"type": "input_image", "image_url": "data:" + i.Type + ";base64," + i.Data})
		}
		parts = append(parts, map[string]any{"type": "input_text", "text": job.Text})
		// Without store the company would keep the conversation, to go on with it there.
		return map[string]any{"model": job.Model, "stream": true, "store": false, "instructions": instruction(job), "input": append(input, map[string]any{"role": "user", "content": parts})}
	}
	c.hear = func(v any, got *Result, hooks Hooks) (bool, *Trouble) {
		cites := func(list any) {
			l, _ := list.([]any)
			for _, a := range l {
				got.rests(words(at(a, "url")), words(at(a, "title")))
			}
		}
		switch words(at(v, "type")) {
		case "response.created":
			if m := words(at(v, "response.model")); m != "" {
				got.Model = m
			}
		case "response.output_item.added":
			if words(at(v, "item.type")) == "message" && got.Text != "" { // Another message than the one before.
				got.Text += "\n\n"
				hooks.Said("\n\n")
			}
		case "response.output_text.delta":
			if w, ok := at(v, "delta").(string); ok && w != "" {
				got.Text += w
				hooks.Said(w)
			}
		case "response.output_text.annotation.added":
			cites([]any{at(v, "annotation")})
		case "response.output_item.done":
			switch words(at(v, "item.type")) {
			case "web_search_call":
				what := words(at(v, "item.action.query"))
				if l, _ := at(v, "item.action.queries").([]any); what == "" && len(l) > 0 {
					what = strings.Join(flat(l), " · ")
				}
				if what == "" {
					what = words(at(v, "item.action.url"))
				}
				hooks.Did(searched, what, words(at(v, "item.status")) != "failed")
			case "message":
				l, _ := at(v, "item.content").([]any)
				for _, p := range l {
					cites(at(p, "annotations"))
				}
			}
		case "response.completed", "response.incomplete":
			got.Used = Tokens{In: number(v, "response.usage.input_tokens"), Out: number(v, "response.usage.output_tokens"), Cached: number(v, "response.usage.input_tokens_details.cached_tokens")}
			switch words(at(v, "response.incomplete_details.reason")) {
			case "max_output_tokens":
				return true, &Trouble{Down, "the answer was cut off: it was longer than this model can write"}
			case "content_filter":
				return true, &Trouble{Down, "the company of this model blocked the answer"}
			}
			return true, nil
		case "response.failed":
			return true, why(words(at(v, "response.error.message")))
		case "error":
			return true, why(words(at(v, "message")))
		}
		return false, nil
	}
	return c
}
