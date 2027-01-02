package httpapi

import (
	"net/http"

	"xeem/api/internal/httpx"
)

func (s *Server) agents(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/agents/today", func(w http.ResponseWriter, r *http.Request) {
		findings, err := s.App.AgentToday(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]any{"items": findings})
	})

	mux.HandleFunc("GET /v1/agents/recurring-jobs", func(w http.ResponseWriter, r *http.Request) {
		rows, err := s.App.ListRecurringJobs(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]any{"items": rows})
	})

	mux.HandleFunc("POST /v1/agents/recurring-jobs", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Name     string `json:"name"`
			Goal     string `json:"goal"`
			Schedule string `json:"schedule"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		j, err := s.App.CreateRecurringJob(r.Context(), in.Name, in.Goal, in.Schedule)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, j)
	})

	mux.HandleFunc("PATCH /v1/agents/recurring-jobs/{id}", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Enabled *bool `json:"enabled"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if in.Enabled != nil {
			if err := s.App.SetRecurringJobEnabled(r.Context(), r.PathValue("id"), *in.Enabled); err != nil {
				httpx.WriteError(w, err)
				return
			}
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("DELETE /v1/agents/recurring-jobs/{id}", func(w http.ResponseWriter, r *http.Request) {
		if err := s.App.DeleteRecurringJob(r.Context(), r.PathValue("id")); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "deleted"})
	})

	mux.HandleFunc("POST /v1/agents/recurring-jobs/{id}/run", func(w http.ResponseWriter, r *http.Request) {
		// Mark as due immediately so the background runner picks it up.
		if err := s.App.MarkRecurringJobDue(r.Context(), r.PathValue("id")); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "queued"})
	})
}
