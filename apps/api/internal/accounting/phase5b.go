package accounting

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"xeem/api/internal/audit"
	"xeem/api/internal/httpx"
)

// ---------- Budgets by dimension ----------

type BudgetLineDimInput struct {
	AccountCode    string `json:"account_code"`
	Month          int    `json:"month"`
	AmountCents    int64  `json:"amount_cents"`
	EntityCode     string `json:"entity_code"`
	CostCenterCode string `json:"cost_center_code"`
	ProjectCode    string `json:"project_code"`
	DepartmentCode string `json:"department_code"`
}

type BudgetVarianceDim struct {
	AccountCode    string `json:"account_code"`
	Month          int    `json:"month"`
	EntityCode     string `json:"entity_code"`
	CostCenterCode string `json:"cost_center_code"`
	ProjectCode    string `json:"project_code"`
	DepartmentCode string `json:"department_code"`
	BudgetCents    int64  `json:"budget_cents"`
	ActualCents    int64  `json:"actual_cents"`
	VarianceCents  int64  `json:"variance_cents"`
}

func (s *Service) CreateBudgetDim(ctx context.Context, name string, year int, lines []BudgetLineDimInput) (string, error) {
	if name == "" || year == 0 {
		return "", httpx.BadRequest("name and year required")
	}
	tid := httpx.TenantID(ctx)
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `insert into budgets (tenant_id, name, year) values ($1,$2,$3) returning id`, tid, name, year).Scan(&id)
		if qerr != nil {
			return httpx.Conflict("budget exists")
		}
		for _, l := range lines {
			if l.Month < 1 || l.Month > 12 {
				return httpx.BadRequest("month must be 1..12")
			}
			if _, err := tx.Exec(ctx, `
				insert into budget_lines (tenant_id, budget_id, account_code, month, amount_cents, entity_code, cost_center_code, project_code, department_code)
				values ($1,$2,$3,$4,$5,$6,$7,$8,$9)
				on conflict (budget_id, account_code, month, entity_code, cost_center_code, project_code, department_code)
				do update set amount_cents=excluded.amount_cents`,
				tid, id, l.AccountCode, l.Month, l.AmountCents, l.EntityCode, l.CostCenterCode, l.ProjectCode, l.DepartmentCode); err != nil {
				return err
			}
		}
		return audit.Write(ctx, tx, tid, "budget.create", "budget", id, nil, map[string]any{"name": name, "year": year})
	})
	return id, err
}

