package httpapi

import (
	"net/http"

	"xeem/api/internal/httpx"
)

// hrOffboarding registers the exit routes.
//
// Starting or cancelling an exit needs manager+. Closing an exit needs
// admin, because it ends contracts and sets the end date on the person.
func (s *Server) hrOffboarding(mux *http.ServeMux) {
	read := func(w http.ResponseWriter, r *http.Request) bool {
		if err := httpx.RequireRole(r.Context(), "viewer"); err != nil {
			httpx.WriteError(w, err)
			return false
		}
		return true
	}
	manager := func(w http.ResponseWriter, r *http.Request) bool {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return false
		}
		return true
	}
	admin := func(w http.ResponseWriter, r *http.Request) bool {
		if err := httpx.RequireRole(r.Context(), "admin"); err != nil {
			httpx.WriteError(w, err)
			return false
		}
		return true
	}

	mux.HandleFunc("POST /v1/offboarding", func(w http.ResponseWriter, r *http.Request) {
		if !manager(w, r) {
			return
		}
		var in struct {
			EmployeeID     string `json:"employee_id"`
			LastWorkingDay string `json:"last_working_day"`
			Reason         string `json:"reason"`
			Note           string `json:"note"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.HR.StartOffboarding(r.Context(), in.EmployeeID, in.LastWorkingDay, in.Reason, in.Note)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, out)
	})

	mux.HandleFunc("GET /v1/offboarding", func(w http.ResponseWriter, r *http.Request) {
		if !read(w, r) {
			return
		}
		out, err := s.HR.ListOffboarding(r.Context(), r.URL.Query().Get("employee_id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	mux.HandleFunc("GET /v1/offboarding/{id}", func(w http.ResponseWriter, r *http.Request) {
		if !read(w, r) {
			return
		}
		out, err := s.HR.GetOffboardingCase(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	mux.HandleFunc("POST /v1/offboarding/{id}/complete", func(w http.ResponseWriter, r *http.Request) {
		if !admin(w, r) {
			return
		}
		out, err := s.HR.CompleteOffboarding(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	mux.HandleFunc("POST /v1/offboarding/{id}/cancel", func(w http.ResponseWriter, r *http.Request) {
		if !manager(w, r) {
			return
		}
		var in struct {
			Reason string `json:"reason"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.CancelOffboarding(r.Context(), r.PathValue("id"), in.Reason); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "cancelled"})
	})

	mux.HandleFunc("POST /v1/offboarding-tasks/{id}/done", func(w http.ResponseWriter, r *http.Request) {
		if !manager(w, r) {
			return
		}
		var in struct {
			Note string `json:"note"`
		}
		_ = httpx.DecodeJSON(r, &in)
		if err := s.HR.CompleteOffboardTask(r.Context(), r.PathValue("id"), in.Note); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "done"})
	})

	mux.HandleFunc("POST /v1/offboarding-tasks/{id}/waive", func(w http.ResponseWriter, r *http.Request) {
		if !admin(w, r) {
			return
		}
		var in struct {
			Reason string `json:"reason"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.WaiveOffboardTask(r.Context(), r.PathValue("id"), in.Reason); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "waived"})
	})

	mux.HandleFunc("GET /v1/employees/{id}/certificate", func(w http.ResponseWriter, r *http.Request) {
		if !read(w, r) {
			return
		}
		text, err := s.HR.CertificateOfService(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"text": text})
	})
}
