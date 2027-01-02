package httpapi

import (
	"net/http"
	"strconv"

	"xeem/api/internal/hr"
	"xeem/api/internal/httpx"
)

// hrFoundation registers the HR foundation routes: contracts, working
// arrangements, employment classifications and effective-dated changes.
//
// Rights: reads need viewer+. Writes need manager+. Deciding a change
// or an amendment needs manager+, and the service records who decided.
func (s *Server) hrFoundation(mux *http.ServeMux) {
	read := func(w http.ResponseWriter, r *http.Request) bool {
		if err := httpx.RequireRole(r.Context(), "viewer"); err != nil {
			httpx.WriteError(w, err)
			return false
		}
		return true
	}
	write := func(w http.ResponseWriter, r *http.Request) bool {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return false
		}
		return true
	}

	// ---------- foundation defaults ----------
	mux.HandleFunc("POST /v1/foundation/defaults", func(w http.ResponseWriter, r *http.Request) {
		if !write(w, r) {
			return
		}
		if err := s.HR.EnsureFoundationDefaults(r.Context()); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})

	// ---------- contract types ----------
	mux.HandleFunc("GET /v1/contract-types", func(w http.ResponseWriter, r *http.Request) {
		if !read(w, r) {
			return
		}
		out, err := s.HR.ListContractTypes(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/contract-types", func(w http.ResponseWriter, r *http.Request) {
		if !write(w, r) {
			return
		}
		var in hr.ContractTypeView
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.UpsertContractType(r.Context(), in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})

	// ---------- contracts ----------
	mux.HandleFunc("GET /v1/contracts", func(w http.ResponseWriter, r *http.Request) {
		if !read(w, r) {
			return
		}
		days, _ := strconv.Atoi(r.URL.Query().Get("expiring_within_days"))
		out, err := s.HR.ListContracts(r.Context(), r.URL.Query().Get("employee_id"), r.URL.Query().Get("status"), days)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/contracts", func(w http.ResponseWriter, r *http.Request) {
		if !write(w, r) {
			return
		}
		var in hr.ContractInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.HR.CreateContract(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, out)
	})
	mux.HandleFunc("GET /v1/contracts/{id}", func(w http.ResponseWriter, r *http.Request) {
		if !read(w, r) {
			return
		}
		out, err := s.HR.GetContract(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/contracts/{id}/amend", func(w http.ResponseWriter, r *http.Request) {
		if !write(w, r) {
			return
		}
		var in hr.AmendmentInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.HR.AmendContract(r.Context(), r.PathValue("id"), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, out)
	})
	mux.HandleFunc("POST /v1/contracts/{id}/renew", func(w http.ResponseWriter, r *http.Request) {
		if !write(w, r) {
			return
		}
		var in hr.ContractInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.HR.RenewContract(r.Context(), r.PathValue("id"), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, out)
	})
	mux.HandleFunc("POST /v1/contracts/{id}/end", func(w http.ResponseWriter, r *http.Request) {
		if !write(w, r) {
			return
		}
		var in struct {
			EndDate string `json:"end_date"`
			Reason  string `json:"reason"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.EndContract(r.Context(), r.PathValue("id"), in.EndDate, in.Reason); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /v1/contract-amendments/{id}/decide", func(w http.ResponseWriter, r *http.Request) {
		if !write(w, r) {
			return
		}
		var in struct {
			Approve bool   `json:"approve"`
			Reason  string `json:"reason"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.DecideAmendment(r.Context(), r.PathValue("id"), in.Approve, in.Reason); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})

	// ---------- arrangements ----------
	mux.HandleFunc("GET /v1/arrangements", func(w http.ResponseWriter, r *http.Request) {
		if !read(w, r) {
			return
		}
		out, err := s.HR.ListArrangements(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/arrangements", func(w http.ResponseWriter, r *http.Request) {
		if !write(w, r) {
			return
		}
		var in hr.ArrangementView
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.UpsertArrangement(r.Context(), in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})

	// ---------- classifications ----------
	mux.HandleFunc("GET /v1/classifications", func(w http.ResponseWriter, r *http.Request) {
		if !read(w, r) {
			return
		}
		out, err := s.HR.ListClassifications(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/classifications", func(w http.ResponseWriter, r *http.Request) {
		if !write(w, r) {
			return
		}
		var in hr.ClassificationView
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.UpsertClassification(r.Context(), in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})

	// ---------- effective-dated changes ----------
	mux.HandleFunc("GET /v1/changes", func(w http.ResponseWriter, r *http.Request) {
		if !read(w, r) {
			return
		}
		out, err := s.HR.ListChanges(r.Context(), r.URL.Query().Get("employee_id"), r.URL.Query().Get("status"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/changes", func(w http.ResponseWriter, r *http.Request) {
		if !write(w, r) {
			return
		}
		var in hr.ChangeInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.HR.ProposeChange(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, out)
	})
	mux.HandleFunc("POST /v1/changes/{id}/decide", func(w http.ResponseWriter, r *http.Request) {
		if !write(w, r) {
			return
		}
		var in struct {
			Approve bool   `json:"approve"`
			Reason  string `json:"reason"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.DecideChange(r.Context(), r.PathValue("id"), in.Approve, in.Reason); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /v1/changes/apply-due", func(w http.ResponseWriter, r *http.Request) {
		if !write(w, r) {
			return
		}
		var in struct {
			AsOf string `json:"as_of"`
		}
		_ = httpx.DecodeJSON(r, &in)
		n, err := s.HR.ApplyDueChanges(r.Context(), in.AsOf)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]any{"applied": n})
	})
}
