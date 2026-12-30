package ai

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
)

// client is shared by the two ways AIs are spoken to over HTTP. Nothing is sent on to another address than the one that was set: a
// redirect would take the person's key with it.
var client = &http.Client{
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	Transport: &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		ForceAttemptHTTP2:     true,
		IdleConnTimeout:       60 * time.Second,
		ResponseHeaderTimeout: 10 * time.Minute, // A model on one's own computer may load for long.
		TLSHandshakeTimeout:   15 * time.Second,
	},
}

func address(s Spec, set Set) (string, *Trouble) {
	at := s.Address
	if set.Address != "" {
		at = set.Address
	}
	u, err := url.Parse(strings.TrimRight(at, "/"))
	if err != nil || u.Host == "" || u.Scheme != "https" && u.Scheme != "http" {
		return "", &Trouble{NoAI, s.Name + " has no valid address; an address must begin with http:// or https://"}
	}
	if u.Scheme == "http" && set.Key != "" && !OwnNetwork(u.Hostname()) {
		return "", &Trouble{Down, "AnyOwl does not send a key over plain http to " + u.Host}
	}
	return u.String(), nil
}

// OwnNetwork tells whether a host is this computer or stands beside it.
func OwnNetwork(host string) bool {
	return host == "localhost" || strings.HasPrefix(host, "127.") || host == "::1" || strings.HasPrefix(host, "10.") || strings.HasPrefix(host, "192.168.") || strings.HasSuffix(host, ".local") || !strings.Contains(host, ".") && !strings.Contains(host, ":")
}

// refusal reads what an HTTP answer that is not an answer says.
func refusal(s Spec, r *http.Response) *Trouble {
	b, _ := io.ReadAll(io.LimitReader(r.Body, 64<<10))
	var v any
	said := strings.TrimSpace(string(b))
	if json.Unmarshal(b, &v) == nil {
		for _, p := range []string{"error.message", "message", "0.error.message", "error", "detail"} {
			if m := words(at(v, p)); m != "" {
				said = m
				break
			}
		}
	}
	t := why(fmt.Sprintf("%s (%d)", said, r.StatusCode))
	switch {
	case r.StatusCode == 401 || r.StatusCode == 403:
		t.Code = SignedOut
	case r.StatusCode == 429 || r.StatusCode == 402:
		t.Code = Limit
	default:
		t.Code = Down
	}
	return t
}

// events reads a stream of server-sent events, one data line at a time.
func events(r io.Reader, each func([]byte) (bool, *Trouble)) *Trouble {
	lines := bufio.NewReaderSize(r, 1<<16)
	for {
		line, err := lines.ReadBytes('\n')
		if d, ok := bytes.CutPrefix(bytes.TrimSpace(line), []byte("data:")); ok {
			d = bytes.TrimSpace(d)
			if string(d) == "[DONE]" {
				return nil
			}
			if done, t := each(d); done || t != nil {
				return t
			}
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				return &Trouble{Down, "the connection ended before the answer was complete"}
			}
			return &Trouble{Down, err.Error()}
		}
	}
}

// remote holds what the two have in common.
type remote struct {
	// head puts the key where this way of speaking wants it.
	head func(http.Header, string)
	// body writes the request; path is where it goes.
	body func(Spec, Job) any
	path string
	// hear reads one event.
	hear func(v any, got *Result, hooks Hooks) (bool, *Trouble)
}

func (c remote) Look(ctx context.Context, specs []Spec, set Set) State {
	spec := specs[0]
	s := State{At: time.Now(), Fit: FitTested, Models: []Model{}}
	at0, t := address(spec, set)
	if t != nil {
		s.Trouble = t
		return s
	}
	s.Path = at0
	if spec.Way == "key" {
		s.Found = true
		if set.Key == "" {
			return s
		}
	}
	ctx, end := context.WithTimeout(ctx, 8*time.Second)
	defer end()
	req, err := http.NewRequestWithContext(ctx, "GET", at0+"/models", nil)
	if err != nil {
		s.Trouble = &Trouble{Down, err.Error()}
		return s
	}
	c.head(req.Header, set.Key)
	r, err := client.Do(req)
	if err != nil {
		if spec.Way == "key" {
			s.Trouble = &Trouble{Down, err.Error()}
		}
		return s
	}
	defer r.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(r.Body, 8<<20))
	r.Body = io.NopCloser(bytes.NewReader(b))
	if spec.Way == "local" && !answers(spec, set, r.StatusCode, b) {
		return s // Another program has that port.
	}
	s.Found = true
	if r.StatusCode != 200 {
		if s.Trouble = refusal(spec, r); s.Trouble.Code != SignedOut && spec.Way == "key" {
			// It keeps no list; whether the key is good shows with the first question.
			s.SignedIn, s.Trouble = true, nil
		}
	} else {
		var v struct {
			Data []listed
		}
		_ = json.Unmarshal(b, &v)
		// The newest first, where it says when they were made.
		made := func(raw json.RawMessage) float64 { var n float64; _ = json.Unmarshal(raw, &n); return n }
		slices.SortStableFunc(v.Data, func(a, b listed) int {
			return cmp.Compare(made(b.Created), made(a.Created))
		})
		for _, m := range v.Data {
			if m.DisplayName == "" {
				m.DisplayName = m.ID
			}
			s.Models = append(s.Models, Model{ID: m.ID, Name: m.DisplayName})
		}
		s.SignedIn = spec.Way == "key" || usual(spec, s.Models) != "" || slices.ContainsFunc(s.Models, func(m Model) bool { return m.ID == set.Model })
	}
	if len(s.Models) == 0 {
		for _, m := range spec.Offers {
			s.Models = append(s.Models, Model{ID: m, Name: m})
		}
	}
	s.Usual = usual(spec, s.Models)
	return s
}

