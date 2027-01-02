package httpapi

import (
	"net/http"
	"time"

	"xeem/api/internal/httpx"
	"xeem/api/internal/payroll"
)

// payroll47 wires Phases 4-7 payroll routes that the main pay()
// registrar does not own. Called from Routes() next to pay().
func (s *Server) payroll47(mux *http.ServeMux) {
	// P4.2 calendar: cut-off + approval deadline per pay group.
	mux.HandleFunc("POST /v1/payroll/calendars", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "admin"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in payroll.CalendarInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.Payroll.UpsertCalendar(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/payroll/calendars", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.Payroll.ListCalendars(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/payroll/calendars/upcoming", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		days := 0
		if v := r.URL.Query().Get("days"); v != "" {
			for _, c := range v {
				if c < '0' || c > '9' {
					httpx.WriteError(w, httpx.BadRequest("days must be a number"))
					return
				}
				days = days*10 + int(c-'0')
			}
		}
		out, err := s.Payroll.UpcomingDeadlines(r.Context(), days)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	// P4.3/P7.2 anomaly checks before approval (read-only).
	mux.HandleFunc("GET /v1/pay-runs/{id}/anomalies", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.Payroll.RunAnomalies(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	// P5.3 reconciliation: payroll vs journal vs payment file.
	mux.HandleFunc("GET /v1/pay-runs/{id}/reconciliation", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.Payroll.ReconcileRun(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/pay-runs/{id}/payment-failures", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.Payroll.ListPaymentFailures(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/pay-runs/{id}/payment-failures/resolve", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in struct {
			EmployeeID string `json:"employee_id"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.Payroll.ResolvePaymentFailure(r.Context(), r.PathValue("id"), in.EmployeeID); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "resolved"})
	})
	mux.HandleFunc("GET /v1/pay-runs/{id}/payment-batch", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, found, err := s.Payroll.LatestPaymentBatch(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		if !found {
			httpx.WriteJSON(w, 200, map[string]any{"found": false})
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/pay-runs/{id}/payment-confirmations", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in struct {
			Scheme        string                      `json:"scheme"`
			Confirmations []payroll.ConfirmationInput `json:"confirmations"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.Payroll.RecordConfirmations(r.Context(), r.PathValue("id"), in.Scheme, in.Confirmations)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/pay-runs/{id}/payment-confirmations", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.Payroll.ListConfirmations(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	// P6.1 manager payslip PDF (stored body, never recomputed).
	mux.HandleFunc("GET /v1/pay-runs/{id}/payslips/{lineID}/pdf", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		pdf, err := s.Payroll.PayslipPDF(r.Context(), r.PathValue("lineID"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		w.Header().Set("Content-Type", "application/pdf")
		w.WriteHeader(200)
		_, _ = w.Write(pdf)
	})

	// P6.2 cost reports by department and by worker category.
	mux.HandleFunc("GET /v1/reports/payroll-cost/department", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.Payroll.PayrollCostByDepartment(r.Context(), r.URL.Query().Get("from"), r.URL.Query().Get("to"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/reports/payroll-cost/category", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.Payroll.PayrollCostByCategory(r.Context(), r.URL.Query().Get("from"), r.URL.Query().Get("to"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	// P6.3 filing: honest export-only status + remittance totals.
	mux.HandleFunc("GET /v1/payroll/filing-status", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		year := 0
		if y := r.URL.Query().Get("year"); y != "" {
			for _, c := range y {
				if c < '0' || c > '9' {
					httpx.WriteError(w, httpx.BadRequest("year must be a number"))
					return
				}
				year = year*10 + int(c-'0')
			}
		}
		out, err := s.Payroll.FilingStatus(r.Context(), year)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/payroll/remittance", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		year := 0
		if y := r.URL.Query().Get("year"); y != "" {
			for _, c := range y {
				if c < '0' || c > '9' {
					httpx.WriteError(w, httpx.BadRequest("year must be a number"))
					return
				}
				year = year*10 + int(c-'0')
			}
		}
		out, err := s.Payroll.TaxRemittanceReport(r.Context(), year)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	// Reports batch 2 (18): location, overtime, allowances, bands,
	// headcount, trend, budget vs actual, filing calendar, obligations.
	report := func(path string, fn func() (any, error)) {
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
				httpx.WriteError(w, err)
				return
			}
			out, err := fn()
			if err != nil {
				httpx.WriteError(w, err)
				return
			}
			httpx.WriteJSON(w, 200, out)
		})
	}
	q := func(r *http.Request) (string, string) { return r.URL.Query().Get("from"), r.URL.Query().Get("to") }
	_ = report
	mux.HandleFunc("GET /v1/reports/payroll-cost/location", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		from, to := q(r)
		out, err := s.Payroll.PayrollCostByLocation(r.Context(), from, to)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/reports/overtime-cost", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		from, to := q(r)
		out, err := s.Payroll.OvertimeCostReport(r.Context(), from, to)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/reports/allowance-breakdown", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		from, to := q(r)
		out, err := s.Payroll.AllowanceBreakdownReport(r.Context(), from, to)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/reports/salary-distribution", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		from, to := q(r)
		out, err := s.Payroll.SalaryDistributionReport(r.Context(), from, to)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/reports/payroll-trend", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		from, to := q(r)
		out, err := s.Payroll.PayrollTrendReport(r.Context(), from, to)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/reports/budget-vs-actual", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		from, to := q(r)
		out, err := s.Payroll.BudgetVsActualReport(r.Context(), from, to)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/payroll/filing-calendar", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		year := parseYearParam(w, r)
		out, err := s.Payroll.FilingCalendarReport(r.Context(), year)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/payroll/obligations", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		year := parseYearParam(w, r)
		out, err := s.Payroll.OutstandingObligationsReport(r.Context(), year)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	// Eligibility attributes (7), leave catalog (9), structure targets (5).
	mux.HandleFunc("POST /v1/payroll/attributes", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in payroll.AttributeInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.Payroll.SetAttribute(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/payroll/attributes", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		emp := r.URL.Query().Get("employee_id")
		if emp == "" {
			httpx.WriteError(w, httpx.BadRequest("employee_id required"))
			return
		}
		on := r.URL.Query().Get("on")
		if on == "" {
			on = time.Now().UTC().Format("2006-01-02")
		}
		out, err := s.Payroll.AttributesForPeriod(r.Context(), emp, on)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/payroll/leave-types", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "admin"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in payroll.LeaveTypeInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.Payroll.UpsertLeaveType(r.Context(), in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "saved"})
	})
	mux.HandleFunc("GET /v1/payroll/leave-types", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Payroll.ListLeaveTypes(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/payroll/structure-targets", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "admin"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in payroll.StructureTargetInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.Payroll.AssignStructureToTarget(r.Context(), in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "saved"})
	})

	// Approval limits + retention (14, 21): admin settings.
	mux.HandleFunc("GET /v1/payroll/approval-limits", func(w http.ResponseWriter, r *http.Request) {
		oout, err := s.Payroll.GetApprovalLimits(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, oout)
	})
	mux.HandleFunc("POST /v1/payroll/approval-limits", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "admin"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in payroll.ApprovalLimitsInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.Payroll.SetApprovalLimits(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/payroll/retention", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Payroll.GetRetention(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/payroll/retention", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "admin"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in payroll.RetentionInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.Payroll.SetRetention(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
}

// parseYearParam reads ?year= safely. Bad input becomes 0 (callers
// treat 0 as current/default year) after writing no error body
// here - the handlers above already require manager role first.
func parseYearParam(w http.ResponseWriter, r *http.Request) int {
	y := r.URL.Query().Get("year")
	if y == "" {
		return 0
	}
	n := 0
	for _, c := range y {
		if c < '0' || c > '9' {
			httpx.WriteError(w, httpx.BadRequest("year must be a number"))
			return -1
		}
		n = n*10 + int(c-'0')
	}
	return n
}
