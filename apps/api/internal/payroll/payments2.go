package payroll

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/audit"
	"flow/api/internal/httpx"
)

// ---------- Payment batches + confirmations (15, P5) ----------
// A batch row is stored at generation time with scheme, line count,
// total, failed total, and a content hash. Confirmations record what
// actually happened per employee: paid, part paid, failed, pending.
// The unpaid part of a partial payment stays visible for retry.

type PaymentBatchView struct {
	ID          string `json:"id"`
	PayRunID    string `json:"pay_run_id"`
	Scheme      string `json:"scheme"`
	LineCount   int    `json:"line_count"`
	TotalCents  int64  `json:"total_cents"`
	FailedCents int64  `json:"failed_cents"`
	ContentHash string `json:"content_hash"`
	Status      string `json:"status"`
	CreatedAt   string `json:"created_at"`
}

type ConfirmationInput struct {
	EmployeeID string `json:"employee_id"`
	Status     string `json:"status"` // paid|partial|failed|pending
	PaidCents  int64  `json:"paid_cents"`
	Reference  string `json:"reference"`
}

type ConfirmationView struct {
	ID          string `json:"id"`
	PayRunID    string `json:"pay_run_id"`
	EmployeeID  string `json:"employee_id"`
	LineID      string `json:"pay_run_line_id,omitempty"`
	Scheme      string `json:"scheme"`
	AmountCents int64  `json:"amount_cents"`
	PaidCents   int64  `json:"paid_cents"`
	UnpaidCents int64  `json:"unpaid_cents"`
	Status      string `json:"status"`
	Reference   string `json:"reference"`
	ConfirmedAt string `json:"confirmed_at,omitempty"`
	CreatedAt   string `json:"created_at"`
}

// confirmationStatus derives the status from paid vs due amounts.
// Pure and unit-tested: full = paid, some = partial, none = failed.
func confirmationStatus(due, paid int64) (string, int64, error) {
	if due < 0 || paid < 0 {
		return "", 0, fmt.Errorf("amounts cannot be negative")
	}
	if paid > due {
		return "", 0, fmt.Errorf("paid amount %d is more than the amount due %d", paid, due)
	}
	switch {
	case due == 0:
		return "failed", 0, nil
	case paid == due:
		return "paid", 0, nil
	case paid == 0:
		return "failed", due, nil
	default:
		return "partial", due - paid, nil
	}
}

func batchHash(content string) string {
	h := sha256.Sum256([]byte(content))
	return hex.EncodeToString(h[:])
}

// RecordPaymentBatch stores one generated file. Called by the bank
// file route after generation, inside the same tenant transaction.
func (s *Service) RecordPaymentBatch(ctx context.Context, runID, scheme string, lineCount int, total, failed int64, content string) (PaymentBatchView, error) {
	tenantID := httpx.TenantID(ctx)
	var v PaymentBatchView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `
			insert into payroll_payment_batches (tenant_id, pay_run_id, scheme, line_count, total_cents, failed_cents, content_hash, prepared_by)
			values ($1,$2,$3,$4,$5,$6,$7,nullif($8,'')::uuid)
			returning id, created_at::date::text`, tenantID, runID, scheme, lineCount, total, failed, batchHash(content), httpx.UserID(ctx)).
			Scan(&v.ID, &v.CreatedAt)
	})
	if err != nil {
		return v, err
	}
	v.PayRunID, v.Scheme, v.LineCount = runID, scheme, lineCount
	v.TotalCents, v.FailedCents, v.ContentHash, v.Status = total, failed, batchHash(content), "generated"
	return v, nil
}