func (s *Service) BudgetVsActualDim(ctx context.Context, budgetID, entityCode, ccCode, projectCode, deptCode string) ([]BudgetVarianceDim, error) {
	tid := httpx.TenantID(ctx)
	var out []BudgetVarianceDim
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var year int
		qerr := tx.QueryRow(ctx, `select year from budgets where id=$1 and tenant_id=$2`, budgetID, tid).Scan(&year)
		if qerr != nil {
			return httpx.NotFound("budget not found")
		}
		type key struct {
			acct, ent, cc, proj, dept string
			month                     int
		}
		budgets := map[key]int64{}
		var keys []key
		rows, err := tx.Query(ctx, `
			select account_code, month, amount_cents, entity_code, cost_center_code, project_code, department_code
			from budget_lines where budget_id=$1 and tenant_id=$2
			  and ($3='' or entity_code=$3) and ($4='' or cost_center_code=$4)
			  and ($5='' or project_code=$5) and ($6='' or department_code=$6)
			order by month, account_code`, budgetID, tid, entityCode, ccCode, projectCode, deptCode)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var k key
			var amt int64
			if err := rows.Scan(&k.acct, &k.month, &amt, &k.ent, &k.cc, &k.proj, &k.dept); err != nil {
				return err
			}
			budgets[k] = amt
			keys = append(keys, k)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		// Actuals include reversed pairs (posted + reversed net to zero),
		// fixing the old posted-only query that left phantom debits.
		yrows, err := tx.Query(ctx, `
			select a.code, extract(month from j.journal_date)::int,
			  coalesce(jl.entity_code,''), coalesce(jl.cost_center_code,''),
			  coalesce(jl.project_code,''), coalesce(jl.department_code,''),
			  coalesce(sum(jl.debit_cents)-sum(jl.credit_cents),0)
			from journal_lines jl
			join accounts a on a.id=jl.account_id
			join journals j on j.id=jl.journal_id
			where jl.tenant_id=$1 and j.tenant_id=$1 and j.status in ('posted','reversed')
			  and extract(year from j.journal_date)=$2
			group by a.code, extract(month from j.journal_date), jl.entity_code, jl.cost_center_code, jl.project_code, jl.department_code`, tid, year)
		if err != nil {
			return err
		}
		defer yrows.Close()
		actual := map[key]int64{}
		for yrows.Next() {
			var k key
			var amt int64
			if err := yrows.Scan(&k.acct, &k.month, &k.ent, &k.cc, &k.proj, &k.dept, &amt); err != nil {
				return err
			}
			actual[k] = amt
		}
		if err := yrows.Err(); err != nil {
			return err
		}
		for _, k := range keys {
			b := budgets[k]
			a := actual[k]
			out = append(out, BudgetVarianceDim{
				AccountCode: k.acct, Month: k.month,
				EntityCode: k.ent, CostCenterCode: k.cc, ProjectCode: k.proj, DepartmentCode: k.dept,
				BudgetCents: b, ActualCents: a, VarianceCents: a - b,
			})
		}
		return nil
	})
	if out == nil {
		out = []BudgetVarianceDim{}
	}
	return out, err
}

// RollingForecast extends a budget forward: for each budget line it
// repeats the base monthly amount for the next `months` months beyond
// the budget year, applying growthBPS compound integer growth per
// month stepped (half-up: (amt*(10000+g)+5000)/10000, growth applied on
// the stepped value). `months` <= 0 defaults to 12. The output is a
// forecast only; it posts no journal and creates no budget rows.
func (s *Service) RollingForecast(ctx context.Context, budgetID string, months int, growthBPS int64) ([]map[string]any, error) {
	if months <= 0 {
		months = 12
	}
	if months > 60 {
		months = 60
	}
	tid := httpx.TenantID(ctx)
	var out []map[string]any
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var year int
		qerr := tx.QueryRow(ctx, `select year from budgets where id=$1 and tenant_id=$2`, budgetID, tid).Scan(&year)
		if qerr != nil {
			return httpx.NotFound("budget not found")
		}
		rows, err := tx.Query(ctx, `select account_code, month, amount_cents from budget_lines where budget_id=$1 and tenant_id=$2 order by account_code, month`, budgetID, tid)
		if err != nil {
			return err
		}
		defer rows.Close()
		type line struct {
			acct  string
			month int
			amt   int64
		}
		var lines []line
		for rows.Next() {
			var l line
			if err := rows.Scan(&l.acct, &l.month, &l.amt); err != nil {
				return err
			}
			lines = append(lines, l)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		// Step each line forward from its own month: month m forecasts
		// into (year, m + k) for k=1..months with k growth steps.
		for _, l := range lines {
			cur := l.amt
			for k := 1; k <= months; k++ {
				if growthBPS != 0 && cur != 0 {
					cur = (cur*(10000+growthBPS) + 5000) / 10000
				}
				tot := l.month + k
				yy := year + (tot-1)/12
				mm := (tot-1)%12 + 1
				out = append(out, map[string]any{"account_code": l.acct, "year": yy, "month": mm, "amount_cents": cur})
			}
		}
		return nil
	})
	if out == nil {
		out = []map[string]any{}
	}
	return out, err
}

// ---------- Webhooks (delivery queue; HTTP send happens in ProcessOutbox tick) ----------

type WebhookInput struct {
	URL    string   `json:"url"`
	Events []string `json:"events"`
	Secret string   `json:"secret"`
}

