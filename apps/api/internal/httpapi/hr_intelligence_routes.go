package httpapi

import (
	"net/http"
	"strconv"

	"xeem/api/internal/hr"
	"xeem/api/internal/httpx"
)

// hrIntelligence registers Phase 6 routes: policy versions, country
// rules, custom records, HR reports, monitors and agent actions.
//
// The service layer checks roles and blocks the agent from publishes,
// signatures, decisions and monitor runs. The agent catalog is
// generated from these routes, so agent HR actions appear there with
// the same guards behind them.
func (s *Server) hrIntelligence(mux *http.ServeMux) {
	signedIn := func(w http.ResponseWriter, r *http.Request) bool {
		if err := httpx.RequireRole(r.Context(), "viewer"); err != nil {
			httpx.WriteError(w, err)
			return false
		}
		return true
	}
	// Policy versions.
	mux.HandleFunc("POST /v1/policies/{id}/versions", func(w http.ResponseWriter, r *http.Request) {
		var in hr.PolicyVersionInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.HR.CreatePolicyVersion(r.Context(), r.PathValue("id"), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		hhtpxOK(w, 201, map[string]string{"id": id})
	})
	mux.HandleFunc("GET /v1/policies/{id}/versions", func(w http.ResponseWriter, r *http.Request) {
		if !signedIn(w, r) {
			return
		}
		out, err := s.HR.ListPolicyVersions(r.Context(), r.PathValue("id"))
		if err != nil {
			hhtpxWriteErr(w, err)
			return
		}
		hhtpxOK(w, 200, out)
	})
	mux.HandleFunc("POST /v1/policies/{id}/versions/{vid}/publish", func(w http.ResponseWriter, r *http.Request) {
		if err := s.HR.PublishPolicyVersion(r.Context(), r.PathValue("vid")); err != nil {
			hhtpxWriteErr(w, err)
			return
		}
		hhtpxOK(w, 200, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /v1/policies/{id}/versions/{vid}/acknowledge", func(w http.ResponseWriter, r *http.Request) {
		if err := s.HR.AcknowledgePolicyVersion(r.Context(), r.PathValue("vid")); err != nil {
			hhtpxWriteErr(w, err)
			return
		}
		hhtpxOK(w, 200, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /v1/policies/{id}/applicable", func(w http.ResponseWriter, r *http.Request) {
		if !signedIn(w, r) {
			return
		}
		out, err := s.HR.ApplicablePolicy(r.Context(), r.PathValue("id"), r.URL.Query().Get("employee_id"))
		if err != nil {
			hhtpxWriteErr(w, err)
			return
		}
		hhtpxOK(w, 200, out)
	})
	// Country rules.
	mux.HandleFunc("POST /v1/hr-country-rules", func(w http.ResponseWriter, r *http.Request) {
		var in hr.CountryRuleInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			hhtpxWriteErr(w, err)
			return
		}
		id, err := s.HR.CreateCountryRule(r.Context(), in)
		if err != nil {
			hhtpxWriteErr(w, err)
			return
		}
		hhtpxOK(w, 201, map[string]string{"id": id, "status": "draft"})
	})
	mux.HandleFunc("GET /v1/hr-country-rules", func(w http.ResponseWriter, r *http.Request) {
		if !signedIn(w, r) {
			return
		}
		out, err := s.HR.ListCountryRules(r.Context(),
			r.URL.Query().Get("country"), r.URL.Query().Get("topic"))
		if err != nil {
			hhtpxWriteErr(w, err)
			return
		}
		hhtpxOK(w, 200, out)
	})
	mux.HandleFunc("GET /v1/hr-country-rules/applicable", func(w http.ResponseWriter, r *http.Request) {
		if !signedIn(w, r) {
			return
		}
		out, err := s.HR.ApplicableCountryRule(r.Context(),
			r.URL.Query().Get("country"), r.URL.Query().Get("topic"))
		if err != nil {
			hhtpxWriteErr(w, err)
			return
		}
		hhtpxOK(w, 200, out)
	})
	mux.HandleFunc("POST /v1/hr-country-rules/{id}/sign", func(w http.ResponseWriter, r *http.Request) {
		if err := s.HR.SignCountryRule(r.Context(), r.PathValue("id")); err != nil {
			hhtpxWriteErr(w, err)
			return
		}
		hhtpxOK(w, 200, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /v1/hr-country-rules/{id}/publish", func(w http.ResponseWriter, r *http.Request) {
		if err := s.HR.PublishCountryRule(r.Context(), r.PathValue("id")); err != nil {
			hhtpxWriteErr(w, err)
			return
		}
		hhtpxOK(w, 200, map[string]string{"status": "ok"})
	})
	// Custom record types and records.
	mux.HandleFunc("POST /v1/hr-custom-record-types", func(w http.ResponseWriter, r *http.Request) {
		var in hr.CustomTypeInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			hhtpxWriteErr(w, err)
			return
		}
		id, err := s.HR.CreateCustomType(r.Context(), in)
		if err != nil {
			hhtpxWriteErr(w, err)
			return
		}
		hhtpxOK(w, 201, map[string]string{"id": id})
	})
	mux.HandleFunc("GET /v1/hr-custom-record-types", func(w http.ResponseWriter, r *http.Request) {
		if !signedIn(w, r) {
			return
		}
		out, err := s.HR.ListCustomTypes(r.Context())
		if err != nil {
			hhtpxWriteErr(w, err)
			return
		}
		hhtpxOK(w, 200, out)
	})
	mux.HandleFunc("POST /v1/hr-custom-records", func(w http.ResponseWriter, r *http.Request) {
		var in hr.CustomRecordInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			hhtpxWriteErr(w, err)
			return
		}
		id, err := s.HR.CreateCustomRecord(r.Context(), in)
		if err != nil {
			hhtpxWriteErr(w, err)
			return
		}
		hhtpxOK(w, 201, map[string]string{"id": id})
	})
	mux.HandleFunc("GET /v1/hr-custom-records", func(w http.ResponseWriter, r *http.Request) {
		if !signedIn(w, r) {
			return
		}
		out, err := s.HR.ListCustomRecords(r.Context(),
			r.URL.Query().Get("type_code"), r.URL.Query().Get("status"))
		if err != nil {
			hhtpxWriteErr(w, err)
			return
		}
		hhtpxOK(w, 200, out)
	})
	mux.HandleFunc("POST /v1/hr-custom-records/{id}/submit", func(w http.ResponseWriter, r *http.Request) {
		if err := s.HR.SubmitCustomRecord(r.Context(), r.PathValue("id")); err != nil {
			hhtpxWriteErr(w, err)
			return
		}
		hhtpxOK(w, 200, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /v1/hr-custom-records/{id}/decide", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Approve bool   `json:"approve"`
			Note    string `json:"note"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			hhtpxWriteErr(w, err)
			return
		}
		if err := s.HR.DecideCustomRecord(r.Context(), r.PathValue("id"), in.Approve, in.Note); err != nil {
			hhtpxWriteErr(w, err)
			return
		}
		hhtpxOK(w, 200, map[string]string{"status": "ok"})
	})
	// Reports, monitors, agent actions.
	mux.HandleFunc("GET /v1/reports/hr-intelligence", func(w http.ResponseWriter, r *http.Request) {
		if !signedIn(w, r) {
			return
		}
		days, _ := strconv.Atoi(r.URL.Query().Get("within_days"))
		out, err := s.HR.HRIntelligenceReport(r.Context(), r.URL.Query().Get("as_of"), days)
		if err != nil {
			hhtpxWriteErr(w, err)
			return
		}
		hhtpxOK(w, 200, out)
	})
	mux.HandleFunc("POST /v1/hr-monitors/run", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.HR.RunHRMonitors(r.Context())
		if err != nil {
			hhtpxWriteErr(w, err)
			return
		}
		hhtpxOK(w, 200, out)
	})
	mux.HandleFunc("GET /v1/agent/hr/contracts-expiring", func(w http.ResponseWriter, r *http.Request) {
		if !signedIn(w, r) {
			return
		}
		days, _ := strconv.Atoi(r.URL.Query().Get("within_days"))
		out, err := s.HR.AgentContractsExpiring(r.Context(), days)
		if err != nil {
			hhtpxWriteErr(w, err)
			return
		}
		hhtpxOK(w, 200, out)
	})
	mux.HandleFunc("GET /v1/agent/hr/headcount", func(w http.ResponseWriter, r *http.Request) {
		if !signedIn(w, r) {
			return
		}
		out, err := s.HR.AgentHeadcount(r.Context())
		if err != nil {
			hhtpxWriteErr(w, err)
			return
		}
		hhtpxOK(w, 200, out)
	})
	mux.HandleFunc("GET /v1/agent/hr/pipeline", func(w http.ResponseWriter, r *http.Request) {
		if !signedIn(w, r) {
			return
		}
		out, err := s.HR.AgentPipeline(r.Context())
		if err != nil {
			hhtpxWriteErr(w, err)
			return
		}
		hhtpxOK(w, 200, out)
	})
	mux.HandleFunc("GET /v1/agent/hr/policies-due", func(w http.ResponseWriter, r *http.Request) {
		if !signedIn(w, r) {
			return
		}
		out, err := s.HR.AgentPoliciesDue(r.Context())
		if err != nil {
			hhtpxWriteErr(w, err)
			return
		}
		hhtpxOK(w, 200, out)
	})
}

func hhtpxOK(w http.ResponseWriter, code int, v any) { httpx.WriteJSON(w, code, v) }
func hhtpxWriteErr(w http.ResponseWriter, err error) { httpx.WriteError(w, err) }
