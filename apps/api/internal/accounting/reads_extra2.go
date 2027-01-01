package accounting

import (
	"context"

	"flow/api/internal/httpx"
	"github.com/jackc/pgx/v5"
)

// mapRows runs a tenant-scoped select and returns each row as a map keyed by
// result column name. Queries must cast non-JSON-native types (dates, numeric,
// uuid) to text so API output stays stable.
func (s *Service) mapRows(ctx context.Context, query string, args ...any) ([]map[string]any, error) {
	out := []map[string]any{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, query, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		fds := rows.FieldDescriptions()
		for rows.Next() {
			vals, err := rows.Values()
			if err != nil {
				return err
			}
			m := make(map[string]any, len(fds))
			for i, fd := range fds {
				m[fd.Name] = vals[i]
			}
			out = append(out, m)
		}
		return rows.Err()
	})
	return out, err
}

// ListBudgets returns budgets with line counts and planned totals.
func (s *Service) ListBudgets(ctx context.Context) ([]map[string]any, error) {
	return s.mapRows(ctx, `
		select b.id::text as id, b.name, b.year, b.status, b.created_at::text as created_at,
		  (select count(*) from budget_lines l where l.tenant_id=b.tenant_id and l.budget_id=b.id) as lines,
		  coalesce((select sum(l.amount_cents) from budget_lines l where l.tenant_id=b.tenant_id and l.budget_id=b.id),0)::bigint as planned_cents
		from budgets b where b.tenant_id=$1 order by b.year desc, b.name limit 200`, httpx.TenantID(ctx))
}

// ListPurchaseOrders returns purchase orders with line counts.
func (s *Service) ListPurchaseOrders(ctx context.Context) ([]map[string]any, error) {
	return s.mapRows(ctx, `
		select po.id::text as id, po.number, po.vendor_name, po.issue_date::text as issue_date, po.status, po.currency,
		  (select count(*) from purchase_order_lines l where l.tenant_id=po.tenant_id and l.purchase_order_id=po.id) as lines
		from purchase_orders po where po.tenant_id=$1 order by po.issue_date desc, po.number limit 200`, httpx.TenantID(ctx))
}

// ListGoodsReceipts returns goods receipts with their purchase order number.
func (s *Service) ListGoodsReceipts(ctx context.Context) ([]map[string]any, error) {
	return s.mapRows(ctx, `
		select g.id::text as id, g.number, g.purchase_order_id::text as purchase_order_id, coalesce(po.number,'') as purchase_order_number,
		  g.receipt_date::text as receipt_date, g.status
		from goods_receipts g
		left join purchase_orders po on po.id=g.purchase_order_id and po.tenant_id=g.tenant_id
		where g.tenant_id=$1 order by g.receipt_date desc, g.number limit 200`, httpx.TenantID(ctx))
}

// ListInventoryItems returns inventory items.
func (s *Service) ListInventoryItems(ctx context.Context) ([]map[string]any, error) {
	return s.mapRows(ctx, `
		select id::text as id, code, name, valuation_method, unit, active
		from inventory_items where tenant_id=$1 order by code limit 200`, httpx.TenantID(ctx))
}

// ListRecurringInvoices returns recurring invoice schedules.
func (s *Service) ListRecurringInvoices(ctx context.Context) ([]map[string]any, error) {
	return s.mapRows(ctx, `
		select id::text as id, code, customer_name, frequency, next_date::text as next_date,
		  coalesce(last_run_date::text,'') as last_run_date, terms_days, active
		from recurring_invoices where tenant_id=$1 order by active desc, next_date limit 200`, httpx.TenantID(ctx))
}

// ListIntercompanyLoans returns intercompany loans.
func (s *Service) ListIntercompanyLoans(ctx context.Context) ([]map[string]any, error) {
	return s.mapRows(ctx, `
		select id::text as id, code, lender_entity_code, borrower_entity_code, currency, principal_cents, rate_bps,
		  start_date::text as start_date, coalesce(due_date::text,'') as due_date, status
		from intercompany_loans where tenant_id=$1 order by start_date desc, code limit 200`, httpx.TenantID(ctx))
}

// ListDunningLevels returns dunning levels ordered by level.
func (s *Service) ListDunningLevels(ctx context.Context) ([]map[string]any, error) {
	return s.mapRows(ctx, `
		select id::text as id, code, level, min_days_overdue, message
		from dunning_levels where tenant_id=$1 order by level limit 200`, httpx.TenantID(ctx))
}

// ListAPPolicies returns accounts-payable control policies.
func (s *Service) ListAPPolicies(ctx context.Context) ([]map[string]any, error) {
	return s.mapRows(ctx, `
		select id::text as id, code, threshold_cents, required_approvals, require_distinct, maker_checker, active
		from ap_policies where tenant_id=$1 order by code limit 200`, httpx.TenantID(ctx))
}

// ListImportBatches returns recent CSV import batches.
func (s *Service) ListImportBatches(ctx context.Context) ([]map[string]any, error) {
	return s.mapRows(ctx, `
		select id::text as id, kind, status, total_rows, ok_rows, error_rows, created_at::text as created_at
		from import_batches where tenant_id=$1 order by created_at desc limit 100`, httpx.TenantID(ctx))
}

// ListBankImportRules returns bank statement auto-match rules.
func (s *Service) ListBankImportRules(ctx context.Context) ([]map[string]any, error) {
	return s.mapRows(ctx, `
		select id::text as id, code, contains_text, account_code, active
		from bank_import_rules where tenant_id=$1 order by code limit 200`, httpx.TenantID(ctx))
}
