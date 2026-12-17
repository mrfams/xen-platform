package httpapi

import (
	"net/http"

	"flow/api/internal/hr"
	"flow/api/internal/httpx"
)

// hrDevelopment registers Phase 4 routes: scorecards, references,
// offers, review workflow, skills and training rules.
//
// Reads need viewer+. Writes need manager+. Offer approval, calibration
// and closing are maker-checker in the service; the agent is blocked
// there too. Cycle close and course rules need admin.
func (s *Server) hrDevelopment(mux *http.ServeMux) {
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

	// ---------- scorecards and references ----------
	mux.HandleFunc("POST /v1/candidates/{id}/scorecards", func(w http.ResponseWriter, r *http.Request) {
		if !manager(w, r) {
			return
		}
		var in hr.ScorecardInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.AddScorecard(r.Context(), r.PathValue("id"), in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("GET /v1/candidates/{id}/summary", func(w http.ResponseWriter, r *http.Request) {
		if !read(w, r) {
			return
		}
		out, err := s.HR.CandidateSummary(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	mux.HandleFunc("POST /v1/candidates/{id}/references", func(w http.ResponseWriter, r *http.Request) {
		if !manager(w, r) {
			return
		}
		var in hr.ReferenceInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.HR.AddReference(r.Context(), r.PathValue("id"), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})

	// ---------- offers ----------
	mux.HandleFunc("POST /v1/offers", func(w http.ResponseWriter, r *http.Request) {
		if !manager(w, r) {
			return
		}
		var in hr.OfferInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.HR.CreateOffer(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, out)
	})

	mux.HandleFunc("GET /v1/offers", func(w http.ResponseWriter, r *http.Request) {
		if !read(w, r) {
			return
		}
		out, err := s.HR.ListOffers(r.Context(), r.URL.Query().Get("candidate_id"), r.URL.Query().Get("status"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	mux.HandleFunc("GET /v1/offers/{id}", func(w http.ResponseWriter, r *http.Request) {
		if !read(w, r) {
			return
		}
		out, err := s.HR.GetOffer(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	mux.HandleFunc("POST /v1/offers/{id}/decide", func(w http.ResponseWriter, r *http.Request) {
		if !manager(w, r) {
			return
		}
		var in struct {
			Action string `json:"action"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.DecideOffer(r.Context(), r.PathValue("id"), in.Action); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("POST /v1/offers/{id}/send", func(w http.ResponseWriter, r *http.Request) {
		if !manager(w, r) {
			return
		}
		if err := s.HR.SendOffer(r.Context(), r.PathValue("id")); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "sent"})
	})

	mux.HandleFunc("POST /v1/offers/{id}/candidate-decision", func(w http.ResponseWriter, r *http.Request) {
		if !manager(w, r) {
			return
		}
		var in struct {
			Accept bool   `json:"accept"`
			Note   string `json:"note"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.DecideCandidateOffer(r.Context(), r.PathValue("id"), in.Accept, in.Note); err != nil {
			httpx.WriteError(w, err)
			return
		}
		status := "declined"
		if in.Accept {
			status = "accepted"
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": status})
	})

	mux.HandleFunc("POST /v1/offers/{id}/hire", func(w http.ResponseWriter, r *http.Request) {
		if !manager(w, r) {
			return
		}
		var in struct {
			LegalEntityID string `json:"legal_entity_id"`
		}
		_ = httpx.DecodeJSON(r, &in)
		out, err := s.HR.HireFromOffer(r.Context(), r.PathValue("id"), in.LegalEntityID)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, out)
	})

	// ---------- performance ----------
	mux.HandleFunc("POST /v1/performance-criteria", func(w http.ResponseWriter, r *http.Request) {
		if !admin(w, r) {
			return
		}
		var in hr.CriterionInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.UpsertCriterion(r.Context(), in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("GET /v1/performance-criteria", func(w http.ResponseWriter, r *http.Request) {
		if !read(w, r) {
			return
		}
		out, err := s.HR.ListCriteria(r.Context(), r.URL.Query().Get("cycle_id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	mux.HandleFunc("POST /v1/performance-reviews/form", func(w http.ResponseWriter, r *http.Request) {
		var in hr.ReviewInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.HR.SetReviewForm(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"id": id})
	})

	mux.HandleFunc("POST /v1/performance-reviews/{id}/decide", func(w http.ResponseWriter, r *http.Request) {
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
		if err := s.HR.DecideReviewForm(r.Context(), r.PathValue("id"), in.Action, in.Note); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("POST /v1/performance-cycles/{id}/close", func(w http.ResponseWriter, r *http.Request) {
		if !admin(w, r) {
			return
		}
		if err := s.HR.ClosePerformanceCycle(r.Context(), r.PathValue("id")); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "closed"})
	})

	// ---------- skills ----------
	mux.HandleFunc("POST /v1/employee-skills", func(w http.ResponseWriter, r *http.Request) {
		if !manager(w, r) {
			return
		}
		var in hr.SkillInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.UpsertSkill(r.Context(), in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("GET /v1/employee-skills", func(w http.ResponseWriter, r *http.Request) {
		if !read(w, r) {
			return
		}
		out, err := s.HR.ListSkills(r.Context(), r.URL.Query().Get("employee_id"), r.URL.Query().Get("kind"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	mux.HandleFunc("GET /v1/employee-skills/expiring", func(w http.ResponseWriter, r *http.Request) {
		if !read(w, r) {
			return
		}
		days := 90
		if v := r.URL.Query().Get("days"); v != "" {
			n := 0
			for _, ch := range v {
				if ch < '0' || ch > '9' {
					break
				}
				n = n*10 + int(ch-'0')
			}
			if n > 0 {
				days = n
			}
		}
		out, err := s.HR.ExpiringSkills(r.Context(), days)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	// ---------- training rules ----------
	mux.HandleFunc("POST /v1/course-requirements", func(w http.ResponseWriter, r *http.Request) {
		if !admin(w, r) {
			return
		}
		var in hr.CourseRequirementInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.UpsertCourseRequirement(r.Context(), in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("GET /v1/course-requirements", func(w http.ResponseWriter, r *http.Request) {
		if !read(w, r) {
			return
		}
		out, err := s.HR.ListCourseRequirements(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	mux.HandleFunc("POST /v1/training/apply", func(w http.ResponseWriter, r *http.Request) {
		if !manager(w, r) {
			return
		}
		var in struct {
			EmployeeID string `json:"employee_id"`
			AnchorDate string `json:"anchor_date"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		n, err := s.HR.ApplyCourseRequirements(r.Context(), in.EmployeeID, in.AnchorDate)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]any{"status": "ok", "enrolments": n})
	})

	mux.HandleFunc("POST /v1/training/enrol-required", func(w http.ResponseWriter, r *http.Request) {
		if !manager(w, r) {
			return
		}
		var in struct {
			CourseID   string `json:"course_id"`
			EmployeeID string `json:"employee_id"`
			DueOn      string `json:"due_on"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.EnrolRequiredCourse(r.Context(), in.CourseID, in.EmployeeID, in.DueOn); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("POST /v1/course-enrolments/{id}/start", func(w http.ResponseWriter, r *http.Request) {
		if !manager(w, r) {
			return
		}
		if err := s.HR.StartCourse(r.Context(), r.PathValue("id")); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "in_progress"})
	})
}
