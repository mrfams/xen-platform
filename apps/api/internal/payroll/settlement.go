package payroll

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"xeem/api/internal/httpx"
)

// FinalSettlementInput is what a person needs to know before paying a leaver.
// All money is whole cents.
type FinalSettlementInput struct {
	MonthlyBaseCents int64  `json:"monthly_base_cents"`
	PeriodStart      string `json:"period_start"`
	PeriodEnd        string `json:"period_end"`
	LastDay          string `json:"last_day"`
	UnusedLeaveDays  int    `json:"unused_leave_days"` // hundredths of a day
	DailyRateCents   int64  `json:"daily_rate_cents"`
}

// FinalSettlementOutput is the gross estimate. The pay run still applies tax.
type FinalSettlementOutput struct {
	DaysInPeriod    int   `json:"days_in_period"`
	DaysWorked      int   `json:"days_worked"`
	ProratedPay     int64 `json:"prorated_pay_cents"`
	LeavePayout     int64 `json:"leave_payout_cents"`
	GrossTotal      int64 `json:"gross_total_cents"`
	UnusedLeaveDays int   `json:"unused_leave_days"`
}

const day = 24 * time.Hour

// ComputeFinalSettlement prorates the monthly base pay to the last working day,
// then adds the unused leave payout. It is pure: no database, no clock. Days are
// counted inclusive, so a person who works the whole period gets the base pay.
func ComputeFinalSettlement(in FinalSettlementInput) (FinalSettlementOutput, error) {
	var out FinalSettlementOutput
	ps, err := time.Parse("2006-01-02", in.PeriodStart)
	if err != nil {
		return out, httpx.BadRequest("period_start must be a date like 2026-01-01")
	}
	pe, err := time.Parse("2006-01-02", in.PeriodEnd)
	if err != nil {
		return out, httpx.BadRequest("period_end must be a date like 2026-01-31")
	}
	ld, err := time.Parse("2006-01-02", in.LastDay)
	if err != nil {
		return out, httpx.BadRequest("last_day must be a date like 2026-01-20")
	}
	if pe.Before(ps) {
		return out, httpx.BadRequest("period_end must not be before period_start")
	}
	if in.MonthlyBaseCents < 0 || in.DailyRateCents < 0 {
		return out, httpx.BadRequest("amounts cannot be negative")
	}
	if in.UnusedLeaveDays < 0 {
		return out, httpx.BadRequest("unused leave cannot be negative")
	}
	if in.UnusedLeaveDays > 1000 { // more than 10 days of hundredths guard
		return out, httpx.BadRequest("unused_leave_days is too large (hundredths of a day)")
	}
	daysInPeriod := int(pe.Sub(ps)/day) + 1
	end := ld
	if end.After(pe) {
		end = pe
	}
	worked := 0
	if !end.Before(ps) {
		worked = int(end.Sub(ps)/day) + 1
	}
	// Round half up so the person is not short by a cent on odd divisions.
	prorated := int64(0)
	if worked > 0 && daysInPeriod > 0 {
		prorated = (in.MonthlyBaseCents*int64(worked) + int64(daysInPeriod)/2) / int64(daysInPeriod)
	}
	leave := (in.DailyRateCents*int64(in.UnusedLeaveDays) + 50) / 100
	out = FinalSettlementOutput{
		DaysInPeriod:    daysInPeriod,
		DaysWorked:      worked,
		ProratedPay:     prorated,
		LeavePayout:     leave,
		GrossTotal:      prorated + leave,
		UnusedLeaveDays: in.UnusedLeaveDays,
	}
	return out, nil
}

// ArrearsInput is a pay change that took effect part way through a period
// that was already paid. The difference for the days already paid is the
// arrears to add in the next run.
type ArrearsInput struct {
	OldPeriodCents int64  `json:"old_period_cents"`
	NewPeriodCents int64  `json:"new_period_cents"`
	PeriodStart    string `json:"period_start"`
	PeriodEnd      string `json:"period_end"`
	EffectiveFrom  string `json:"effective_from"`
}

