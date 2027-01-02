package app

import (
	"context"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"xeem/api/internal/audit"
	"xeem/api/internal/httpx"
)

// ExportOptions narrows a tenant export. An empty Sections list exports all
// sections. From and To (YYYY-MM-DD, inclusive) filter the audit log only.
type ExportOptions struct {
	From       string   `json:"from,omitempty"`
	To         string   `json:"to,omitempty"`
	Sections   []string `json:"sections,omitempty"`
	AuditLimit int      `json:"audit_limit,omitempty"`
}

var exportSections = map[string]bool{
	"tenant": true, "members": true, "hr": true, "payroll": true,
	"accounting": true, "meta": true, "audit_log": true, "webhooks": true,
}

// exportAliases accepts older or plain names for a section.
var exportAliases = map[string]string{
	"employees": "hr", "people": "hr", "journals": "accounting", "accounts": "accounting",
	"audit": "audit_log", "rules": "meta", "custom_fields": "meta",
}

// ExportTenant returns a full, read-only snapshot of the caller's tenant
// data across the core HR, payroll and accounting tables. Bank account
// numbers are never exported (only last-4 metadata is stored). The result
// is a single JSON document suitable for download and for portability.
func (s *Service) ExportTenant(ctx context.Context, opt ExportOptions) (map[string]any, error) {
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return nil, err
	}
	opt.From = strings.TrimSpace(opt.From)
	opt.To = strings.TrimSpace(opt.To)
	for _, d := range []string{opt.From, opt.To} {
		if d == "" {
			continue
		}
		if _, err := time.Parse("2006-01-02", d); err != nil {
			return nil, httpx.BadRequest("from and to must be YYYY-MM-DD dates")
		}
	}
	if opt.From != "" && opt.To != "" && opt.From > opt.To {
		return nil, httpx.BadRequest("from must be on or before to")
	}
	want := map[string]bool{}
	if len(opt.Sections) > 0 {
		for _, raw := range opt.Sections {
			for _, sec := range strings.Split(raw, ",") {
				sec = strings.ToLower(strings.TrimSpace(sec))
				if sec == "" {
					continue
				}
				if alias, ok := exportAliases[sec]; ok {
					sec = alias
				}
				if !exportSections[sec] {
					return nil, httpx.BadRequest("unknown export section: " + sec)
				}
				want[sec] = true
			}
		}
	}
	if opt.AuditLimit <= 0 {
		opt.AuditLimit = 2000
	}
	if opt.AuditLimit > 5000 {
		opt.AuditLimit = 5000
	}
	section := func(name string) bool { return len(want) == 0 || want[name] }
	from, to := opt.From, opt.To

	tid := httpx.TenantID(ctx)
	uid := httpx.UserID(ctx)
	out := map[string]any{
		"tenant_id": tid,
		"export_options": map[string]any{
			"from": from, "to": to, "sections": opt.Sections, "audit_limit": opt.AuditLimit,
		},
	}
	err := s.Store.WithTenant(ctx, tid, uid, func(tx pgx.Tx) error {
		// Tenant row.
		if section("tenant") {
			trow, err := queryMaps(ctx, tx, `select id::text, name, slug, country, currency, created_at::text from tenants where id=$1`, tid)
			if err != nil {
				return err
			}
			out["tenant"] = firstOrEmpty(trow)
		}

		// Memberships with user identity (email/name only).
		if section("members") {
			mrows, err := queryMaps(ctx, tx, `select m.user_id::text, u.email, u.name, m.role, m.created_at::text from memberships m join users u on u.id=m.user_id where m.tenant_id=$1 order by m.created_at`, tid)
			if err != nil {
				return err
			}
			out["members"] = mrows
		}

		// Core HR.
		if section("hr") {
			for _, spec := range []struct {
				key, sql string
			}{
				{"employees", `select id::text, first_name, last_name, email, phone, status, start_date::text, end_date::text, custom_fields, created_at::text from employees where tenant_id=$1 order by created_at`},
				{"employment_terms", `select id::text, employee_id::text, kind, amount_cents, hours_per_period::text, fte::text, pay_frequency, effective_from::text, effective_to::text from employment_terms where tenant_id=$1 order by created_at`},
				{"employee_bank", `select id::text, employee_id::text, account_holder, routing_last4, account_last4, created_at::text from employee_bank where tenant_id=$1`},
				{"departments", `select id::text, name, code, manager_employee_id::text, cost_center_id::text, entity_id::text, created_at::text from departments where tenant_id=$1`},
				{"cost_centers", `select id::text, code, name, owner_employee_id::text, department_id::text, active, created_at::text from cost_centers where tenant_id=$1`},
				{"projects", `select id::text, code, name, owner_employee_id::text, active, created_at::text from projects where tenant_id=$1`},
				{"entities", `select id::text, code, name, country, currency, fiscal_year_start_month, parent_id::text, active, created_at::text from legal_entities where tenant_id=$1`},
				{"positions", `select id::text, code, title, department_id::text, entity_id::text, job_level, fte::text, employee_id::text, active, created_at::text from positions where tenant_id=$1`},
				{"time_entries", `select id::text, employee_id::text, work_date::text, hours::text, kind, note, created_at::text from time_entries where tenant_id=$1`},
				{"leave_requests", `select id::text, employee_id::text, kind, start_date::text, end_date::text, status, created_at::text from leave_requests where tenant_id=$1`},
				{"employee_documents", `select id::text, employee_id::text, doc_type, title, issuer, issue_date::text, expiry_date::text, reference, note, created_at::text from employee_documents where tenant_id=$1`},
				{"public_holidays", `select id::text, country, region, name, holiday_date::text, recurring from public_holidays where tenant_id=$1`},
			} {
				rows, qerr := queryMaps(ctx, tx, spec.sql, tid)
				if qerr != nil {
					return qerr
				}
				out[spec.key] = rows
			}
		}

		// Payroll.
		if section("payroll") {
			for _, spec := range []struct {
				key, sql string
			}{
				{"pay_elements", `select id::text, code, name, kind, taxable, account_code, active from pay_elements where tenant_id=$1 or tenant_id is null`},
				{"pay_cycles", `select id::text, frequency, anchor_date::text, label from pay_cycles where tenant_id=$1`},
				{"pay_runs", `select id::text, cycle_id::text, label, period_start::text, period_end::text, pay_date::text, status, totals, journal_id::text, created_at::text from pay_runs where tenant_id=$1 order by period_start desc`},
				{"pay_run_lines", `select id::text, pay_run_id::text, employee_id::text, gross_cents, pretax_cents, federal_tax_cents, state_tax_cents, fica_cents, other_deductions_cents, employer_cost_cents, net_cents, breakdown from pay_run_lines where tenant_id=$1`},
			} {
				rows, qerr := queryMaps(ctx, tx, spec.sql, tid)
				if qerr != nil {
					return qerr
				}
				out[spec.key] = rows
			}
		}

		// Accounting.
		if section("accounting") {
			for _, spec := range []struct {
				key, sql string
			}{
				{"periods", `select id::text, label, start_date::text, end_date::text, status from periods where tenant_id=$1`},
				{"accounts", `select id::text, code, name, type, normal, parent_code, active from accounts where tenant_id=$1`},
				{"journals", `select id::text, number, period_id::text, journal_date::text, memo, status, source_type, source_id, created_at::text from journals where tenant_id=$1 order by journal_date desc`},
				{"journal_lines", `select id::text, journal_id::text, account_id::text, debit_cents, credit_cents, memo from journal_lines where tenant_id=$1`},
				{"invoices", `select id::text, number, customer_name, customer_email, issue_date::text, due_date::text, status, currency, memo, created_at::text from invoices where tenant_id=$1`},
				{"invoice_lines", `select id::text, invoice_id::text, description, quantity::text, unit_cents, tax_cents from invoice_lines where tenant_id=$1`},
				{"bills", `select id::text, number, vendor_name, issue_date::text, due_date::text, status, currency, memo, created_at::text from bills where tenant_id=$1`},
				{"bill_lines", `select id::text, bill_id::text, description, quantity::text, unit_cents from bill_lines where tenant_id=$1`},
				{"payments", `select id::text, kind, invoice_id::text, bill_id::text, amount_cents, paid_date::text, method, created_at::text from payments where tenant_id=$1`},
			} {
				rows, qerr := queryMaps(ctx, tx, spec.sql, tid)
				if qerr != nil {
					return qerr
				}
				out[spec.key] = rows
			}
		}

		// Meta + rules.
		if section("meta") {
			for _, spec := range []struct {
				key, sql string
			}{
				{"object_defs", `select key, label, is_core from object_defs where tenant_id=$1`},
				{"field_defs", `select object_key, key, label, type, required, is_core from field_defs where tenant_id=$1`},
				{"rules", `select id::text, code, scope, module, coalesce(country,''), coalesce(region,''), status, created_at::text from rules where tenant_id=$1 or tenant_id is null`},
			} {
				rows, qerr := queryMaps(ctx, tx, spec.sql, tid)
				if qerr != nil {
					return qerr
				}
				out[spec.key] = rows
			}
		}

		// Audit log (capped, optional inclusive date range).
		if section("audit_log") {
			arows, err := queryMaps(ctx, tx, `
				select id::text, actor_type, actor_id::text, action, entity_type, entity_id, request_id, created_at::text
				from audit_log
				where tenant_id=$1
				  and ($2 = '' or created_at >= $2::date)
				  and ($3 = '' or created_at < ($3::date + interval '1 day'))
				order by created_at desc limit $4`, tid, from, to, opt.AuditLimit)
			if err != nil {
				return err
			}
			out["audit_log"] = arows
		}

		// Webhooks.
		if section("webhooks") {
			wrows, err := queryMaps(ctx, tx, `select id::text, url, events, active, created_at::text from webhooks where tenant_id=$1`, tid)
			if err != nil {
				return err
			}
			out["webhooks"] = wrows
		}

		return nil
	})
	if err != nil {
		return nil, err
	}
	// Audit the export itself.
	_ = s.Store.WithTenant(ctx, tid, uid, func(tx pgx.Tx) error {
		return audit.Write(ctx, tx, tid, "tenant.export", "tenant", tid, nil,
			map[string]any{"from": from, "to": to, "sections": opt.Sections, "audit_limit": opt.AuditLimit})
	})
	return out, nil
}

// queryMaps runs a read-only query and returns each row as a name -> value
// map so the export can be encoded as JSON without fixed structs.
func queryMaps(ctx context.Context, tx pgx.Tx, sql string, args ...any) ([]map[string]any, error) {
	rows, err := tx.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	fields := rows.FieldDescriptions()
	out := []map[string]any{}
	for rows.Next() {
		vals, err := rows.Values()
		if err != nil {
			return nil, err
		}
		m := make(map[string]any, len(fields))
		for i, f := range fields {
			v := vals[i]
			if b, ok := v.([]byte); ok {
				v = string(b)
			}
			m[f.Name] = v
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func firstOrEmpty(rows []map[string]any) map[string]any {
	if len(rows) == 0 {
		return map[string]any{}
	}
	return rows[0]
}
