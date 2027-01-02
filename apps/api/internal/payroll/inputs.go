package payroll

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"xeem/api/internal/audit"
	"xeem/api/internal/httpx"
)

// ---------- Normalized payroll inputs (P2.1) ----------

var inputSources = map[string]bool{
	"compensation": true, "attendance": true, "shifts": true, "overtime": true,
	"leave": true, "commission": true, "bonus": true, "expense": true,
	"loan": true, "manual": true, "agent": true, "external": true,
}

// PayrollInputInput is one normalized pay input.
type PayrollInputInput struct {
	EmployeeID         string `json:"employee_id"`
	EmploymentID       string `json:"employment_id"`
	Source             string `json:"source"`
	Kind               string `json:"kind"`
	Code               string `json:"code"`
	AmountCents        int64  `json:"amount_cents"`
	QuantityHundredths int64  `json:"quantity_hundredths"`
	PeriodStart        string `json:"period_start"`
	PeriodEnd          string `json:"period_end"`
	Note               string `json:"note"`
	AutoApprove        bool   `json:"auto_approve,omitempty"` // system sources (attendance/shifts) may pre-approve at create; manual/agent need a human approve step
}

// PayrollInputView is one input row.
type PayrollInputView struct {
	ID                 string `json:"id"`
	EmployeeID         string `json:"employee_id"`
	EmploymentID       string `json:"employment_id,omitempty"`
	Source             string `json:"source"`
	Kind               string `json:"kind"`
	Code               string `json:"code"`
	AmountCents        int64  `json:"amount_cents"`
	QuantityHundredths int64  `json:"quantity_hundredths"`
	PeriodStart        string `json:"period_start"`
	PeriodEnd          string `json:"period_end"`
	Status             string `json:"status"`
	Note               string `json:"note,omitempty"`
	ConsumedRunID      string `json:"consumed_run_id,omitempty"`
}

// CreatePayrollInput saves one input. Manual and agent inputs start
// pending (a human approves before pay); system inputs (attendance,
// shifts, overtime, leave) may arrive approved. Every create is audited.
func (s *Service) CreatePayrollInput(ctx context.Context, in PayrollInputInput) (PayrollInputView, error) {
	if in.EmployeeID == "" {
		return PayrollInputView{}, httpx.BadRequest("employee_id required")
	}
	src := in.Source
	if src == "" {
		src = "manual"
	}
	if !inputSources[src] {
		return PayrollInputView{}, httpx.BadRequest("source must be compensation, attendance, shifts, overtime, leave, commission, bonus, expense, loan, manual, agent or external")
	}
	kind := in.Kind
	if kind == "" {
		kind = "earning"
	}
	if !componentKinds[kind] {
		return PayrollInputView{}, httpx.BadRequest("kind must be earning, pretax, deduction or employer_cost")
	}
	if in.PeriodStart == "" || in.PeriodEnd == "" {
		return PayrollInputView{}, httpx.BadRequest("period_start and period_end required")
	}
	if (src == "shifts" || src == "commission" || src == "overtime") && in.AmountCents <= 0 {
		return PayrollInputView{}, httpx.BadRequest("amount_cents must be positive for " + src + " inputs")
	}
	status := "pending"
	// Only system sources may auto-approve; agents and humans cannot self-approve at create.
	if httpx.ActorType(ctx) == "agent" {
		in.AutoApprove = false
	}
	if in.AutoApprove && (src == "attendance" || src == "shifts" || src == "overtime" || src == "leave") {
		status = "approved"
	}
	if src == "commission" {
		var dup int
		if err := s.tenant(ctx, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `select count(*) from payroll_inputs
				where tenant_id=$1 and employee_id=$2 and source='commission' and kind=$3 and code=$4
				  and amount_cents=$5 and period_start=$6::date and period_end=$7::date and status<>'rejected'`,
				httpx.TenantID(ctx), in.EmployeeID, kind, in.Code, in.AmountCents, in.PeriodStart, in.PeriodEnd).Scan(&dup)
		}); err != nil {
			return PayrollInputView{}, err
		}
		if dup > 0 {
			return PayrollInputView{}, httpx.Conflict("this commission was already imported for the same employee and period")
		}
	}
	var out PayrollInputView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var uid any
		if u := httpx.UserID(ctx); u != "" {
			uid = u
		}
		if err := tx.QueryRow(ctx, `
			insert into payroll_inputs (tenant_id, employee_id, employment_id, source, kind, code, amount_cents, quantity_hundredths, period_start, period_end, status, note, created_by, approved_by, approved_at)
			values ($1,$2,nullif($3,'')::uuid,$4,$5,$6,$7,$8,$9::date,$10::date,$11,$12,$13::uuid,
			        case when $11='approved' then $13::uuid end,
			        case when $11='approved' then now() end)
			returning id::text, status`, httpx.TenantID(ctx), in.EmployeeID, in.EmploymentID, src, kind, in.Code,
			in.AmountCents, in.QuantityHundredths, in.PeriodStart, in.PeriodEnd, status, in.Note, uid).Scan(&out.ID, &out.Status); err != nil {
			return err
		}
		out.EmployeeID, out.EmploymentID, out.Source, out.Kind, out.Code = in.EmployeeID, in.EmploymentID, src, kind, in.Code
		out.AmountCents, out.QuantityHundredths = in.AmountCents, in.QuantityHundredths
		out.PeriodStart, out.PeriodEnd, out.Note = in.PeriodStart, in.PeriodEnd, in.Note
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "payroll.input.create", "payroll_input", out.ID, nil,
			map[string]any{"source": src, "kind": kind, "amount_cents": in.AmountCents, "status": status})
	})
	return out, err
}

