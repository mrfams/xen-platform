package accounting

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"xeem/api/internal/httpx"
)

// CloseItem is one check on the month-end close list. Attention items have a
// count above zero; Fix names the screen that clears it.
type CloseItem struct {
	Key     string `json:"key"`
	Label   string `json:"label"`
	Detail  string `json:"detail"`
	Count   int    `json:"count"`
	Status  string `json:"status"` // "ok" or "attention"
	Fix     string `json:"fix,omitempty"`
	FixHref string `json:"fix_href,omitempty"`
}

// CloseChecklist is the month-end view: what still needs a person before the
// period can be locked.
type CloseChecklist struct {
	AsOf        string       `json:"as_of"`
	Items       []CloseItem  `json:"items"`
	Attention   int          `json:"attention"`
	Ready       bool         `json:"ready"`
	OpenPeriods []OpenPeriod `json:"open_periods"`
}

// OpenPeriod is an open period that has already ended, so it can be locked.
type OpenPeriod struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	End   string `json:"end_date"`
}

func item(key, label, detail string, count int, fix, href string) CloseItem {
	st := "ok"
	if count > 0 {
		st = "attention"
	}
	return CloseItem{Key: key, Label: label, Detail: detail, Count: count, Status: st, Fix: fix, FixHref: href}
}

// BSLine is one balance-sheet row: an account and its amount in its normal
// direction.
type BSLine struct {
	Code   string `json:"code"`
	Name   string `json:"name"`
	Type   string `json:"type"`
	Amount int64  `json:"amount_cents"`
}

// BuildBalanceSheet turns trial-balance rows into the balance-sheet totals.
// Assets are debit-positive; liabilities, equity, and income are
// credit-positive. Retained earnings is income minus expense, so the equation
// assets = liabilities + equity + retained must hold for any balanced ledger.
// It is pure, so the equation is easy to test.
func BuildBalanceSheet(rows []ReportRow) (assets, liab, equity, retained int64, lines []BSLine, balanced bool) {
	var revenue, expense int64
	lines = []BSLine{}
	for _, row := range rows {
		var amt int64
		switch row.Type {
		case "asset":
			amt = row.Debit - row.Credit
			assets += amt
		case "liability":
			amt = row.Credit - row.Debit
			liab += amt
		case "equity":
			amt = row.Credit - row.Debit
			equity += amt
		case "income":
			amt = row.Credit - row.Debit
			revenue += amt
		case "expense":
			amt = row.Debit - row.Credit
			expense += amt
		default:
			continue
		}
		if amt != 0 {
			lines = append(lines, BSLine{Code: row.Code, Name: row.Name, Type: row.Type, Amount: amt})
		}
	}
	retained = revenue - expense
	return assets, liab, equity, retained, lines, assets == liab+equity+retained
}

// PLRange sums income and expense for a closed date range. Ledger entries
// only count once, so a range P&L can be compared with the month before.
func (s *Service) PLRange(ctx context.Context, from, to string) (revenue, expense int64, err error) {
	tid := httpx.TenantID(ctx)
	err = s.tenant(ctx, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `
			select
			  coalesce(sum(case when a.type='income' then jl.credit_cents - jl.debit_cents else 0 end),0),
			  coalesce(sum(case when a.type='expense' then jl.debit_cents - jl.credit_cents else 0 end),0)
			from journal_lines jl
			join journals j on j.id=jl.journal_id
			join accounts a on a.id=jl.account_id
			where jl.tenant_id=$1 and j.status in ('posted','reversed')
			  and j.journal_date >= $2::date and j.journal_date <= $3::date`,
			tid, from, to).Scan(&revenue, &expense)
	})
	return revenue, expense, err
}

// PreviousRange returns the window of the same length that ends the day
// before from. Used for the month-on-month comparison.
func PreviousRange(from, to string) (string, string, error) {
	f, err := time.Parse("2006-01-02", from)
	if err != nil {
		return "", "", err
	}
	t, err := time.Parse("2006-01-02", to)
	if err != nil {
		return "", "", err
	}
	if t.Before(f) {
		return "", "", httpx.BadRequest("to must be on or after from")
	}
	days := int(t.Sub(f).Hours()/24) + 1
	prevTo := f.AddDate(0, 0, -1)
	prevFrom := prevTo.AddDate(0, 0, -(days - 1))
	return prevFrom.Format("2006-01-02"), prevTo.Format("2006-01-02"), nil
}