// CreateWebhook validates the target URL and events, stores the webhook,
// and returns the signing secret once. An empty secret is generated
// (64 hex chars); a supplied secret must be at least 16 chars.
func (s *Service) CreateWebhook(ctx context.Context, in WebhookInput) (string, string, error) {
	in.URL = strings.TrimSpace(in.URL)
	if err := ValidateWebhookURL(in.URL); err != nil {
		return "", "", err
	}
	events := make([]string, 0, len(in.Events))
	for _, e := range in.Events {
		e = strings.ToLower(strings.TrimSpace(e))
		if !validWebhookEvent(e) {
			return "", "", httpx.BadRequest("invalid webhook event name: " + e)
		}
		events = append(events, e)
	}
	if len(events) == 0 {
		return "", "", httpx.BadRequest("at least one event is required")
	}
	secret := strings.TrimSpace(in.Secret)
	if secret == "" {
		b := make([]byte, 32)
		if _, err := rand.Read(b); err != nil {
			return "", "", httpx.Internal("could not generate webhook secret")
		}
		secret = hex.EncodeToString(b)
	} else if len(secret) < 16 {
		return "", "", httpx.BadRequest("webhook secret must be at least 16 characters")
	}
	tid := httpx.TenantID(ctx)
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into webhooks (tenant_id, url, events, secret, active, created_by)
			values ($1,$2,$3,$4,true,nullif($5,'')::uuid) returning id`,
			tid, in.URL, events, secret, httpx.UserID(ctx)).Scan(&id)
		if qerr != nil {
			return qerr
		}
		return audit.Write(ctx, tx, tid, "webhook.create", "webhook", id, nil, map[string]any{"url": in.URL, "events": events})
	})
	if err != nil {
		return "", "", err
	}
	return id, secret, nil
}

func (s *Service) ListWebhooks(ctx context.Context) ([]map[string]any, error) {
	tid := httpx.TenantID(ctx)
	var out []map[string]any
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, url, events, active, created_at::text from webhooks where tenant_id=$1 order by created_at`, tid)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, url, created string
			var events []string
			var active bool
			if err := rows.Scan(&id, &url, &events, &active, &created); err != nil {
				return err
			}
			out = append(out, map[string]any{"id": id, "url": url, "events": events, "active": active, "created_at": created})
		}
		return rows.Err()
	})
	if out == nil {
		out = []map[string]any{}
	}
	return out, err
}

// EnqueueWebhookEvent inserts a pending delivery for each active webhook
// subscribed to event (or subscribed to "*"). Called inside tenant txs by
// services, or in its own tx here.
func (s *Service) EnqueueWebhookEvent(ctx context.Context, event string, payload any) (int, error) {
	tid := httpx.TenantID(ctx)
	payloadJSON, _ := json.Marshal(payload)
	var n int
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id from webhooks where tenant_id=$1 and active and ($2 = any(events) or '*' = any(events))`, tid, event)
		if err != nil {
			return err
		}
		defer rows.Close()
		var ids []string
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				return err
			}
			ids = append(ids, id)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		rows.Close()
		for _, id := range ids {
			if _, err := tx.Exec(ctx, `
				insert into webhook_deliveries (tenant_id, webhook_id, event, payload, status)
				values ($1,$2,$3,$4,'pending')`, tid, id, event, payloadJSON); err != nil {
				return err
			}
			n++
		}
		return nil
	})
	return n, err
}

func (s *Service) ListWebhookDeliveries(ctx context.Context, limit int) ([]map[string]any, error) {
	tid := httpx.TenantID(ctx)
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	var out []map[string]any
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, webhook_id, event, status, attempts, last_error, created_at::text
			from webhook_deliveries where tenant_id=$1 order by created_at desc limit $2`, tid, limit)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, wid, event, status, lastErr, created string
			var attempts int
			if err := rows.Scan(&id, &wid, &event, &status, &attempts, &lastErr, &created); err != nil {
				return err
			}
			out = append(out, map[string]any{"id": id, "webhook_id": wid, "event": event, "status": status, "attempts": attempts, "last_error": lastErr, "created_at": created})
		}
		return rows.Err()
	})
	if out == nil {
		out = []map[string]any{}
	}
	return out, err
}