// ArrearsOutput is the gross arrears estimate. Tax applies in the run.
type ArrearsOutput struct {
	DaysInPeriod int   `json:"days_in_period"`
	DaysAtOld    int   `json:"days_at_old"`
	DaysAtNew    int   `json:"days_at_new"`
	ArrearsCents int64 `json:"arrears_cents"`
}

// ComputeArrears splits a paid period at the change date and values the
// difference for the days that were paid at the old rate. Pure: no database,
// no clock. A change on or before the period start gives nothing, because the
// whole period was paid at the new rate; a change after the period end gives
// the full difference.
func ComputeArrears(in ArrearsInput) (ArrearsOutput, error) {
	var out ArrearsOutput
	ps, err := time.Parse("2006-01-02", in.PeriodStart)
	if err != nil {
		return out, httpx.BadRequest("period_start must be a date like 2026-01-01")
	}
	pe, err := time.Parse("2006-01-02", in.PeriodEnd)
	if err != nil {
		return out, httpx.BadRequest("period_end must be a date like 2026-01-31")
	}
	ef, err := time.Parse("2006-01-02", in.EffectiveFrom)
	if err != nil {
		return out, httpx.BadRequest("effective_from must be a date like 2026-01-15")
	}
	if pe.Before(ps) {
		return out, httpx.BadRequest("period_end must not be before period_start")
	}
	if in.OldPeriodCents < 0 || in.NewPeriodCents < 0 {
		return out, httpx.BadRequest("amounts cannot be negative")
	}
	days := int(pe.Sub(ps)/day) + 1
	atOld := 0
	switch {
	case !ef.After(ps):
		atOld = 0
	case ef.After(pe):
		atOld = days
	default:
		atOld = int(ef.Sub(ps) / day)
	}
	atNew := days - atOld
	// Exact cents: value each part, round half up once at the end.
	diffPerDay := in.NewPeriodCents - in.OldPeriodCents
	arrears := int64(0)
	if diffPerDay != 0 && atOld > 0 {
		num := diffPerDay * int64(atOld)
		if num >= 0 {
			arrears = (num + int64(days)/2) / int64(days)
		} else {
			arrears = -((-num + int64(days)/2) / int64(days))
		}
	}
	return ArrearsOutput{DaysInPeriod: days, DaysAtOld: atOld, DaysAtNew: atNew, ArrearsCents: arrears}, nil
}

// PreviewArrears is a calculator: it reads nothing and writes nothing.
func (s *Service) PreviewArrears(ctx context.Context, in ArrearsInput) (ArrearsOutput, error) {
	if httpx.ActorType(ctx) == "agent" {
		return ArrearsOutput{}, httpx.Forbidden("the agent cannot prepare pay amounts. A person must do it.")
	}
	return ComputeArrears(in)
}

// ValidPayFrequency reports whether a frequency string is a preset or a validated
// custom value.
func ValidPayFrequency(freq string) bool {
	switch freq {
	case "", "weekly", "biweekly", "semimonthly", "monthly":
		return true
	}
	if !strings.HasPrefix(freq, "every:") {
		return false
	}
	parts := strings.Split(freq, ":")
	if len(parts) != 3 {
		return false
	}
	n, err := strconv.Atoi(parts[1])
	if err != nil || n < 1 || n > 365 {
		return false
	}
	switch parts[2] {
	case "days":
		return n >= 1 && n <= 365
	case "weeks":
		return n >= 1 && n <= 52
	default:
		return false
	}
}

