package httpapi

import (
	"net/http"
	"strconv"

	"flow/api/internal/httpx"
)

// hrPhase7 registers the Phase 7 sensitive-read log route.
//
// Path chosen so the agent catalog generator never matches it:
// the People regex has no "sensitive-reads" segment and the Setup
// module has no "hr-sensitive" entry. The route also excludes
// itself by service guard (admin role + noAgent), so even a direct
// call by the agent is refused. Service layer does the real checks.
func (s *Server) hrPhase7(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/hr-sensitive-reads", func(w http.ResponseWriter, r *http.Request) {
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		out, err := s.HR.ListSensitiveReads(r.Context(), r.URL.Query().Get("employee_id"), limit)
		if err != nil {
			hhtpxWriteErr(w, err)
			return
		}
		hhtpxOK(w, 200, out)
	})
	_ = httpx.ActorType
}
