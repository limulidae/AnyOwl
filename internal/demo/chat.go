package demo

import (
	"encoding/json"
	"io/fs"
	"net"
	"net/http"
	"net/url"

	"github.com/limulidae/AnyOwl/examples"
)

// Chat is a whole small site around the door: one page, one person, everything on this computer. owl is where the person's own
// AnyOwl is; door is where it finds this site.
func (s *Site) Chat(owl, door string) http.Handler {
	const me = Me
	m := http.NewServeMux()
	give := func(w http.ResponseWriter, v any) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(v)
	}
	files, _ := fs.Sub(examples.Files, "chat-site/public")
	m.Handle("GET /", http.FileServerFS(files))
	m.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }) // Asked for before the page is read.
	m.Handle("GET /owl", s)
	m.HandleFunc("GET /api/me", func(w http.ResponseWriter, _ *http.Request) {
		give(w, map[string]any{"linked": s.Linked(me), "status": s.Status(me)})
	})
	m.HandleFunc("POST /api/link", func(w http.ResponseWriter, _ *http.Request) {
		code := s.Code(me)
		give(w, map[string]any{"code": code, "site": door, "open": owl + "/connect#site=" + url.QueryEscape(door) + "&code=" + code})
	})
	m.HandleFunc("POST /api/ask", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ ID, Text, After string }
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in) != nil {
			http.Error(w, "a question is needed", 400)
			return
		}
		q := map[string]any{"id": in.ID, "text": in.Text, "system": "You are a friendly partner in a small chat. Answer briefly.", "remember": true}
		if in.After != "" {
			q["after"] = in.After
		}
		a, err := s.Ask(r.Context(), me, q)
		if err != nil {
			give(w, map[string]any{"type": "error", "message": err.Error()})
			return
		}
		w.Header().Set("Content-Type", "application/x-ndjson")
		out := json.NewEncoder(w)
		for {
			select {
			case e := <-a.Events:
				if out.Encode(e) != nil {
					return
				}
				_ = http.NewResponseController(w).Flush()
				if e["type"] == "done" || e["type"] == "error" {
					return
				}
			case <-r.Context().Done():
				s.Stop(me, a.ID()) // Nobody reads it any more.
				return
			}
		}
	})
	m.HandleFunc("POST /api/stop", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ ID string }
		_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&in)
		s.Stop(me, in.ID)
		w.WriteHeader(http.StatusNoContent)
	})
	// Another site's page cannot ask here in the person's name, nor one that had its own name point here.
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if h, _, _ := net.SplitHostPort(r.Host); h != "localhost" && h != "127.0.0.1" || r.Method != "GET" && r.Header.Get("Sec-Fetch-Site") != "" && r.Header.Get("Sec-Fetch-Site") != "same-origin" {
			http.Error(w, "not from another site", http.StatusForbidden)
			return
		}
		m.ServeHTTP(w, r)
	})
}