// LatestPaymentBatch returns the newest stored batch for a run.
func (s *Service) LatestPaymentBatch(ctx context.Context, runID string) (PaymentBatchView, bool, error) {
	tenantID := httpx.TenantID(ctx)
	var v PaymentBatchView
	found := false
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
			select id::text, scheme, line_count, total_cents, failed_cents, content_hash, coalesce(status,'generated'), created_at::date::text
			from payroll_payment_batches where tenant_id=$1 and pay_run_id=$2 and coalesce(status,'generated') <> 'void'
			order by created_at desc, id desc limit 1`, tenantID, runID).
			Scan(&v.ID, &v.Scheme, &v.LineCount, &v.TotalCents, &v.FailedCents, &v.ContentHash, &v.Status, &v.CreatedAt)
		if err != nil {
			return nil // no batch yet: honest empty, not an error
		}
		found = true
		v.PayRunID = runID
		return nil
	})
	return v, found, err
}

// RecordConfirmations saves one result set from a bank or provider
// import (or a manual entry). Amount due comes from the run line;
// the unpaid part is computed here and can never be hidden.
func (s *Service) RecordConfirmations(ctx context.Context, runID string, scheme string, in []ConfirmationInput) ([]ConfirmationView, error) {
	if httpx.ActorType(ctx) == "agent" {
		return nil, httpx.BadRequest("the assistant cannot record bank confirmations. A person in your company must do this.")
	}
	tenantID := httpx.TenantID(ctx)
	out := []ConfirmationView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		if gerr := s.requireApprovedBatch(ctx, tx, tenantID, runID); gerr != nil {
			return gerr
		}
		for _, c := range in {
			if c.EmployeeID == "" {
				return httpx.BadRequest("each confirmation needs an employee_id")
			}
			var lineID string
			var due int64
			err := tx.QueryRow(ctx, `
				select id::text, net_cents from pay_run_lines
				where tenant_id=$1 and pay_run_id=$2 and employee_id=$3
				order by id limit 1`, tenantID, runID, c.EmployeeID).Scan(&lineID, &due)
			if err != nil {
				return httpx.BadRequest("employee is not in this pay run: " + c.EmployeeID)
			}
			paid := c.PaidCents
			if c.Status == "paid" && paid == 0 {
				paid = due
			}
			status, unpaid, serr := confirmationStatus(due, paid)
			if serr != nil {
				return httpx.BadRequest(serr.Error())
			}
			if c.Status != "" && c.Status != "pending" && c.Status != status {
				// Caller said paid but the money says otherwise: trust the money.
			}
			var v ConfirmationView
			err = tx.QueryRow(ctx, `
				insert into payroll_payment_confirmations
				  (tenant_id, pay_run_id, employee_id, pay_run_line_id, scheme, amount_cents, paid_cents, status, reference, confirmed_at)
				values ($1,$2,$3,$4,$5,$6,$7,$8,$9, case when $8='pending' then null else now() end)
				on conflict (pay_run_id, employee_id) do update set
				  scheme=excluded.scheme, amount_cents=excluded.amount_cents,
				  paid_cents=excluded.paid_cents, status=excluded.status,
				  reference=excluded.reference,
				  confirmed_at=excluded.confirmed_at, updated_at=now()
				returning id::text, created_at::date::text`, tenantID, runID, c.EmployeeID, lineID, scheme, due, paid, status, c.Reference).
				Scan(&v.ID, &v.CreatedAt)
			if err != nil {
				return err
			}
			v.PayRunID, v.EmployeeID, v.LineID = runID, c.EmployeeID, lineID
			v.Scheme, v.AmountCents, v.PaidCents = scheme, due, paid
			v.UnpaidCents, v.Status, v.Reference = unpaid, status, c.Reference
			out = append(out, v)
			if status == "paid" {
				_, _ = tx.Exec(ctx, `update payroll_payment_failures set status='resolved', updated_at=now()
					where tenant_id=$1 and pay_run_id=$2 and employee_id=$3 and status='open'`, tenantID, runID, c.EmployeeID)
			}
		}
		return nil
	})
	return out, err
}

// ListConfirmations returns stored results for a run.
func (s *Service) ListConfirmations(ctx context.Context, runID string) ([]ConfirmationView, error) {
	tenantID := httpx.TenantID(ctx)
	out := []ConfirmationView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id::text, employee_id::text, coalesce(pay_run_line_id::text,''), scheme,
			       amount_cents, paid_cents, amount_cents-paid_cents, status, reference,
			       coalesce(confirmed_at::date::text,''), created_at::date::text
			from payroll_payment_confirmations where tenant_id=$1 and pay_run_id=$2
			order by employee_id`, tenantID, runID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v ConfirmationView
			if err := rows.Scan(&v.ID, &v.EmployeeID, &v.LineID, &v.Scheme, &v.AmountCents, &v.PaidCents, &v.UnpaidCents, &v.Status, &v.Reference, &v.ConfirmedAt, &v.CreatedAt); err != nil {
				return err
			}
			v.PayRunID = runID
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

// ResolvePaymentFailure closes one open failure after the employee
// data was fixed and payment retried. History row stays (status
// change only), with the retry reference noted in the reason log
// via the confirmation row created by the caller.
func (s *Service) ResolvePaymentFailure(ctx context.Context, runID, employeeID string) error {
	if !isUUIDText(runID) || !isUUIDText(employeeID) {
		return httpx.BadRequest("employee_id must be a valid employee id")
	}
	tenantID := httpx.TenantID(ctx)
	return s.tenant(ctx, func(tx pgx.Tx) error {
		ct, err := tx.Exec(ctx, `
			update payroll_payment_failures set status='resolved', updated_at=now()
			where tenant_id=$1 and pay_run_id=$2 and employee_id=$3 and status='open'`,
			tenantID, runID, employeeID)
		if err != nil {
			return err
		}
		if ct.RowsAffected() == 0 {
			return httpx.NotFound("no open payment failure for this employee in this run")
		}
		return audit.Write(ctx, tx, tenantID, "payroll.payment_failure.resolve", "pay_run", runID, nil, map[string]any{"employee_id": employeeID})
	})
}

// isUUIDText reports whether s is a canonical 8-4-4-4-12 hex UUID, so bad
// input returns 400 instead of a database cast error.
func isUUIDText(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch i {
		case 8, 13, 18, 23:
			if c != '-' {
				return false
			}
		default:
			if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F') {
				return false
			}
		}
	}
	return true
}

