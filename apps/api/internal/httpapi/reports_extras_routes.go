package httpapi

import (
	"fmt"
	"net/http"
	"strconv"

	"xeem/api/internal/accounting"
	"xeem/api/internal/httpx"
)

// Reporting extras: monthly trial balance CSV, prior-year comparatives for
// P&L and balance sheet, and the fiscal calendar editor routes.
func (s *Server) reportsExtras(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/exports/trial-balance-monthly.csv", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		year, err := strconv.Atoi(q.Get("year"))
		if err != nil {
			httpx.WriteError(w, httpx.BadRequest("year is required, like 2026"))
			return
		}
		raw, err := s.Acct.TrialBalanceMonthlyCSV(r.Context(), year, q.Get("entity_code"), q.Get("cost_center_code"), q.Get("project_code"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=trial-balance-%d-monthly.csv", year))
		_, _ = w.Write(raw)
	})
	mux.HandleFunc("GET /v1/reports/pl-prior-year", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		from, to := q.Get("from"), q.Get("to")
		if from == "" || to == "" {
			httpx.WriteError(w, httpx.BadRequest("send both from and to as dates like 2026-01-01"))
			return
		}
		nowRev, nowExp, err := s.Acct.PLRange(r.Context(), from, to)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		pyFrom, pyTo, err := accounting.ShiftYears(from, to, -1)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		pyRev, pyExp, err := s.Acct.PLRange(r.Context(), pyFrom, pyTo)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		pct := func(now, before int64) *float64 {
			if before == 0 {
				return nil
			}
			v := float64(now-before) * 100 / float64(before)
			return &v
		}
		httpx.WriteJSON(w, 200, map[string]any{
			"from": from, "to": to,
			"revenue_cents": nowRev, "expense_cents": nowExp, "net_cents": nowRev - nowExp,
			"prior_year": map[string]any{
				"from": pyFrom, "to": pyTo,
				"revenue_cents": pyRev, "expense_cents": pyExp, "net_cents": pyRev - pyExp,
			},
			"change": map[string]any{
				"revenue_percent": pct(nowRev, pyRev),
				"expense_percent": pct(nowExp, pyExp),
				"net_percent":     pct(nowRev-nowExp, pyRev-pyExp),
			},
		})
	})
	mux.HandleFunc("GET /v1/reports/balance-sheet-prior-year", func(w http.ResponseWriter, r *http.Request) {
		asOf := r.URL.Query().Get("as_of")
		if asOf == "" {
			httpx.WriteError(w, httpx.BadRequest("as_of is required, like 2026-12-31"))
			return
		}
		pyDate, _, err := accounting.ShiftYears(asOf, asOf, -1)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		build := func(date string) (map[string]any, error) {
			rows, _, _, err := s.Acct.TrialBalance(r.Context(), date)
			if err != nil {
				return nil, err
			}
			assets, liab, equity, retained, lines, balanced := accounting.BuildBalanceSheet(rows)
			return map[string]any{
				"as_of": date, "assets_cents": assets, "liabilities_cents": liab,
				"equity_cents": equity + retained, "retained_earnings_cents": retained,
				"balanced": balanced, "rows": lines,
			}, nil
		}
		now, err := build(asOf)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		prior, err := build(pyDate)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]any{"current": now, "prior_year": prior})
	})
	mux.HandleFunc("GET /v1/fiscal-calendars", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Acct.ListCalendars(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("PATCH /v1/fiscal-calendars/{id}", func(w http.ResponseWriter, r *http.Request) {
		if httpx.ActorType(r.Context()) == "agent" {
			httpx.WriteError(w, httpx.Forbidden("the agent cannot change fiscal calendars. A person must do it."))
			return
		}
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in accounting.CalendarInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.Acct.UpdateCalendar(r.Context(), r.PathValue("id"), in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]any{"updated": true})
	})
	mux.HandleFunc("GET /v1/fiscal-calendars/{id}/periods", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Acct.ListFiscalPeriods(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
}
