package httpapi

import (
	"net/http"

	"flow/api/internal/httpx"
)

// hrReads registers the HR read routes that were missing: many records
// could be created but never listed, so the screens had nothing to show.
//
// Every route needs viewer or more. The company is taken from the login
// token, never from the request, so one company cannot read another.
func (s *Server) hrReads(mux *http.ServeMux) {
	read := func(w http.ResponseWriter, r *http.Request) bool {
		if err := httpx.RequireRole(r.Context(), "viewer"); err != nil {
			httpx.WriteError(w, err)
			return false
		}
		return true
	}
	q := func(r *http.Request, key string) string { return r.URL.Query().Get(key) }

	// One call for the whole person screen.
	mux.HandleFunc("GET /v1/employees/{id}/profile", func(w http.ResponseWriter, r *http.Request) {
		if !read(w, r) {
			return
		}
		out, err := s.HR.Profile(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	mux.HandleFunc("GET /v1/employments", func(w http.ResponseWriter, r *http.Request) {
		if !read(w, r) {
			return
		}
		out, err := s.HR.ListEmployments(r.Context(), q(r, "employee_id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	// ---------- recruitment ----------
	mux.HandleFunc("GET /v1/jobs", func(w http.ResponseWriter, r *http.Request) {
		if !read(w, r) {
			return
		}
		out, err := s.HR.ListJobs(r.Context(), q(r, "status"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/candidates", func(w http.ResponseWriter, r *http.Request) {
		if !read(w, r) {
			return
		}
		out, err := s.HR.ListCandidates(r.Context(), q(r, "job_id"), q(r, "stage"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/interviews", func(w http.ResponseWriter, r *http.Request) {
		if !read(w, r) {
			return
		}
		out, err := s.HR.ListInterviews(r.Context(), q(r, "candidate_id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	// ---------- performance ----------
	mux.HandleFunc("GET /v1/performance-cycles", func(w http.ResponseWriter, r *http.Request) {
		if !read(w, r) {
			return
		}
		out, err := s.HR.ListPerformanceCycles(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/performance-reviews", func(w http.ResponseWriter, r *http.Request) {
		if !read(w, r) {
			return
		}
		out, err := s.HR.ListReviews(r.Context(), q(r, "cycle_id"), q(r, "employee_id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/goals", func(w http.ResponseWriter, r *http.Request) {
		if !read(w, r) {
			return
		}
		out, err := s.HR.ListGoals(r.Context(), q(r, "employee_id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	// ---------- pay fairness ----------
	mux.HandleFunc("GET /v1/salary-bands", func(w http.ResponseWriter, r *http.Request) {
		if !read(w, r) {
			return
		}
		out, err := s.HR.ListSalaryBands(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/raise-proposals", func(w http.ResponseWriter, r *http.Request) {
		if !read(w, r) {
			return
		}
		out, err := s.HR.ListRaiseProposals(r.Context(), q(r, "status"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	// ---------- policy, learning, surveys ----------
	mux.HandleFunc("GET /v1/policies", func(w http.ResponseWriter, r *http.Request) {
		if !read(w, r) {
			return
		}
		out, err := s.HR.ListPolicies(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/courses", func(w http.ResponseWriter, r *http.Request) {
		if !read(w, r) {
			return
		}
		out, err := s.HR.ListCourses(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/course-enrolments", func(w http.ResponseWriter, r *http.Request) {
		if !read(w, r) {
			return
		}
		out, err := s.HR.ListEnrolments(r.Context(), q(r, "course_id"), q(r, "employee_id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/surveys", func(w http.ResponseWriter, r *http.Request) {
		if !read(w, r) {
			return
		}
		out, err := s.HR.ListSurveys(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	// ---------- workflows and planning ----------
	mux.HandleFunc("GET /v1/workflows", func(w http.ResponseWriter, r *http.Request) {
		if !read(w, r) {
			return
		}
		out, err := s.HR.ListWorkflows(r.Context(), q(r, "entity_type"), q(r, "state"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/headcount-plans", func(w http.ResponseWriter, r *http.Request) {
		if !read(w, r) {
			return
		}
		out, err := s.HR.ListHeadcountPlans(r.Context(), q(r, "period_month"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	// ---------- org and permits ----------
	mux.HandleFunc("GET /v1/org/assignments", func(w http.ResponseWriter, r *http.Request) {
		if !read(w, r) {
			return
		}
		out, err := s.HR.ListAssignments(r.Context(), q(r, "employee_id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/permits", func(w http.ResponseWriter, r *http.Request) {
		if !read(w, r) {
			return
		}
		out, err := s.HR.ListPermits(r.Context(), q(r, "employee_id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
}