// ---------- Ops alerts ----------

func (s *Service) ListAlerts(ctx context.Context) ([]map[string]any, error) {
	tid := httpx.TenantID(ctx)
	var out []map[string]any
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, kind, message, ref_id, acknowledged, created_at::text
			from ops_alerts where tenant_id=$1 order by created_at desc limit 100`, tid)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, kind, msg, ref, created string
			var ack bool
			if err := rows.Scan(&id, &kind, &msg, &ref, &ack, &created); err != nil {
				return err
			}
			out = append(out, map[string]any{"id": id, "kind": kind, "message": msg, "ref_id": ref, "acknowledged": ack, "created_at": created})
		}
		return rows.Err()
	})
	if out == nil {
		out = []map[string]any{}
	}
	return out, err
}

func (s *Service) AcknowledgeAlert(ctx context.Context, alertID string) error {
	tid := httpx.TenantID(ctx)
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `update ops_alerts set acknowledged=true where id=$1 and tenant_id=$2`, alertID, tid)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.NotFound("alert not found")
		}
		return audit.Write(ctx, tx, tid, "alert.ack", "ops_alert", alertID, nil, nil)
	})
}

// RaiseAlert dedupes by (kind, ref) within the last day.
func (s *Service) RaiseAlert(ctx context.Context, kind, message, ref string) error {
	tid := httpx.TenantID(ctx)
	return s.tenant(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			insert into ops_alerts (tenant_id, kind, message, ref_id)
			select $1,$2,$3,$4 where not exists (
			  select 1 from ops_alerts where tenant_id=$1 and kind=$2 and ref_id=$4 and created_at > now() - interval '1 day')`,
			tid, kind, message, ref)
		return err
	})
}

// ---------- Backup manifest (restore drill record) ----------

func (s *Service) BackupManifest(ctx context.Context, kind string) (map[string]any, error) {
	tid := httpx.TenantID(ctx)
	if kind != "restore_drill" {
		kind = "manifest"
	}
	start := time.Now()
	manifest := map[string]any{"tenant_id": tid, "generated_at": time.Now().UTC().Format(time.RFC3339), "tables": []string{}}
	tables := []string{"accounts", "journals", "journal_lines", "invoices", "bills", "payments", "employees", "pay_runs", "pay_run_lines", "tax_codes", "purchase_orders", "inventory_items", "stock_moves", "expense_claims", "payment_runs"}
	counts := map[string]int64{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		for _, t := range tables {
			var n int64
			qerr := tx.QueryRow(ctx, fmt.Sprintf(`select count(*) from %s where tenant_id=$1`, t), tid).Scan(&n)
			if qerr != nil {
				// Table may not exist in very old tenants; record 0.
				n = 0
			}
			counts[t] = n
			manifest["tables"] = append(manifest["tables"].([]string), t)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	manifest["counts"] = counts
	dur := time.Since(start).Milliseconds()
	manifestJSON, _ := json.Marshal(manifest)
	var id string
	err = s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into backup_runs (tenant_id, kind, status, manifest, duration_ms, note, created_by)
			values ($1,$2,'completed',$3,$4,$5,nullif($6,'')::uuid) returning id`,
			tid, kind, manifestJSON, dur, "manifest counts per table; restore drill = re-run with kind restore_drill", httpx.UserID(ctx)).Scan(&id)
		if qerr != nil {
			return qerr
		}
		return audit.Write(ctx, tx, tid, "backup."+kind, "backup_run", id, nil, map[string]any{"duration_ms": dur})
	})
	if err != nil {
		return nil, err
	}
	manifest["id"] = id
	manifest["duration_ms"] = dur
	manifest["kind"] = kind
	return manifest, nil
}

func (s *Service) ListBackups(ctx context.Context) ([]map[string]any, error) {
	tid := httpx.TenantID(ctx)
	var out []map[string]any
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, kind, status, duration_ms, note, created_at::text from backup_runs
			where tenant_id=$1 order by created_at desc limit 20`, tid)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, kind, status, note, created string
			var dur int64
			if err := rows.Scan(&id, &kind, &status, &dur, &note, &created); err != nil {
				return err
			}
			out = append(out, map[string]any{"id": id, "kind": kind, "status": status, "duration_ms": dur, "note": note, "created_at": created})
		}
		return rows.Err()
	})
	if out == nil {
		out = []map[string]any{}
	}
	return out, err
}

