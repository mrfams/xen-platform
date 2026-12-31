package payroll

import (
	"context"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/audit"
	"flow/api/internal/httpx"
)

// ArrearsPostInput records a pay change for a period that was already paid,
// and puts the difference into the next pay run as an approved input.
type ArrearsPostInput struct {
	EmployeeID      string `json:"employee_id"`
	OldPeriodCents  int64  `json:"old_period_cents"`
	NewPeriodCents  int64  `json:"new_period_cents"`
	PeriodStart     string `json:"period_start"`      // the period already paid
	PeriodEnd       string `json:"period_end"`        // the period already paid
	EffectiveFrom   string `json:"effective_from"`    // when the new rate starts
	NextPeriodStart string `json:"next_period_start"` // the run that should pay it
	NextPeriodEnd   string `json:"next_period_end"`   // the run that should pay it
	Note            string `json:"note"`
}

// PostArrearsInput works out the arrears for a paid period split at a pay
// change and saves one approved payroll input in the next period, so the next
// calculated run pays it once and consumes it. Positive arrears become an
// earning; negative arrears become a deduction. The same employee and next
// period cannot be posted twice.
func (s *Service) PostArrearsInput(ctx context.Context, in ArrearsPostInput) (map[string]any, error) {
	if httpx.ActorType(ctx) == "agent" {
		return nil, httpx.Forbidden("the agent cannot post arrears. A person must do it.")
	}
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return nil, err
	}
	if in.EmployeeID == "" {
		return nil, httpx.BadRequest("employee_id required")
	}
	for _, d := range []struct{ name, val string }{
		{"next_period_start", in.NextPeriodStart}, {"next_period_end", in.NextPeriodEnd},
	} {
		if _, err := time.Parse("2006-01-02", d.val); err != nil {
			return nil, httpx.BadRequest(d.name + " must be a date like 2026-02-28")
		}
	}
	est, err := ComputeArrears(ArrearsInput{
		OldPeriodCents: in.OldPeriodCents, NewPeriodCents: in.NewPeriodCents,
		PeriodStart: in.PeriodStart, PeriodEnd: in.PeriodEnd, EffectiveFrom: in.EffectiveFrom,
	})
	if err != nil {
		return nil, err
	}
	if est.ArrearsCents == 0 {
		return nil, httpx.BadRequest("no arrears to post for this change")
	}
	kind := "earning"
	amount := est.ArrearsCents
	if amount < 0 {
		kind = "deduction"
		amount = -amount
	}
	note := strings.TrimSpace(in.Note)
	if note == "" {
		note = "Arrears from a pay change effective " + in.EffectiveFrom
	}
	tid := httpx.TenantID(ctx)
	uid := httpx.UserID(ctx)
	var inputID string
	err = s.tenant(ctx, func(tx pgx.Tx) error {
		var dup int
		if err := tx.QueryRow(ctx, `
			select count(*) from payroll_inputs
			where tenant_id=$1 and employee_id=$2 and code='arrears'
			  and period_start=$3::date and period_end=$4::date and status<>'rejected'`,
			tid, in.EmployeeID, in.NextPeriodStart, in.NextPeriodEnd).Scan(&dup); err != nil {
			return err
		}
		if dup > 0 {
			return httpx.Conflict("arrears already posted for this employee and next period")
		}
		if qerr := tx.QueryRow(ctx, `
			insert into payroll_inputs (tenant_id, employee_id, source, kind, code, amount_cents, period_start, period_end, status, note, created_by, approved_by, approved_at)
			values ($1,$2,'compensation',$3,'arrears',$4,$5::date,$6::date,'approved',$7,nullif($8,'')::uuid,nullif($8,'')::uuid,now())
			returning id::text`,
			tid, in.EmployeeID, kind, amount, in.NextPeriodStart, in.NextPeriodEnd, note, uid).Scan(&inputID); qerr != nil {
			return qerr
		}
		return audit.Write(ctx, tx, tid, "payroll.arrears.post", "payroll_input", inputID, nil, map[string]any{
			"employee_id": in.EmployeeID, "kind": kind, "amount_cents": amount,
			"next_period_start": in.NextPeriodStart, "next_period_end": in.NextPeriodEnd,
			"effective_from": in.EffectiveFrom, "days_at_old": est.DaysAtOld,
		})
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"input_id": inputID, "kind": kind, "amount_cents": amount,
		"arrears_cents": est.ArrearsCents, "days_at_old": est.DaysAtOld, "days_at_new": est.DaysAtNew,
		"next_period_start": in.NextPeriodStart, "next_period_end": in.NextPeriodEnd,
		"status": "approved",
	}, nil
}
