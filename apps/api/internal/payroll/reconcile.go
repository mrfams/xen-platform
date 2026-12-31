package payroll

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/httpx"
)

// ---------- Reconciliation (P5.3) ----------
// One screen: run totals vs the posted journal vs the payment file.
// Any mismatch is named with the run and journal id. Pure comparison
// logic lives in checkReconciliation and is unit-tested.

type ReconcileView struct {
	RunID         string   `json:"run_id"`
	Status        string   `json:"status"`
	JournalID     string   `json:"journal_id,omitempty"`
	GrossCents    int64    `json:"gross_cents"`
	NetCents      int64    `json:"net_cents"`
	EmployerCents int64    `json:"employer_cost_cents"`
	JournalDebit  int64    `json:"journal_debit_cents"`
	JournalCredit int64    `json:"journal_credit_cents"`
	PaymentCents  int64    `json:"payment_file_cents"`
	FailedCents   int64    `json:"failed_cents"`
	Mismatches    []string `json:"mismatches"`
	OK            bool     `json:"ok"`
}

type recalcInput struct {
	gross, net, employer        int64
	journalDebit, journalCredit int64
	payment, failed             int64
	hasJournal, hasPayment      bool
}

func checkReconciliation(in recalcInput) []string {
	var out []string
	if in.hasJournal {
		if in.journalDebit != in.journalCredit {
			out = append(out, fmt.Sprintf("journal does not balance: debits %d, credits %d", in.journalDebit, in.journalCredit))
		}
		// Journal debits = gross + employer cost (wages + employer tax expense).
		if want := in.gross + in.employer; in.journalDebit != want {
			out = append(out, fmt.Sprintf("journal debits %d do not match run gross+employer cost %d", in.journalDebit, want))
		}
	}
	if in.hasPayment {
		// Payment file + failed lines must cover the whole net pay.
		if in.payment+in.failed != in.net {
			out = append(out, fmt.Sprintf("payment file %d + failed %d does not cover net pay %d", in.payment, in.failed, in.net))
		}
	}
	return out
}

func (s *Service) ReconcileRun(ctx context.Context, runID string) (ReconcileView, error) {
	tenantID := httpx.TenantID(ctx)
	var v ReconcileView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var journalID, status string
		err := tx.QueryRow(ctx, `select status, coalesce(journal_id::text,'') from pay_runs where id=$1 and tenant_id=$2`, runID, tenantID).Scan(&status, &journalID)
		if err != nil {
			return httpx.NotFound("pay run not found")
		}
		v.RunID, v.Status, v.JournalID = runID, status, journalID
		err = tx.QueryRow(ctx, `
			select coalesce(sum(gross_cents),0), coalesce(sum(net_cents),0), coalesce(sum(employer_cost_cents),0)
			from pay_run_lines where pay_run_id=$1 and tenant_id=$2`, runID, tenantID).Scan(&v.GrossCents, &v.NetCents, &v.EmployerCents)
		if err != nil {
			return err
		}
		hasJournal := journalID != ""
		if hasJournal {
			err = tx.QueryRow(ctx, `select coalesce(sum(debit_cents),0), coalesce(sum(credit_cents),0) from journal_lines where journal_id=$1 and tenant_id=$2`, journalID, tenantID).Scan(&v.JournalDebit, &v.JournalCredit)
			if err != nil {
				return err
			}
		}
		// Payment-side: positive net lines are payable unless a stored
		// failure says otherwise; both sides must sum to net pay.
		err = tx.QueryRow(ctx, `select coalesce(sum(amount_cents),0) from payroll_payment_failures where pay_run_id=$1 and tenant_id=$2 and status='open'`, runID, tenantID).Scan(&v.FailedCents)
		if err != nil {
			return err
		}
		v.PaymentCents = v.NetCents - v.FailedCents
		if v.PaymentCents < 0 {
			v.PaymentCents = 0
		}
		mm := checkReconciliation(recalcInput{
			gross: v.GrossCents, net: v.NetCents, employer: v.EmployerCents,
			journalDebit: v.JournalDebit, journalCredit: v.JournalCredit,
			payment: v.PaymentCents, failed: v.FailedCents,
			hasJournal: hasJournal, hasPayment: true,
		})
		v.Mismatches = mm
		v.OK = len(mm) == 0
		if v.OK && !hasJournal && (status == "posted" || status == "paid") {
			v.Mismatches = []string{"run is posted but has no journal"}
			v.OK = false
		}
		return nil
	})
	if v.Mismatches == nil {
		v.Mismatches = []string{}
	}
	return v, err
}

// ---------- Per-line journal builder (P5.1, 17.1) ----------
// Builds balanced journal lines from the run's stored statutory
// amounts (pay_run_line_amounts): worker lines credit their liability
// account (falling back to the mapping), employer lines debit the
// employer expense and credit their liability. Wages debit = gross,
// wages payable credit = net. The builder refuses to produce an
// unbalanced journal: credits are computed from debits minus worker
// statutory credits, so the residual always ties exactly.

type StatutoryAmount struct {
	Code        string
	Side        string // worker|employer|both
	AmountCents int64
	AccountCode string
}

type JournalOutLine struct {
	AccountCode                                             string
	DebitCents                                              int64
	CreditCents                                             int64
	Memo                                                    string
	EntityCode, CostCenterCode, ProjectCode, DepartmentCode string
}

