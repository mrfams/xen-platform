package httpapi

import (
	"net/http"

	"xeem/api/internal/hr"
	"xeem/api/internal/httpx"
)

// hrCases registers Phase 5 routes: sensitive HR cases.
//
// The service layer checks the hr_case permission and blocks the
// agent. These routes only need a signed-in user; the service decides
// what the person may see. Every read is logged in the service.
func (s *Server) hrCases(mux *http.ServeMux) {
	signedIn := func(w http.ResponseWriter, r *http.Request) bool {
		if err := httpx.RequireRole(r.Context(), "viewer"); err != nil {
			httpx.WriteError(w, err)
			return false
		}
		return true
	}

	mux.HandleFunc("POST /v1/hr-cases", func(w http.ResponseWriter, r *http.Request) {
		if !signedIn(w, r) {
			return
		}
		var in hr.CaseInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.HR.CreateCase(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})

	mux.HandleFunc("GET /v1/hr-cases", func(w http.ResponseWriter, r *http.Request) {
		if !signedIn(w, r) {
			return
		}
		out, err := s.HR.ListCases(r.Context(), r.URL.Query().Get("employee_id"), r.URL.Query().Get("status"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	mux.HandleFunc("GET /v1/hr-cases/{id}", func(w http.ResponseWriter, r *http.Request) {
		if !signedIn(w, r) {
			return
		}
		out, err := s.HR.GetCase(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	mux.HandleFunc("POST /v1/hr-cases/{id}/events", func(w http.ResponseWriter, r *http.Request) {
		if !signedIn(w, r) {
			return
		}
		var in hr.CaseEventInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.AddCaseEvent(r.Context(), r.PathValue("id"), in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("POST /v1/hr-cases/{id}/close", func(w http.ResponseWriter, r *http.Request) {
		if !signedIn(w, r) {
			return
		}
		var in struct {
			Outcome string `json:"outcome"`
			Note    string `json:"note"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.CloseCase(r.Context(), r.PathValue("id"), in.Outcome, in.Note); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("GET /v1/hr-case-access-log", func(w http.ResponseWriter, r *http.Request) {
		if !signedIn(w, r) {
			return
		}
		out, err := s.HR.CaseAccessLog(r.Context(), r.URL.Query().Get("case_id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
}