// CloseChecklist answers one question: is this month ready to lock? It only
// reads. A person still locks the period, which writes an audit row.
func (s *Service) CloseChecklist(ctx context.Context, asOf string) (CloseChecklist, error) {
	if asOf == "" {
		asOf = time.Now().UTC().Format("2006-01-02")
	}
	out := CloseChecklist{AsOf: asOf, Items: []CloseItem{}, OpenPeriods: []OpenPeriod{}}
	tenantID := httpx.TenantID(ctx)
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		// A failed check must not look like a pass: keep the first error and
		// hand it back at the end.
		var firstErr error
		count := func(q string, args ...any) int {
			var n int
			if err := tx.QueryRow(ctx, q, args...).Scan(&n); err != nil {
				if firstErr == nil {
					firstErr = err
				}
				return 0
			}
			return n
		}

		draftBills := count(`select count(*) from bills where tenant_id=$1 and status='draft'`, tenantID)
		out.Items = append(out.Items, item("draft_bills", "Bills still in draft",
			"A draft bill is not in the ledger yet. Approve or delete it.", draftBills,
			"Open bills", "/records"))

		payRuns := count(`select count(*) from pay_runs where tenant_id=$1 and status in ('draft','calculated','pending_approval','approved')`, tenantID)
		out.Items = append(out.Items, item("pay_runs_open", "Pay runs not posted",
			"A pay run that is not posted has no journal in the ledger.", payRuns,
			"Open pay runs", "/records"))

		unmatched := count(`select count(*) from bank_lines where tenant_id=$1 and matched_journal_id is null`, tenantID)
		out.Items = append(out.Items, item("bank_unmatched", "Bank lines not matched",
			"Each imported bank line should match one journal, or be marked as a fee or transfer.", unmatched,
			"Bank reconciliation", "/records"))

		noJournal := count(`select count(*) from invoices where tenant_id=$1 and status in ('sent','partial') and journal_id is null`, tenantID)
		out.Items = append(out.Items, item("invoices_no_journal", "Sent invoices with no journal",
			"A sent invoice should have a posted journal, so revenue is in the ledger.", noJournal,
			"Invoices", "/records"))

		claims := count(`select count(*) from expense_claims where tenant_id=$1 and status='approved'`, tenantID)
		out.Items = append(out.Items, item("claims_approved", "Approved claims not paid",
			"Approved claims are a known cost. Pay them or leave them for next month.", claims,
			"Expense claims", "/records"))

		// A period that ended but is still open means the month was never locked.
		rows, qerr := tx.Query(ctx, `
			select id::text, label, end_date::text from periods
			where tenant_id=$1 and status='open' and end_date < $2::date
			order by end_date`, tenantID, asOf)
		if qerr != nil {
			return qerr
		}
		for rows.Next() {
			var p OpenPeriod
			if err := rows.Scan(&p.ID, &p.Label, &p.End); err != nil {
				rows.Close()
				return err
			}
			out.OpenPeriods = append(out.OpenPeriods, p)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		out.Items = append(out.Items, item("periods_open", "Ended periods still open",
			"Lock a period to stop changes to a month that is already reported.", len(out.OpenPeriods),
			"Lock the period below", ""))

		var covers int
		if err := tx.QueryRow(ctx, `
			select count(*) from periods
			where tenant_id=$1 and start_date <= $2::date and end_date >= $2::date`, tenantID, asOf).Scan(&covers); err != nil && firstErr == nil {
			firstErr = err
		}
		missing := 0
		if covers == 0 {
			missing = 1
		}
		out.Items = append(out.Items, item("period_covers", "A period covers this date",
			"Payroll and journals need a period on the posting date.", missing,
			"Add a period", "/records"))

		var debits, credits int64
		if err := tx.QueryRow(ctx, `
			select coalesce(sum(jl.debit_cents),0), coalesce(sum(jl.credit_cents),0)
			from journal_lines jl join journals j on j.id=jl.journal_id
			where jl.tenant_id=$1 and j.status in ('posted','reversed') and j.journal_date <= $2::date`,
			tenantID, asOf).Scan(&debits, &credits); err != nil && firstErr == nil {
			firstErr = err
		}
		unbalanced := 0
		if debits != credits {
			unbalanced = 1
		}
		out.Items = append(out.Items, item("ledger_balanced", "Ledger balances",
			"Total debits must equal total credits up to this date.", unbalanced,
			"Trial balance", "/records"))
		return firstErr
	})
	if err != nil {
		return out, err
	}
	for _, it := range out.Items {
		if it.Status == "attention" {
			out.Attention++
		}
	}
	out.Ready = out.Attention == 0
	return out, nil
}
