package httpapi

import (
	"encoding/csv"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"xeem/api/internal/accounting"
	"xeem/api/internal/audit"
	"xeem/api/internal/httpx"
	"xeem/api/internal/pack"
)

// phase6 registers platform routes: import wizard, webhooks, ops alerts,
// backups, module permissions, and the Gambia pack install. Accounting
// module guard applies (owner/admin always pass).
func (s *Server) phase6(mux *http.ServeMux) {

	mux.HandleFunc("GET /v1/imports", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Acct.ListImportBatches(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/imports/csv", func(w http.ResponseWriter, r *http.Request) {
		if httpx.ActorType(r.Context()) == "agent" {
			hx(w, httpx.Forbidden("the agent cannot import data. A person must do it."))
			return
		}
		if !s.featureAllowed(r.Context(), "imports.csv") {
			hx(w, featureOff("imports.csv"))
			return
		}
		if err := s.Acct.GuardModule(r.Context(), "accounting", true); err != nil {
			hx(w, err)
			return
		}
		var in accounting.ImportInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			hx(w, err)
			return
		}
		out, err := s.Acct.ImportCSV(r.Context(), in)
		if err != nil {
			hx(w, err)
			return
		}
		hx2(w, 200, out)
	})
	mux.HandleFunc("GET /v1/imports/{batchID}/errors", func(w http.ResponseWriter, r *http.Request) {
		if err := s.Acct.GuardModule(r.Context(), "accounting", false); err != nil {
			hx(w, err)
			return
		}
		limit, _ := httpx.ParsePagination(r)
		out, err := s.Acct.ListImportErrors(r.Context(), r.PathValue("batchID"), limit)
		if err != nil {
			hx(w, err)
			return
		}
		hx2(w, 200, out)
	})

	mux.HandleFunc("POST /v1/webhooks", func(w http.ResponseWriter, r *http.Request) {
		if err := s.Acct.GuardModule(r.Context(), "accounting", true); err != nil {
			hx(w, err)
			return
		}
		var in accounting.WebhookInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			hx(w, err)
			return
		}
		id, secret, err := s.Acct.CreateWebhook(r.Context(), in)
		if err != nil {
			hx(w, err)
			return
		}
		hx2(w, 201, map[string]string{"id": id, "secret": secret})
	})
	mux.HandleFunc("GET /v1/webhooks", func(w http.ResponseWriter, r *http.Request) {
		if err := s.Acct.GuardModule(r.Context(), "accounting", false); err != nil {
			hx(w, err)
			return
		}
		out, err := s.Acct.ListWebhooks(r.Context())
		if err != nil {
			hx(w, err)
			return
		}
		hx2(w, 200, out)
	})
	mux.HandleFunc("GET /v1/webhooks/deliveries", func(w http.ResponseWriter, r *http.Request) {
		if err := s.Acct.GuardModule(r.Context(), "accounting", false); err != nil {
			hx(w, err)
			return
		}
		limit, _ := httpx.ParsePagination(r)
		out, err := s.Acct.ListWebhookDeliveries(r.Context(), limit)
		if err != nil {
			hx(w, err)
			return
		}
		hx2(w, 200, out)
	})
	mux.HandleFunc("POST /v1/webhooks/deliveries/{id}/replay", func(w http.ResponseWriter, r *http.Request) {
		if !s.featureAllowed(r.Context(), "webhooks.outbound") {
			hx(w, featureOff("webhooks.outbound"))
			return
		}
		if err := s.Acct.GuardModule(r.Context(), "accounting", true); err != nil {
			hx(w, err)
			return
		}
		if err := s.Acct.ReplayDelivery(r.Context(), r.PathValue("id")); err != nil {
			hx(w, err)
			return
		}
		hx2(w, 200, map[string]string{"status": "queued"})
	})
	mux.HandleFunc("POST /v1/webhooks/{event}/test", func(w http.ResponseWriter, r *http.Request) {
		if !s.featureAllowed(r.Context(), "webhooks.outbound") {
			hx(w, featureOff("webhooks.outbound"))
			return
		}
		if err := s.Acct.GuardModule(r.Context(), "accounting", true); err != nil {
			hx(w, err)
			return
		}
		n, err := s.Acct.EnqueueWebhookEvent(r.Context(), r.PathValue("event"), map[string]any{"test": true})
		if err != nil {
			hx(w, err)
			return
		}
		hx2(w, 201, map[string]any{"queued": n})
	})

	mux.HandleFunc("GET /v1/ops/alerts", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "admin"); err != nil {
			hx(w, err)
			return
		}
		out, err := s.Acct.ListAlerts(r.Context())
		if err != nil {
			hx(w, err)
			return
		}
		hx2(w, 200, out)
	})
	mux.HandleFunc("POST /v1/ops/alerts/{id}/ack", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "admin"); err != nil {
			hx(w, err)
			return
		}
		if err := s.Acct.AcknowledgeAlert(r.Context(), r.PathValue("id")); err != nil {
			hx(w, err)
			return
		}
		hx2(w, 200, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /v1/ops/backups", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "admin"); err != nil {
			hx(w, err)
			return
		}
		var in struct {
			Kind string `json:"kind"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			hx(w, err)
			return
		}
		out, err := s.Acct.BackupManifest(r.Context(), in.Kind)
		if err != nil {
			hx(w, err)
			return
		}
		hx2(w, 201, out)
	})
	mux.HandleFunc("GET /v1/ops/backups", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "admin"); err != nil {
			hx(w, err)
			return
		}
		out, err := s.Acct.ListBackups(r.Context())
		if err != nil {
			hx(w, err)
			return
		}
		hx2(w, 200, out)
	})

	mux.HandleFunc("POST /v1/module-permissions", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "admin"); err != nil {
			hx(w, err)
			return
		}
		var in accounting.ModulePermInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			hx(w, err)
			return
		}
		if err := s.Acct.SetModulePermission(r.Context(), in); err != nil {
			hx(w, err)
			return
		}
		hx2(w, 200, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /v1/module-permissions", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "admin"); err != nil {
			hx(w, err)
			return
		}
		out, err := s.Acct.ListModulePermissions(r.Context())
		if err != nil {
			hx(w, err)
			return
		}
		hx2(w, 200, out)
	})

	// Gambia pack install (data; mirrors US/UK install handlers).
	mux.HandleFunc("POST /v1/packs/gm/install", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "admin"); err != nil {
			hx(w, err)
			return
		}
		err := s.tenant(r.Context(), func(tx pgx.Tx) error {
			pk, _ := pack.LoadPack("gm/2026")
			return pack.InstallPack(r.Context(), tx, httpx.TenantID(r.Context()), pk)
		})
		if err != nil {
			hx(w, err)
			return
		}
		_ = s.Meta.EnsureCore(r.Context())
		hx2(w, 200, map[string]string{"status": "installed", "pack": "gm-2026"})
	})

	// Kenya, Tanzania and Nigeria pack installs (same data pattern).
	mux.HandleFunc("POST /v1/packs/ke/install", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "admin"); err != nil {
			hx(w, err)
			return
		}
		err := s.tenant(r.Context(), func(tx pgx.Tx) error {
			pk, _ := pack.LoadPack("ke/2026")
			return pack.InstallPack(r.Context(), tx, httpx.TenantID(r.Context()), pk)
		})
		if err != nil {
			hx(w, err)
			return
		}
		_ = s.Meta.EnsureCore(r.Context())
		hx2(w, 200, map[string]string{"status": "installed", "pack": "ke-2026"})
	})
	mux.HandleFunc("POST /v1/packs/tz/install", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "admin"); err != nil {
			hx(w, err)
			return
		}
		err := s.tenant(r.Context(), func(tx pgx.Tx) error {
			pk, _ := pack.LoadPack("tz/2026")
			return pack.InstallPack(r.Context(), tx, httpx.TenantID(r.Context()), pk)
		})
		if err != nil {
			hx(w, err)
			return
		}
		_ = s.Meta.EnsureCore(r.Context())
		hx2(w, 200, map[string]string{"status": "installed", "pack": "tz-2026"})
	})
	mux.HandleFunc("POST /v1/packs/ng/install", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "admin"); err != nil {
			hx(w, err)
			return
		}
		err := s.tenant(r.Context(), func(tx pgx.Tx) error {
			pk, _ := pack.LoadPack("ng/2026")
			return pack.InstallPack(r.Context(), tx, httpx.TenantID(r.Context()), pk)
		})
		if err != nil {
			hx(w, err)
			return
		}
		_ = s.Meta.EnsureCore(r.Context())
		hx2(w, 200, map[string]string{"status": "installed", "pack": "ng-2026"})
	})

	// CSV exports: employees and trial balance as files the company keeps.
	mux.HandleFunc("GET /v1/exports/employees.csv", func(w http.ResponseWriter, r *http.Request) {
		if httpx.ActorType(r.Context()) == "agent" {
			hx(w, httpx.Forbidden("the agent cannot export employee data. A person must do it."))
			return
		}
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			hx(w, err)
			return
		}
		rows, _, err := s.HR.ListEmployees(r.Context(), "", 1000, 0)
		if err != nil {
			hx(w, err)
			return
		}
		w.Header().Set("Content-Type", "text/csv")
		w.Header().Set("Content-Disposition", "attachment; filename=employees.csv")
		cw := csv.NewWriter(w)
		_ = cw.Write([]string{"id", "first_name", "last_name", "email", "job_title", "status", "start_date"})
		for _, e := range rows {
			_ = cw.Write([]string{e.ID, e.FirstName, e.LastName, e.Email, e.JobTitle, e.Status, e.StartDate})
		}
		cw.Flush()
	})
	mux.HandleFunc("GET /v1/exports/trial-balance.csv", func(w http.ResponseWriter, r *http.Request) {
		if err := s.Acct.GuardModule(r.Context(), "accounting", false); err != nil {
			hx(w, err)
			return
		}
		asOf := r.URL.Query().Get("as_of")
		rows, totalD, totalC, err := s.Acct.TrialBalanceDims(r.Context(), asOf, "", "", "", "")
		if err != nil {
			hx(w, err)
			return
		}
		w.Header().Set("Content-Type", "text/csv")
		w.Header().Set("Content-Disposition", "attachment; filename=trial-balance.csv")
		cw := csv.NewWriter(w)
		_ = cw.Write([]string{"code", "account", "debit_cents", "credit_cents"})
		for _, row := range rows {
			_ = cw.Write([]string{row.Code, row.Name, strconv.FormatInt(row.Debit, 10), strconv.FormatInt(row.Credit, 10)})
		}
		_ = cw.Write([]string{"TOTAL", "", strconv.FormatInt(totalD, 10), strconv.FormatInt(totalC, 10)})
		cw.Flush()
	})

	// Customer statement: opening balance, every movement, closing balance,
	// as JSON or as a CSV the company can send with an email.
	statement := func(w http.ResponseWriter, r *http.Request, partyID string) (accounting.PartyStatement, bool) {
		var out accounting.PartyStatement
		if err := httpx.RequirePermission(r.Context(), "finance.read"); err != nil {
			hx(w, err)
			return out, false
		}
		q := r.URL.Query()
		st, err := s.Acct.PartyStatement(r.Context(), partyID, q.Get("from"), q.Get("to"))
		if err != nil {
			hx(w, err)
			return out, false
		}
		return st, true
	}
	mux.HandleFunc("GET /v1/parties/{id}/statement", func(w http.ResponseWriter, r *http.Request) {
		st, ok := statement(w, r, r.PathValue("id"))
		if !ok {
			return
		}
		hx2(w, 200, st)
	})
	mux.HandleFunc("GET /v1/exports/party-statement.csv", func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Query().Get("party_id")
		if id == "" {
			hx(w, httpx.BadRequest("party_id is required"))
			return
		}
		st, ok := statement(w, r, id)
		if !ok {
			return
		}
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", "attachment; filename=statement.csv")
		cw := csv.NewWriter(w)
		_ = cw.Write([]string{"Statement", st.PartyName})
		_ = cw.Write([]string{"From", st.From, "To", st.To, "Currency", st.Currency})
		_ = cw.Write([]string{"Opening balance", strconv.FormatInt(st.OpeningCents, 10)})
		_ = cw.Write([]string{"date", "kind", "number", "due_date", "debit_cents", "credit_cents", "balance_cents"})
		for _, l := range st.Lines {
			_ = cw.Write([]string{l.Date, l.Kind, l.Number, l.DueDate,
				strconv.FormatInt(l.Debit, 10), strconv.FormatInt(l.Credit, 10), strconv.FormatInt(l.Balance, 10)})
		}
		_ = cw.Write([]string{"Closing balance", strconv.FormatInt(st.ClosingCents, 10)})
		cw.Flush()
	})

	// Audit log export (admin): CSV with an optional date range. The export
	// itself is written to the audit log, with the exact range and row count.
	mux.HandleFunc("GET /v1/audit-report.csv", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "admin"); err != nil {
			hx(w, err)
			return
		}
		from := strings.TrimSpace(r.URL.Query().Get("from"))
		to := strings.TrimSpace(r.URL.Query().Get("to"))
		if from != "" {
			if _, err := time.Parse("2006-01-02", from); err != nil {
				hx(w, httpx.BadRequest("from must be a date like 2026-01-31"))
				return
			}
		}
		if to != "" {
			if _, err := time.Parse("2006-01-02", to); err != nil {
				hx(w, httpx.BadRequest("to must be a date like 2026-01-31"))
				return
			}
		}
		limit, _ := httpx.ParsePagination(r)
		if limit <= 0 || limit > 50000 {
			limit = 5000
		}
		tid := httpx.TenantID(r.Context())
		var lines [][]string
		err := s.tenant(r.Context(), func(tx pgx.Tx) error {
			rows, err := tx.Query(r.Context(), `
				select a.id, a.created_at::text, coalesce(a.actor_type,''),
				       coalesce(u.email,''), coalesce(a.action,''),
				       coalesce(a.entity_type,''), coalesce(a.entity_id,''),
				       coalesce(a.request_id,'')
				from audit_log a
				left join users u on u.id = a.actor_id
				where a.tenant_id=$1
				  and (nullif($2::text,'') is null or a.created_at >= $2::date)
				  and (nullif($3::text,'') is null or a.created_at < ($3::date + 1))
				order by a.created_at desc, a.id desc limit $4`,
				tid, from, to, limit)
			if err != nil {
				return err
			}
			defer rows.Close()
			for rows.Next() {
				var id int64
				var created, actor, email, action, etype, eid, reqID string
				if err := rows.Scan(&id, &created, &actor, &email, &action, &etype, &eid, &reqID); err != nil {
					return err
				}
				lines = append(lines, []string{
					strconv.FormatInt(id, 10), created, actor, email, action, etype, eid, reqID,
				})
			}
			if err := rows.Err(); err != nil {
				return err
			}
			return audit.Write(r.Context(), tx, tid, "audit.export", "audit_log", tid,
				map[string]any{"from": from, "to": to},
				map[string]any{"rows": len(lines)})
		})
		if err != nil {
			hx(w, err)
			return
		}
		w.Header().Set("Content-Type", "text/csv")
		w.Header().Set("Content-Disposition", "attachment; filename=audit-report.csv")
		cw := csv.NewWriter(w)
		_ = cw.Write([]string{"id", "created_at", "actor_type", "actor_email", "action", "entity_type", "entity_id", "request_id"})
		for _, l := range lines {
			_ = cw.Write(l)
		}
		cw.Flush()
	})

	// Month-end close checklist: read-only view of what still needs a person
	// before the period can be locked. The lock itself stays on
	// POST /v1/periods/{id}/lock and needs a fresh authenticator code.
	mux.HandleFunc("GET /v1/close/checklist", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequirePermission(r.Context(), "finance.read"); err != nil {
			hx(w, err)
			return
		}
		out, err := s.Acct.CloseChecklist(r.Context(), r.URL.Query().Get("as_of"))
		if err != nil {
			hx(w, err)
			return
		}
		hx2(w, 200, out)
	})
}

func hx(w http.ResponseWriter, err error)          { httpx.WriteError(w, err) }
func hx2(w http.ResponseWriter, status int, v any) { httpx.WriteJSON(w, status, v) }