// MonthlyBaseCents turns one term amount into a monthly figure. Pure, so the
// conversion is easy to test. Rounding is half up.
func MonthlyBaseCents(amount int64, payFrequency string) (int64, error) {
	if amount < 0 {
		return 0, httpx.BadRequest("amount cannot be negative")
	}
	switch {
	case payFrequency == "monthly":
		return amount, nil
	case payFrequency == "semimonthly":
		return amount * 2, nil
	case payFrequency == "biweekly":
		return (amount*26 + 6) / 12, nil
	case payFrequency == "weekly":
		return (amount*52 + 6) / 12, nil
	case strings.HasPrefix(payFrequency, "every:"):
		// Custom validated frequency: every:N:days or every:N:weeks.
		parts := strings.Split(payFrequency, ":")
		if len(parts) != 3 {
			return 0, httpx.BadRequest("custom pay_frequency must be every:N:days or every:N:weeks")
		}
		n, err := strconv.Atoi(parts[1])
		if err != nil || n < 1 || n > 365 {
			return 0, httpx.BadRequest("custom frequency count must be 1..365")
		}
		switch parts[2] {
		case "days":
			if n == 0 {
				return 0, httpx.BadRequest("custom frequency count must be positive")
			}
			return (amount * 30) / int64(n), nil
		case "weeks":
			if n < 1 || n > 52 {
				return 0, httpx.BadRequest("custom week count must be 1..52")
			}
			return (amount * 52) / (int64(n) * 12), nil
		default:
			return 0, httpx.BadRequest("custom pay_frequency unit must be days or weeks")
		}
	default:
		return 0, httpx.BadRequest("pay_frequency must be weekly, biweekly, semimonthly, monthly, or every:N:days/weeks")
	}
}

// DailyRateCents is the leave payout rate: monthly base over 30 days, rounded
// half up. A common payroll convention; a tenant can override it with a
// daily term in a later release.
func DailyRateCents(monthly int64) int64 {
	if monthly <= 0 {
		return 0
	}
	return (monthly + 15) / 30
}

// SalaryTerm is the pay term that applied on a date.
type SalaryTerm struct {
	EmployeeName  string `json:"employee_name"`
	Kind          string `json:"kind"`
	AmountCents   int64  `json:"amount_cents"`
	PayFrequency  string `json:"pay_frequency"`
	EffectiveFrom string `json:"effective_from"`
}

// SalaryTermFor reads the salary term that applied to an employee on a date.
// It reads one row and posts nothing.
func (s *Service) SalaryTermFor(ctx context.Context, employeeID, onDate string) (SalaryTerm, error) {
	var out SalaryTerm
	if employeeID == "" {
		return out, httpx.BadRequest("employee_id required")
	}
	if _, err := time.Parse("2006-01-02", onDate); err != nil {
		return out, httpx.BadRequest("on_date must be a date like 2026-01-31")
	}
	tid := httpx.TenantID(ctx)
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			select coalesce(e.first_name,'') || ' ' || coalesce(e.last_name,''), t.kind, t.amount_cents, t.pay_frequency, t.effective_from::text
			from employment_terms t join employees e on e.id=t.employee_id and e.tenant_id=t.tenant_id
			where t.tenant_id=$1 and t.employee_id=$2 and t.kind='salary'
			  and t.effective_from <= $3::date and (t.effective_to is null or t.effective_to >= $3::date)
			order by t.effective_from desc limit 1`, tid, employeeID, onDate).Scan(
			&out.EmployeeName, &out.Kind, &out.AmountCents, &out.PayFrequency, &out.EffectiveFrom)
		if qerr != nil {
			return httpx.NotFound("no salary term for this employee on that date")
		}
		return nil
	})
	return out, err
}

// PreviewFinalSettlement is a calculator: it reads nothing and writes nothing.
// A person copies the numbers into a final_settlement run, where tax applies.
func (s *Service) PreviewFinalSettlement(ctx context.Context, in FinalSettlementInput) (FinalSettlementOutput, error) {
	if httpx.ActorType(ctx) == "agent" {
		return FinalSettlementOutput{}, httpx.Forbidden("the agent cannot prepare pay amounts. A person must do it.")
	}
	return ComputeFinalSettlement(in)
}