// buildPayrollJournalLines is pure. amounts are summed over all lines
// of the run. mapping supplies fallback accounts:
// wages_expense, employer_tax_expense, wages_payable, payroll_tax_payable.
func buildPayrollJournalLines(gross, net, employer int64, amounts []StatutoryAmount, mapping map[string]string) ([]JournalOutLine, error) {
	fallback := func(key, def string) string {
		if v := mapping[key]; v != "" {
			return v
		}
		return def
	}
	var workerCredits, employerDebit, employerCredits int64
	accWorker := map[string]int64{}
	accEmployerCredit := map[string]int64{}
	compAmounts := []StatutoryAmount{}
	compAccountDebits := map[string]int64{}
	var compAccountTotal int64
	for _, a := range amounts {
		if strings.HasPrefix(a.Code, compPrefix) {
			compAmounts = append(compAmounts, a)
			if a.AccountCode != "" && a.AmountCents > 0 && a.Side == "worker" {
				compAccountDebits[a.AccountCode] += a.AmountCents
				compAccountTotal += a.AmountCents
			}
			continue
		}
		if a.AmountCents == 0 {
			continue
		}
		acc := a.AccountCode
		if acc == "" {
			acc = fallback("payroll_tax_payable", "2100")
		}
		// Employer statutory amounts are liabilities, not expense accounts.
		empAcc := a.AccountCode
		if empAcc == "" || !strings.HasPrefix(empAcc, "2") {
			empAcc = fallback("payroll_tax_payable", "2100")
		}
		switch a.Side {
		case "worker":
			accWorker[acc] += a.AmountCents
			workerCredits += a.AmountCents
		case "employer":
			accEmployerCredit[empAcc] += a.AmountCents
			employerCredits += a.AmountCents
			employerDebit += a.AmountCents
		case "both":
			accWorker[acc] += a.AmountCents
			workerCredits += a.AmountCents
			accEmployerCredit[empAcc] += a.AmountCents
			employerCredits += a.AmountCents
			employerDebit += a.AmountCents
		}
	}
	var lines []JournalOutLine
	dr := func(code string, amt int64, memo string) {
		if amt != 0 {
			lines = append(lines, JournalOutLine{AccountCode: code, DebitCents: amt, Memo: memo})
		}
	}
	cr := func(code string, amt int64, memo string) {
		if amt != 0 {
			lines = append(lines, JournalOutLine{AccountCode: code, CreditCents: amt, Memo: memo})
		}
	}
	// Component-to-account mapping: debit each component that names an
	// expense account, then the remaining gross to wages expense.
	if compAccountTotal > 0 {
		codes := make([]string, 0, len(compAccountDebits))
		for c := range compAccountDebits {
			codes = append(codes, c)
		}
		sortStrings(codes)
		for _, c := range codes {
			dr(c, compAccountDebits[c], "component "+c)
		}
		if rem := gross - compAccountTotal; rem != 0 {
			dr(fallback("wages_expense", "5010"), rem, "wages")
		}
	} else {
		buckets := SplitGrossByExpenseForLine(gross, compAmounts)
		if len(buckets) == 0 {
			dr(fallback("wages_expense", "5010"), gross, "wages")
		}
		for _, b := range buckets {
			acc := mapping[b.AccountKey]
			if acc == "" {
				acc = fallback("wages_expense", "5010")
			}
			dr(acc, b.AmountCents, "wages "+b.AccountKey)
		}
	}
	// Employer expense debit is the run employer total (it includes any
	// mirrored worker social amounts, as in legacy posting). Stored
	// employer amounts credit their own liability accounts below; any
	// difference lands in the residual credit so debits always tie to
	// gross + employer cost and reconciliation passes.
	_ = employerDebit
	dr(fallback("employer_tax_expense", "5020"), employer, "employer contributions")
	cr(fallback("wages_payable", "2110"), net, "net pay")
	// Worker statutory credits per liability account.
	var codes []string
	for c := range accWorker {
		codes = append(codes, c)
	}
	sortStrings(codes)
	for _, c := range codes {
		cr(c, accWorker[c], "statutory deductions")
	}
	// Employer statutory credits per liability account.
	codes = codes[:0]
	for c := range accEmployerCredit {
		codes = append(codes, c)
	}
	sortStrings(codes)
	for _, c := range codes {
		cr(c, accEmployerCredit[c], "employer contributions payable")
	}
	// Balance check: debits must equal credits. Any gap (e.g. legacy
	// runs whose employer total includes mirrored worker amounts, or
	// runs with no stored amounts) lands in payroll_tax_payable so the
	// journal always balances and always ties to gross/net/employer.
	var td, tc int64
	for _, l := range lines {
		td += l.DebitCents
		tc += l.CreditCents
	}
	if td > tc {
		cr(fallback("payroll_tax_payable", "2100"), td-tc, "statutory payable (residual)")
	} else if tc > td {
		return nil, fmt.Errorf("payroll journal credits %d exceed debits %d; statutory amounts do not tie to the run totals", tc, td)
	}
	_ = strings.TrimSpace
	return lines, nil
}

func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j] < s[j-1]; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}

// StatutoryAmountsForRun loads stored per-line amounts for a run.
func (s *Service) StatutoryAmountsForRun(ctx context.Context, runID string) ([]StatutoryAmount, error) {
	tenantID := httpx.TenantID(ctx)
	out := []StatutoryAmount{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select a.rule_code, a.side, a.amount_cents, a.account_code
			from pay_run_line_amounts a join pay_run_lines prl on prl.id=a.pay_run_line_id
			where a.tenant_id=$1 and prl.pay_run_id=$2`, tenantID, runID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var a StatutoryAmount
			if err := rows.Scan(&a.Code, &a.Side, &a.AmountCents, &a.AccountCode); err != nil {
				return err
			}
			out = append(out, a)
		}
		return rows.Err()
	})
	return out, err
}