// answers tells whether what came from an address of this computer is what a program for models says: a list in which each has a name, or that
// it wants a key first. Any website of the person's own may have the same port.
func answers(spec Spec, set Set, status int, b []byte) bool {
	var v struct {
		Data  []listed
		Error any
	}
	if json.Unmarshal(b, &v) != nil {
		return false
	}
	if status == 401 {
		return v.Error != nil
	}
	return status == 200 && v.Data != nil && !slices.ContainsFunc(v.Data, func(m listed) bool { return m.ID == "" }) &&
		(spec.Is == "" || set.Address != "" || len(v.Data) == 0 || regexp.MustCompile(spec.Is).Match(b))
}

// listed is a model as an API lists it.
type listed struct {
	ID          string
	Created     json.RawMessage
	DisplayName string `json:"display_name"`
}

// notForWords are models that do something else than answer.
var notForWords = regexp.MustCompile(`(?i)embed|rerank|moderation|whisper|transcri|speech|audio|realtime|tts|voice|image|dall-e|flux|diffusion|imagen|veo|sora|video|ocr|guard`)

// usual is the model that is taken when nobody chose one: what the adapter offers, or else the first that answers in words.
func usual(spec Spec, models []Model) string {
	for _, o := range spec.Offers {
		if len(models) == 0 || slices.ContainsFunc(models, func(m Model) bool { return m.ID == o }) {
			return o
		}
	}
	for _, m := range models {
		if !notForWords.MatchString(m.ID) {
			return m.ID
		}
	}
	if len(models) > 0 && spec.Way != "local" {
		return models[0].ID
	}
	return ""
}

