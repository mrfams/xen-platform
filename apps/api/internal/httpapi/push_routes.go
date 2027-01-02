package httpapi

import (
	"net/http"

	"xeem/api/internal/httpx"
	"xeem/api/internal/push"
)

// Device token routes for push notifications. A signed-in person (or the
// Android app they use) registers the phone's FCM token here. Only the
// owner of the token can delete it. The test route sends one push to the
// caller's own devices.
func (s *Server) pushRoutes(mux *http.ServeMux) {
	svc := func() *push.Service {
		if s.Push != nil {
			return s.Push
		}
		return &push.Service{Store: s.Store}
	}
	mux.HandleFunc("POST /v1/me/device-tokens", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "employee"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in struct {
			Token    string `json:"token"`
			Platform string `json:"platform"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := svc().Register(r.Context(), httpx.TenantID(r.Context()), httpx.UserID(r.Context()), in.Token, in.Platform); err != nil {
			httpx.WriteError(w, httpx.BadRequest(err.Error()))
			return
		}
		httpx.WriteJSON(w, 200, map[string]any{"registered": true})
	})
	mux.HandleFunc("DELETE /v1/me/device-tokens/{token}", func(w http.ResponseWriter, r *http.Request) {
		if err := svc().Unregister(r.Context(), httpx.TenantID(r.Context()), httpx.UserID(r.Context()), r.PathValue("token")); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]any{"removed": true})
	})
	mux.HandleFunc("POST /v1/me/device-tokens/test", func(w http.ResponseWriter, r *http.Request) {
		tokens, err := svc().TokensForUser(r.Context(), httpx.TenantID(r.Context()), httpx.UserID(r.Context()))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		if len(tokens) == 0 {
			httpx.WriteError(w, httpx.BadRequest("no device token is registered for this account"))
			return
		}
		sent := 0
		var lastErr error
		for _, t := range tokens {
			if err := svc().Send(r.Context(), t, "Xeem test", "Push notifications work for this device.", map[string]string{"kind": "test"}); err != nil {
				lastErr = err
				continue
			}
			sent++
		}
		if sent == 0 {
			msg := "push was not sent"
			if lastErr != nil {
				msg = lastErr.Error()
			}
			httpx.WriteError(w, httpx.BadRequest(msg))
			return
		}
		httpx.WriteJSON(w, 200, map[string]any{"sent": sent})
	})
}
