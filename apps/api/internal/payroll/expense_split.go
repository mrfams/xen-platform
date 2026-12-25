package payroll

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/httpx"
)

// ---------- Wage expense split (17) ----------
// Gross pay is split into salary, allowance, bonus, and other
// earnings from stored component amounts. Each bucket debits its
// own expense account from the journal mapping. Buckets with no
// mapping fall back to wages_expense. The split always sums to
// gross: any remainder lands in salary, never vanishes.

type ExpenseBucket struct {
	AccountKey  string `json:"account_key"` // wages_expense etc. (mapping key)
	Label       string `json:"label"`
	AccountCode string `json:"account_code,omitempty"`
	AmountCents int64  `json:"amount_cents"`
}

// classifyExpenseBucket is pure: component code to mapping key.
// Salary codes land in wages_expense; bonus codes in bonus_expense;
// allowance codes in allowance_expense; everything else follows
// the component definition kind when known, else wages_expense.
func classifyExpenseBucket(code string) string {
	c := strings.ToLower(strings.TrimSpace(code))
	switch {
	case c == "":
		return "wages_expense"
	case strings.Contains(c, "bonus") || strings.Contains(c, "commission") || strings.Contains(c, "thirteenth"):
		return "bonus_expense"
	case strings.Contains(c, "allowance") || strings.Contains(c, "housing") || strings.Contains(c, "transport") ||
		strings.Contains(c, "meal") || strings.Contains(c, "communication") || strings.Contains(c, "medical") ||
		strings.Contains(c, "education") || strings.Contains(c, "utility") || strings.Contains(c, "hardship") ||
		strings.Contains(c, "shift") || strings.Contains(c, "night"):
		return "allowance_expense"
	case strings.Contains(c, "overtime") || strings.Contains(c, "weekend") || strings.Contains(c, "holiday"):
		return "allowance_expense"
	case strings.Contains(c, "salary") || strings.Contains(c, "basic_pay") || strings.Contains(c, "wage"):
		return "wages_expense"
	default:
		return "other_earnings_expense"
	}
}

// splitGrossByExpense is pure: amounts are stored component lines
// (code, cents). Result buckets sum exactly to gross.
func splitGrossByExpense(gross int64, compAmounts []StatutoryAmount) []ExpenseBucket {
	buckets := map[string]int64{}
	var coded int64
	for _, a := range compAmounts {
		if a.Side != "worker" && a.Side != "both" {
			continue
		}
		if a.AmountCents <= 0 {
			continue
		}
		k := classifyExpenseBucket(a.Code)
		if a.AccountCode != "" {
			k = "acct:" + a.AccountCode
		}
		buckets[k] += a.AmountCents
		coded += a.AmountCents
	}
	// Remainder (uncoded gross, e.g. basic pay folded into gross)
	// lands in salary so buckets always tie to gross.
	if rem := gross - coded; rem != 0 {
		buckets["wages_expense"] += rem
	}
	out := []ExpenseBucket{}
	for _, k := range []string{"wages_expense", "allowance_expense", "bonus_expense", "other_earnings_expense"} {
		v := buckets[k]
		if v != 0 {
			out = append(out, ExpenseBucket{AccountKey: k, Label: k, AmountCents: v})
		}
	}
	for k, v := range buckets {
		if strings.HasPrefix(k, "acct:") && v != 0 {
			code := strings.TrimPrefix(k, "acct:")
			out = append(out, ExpenseBucket{AccountKey: k, Label: code, AccountCode: code, AmountCents: v})
		}
	}
	return out
}

// WageExpenseSplitForRun loads stored component amounts for a run
// and returns the expense buckets for journal posting.
func (s *Service) WageExpenseSplitForRun(ctx context.Context, runID string, gross int64) ([]ExpenseBucket, error) {
	tenantID := httpx.TenantID(ctx)
	amts := []StatutoryAmount{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select a.rule_code, a.side, a.amount_cents
			from pay_run_line_amounts a
			join pay_run_lines prl on prl.id=a.pay_run_line_id
			where a.tenant_id=$1 and prl.pay_run_id=$2 and a.rule_code like 'comp:%'`, tenantID, runID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var a StatutoryAmount
			if err := rows.Scan(&a.Code, &a.Side, &a.AmountCents); err != nil {
				return err
			}
			amts = append(amts, a)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	return splitGrossByExpense(gross, amts), nil
}

// compPrefix marks component amount rows inside
// pay_run_line_amounts. Statutory credit queries filter it out;
// expense-split queries filter it in.
const compPrefix = "comp:"

// SplitGrossByExpenseForLine splits one line gross into expense
// buckets from that line's stored component amounts. Codes may
// carry the comp: prefix; it is stripped before classification.
func SplitGrossByExpenseForLine(gross int64, compAmounts []StatutoryAmount) []ExpenseBucket {
	cp := make([]StatutoryAmount, len(compAmounts))
	for i, a := range compAmounts {
		a.Code = strings.TrimPrefix(a.Code, compPrefix)
		cp[i] = a
	}
	return splitGrossByExpense(gross, cp)
}

// ComponentAmountsByLineForRun loads stored comp: amounts grouped
// by pay run line id, for per-line expense journal legs.
func (s *Service) ComponentAmountsByLineForRun(ctx context.Context, runID string) (map[string][]StatutoryAmount, error) {
	tenantID := httpx.TenantID(ctx)
	out := map[string][]StatutoryAmount{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select a.pay_run_line_id::text, a.rule_code, a.side, a.amount_cents, coalesce(a.account_code,'')
			from pay_run_line_amounts a
			join pay_run_lines prl on prl.id=a.pay_run_line_id
			where a.tenant_id=$1 and prl.pay_run_id=$2 and a.rule_code like 'comp:%'`, tenantID, runID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var lineID string
			var a StatutoryAmount
			if err := rows.Scan(&lineID, &a.Code, &a.Side, &a.AmountCents, &a.AccountCode); err != nil {
				return err
			}
			out[lineID] = append(out[lineID], a)
		}
		return rows.Err()
	})
	return out, err
}