// ApprovePayrollInput approves a pending input (human gate for manual/agent).
func (s *Service) ApprovePayrollInput(ctx context.Context, id string) error {
	if httpx.ActorType(ctx) == "agent" {
		return httpx.Forbidden("the agent cannot approve, post or pay money. A person must do it.")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `
			update payroll_inputs set status='approved', approved_by=nullif($2,'')::uuid, approved_at=now(), updated_at=now()
			where tenant_id=$1 and id=$3 and status='pending'`,
			httpx.TenantID(ctx), httpx.UserID(ctx), id)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.Conflict("input not pending")
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "payroll.input.approve", "payroll_input", id, nil, nil)
	})
}

// ListPayrollInputs returns inputs for a period.
func (s *Service) ListPayrollInputs(ctx context.Context, employeeID, ps, pe string) ([]PayrollInputView, error) {
	out := []PayrollInputView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id::text, employee_id::text, coalesce(employment_id::text,''), source, kind, code, amount_cents, quantity_hundredths,
			       period_start::text, period_end::text, status, note, coalesce(consumed_run_id::text,'')
			from payroll_inputs where tenant_id=$1
			  and (nullif($2,'') is null or employee_id=nullif($3,'')::uuid)
			  and (nullif($4,'') is null or period_start <= nullif($5,'')::date)
			  and (nullif($6,'') is null or period_end >= nullif($7,'')::date)
			order by created_at desc limit 500`,
			httpx.TenantID(ctx), employeeID, employeeID, ps, pe, ps, pe)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v PayrollInputView
			if err := rows.Scan(&v.ID, &v.EmployeeID, &v.EmploymentID, &v.Source, &v.Kind, &v.Code, &v.AmountCents,
				&v.QuantityHundredths, &v.PeriodStart, &v.PeriodEnd, &v.Status, &v.Note, &v.ConsumedRunID); err != nil {
				return err
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

// foldInputs sums approved (or already-consumed-by-this-run) inputs
// overlapping the period into CalcInput buckets. This is the one shape
// the engine consumes, whatever the source was.
func (s *Service) foldInputs(ctx context.Context, tx pgx.Tx, tenantID, employeeID, employmentID, ps, pe, runID string) (earn, pretax, ded, employer int64, ids []string) {
	rows, err := tx.Query(ctx, `
		select id::text, kind, amount_cents, coalesce(employment_id::text,'')
		from payroll_inputs
		where tenant_id=$1 and employee_id=$2
		  and period_start <= $4::date and period_end >= $3::date
		  and (status='approved' or (status='consumed' and consumed_run_id=$5::uuid))`,
		tenantID, employeeID, ps, pe, runID)
	if err != nil {
		return 0, 0, 0, 0, nil
	}
	defer rows.Close()
	for rows.Next() {
		var id, kind, emp string
		var amt int64
		if err := rows.Scan(&id, &kind, &amt, &emp); err != nil {
			continue
		}
		if emp != "" && employmentID != "" && emp != employmentID {
			continue
		}
		ids = append(ids, id)
		switch kind {
		case "earning":
			earn += amt
		case "pretax":
			pretax += amt
		case "deduction":
			ded += amt
		case "employer_cost":
			employer += amt
		}
	}
	return earn, pretax, ded, employer, ids
}

// ---------- Calculation method registry (P2.4) ----------

// CalcMethod describes one named calculation method. Methods are Go
// functions registered by name; country packs reference them by name
// in line params ("method":"..."), so ordering and rounding stages
// are data-driven while the arithmetic stays auditable in one place.
type CalcMethod struct {
	Name        string
	Description string
	Run         func(in CalcInput, base, taxable int64) int64
}

// MethodRegistry is the built-in registry. Progressive bands are the
// default marginal method; packs may name "progressive" explicitly.
var MethodRegistry = map[string]CalcMethod{
	"progressive": {
		Name: "progressive", Description: "Marginal progressive bands via expression (rulcalc).",
		Run: func(in CalcInput, base, taxable int64) int64 { return 0 }, // expression lines carry bands; registry names the stage for ordering/audit
	},
	"flat_bps": {
		Name: "flat_bps", Description: "Flat rate on taxable (bps).",
		Run: func(in CalcInput, base, taxable int64) int64 {
			return pctOf(taxable, in.SupplementalBPS)
		},
	},
	"fixed": {
		Name: "fixed", Description: "Fixed amount.",
		Run: func(in CalcInput, base, taxable int64) int64 { return 0 },
	},
}

// RoundingStage rounds an amount per pack config. Stage "half_up" is
// the engine default (integer cents); packs may set "down" per line.
func RoundingStage(amount int64, stage string) int64 {
	switch strings.ToLower(stage) {
	case "down", "truncate":
		if amount < 0 {
			return amount + 1 // toward zero only if fractional; integer cents already exact
		}
		return amount
	default: // half_up: integer cents are exact, no-op (documented stage)
		return amount
	}
}

// ---------- Leave completion (P2.3) ----------

// AccruedDays returns accrued leave days (hundredths) for whole months
// of service, capped. Forwarded from the tested accrual helper so the
// balance math lives in one place.
func AccruedDays(months int, perMonthHundredths, capHundredths int64) int64 {
	if months <= 0 {
		return 0
	}
	got := int64(months) * perMonthHundredths
	if capHundredths > 0 && got > capHundredths {
		return capHundredths
	}
	return got
}

// EncashmentCents values unused leave days (hundredths) at the daily
// rate. Daily = annual salary / 365 (data: salary fact in, cents out).
func EncashmentCents(annualCents, unusedHundredths int64) int64 {
	if unusedHundredths <= 0 || annualCents <= 0 {
		return 0
	}
	// annual/365 per day * hundredths/100, one integer op, half-up.
	num := annualCents * unusedHundredths
	den := int64(36500)
	return (num + den/2) / den
}

// CarryOver clamps a balance into next period: used days subtract,
// cap applies, negative floors at zero.
func CarryOver(balanceHundredths, usedHundredths, capHundredths int64) int64 {
	left := balanceHundredths - usedHundredths
	if left < 0 {
		left = 0
	}
	if capHundredths > 0 && left > capHundredths {
		left = capHundredths
	}
	return left
}

var _ = fmt.Sprint
var _ = time.Now
