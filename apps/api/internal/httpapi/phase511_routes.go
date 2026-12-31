package httpapi

import (
	"net/http"
	"strconv"

	"flow/api/internal/accounting"
	"flow/api/internal/httpx"
	"flow/api/internal/payroll"
)

// phase511 registers Phase 5-11 routes. Called from Routes()
// after phase34. Money actions require manager+; batch approval
// and filing submission need a person (agent actor refused in the
// service). Doc templates: read viewer+, write manager+ via the
// doc-template module guard pattern used elsewhere.
func (s *Server) phase511(mux *http.ServeMux) {
	// Phase 5: payment batch approve/void.
	mux.HandleFunc("POST /v1/pay-runs/{id}/payment-batch/approve", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in struct {
			BatchID string `json:"batch_id"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.Payroll.ApprovePaymentBatch(r.Context(), r.PathValue("id"), in.BatchID)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/pay-runs/{id}/payment-batch/void", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in struct {
			BatchID string `json:"batch_id"`
			Reason  string `json:"reason"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.Payroll.VoidPaymentBatch(r.Context(), r.PathValue("id"), in.BatchID, in.Reason); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "void"})
	})

	// Phase 6/10 prep: filing preparation (local only).
	mux.HandleFunc("POST /v1/payroll/filing-prep", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in struct {
			PackKey string `json:"pack_key"`
			Year    int    `json:"tax_year"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if !payroll.ValidPackKey(in.PackKey) {
			httpx.WriteError(w, httpx.BadRequest("pack_key must be one of gm/2026, us/2024, gb/2024, ke/2026, tz/2026, ng/2026"))
			return
		}
		out, err := s.Payroll.PrepareFiling(r.Context(), in.PackKey, in.Year)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/payroll/filing-prep", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		year := 0
		if y := r.URL.Query().Get("year"); y != "" {
			if n, perr := strconv.Atoi(y); perr == nil {
				year = n
			}
		}
		out, err := s.Payroll.ListFilingPreparations(r.Context(), year)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/payroll/filing-prep/{id}/submit-local", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.Payroll.SubmitPreparedFiling(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	// Phase 7: document templates.
	mux.HandleFunc("POST /v1/doc-templates", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in payroll.DocTemplateInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.Payroll.UpsertDocTemplate(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, out)
	})
	mux.HandleFunc("GET /v1/doc-templates", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Payroll.ListDocTemplates(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/doc-templates/{code}/render", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "viewer"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in struct {
			Vars map[string]string `json:"vars"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		text, meta, err := s.Payroll.RenderDocument(r.Context(), r.PathValue("code"), in.Vars)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]any{"text": text, "code": meta["code"], "kind": meta["kind"]})
	})

	// Phase 8: single sign-on exchange (public path; token verified
	// in the service). Registered here; isPublic covers it in app.
	mux.HandleFunc("POST /v1/auth/oidc", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			IDToken string `json:"id_token"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.App.LoginWithOIDC(r.Context(), in.IDToken)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		s.setAuthCookies(w, r, out)
		httpx.WriteJSON(w, 200, out)
	})

	// Phase 9: deferred revenue + e-invoice.
	mux.HandleFunc("POST /v1/deferred-revenue", func(w http.ResponseWriter, r *http.Request) {
		if err := s.Acct.GuardModule(r.Context(), "accounting", true); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in accounting.DeferredScheduleInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.Acct.CreateDeferredSchedule(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, out)
	})
	mux.HandleFunc("GET /v1/deferred-revenue", func(w http.ResponseWriter, r *http.Request) {
		if err := s.Acct.GuardModule(r.Context(), "accounting", false); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.Acct.ListDeferredSchedules(r.Context(), r.URL.Query().Get("invoice_id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/deferred-revenue/post-due", func(w http.ResponseWriter, r *http.Request) {
		if err := s.Acct.GuardModule(r.Context(), "accounting", true); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in struct {
			AsOf string `json:"as_of"`
		}
		_ = httpx.DecodeJSON(r, &in)
		out, err := s.Acct.PostDueRevenueRecognition(r.Context(), in.AsOf)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/invoices/{id}/e-invoice", func(w http.ResponseWriter, r *http.Request) {
		if err := s.Acct.GuardModule(r.Context(), "accounting", true); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.Acct.PrepareEInvoice(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	// Phase 11: launch readiness (admin only).
	mux.HandleFunc("GET /v1/ops/launch-readiness", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "admin"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.App.LaunchReadiness(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
}