// ---------- Module permissions ----------

type ModulePermInput struct {
	Role     string `json:"role"`
	Module   string `json:"module"`
	CanRead  bool   `json:"can_read"`
	CanWrite bool   `json:"can_write"`
}

func (s *Service) SetModulePermission(ctx context.Context, in ModulePermInput) error {
	if in.Role == "" || in.Module == "" {
		return httpx.BadRequest("role and module required")
	}
	tid := httpx.TenantID(ctx)
	return s.tenant(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			insert into module_permissions (tenant_id, role, module, can_read, can_write)
			values ($1,$2,$3,$4,$5)
			on conflict (tenant_id, role, module) do update set can_read=excluded.can_read, can_write=excluded.can_write`,
			tid, in.Role, in.Module, in.CanRead, in.CanWrite); err != nil {
			return err
		}
		return audit.Write(ctx, tx, tid, "module_permission.set", "module_permission", in.Role+":"+in.Module, nil, map[string]any{"can_read": in.CanRead, "can_write": in.CanWrite})
	})
}

func (s *Service) ListModulePermissions(ctx context.Context) ([]map[string]any, error) {
	tid := httpx.TenantID(ctx)
	var out []map[string]any
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select role, module, can_read, can_write from module_permissions where tenant_id=$1 order by role, module`, tid)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var role, mod string
			var r, w bool
			if err := rows.Scan(&role, &mod, &r, &w); err != nil {
				return err
			}
			out = append(out, map[string]any{"role": role, "module": mod, "can_read": r, "can_write": w})
		}
		return rows.Err()
	})
	if out == nil {
		out = []map[string]any{}
	}
	return out, err
}

// CheckModuleAccess: no row = default from membership role (owner/admin full,
// manager write, member read, viewer read-only). Explicit row wins.
func (s *Service) CheckModuleAccess(ctx context.Context, module string, write bool) (bool, error) {
	role := httpx.Role(ctx)
	if role == "owner" || role == "admin" {
		return true, nil
	}
	tid := httpx.TenantID(ctx)
	var allowed bool
	var found bool
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var r, w bool
		qerr := tx.QueryRow(ctx, `select can_read, can_write from module_permissions where tenant_id=$1 and role=$2 and module=$3`, tid, role, module).Scan(&r, &w)
		if qerr != nil {
			found = false
			return nil
		}
		found = true
		if write {
			allowed = w
		} else {
			allowed = r
		}
		return nil
	})
	if err != nil {
		return false, err
	}
	if found {
		return allowed, nil
	}
	// Defaults.
	switch role {
	case "manager":
		return true, nil
	case "member":
		return !write, nil
	case "viewer":
		return false, nil
	default:
		return !write, nil
	}
}

// GuardModule returns 403 when ctx role lacks access. Used by new routes.
func (s *Service) GuardModule(ctx context.Context, module string, write bool) error {
	ok, err := s.CheckModuleAccess(ctx, module, write)
	if err != nil {
		return err
	}
	if !ok {
		return httpx.Forbidden("role " + httpx.Role(ctx) + " cannot access module " + module)
	}
	return nil
}
