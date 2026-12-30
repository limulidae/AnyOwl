package web

import (
	"net/http"
	"strings"

	"github.com/limulidae/AnyOwl/internal/keep"
	"github.com/limulidae/AnyOwl/internal/line"
	"github.com/limulidae/AnyOwl/internal/phone"
)

// UsePhones lets apps on the person's phone in. Nothing of it runs before the person asks for a code.
func (s *Server) UsePhones(p *phone.Phones) {
	s.phones = p
	p.Arrive = func(w *phone.Waiting) bool {
		return s.addLink(&Link{About: w.About, Account: w.Device, App: w.App, Kind: keep.Phone, Needs: w.Needs, Site: w.Meet, phone: w})
	}
	p.Left = func(id string) { _ = s.cut(id) }
	p.Tend()
}

func (s *Server) phonePage(m *http.ServeMux, mine func(func(http.ResponseWriter, *http.Request)) http.HandlerFunc) {
	m.HandleFunc("POST /ui/phone", mine(func(w http.ResponseWriter, r *http.Request) {
		var in struct{ New bool }
		if read(w, r, 1<<10, &in) != nil || s.phones == nil {
			bad(w, "request")
			return
		}
		a, err := s.phones.Begin(in.New)
		if err != nil {
			bad(w, err.Error())
			return
		}
		give(w, 200, a)
	}))
	m.HandleFunc("DELETE /ui/phone", mine(func(w http.ResponseWriter, _ *http.Request) {
		if s.phones != nil {
			s.phones.End()
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	// What a network needs that lets no direct line through, and where phones find this computer.
	m.HandleFunc("PATCH /ui/phone", mine(func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Meet     *string `json:"meet"`
			Relay    *string `json:"relay"`
			RelayAs  *string `json:"relayAs"`
			Password *string `json:"password"`
		}
		if read(w, r, 4<<10, &in) != nil {
			bad(w, "request")
			return
		}
		n := s.k.Settings()
		if in.Meet != nil {
			if n.Meet = strings.TrimSpace(*in.Meet); n.Meet != "" {
				at, err := phone.Address(n.Meet)
				if err != nil {
					bad(w, err.Error())
					return
				}
				n.Meet = at
			}
		}
		if in.Relay != nil {
			if n.Relay = strings.TrimSpace(*in.Relay); n.Relay != "" {
				if !strings.HasPrefix(n.Relay, "turn:") && !strings.HasPrefix(n.Relay, "turns:") {
					n.Relay = "turn:" + n.Relay
				}
				if phone.CheckRelay(n.Relay) != nil {
					bad(w, "relay_address")
					return
				}
			}
		}
		if in.RelayAs != nil {
			n.RelayAs = line.Line(*in.RelayAs, 200)
		}
		if in.Password != nil && s.k.SetKey(phone.RelayKey, line.Line(*in.Password, 500)) != nil || s.k.Set(n) != nil {
			bad(w, "disk")
			return
		}
		s.d.Changed()
		w.WriteHeader(http.StatusNoContent)
	}))
}

// phoneView is what the page shows of it: whether there are phones at all, the code while one is awaited, and whether the relay has a password.
func (s *Server) phoneView() map[string]any {
	if s.phones == nil {
		return map[string]any{"can": false}
	}
	return map[string]any{"can": s.phones.At() != "", "code": s.phones.Now(), "password": s.k.Key(phone.RelayKey) != "", "usual": phone.Meet}
}