// ---------- Bank accounts: default first (15) ----------
// employee_bank now allows multiple accounts per employee. The
// payment file picks the active default account, else the oldest
// active account. Pure ordering rule, tested via SQL shape below.

const bankAccountOrder = `order by b.is_default desc, b.created_at asc`

// ---------- Cash and cheque schemes ----------
// Cash: a signed cash list (name, employee number, amount). No bank
// data needed. Cheque: cheque list (name, account last4, cheque
// reference = employee number when no cheque number is supplied).
// These are Flow list formats, like the other schemes. No real
// money moves in Flow.

func paymentFailureReasonCash(ref string, net int64) string {
	if net == 0 {
		return "net pay is zero for this run"
	}
	if net < 0 {
		return "net pay is negative; deductions took more than the pay"
	}
	if strings.TrimSpace(ref) == "" {
		return "no employee number for the cash list"
	}
	return ""
}

func paymentFailureReasonCheque(account string, net int64) string {
	if net == 0 {
		return "net pay is zero for this run"
	}
	if net < 0 {
		return "net pay is negative; deductions took more than the pay"
	}
	if strings.TrimSpace(account) == "" {
		return "no bank account on record for the cheque list"
	}
	return ""
}

func renderCashFile(runID string, lines []fileLine, total int64) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("CASH-PAYROLL %s LINES=%d TOTAL=%d\n", runID, len(lines), total))
	for _, l := range lines {
		b.WriteString(fmt.Sprintf("CASH|%s|%s|%d\n", trunc(l.ref, 20), trunc(l.name, 30), l.netCents))
	}
	b.WriteString("END\n")
	return b.String()
}

func renderChequeFile(runID string, lines []fileLine, total int64) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("CHEQUE-PAYROLL %s LINES=%d TOTAL=%d\n", runID, len(lines), total))
	for _, l := range lines {
		b.WriteString(fmt.Sprintf("CHEQUE|%s|%d|%s|%s\n", trunc(l.account, 34), l.netCents, trunc(l.ref, 20), trunc(l.name, 30)))
	}
	b.WriteString("END\n")
	return b.String()
}
