package httpapi

import (
	"net/http"

	"xeem/api/internal/hr"
	"xeem/api/internal/httpx"
)

// hrTimesheets registers the timesheet routes.
//
// Reads need viewer+. Build, correct and submit need manager+. Approve
// needs manager+ and the service refuses the submitter. Reopen and lock
// need admin.
func (s *Server) hrTimesheets(mux *http.ServeMux) {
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

	// ---------- rules ----------
	mux.HandleFunc("GET /v1/time-rules", func(w http.ResponseWriter, r *http.Request) {
		if !read(w, r) {
			return
		}
		out, err := s.HR.ListTimeRules(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/time-rules", func(w http.ResponseWriter, r *http.Request) {
		if !admin(w, r) {
			return
		}
		var in hr.TimeRule
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.UpsertTimeRule(r.Context(), in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})

	// ---------- timesheets ----------
	mux.HandleFunc("POST /v1/timesheets/build", func(w http.ResponseWriter, r *http.Request) {
		if !manager(w, r) {
			return
		}
		var in struct {
			EmployeeID  string `json:"employee_id"`
			PeriodStart string `json:"period_start"`
			PeriodEnd   string `json:"period_end"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.HR.BuildTimesheet(r.Context(), in.EmployeeID, in.PeriodStart, in.PeriodEnd)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	mux.HandleFunc("GET /v1/timesheets", func(w http.ResponseWriter, r *http.Request) {
		if !read(w, r) {
			return
		}
		out, err := s.HR.ListTimesheets(r.Context(), r.URL.Query().Get("employee_id"), r.URL.Query().Get("status"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	mux.HandleFunc("GET /v1/timesheets/{id}", func(w http.ResponseWriter, r *http.Request) {
		if !read(w, r) {
			return
		}
		out, err := s.HR.GetTimesheet(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	mux.HandleFunc("POST /v1/timesheets/{id}/lines", func(w http.ResponseWriter, r *http.Request) {
		if !manager(w, r) {
			return
		}
		var in struct {
			WorkDate        string `json:"work_date"`
			Kind            string `json:"kind"`
			HoursHundredths int    `json:"hours_hundredths"`
			Note            string `json:"note"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.SetLine(r.Context(), r.PathValue("id"), in.WorkDate, in.Kind, in.HoursHundredths, in.Note); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("DELETE /v1/timesheet-lines/{id}", func(w http.ResponseWriter, r *http.Request) {
		if !manager(w, r) {
			return
		}
		if err := s.HR.DeleteLine(r.Context(), r.PathValue("id")); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("POST /v1/timesheets/{id}/submit", func(w http.ResponseWriter, r *http.Request) {
		if !manager(w, r) {
			return
		}
		if err := s.HR.SubmitTimesheet(r.Context(), r.PathValue("id")); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "submitted"})
	})

	mux.HandleFunc("POST /v1/timesheets/{id}/approve", func(w http.ResponseWriter, r *http.Request) {
		if !manager(w, r) {
			return
		}
		out, err := s.HR.ApproveTimesheet(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	mux.HandleFunc("POST /v1/timesheets/{id}/reject", func(w http.ResponseWriter, r *http.Request) {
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
		if err := s.HR.RejectTimesheet(r.Context(), r.PathValue("id"), in.Reason); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "rejected"})
	})

	mux.HandleFunc("POST /v1/timesheets/{id}/lock", func(w http.ResponseWriter, r *http.Request) {
		if !admin(w, r) {
			return
		}
		var in struct {
			PayRunID string `json:"pay_run_id"`
		}
		_ = httpx.DecodeJSON(r, &in)
		if err := s.HR.LockTimesheet(r.Context(), r.PathValue("id"), in.PayRunID); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "locked"})
	})

	mux.HandleFunc("POST /v1/timesheets/{id}/reopen", func(w http.ResponseWriter, r *http.Request) {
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
		if err := s.HR.ReopenTimesheet(r.Context(), r.PathValue("id"), in.Reason); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "draft"})
	})
}
