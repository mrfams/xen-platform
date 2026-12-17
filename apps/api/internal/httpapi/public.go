package httpapi

import (
	"net"
	"net/http"
	"net/mail"
	"strings"
	"sync"
	"time"

	"flow/api/internal/httpx"

	"github.com/jackc/pgx/v5"
)

// Small in-memory guard for the public contact form: 5 messages per IP per hour.
// It is enough to stop casual spam; the form also has a honeypot field.
var contactLimit = struct {
	sync.Mutex
	hits map[string][]time.Time
}{hits: map[string][]time.Time{}}

func allowContact(ip string) bool {
	if ip == "" {
		return true
	}
	contactLimit.Lock()
	defer contactLimit.Unlock()
	now := time.Now()
	cut := now.Add(-time.Hour)
	list := contactLimit.hits[ip][:0:0]
	for _, t := range contactLimit.hits[ip] {
		if t.After(cut) {
			list = append(list, t)
		}
	}
	if len(list) >= 5 {
		contactLimit.hits[ip] = list
		return false
	}
	contactLimit.hits[ip] = append(list, now)
	return true
}

func clientIP(r *http.Request) string {
	if x := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); x != "" {
		if i := strings.IndexByte(x, ','); i >= 0 {
			x = x[:i]
		}
		return strings.TrimSpace(x)
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func (s *Server) public(mux *http.ServeMux) {
	mux.HandleFunc("POST /v1/contact", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Name         string `json:"name"`
			Email        string `json:"email"`
			Organisation string `json:"organisation"`
			Topic        string `json:"topic"`
			Message      string `json:"message"`
			Website      string `json:"website"` // honeypot; people never see this field
		}
		r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, httpx.BadRequest("Please fill in the form and try again."))
			return
		}
		name := strings.TrimSpace(in.Name)
		email := strings.TrimSpace(in.Email)
		org := strings.TrimSpace(in.Organisation)
		msg := strings.TrimSpace(in.Message)
		topic := strings.TrimSpace(in.Topic)
		if topic == "" {
			topic = "general"
		}
		switch topic {
		case "general", "sales", "security", "support", "partner":
		default:
			httpx.WriteError(w, httpx.BadRequest("Choose a topic from the list."))
			return
		}
		if name == "" || len(name) > 120 {
			httpx.WriteError(w, httpx.BadRequest("Please add your name."))
			return
		}
		if len(email) > 254 {
			httpx.WriteError(w, httpx.BadRequest("Please check your email address."))
			return
		}
		if addr, err := mail.ParseAddress(email); err != nil || addr.Address != email {
			httpx.WriteError(w, httpx.BadRequest("Please check your email address."))
			return
		}
		if len(org) > 160 {
			httpx.WriteError(w, httpx.BadRequest("Please shorten the organisation name."))
			return
		}
		if len(msg) < 10 {
			httpx.WriteError(w, httpx.BadRequest("Please write a little more so we can help."))
			return
		}
		if len(msg) > 5000 {
			httpx.WriteError(w, httpx.BadRequest("Please keep your message under 5,000 characters."))
			return
		}
		// Honeypot: pretend success, store nothing.
		if strings.TrimSpace(in.Website) != "" {
			httpx.WriteJSON(w, 201, map[string]any{"ok": true})
			return
		}
		if !allowContact(clientIP(r)) {
			httpx.WriteError(w, &httpx.Error{Code: "rate_limited", Message: "Too many messages from this connection. Please try again later.", Status: 429})
			return
		}
		err := s.Store.WithUser(r.Context(), "", func(tx pgx.Tx) error {
			_, err := tx.Exec(r.Context(), `insert into contact_messages (name, email, organisation, topic, message) values ($1,$2,$3,$4,$5)`, name, email, org, topic, msg)
			return err
		})
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]any{"ok": true})
	})
}
