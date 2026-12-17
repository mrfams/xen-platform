package httpapi

import (
	"encoding/csv"
	"net/http"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/accounting"
	"flow/api/internal/httpx"
	"flow/api/internal/pack"
)

// phase6 registers platform routes: import wizard, webhooks, ops alerts,
// backups, module permissions, and the Gambia pack install. Accounting
// module guard applies (owner/admin always pass).
func (s *Server) phase6(mux *http.ServeMux) {

	mux.HandleFunc("POST /v1/imports/csv", func(w http.ResponseWriter, r *http.Request) {
		if httpx.ActorType(r.Context()) == "agent" {
			hx(w, httpx.Forbidden("the agent cannot import data. A person must do it."))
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
		id, err := s.Acct.CreateWebhook(r.Context(), in)
		if err != nil {
			hx(w, err)
			return
		}
		hx2(w, 201, map[string]string{"id": id})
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
	mux.HandleFunc("POST /v1/webhooks/{event}/test", func(w http.ResponseWriter, r *http.Request) {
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
			pk, _ := pack.LoadPack("gm/2026"); return pack.InstallPack(r.Context(), tx, httpx.TenantID(r.Context()), pk)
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
			pk, _ := pack.LoadPack("ke/2026"); return pack.InstallPack(r.Context(), tx, httpx.TenantID(r.Context()), pk)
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
			pk, _ := pack.LoadPack("tz/2026"); return pack.InstallPack(r.Context(), tx, httpx.TenantID(r.Context()), pk)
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
			pk, _ := pack.LoadPack("ng/2026"); return pack.InstallPack(r.Context(), tx, httpx.TenantID(r.Context()), pk)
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

	// Field-level audit report (admin): recent audit rows as CSV.
	mux.HandleFunc("GET /v1/audit-report.csv", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "admin"); err != nil {
			hx(w, err)
			return
		}
		limit, _ := httpx.ParsePagination(r)
		var lines []string
		err := s.tenant(r.Context(), func(tx pgx.Tx) error {
			rows, err := tx.Query(r.Context(), `
				select coalesce(action,''), coalesce(entity_type,''), coalesce(entity_id::text,''),
				       coalesce(actor_type,''), created_at::text
				from audit_log where tenant_id=$1 order by created_at desc limit $2`,
				httpx.TenantID(r.Context()), limit)
			if err != nil {
				return err
			}
			defer rows.Close()
			for rows.Next() {
				var action, etype, eid, actor, created string
				if err := rows.Scan(&action, &etype, &eid, &actor, &created); err != nil {
					return err
				}
				lines = append(lines, strings.Join([]string{action, etype, eid, actor, created}, ","))
			}
			return rows.Err()
		})
		if err != nil {
			hx(w, err)
			return
		}
		w.Header().Set("Content-Type", "text/csv")
		w.Header().Set("Content-Disposition", "attachment; filename=audit-report.csv")
		w.WriteHeader(200)
		_, _ = w.Write([]byte("action,entity_type,entity_id,actor_type,created_at\n"))
		for _, l := range lines {
			_, _ = w.Write([]byte(l + "\n"))
		}
	})
}

func hx(w http.ResponseWriter, err error) { httpx.WriteError(w, err) }
func hx2(w http.ResponseWriter, status int, v any) { httpx.WriteJSON(w, status, v) }
