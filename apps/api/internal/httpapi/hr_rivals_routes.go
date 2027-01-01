package httpapi

import (
	"net/http"

	"flow/api/internal/hr"
	"flow/api/internal/httpx"
)

// hrRivals registers the rival-parity HR routes from migration 0037:
// shift swaps/pickups, talent pools, referrals, recognition,
// engagement surveys with eNPS, goal cascade, and clock stamps.
//
// Flat paths match the other HR routes. The agent catalog generator
// matches these into People (reads are safe; decides are blocked in
// the service for the agent). Case and sensitive-read paths stay out
// of the catalog by their regexes, unchanged.
func (s *Server) hrRivals(mux *http.ServeMux) {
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
	member := func(w http.ResponseWriter, r *http.Request) bool {
		if err := httpx.RequireRole(r.Context(), "member"); err != nil {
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

	// ---------- shift requests ----------

	mux.HandleFunc("POST /v1/shift-requests", func(w http.ResponseWriter, r *http.Request) {
		if !manager(w, r) {
			return
		}
		var in hr.ShiftRequestInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.HR.CreateShiftRequest(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})

	mux.HandleFunc("GET /v1/shift-requests", func(w http.ResponseWriter, r *http.Request) {
		if !read(w, r) {
			return
		}
		out, err := s.HR.ListShiftRequests(r.Context(), r.URL.Query().Get("status"), r.URL.Query().Get("kind"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	mux.HandleFunc("POST /v1/shift-requests/{id}/decide", func(w http.ResponseWriter, r *http.Request) {
		if !manager(w, r) {
			return
		}
		var in struct {
			Action string `json:"action"`
			Note   string `json:"note"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.DecideShiftRequest(r.Context(), r.PathValue("id"), in.Action, in.Note); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})

	// ---------- talent pools ----------

	mux.HandleFunc("POST /v1/talent-pools", func(w http.ResponseWriter, r *http.Request) {
		if !manager(w, r) {
			return
		}
		var in hr.TalentPoolInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.HR.CreateTalentPool(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})

	mux.HandleFunc("GET /v1/talent-pools", func(w http.ResponseWriter, r *http.Request) {
		if !read(w, r) {
			return
		}
		out, err := s.HR.ListTalentPools(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	mux.HandleFunc("POST /v1/talent-pools/{id}/members", func(w http.ResponseWriter, r *http.Request) {
		if !manager(w, r) {
			return
		}
		var in struct {
			CandidateID string `json:"candidate_id"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.AddToTalentPool(r.Context(), r.PathValue("id"), in.CandidateID); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("GET /v1/talent-pool-members", func(w http.ResponseWriter, r *http.Request) {
		if !read(w, r) {
			return
		}
		out, err := s.HR.ListTalentPoolMembers(r.Context(), r.URL.Query().Get("pool_id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	// ---------- referrals ----------

	mux.HandleFunc("POST /v1/employee-referrals", func(w http.ResponseWriter, r *http.Request) {
		if !member(w, r) {
			return
		}
		var in hr.ReferralInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.HR.CreateReferral(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})

	mux.HandleFunc("GET /v1/employee-referrals", func(w http.ResponseWriter, r *http.Request) {
		if !read(w, r) {
			return
		}
		out, err := s.HR.ListReferrals(r.Context(), r.URL.Query().Get("status"), r.URL.Query().Get("referrer_id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	mux.HandleFunc("POST /v1/employee-referrals/{id}/status", func(w http.ResponseWriter, r *http.Request) {
		if !manager(w, r) {
			return
		}
		var in struct {
			Status string `json:"status"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.SetReferralStatus(r.Context(), r.PathValue("id"), in.Status); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})

	// ---------- recognition ----------

	mux.HandleFunc("POST /v1/recognitions", func(w http.ResponseWriter, r *http.Request) {
		if !member(w, r) {
			return
		}
		var in struct {
			ToEmployee string `json:"to_employee"`
			Message    string `json:"message"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.HR.CreateRecognition(r.Context(), in.ToEmployee, in.Message)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})

	mux.HandleFunc("GET /v1/recognitions", func(w http.ResponseWriter, r *http.Request) {
		if !read(w, r) {
			return
		}
		out, err := s.HR.ListRecognitions(r.Context(), r.URL.Query().Get("employee_id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	// ---------- engagement surveys ----------

	mux.HandleFunc("GET /v1/engagement-surveys", func(w http.ResponseWriter, r *http.Request) {
		if !manager(w, r) {
			return
		}
		out, err := s.HR.ListEngagementSurveys(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	mux.HandleFunc("POST /v1/engagement-surveys", func(w http.ResponseWriter, r *http.Request) {
		if !admin(w, r) {
			return
		}
		var in hr.SurveyInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.HR.CreateSurveyFull(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})

	mux.HandleFunc("POST /v1/engagement-surveys/{id}/respond", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Answer string `json:"answer"`
			Score  *int   `json:"score"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.RespondSurveyFull(r.Context(), r.PathValue("id"), in.Answer, in.Score); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("GET /v1/engagement-surveys/{id}/report", func(w http.ResponseWriter, r *http.Request) {
		if !manager(w, r) {
			return
		}
		out, err := s.HR.EngagementReport(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	// ---------- goals: cascade + progress ----------

	mux.HandleFunc("POST /v1/goals/full", func(w http.ResponseWriter, r *http.Request) {
		if !manager(w, r) {
			return
		}
		var in hr.GoalInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.HR.CreateGoalFull(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})

	mux.HandleFunc("GET /v1/goals/full", func(w http.ResponseWriter, r *http.Request) {
		if !read(w, r) {
			return
		}
		out, err := s.HR.ListGoalsFull(r.Context(), r.URL.Query().Get("employee_id"), r.URL.Query().Get("kind"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	mux.HandleFunc("POST /v1/goals/{id}/progress", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ProgressHundredths int64 `json:"progress_hundredths"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.UpdateGoalProgress(r.Context(), r.PathValue("id"), in.ProgressHundredths); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})

	// ---------- stamped clock reads ----------

	mux.HandleFunc("GET /v1/clock/punches-stamped", func(w http.ResponseWriter, r *http.Request) {
		if !read(w, r) {
			return
		}
		out, err := s.HR.ListPunchesStamped(r.Context(), r.URL.Query().Get("employee_id"), r.URL.Query().Get("from"), r.URL.Query().Get("to"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
}