func (c remote) Run(ctx context.Context, specs []Spec, set Set, job Job, hooks Hooks) (Result, *Trouble) {
	spec := specs[0]
	switch {
	case job.Folder != "":
		return Result{}, &Trouble{Cannot, spec.Name + " gives only text answers; it cannot work in folders"}
	case job.Web && !spec.Can.Web:
		return Result{}, &Trouble{Cannot, spec.Name + " cannot search the web here"}
	case len(job.Images) > 0 && !spec.Can.Images:
		return Result{}, &Trouble{Cannot, spec.Name + " cannot take images here"}
	case spec.Way == "key" && set.Key == "":
		return Result{}, &Trouble{SignedOut, "there is no key for " + spec.Name}
	}
	at0, t := address(spec, set)
	if t != nil {
		return Result{}, t
	}
	if job.Model == "" {
		s := c.Look(ctx, specs, set)
		if !s.Found {
			return Result{}, &Trouble{NoAI, spec.Name + " is not running at " + at0}
		}
		if job.Model = usual(spec, s.Models); job.Model == "" {
			return Result{}, &Trouble{NoAI, spec.Name + " has no model yet"}
		}
	}
	b, err := json.Marshal(c.body(spec, job))
	if err != nil {
		return Result{}, &Trouble{Down, err.Error()}
	}
	req, err := http.NewRequestWithContext(ctx, "POST", at0+c.path, bytes.NewReader(b))
	if err != nil {
		return Result{}, &Trouble{Down, err.Error()}
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	c.head(req.Header, set.Key)
	stopped := func(t *Trouble) *Trouble {
		if ctx.Err() != nil {
			return &Trouble{Stopped, ""}
		}
		return t
	}
	r, err := client.Do(req)
	if err != nil {
		if spec.Way == "local" {
			return Result{}, stopped(&Trouble{NoAI, spec.Name + " is not running at " + at0})
		}
		return Result{}, stopped(&Trouble{Down, err.Error()})
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return Result{}, stopped(refusal(spec, r))
	}
	got := Result{Model: job.Model}
	hooks.Began(job.Model)
	t = events(r.Body, func(d []byte) (bool, *Trouble) {
		var v any
		if json.Unmarshal(d, &v) != nil {
			return false, nil
		}
		if e := at(v, "error"); e != nil {
			said := words(at(e, "message"))
			if said == "" {
				said = words(e)
			}
			return true, why(said)
		}
		return c.hear(v, &got, hooks)
	})
	got.Text = strings.TrimSpace(got.Text)
	if t != nil && !got.whole {
		return got, stopped(t)
	}
	if got.Text == "" {
		return got, &Trouble{Down, "the answer was empty"}
	}
	return got, nil
}

// OpenAI speaks the format OpenAI made and most others took over: hosted ones, and models on one's own computer.
func OpenAI() Driver {
	return remote{
		path: "/chat/completions",
		head: func(h http.Header, key string) {
			if key != "" {
				h.Set("Authorization", "Bearer "+key)
			}
		},
		body: func(s Spec, job Job) any {
			messages := []any{map[string]any{"role": "system", "content": instruction(job)}}
			for _, p := range job.Past {
				messages = append(messages, map[string]any{"role": "user", "content": p.Text}, map[string]any{"role": "assistant", "content": p.Answer})
			}
			var content any = job.Text
			if len(job.Images) > 0 {
				parts := []any{}
				for _, i := range job.Images {
					parts = append(parts, map[string]any{"type": "image_url", "image_url": map[string]any{"url": "data:" + i.Type + ";base64," + i.Data}})
				}
				content = append(parts, map[string]any{"type": "text", "text": job.Text})
			}
			out := map[string]any{"model": job.Model, "stream": true, "messages": append(messages, map[string]any{"role": "user", "content": content})}
			if s.Count {
				out["stream_options"] = map[string]any{"include_usage": true}
			}
			return out
		},
		hear: func(v any, got *Result, hooks Hooks) (bool, *Trouble) {
			if m := words(at(v, "model")); m != "" {
				got.Model = m
			}
			if n := number(v, "usage.prompt_tokens"); n > 0 {
				got.Used = Tokens{In: n, Out: number(v, "usage.completion_tokens"), Cached: number(v, "usage.prompt_tokens_details.cached_tokens")}
			}
			if w, ok := at(v, "choices.0.delta.content").(string); ok && w != "" {
				got.Text += w
				hooks.Said(w)
			}
			switch words(at(v, "choices.0.finish_reason")) {
			case "":
				return false, nil
			case "length":
				return true, &Trouble{Down, "the answer was cut off: it was longer than this model can write"}
			case "content_filter":
				return true, &Trouble{Down, "the company of this model blocked the answer"}
			}
			// The count comes after the last word.
			got.whole = true
			return false, nil
		},
	}
}

// Anthropic speaks the format of Anthropic's own API.
func Anthropic() Driver {
	return remote{
		path: "/messages",
		head: func(h http.Header, key string) {
			h.Set("anthropic-version", "2023-06-01")
			if key != "" {
				h.Set("x-api-key", key)
			}
		},
		body: func(s Spec, job Job) any {
			messages := []any{}
			for _, p := range job.Past {
				messages = append(messages, map[string]any{"role": "user", "content": p.Text}, map[string]any{"role": "assistant", "content": p.Answer})
			}
			parts := []any{}
			for _, i := range job.Images {
				parts = append(parts, map[string]any{"type": "image", "source": map[string]any{"type": "base64", "media_type": i.Type, "data": i.Data}})
			}
			parts = append(parts, map[string]any{"type": "text", "text": job.Text})
			most := s.Most
			if most == 0 {
				most = 16_000
			}
			return map[string]any{"model": job.Model, "stream": true, "max_tokens": most, "system": instruction(job), "messages": append(messages, map[string]any{"role": "user", "content": parts})}
		},
		hear: func(v any, got *Result, hooks Hooks) (bool, *Trouble) {
			switch words(at(v, "type")) {
			case "message_start":
				if m := words(at(v, "message.model")); m != "" {
					got.Model = m
				}
				got.Used.In = number(v, "message.usage.input_tokens+message.usage.cache_creation_input_tokens+message.usage.cache_read_input_tokens")
				got.Used.Cached = number(v, "message.usage.cache_read_input_tokens")
			case "content_block_delta":
				if w, ok := at(v, "delta.text").(string); ok {
					got.Text += w
					hooks.Said(w)
				}
			case "message_delta":
				got.Used.Out = number(v, "usage.output_tokens")
				switch words(at(v, "delta.stop_reason")) {
				case "max_tokens":
					return true, &Trouble{Down, "the answer was cut off: it was longer than the requested limit"}
				case "refusal":
					return true, &Trouble{Down, "the model refused to answer this"}
				}
			case "message_stop":
				return true, nil
			}
			return false, nil
		},
	}
}
