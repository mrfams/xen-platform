package httpapi

import (
	"net/http"

	"xeem/api/internal/httpx"
)

// scimTokenRoutes manages SCIM bearer tokens from the signed-in admin UI.
// The raw token is returned once at creation and never listed again.
func (s *Server) scimTokenRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/scim/tokens", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.App.ListSCIMTokens(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/scim/tokens", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Name string `json:"name"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, raw, err := s.App.CreateSCIMToken(r.Context(), in.Name)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id, "token": raw})
	})
	mux.HandleFunc("POST /v1/scim/tokens/{id}/revoke", func(w http.ResponseWriter, r *http.Request) {
		if err := s.App.RevokeSCIMToken(r.Context(), r.PathValue("id")); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "revoked"})
	})
}
