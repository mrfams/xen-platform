package payroll

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/audit"
	"flow/api/internal/httpx"
)

// ---------- Benefit plans and enrollments ----------

type BenefitPlanView struct {
	ID     string `json:"id"`
	Code   string `json:"code"`
	Name   string `json:"name"`
	Kind   string `json:"kind"`
	Active bool   `json:"active"`
}

func (s *Service) CreateBenefitPlan(ctx context.Context, code, name, kind string) (BenefitPlanView, error) {
	if code == "" || name == "" {
		return BenefitPlanView{}, httpx.BadRequest("code and name required")
	}
	if kind == "" {
		kind = "deduction"
	}
	switch kind {
	case "pretax", "deduction", "employer_cost":
	default:
		return BenefitPlanView{}, httpx.BadRequest("kind must be pretax, deduction or employer_cost")
	}
	var out BenefitPlanView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into benefit_plans (tenant_id, code, name, kind) values ($1,$2,$3,$4)
			on conflict (tenant_id, code) do update set name=excluded.name, kind=excluded.kind, active=true
			returning id`, httpx.TenantID(ctx), code, name, kind).Scan(&out.ID)
		if qerr != nil {
			return qerr
		}
		out.Code, out.Name, out.Kind, out.Active = code, name, kind, true
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "benefit.plan.create", "benefit_plan", out.ID, nil, map[string]any{"code": code})
	})
	return out, err
}

func (s *Service) ListBenefitPlans(ctx context.Context) ([]BenefitPlanView, error) {
	out := []BenefitPlanView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, code, name, kind, active from benefit_plans
			where tenant_id=$1 order by code`, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v BenefitPlanView
			if err := rows.Scan(&v.ID, &v.Code, &v.Name, &v.Kind, &v.Active); err != nil {
				return err
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

type EnrollmentInput struct {
	EmployeeID       string `json:"employee_id"`
	PlanCode         string `json:"plan_code"`
	CalcType         string `json:"calc_type"` // fixed|pct_gross|pct_taxable
	EmployeeCents    int64  `json:"employee_cents"`
	EmployeeBPS      int64  `json:"employee_bps"`
	EmployerCents    int64  `json:"employer_cents"`
	EmployerBPS      int64  `json:"employer_bps"`
	AnnualCapCents   int64  `json:"annual_cap_cents"`
	WaitingDays      int    `json:"waiting_days,omitempty"`
	EffectiveFrom    string `json:"effective_from"`
	EffectiveTo      string `json:"effective_to"`
}

type EnrollmentView struct {
	ID              string `json:"id"`
	EmployeeID      string `json:"employee_id"`
	PlanCode        string `json:"plan_code"`
	CalcType        string `json:"calc_type"`
	EmployeeCents   int64  `json:"employee_cents"`
	EmployeeBPS     int64  `json:"employee_bps"`
	EmployerCents   int64  `json:"employer_cents"`
	EmployerBPS     int64  `json:"employer_bps"`
	AnnualCapCents  int64  `json:"annual_cap_cents"`
	EffectiveFrom   string `json:"effective_from"`
	Status          string `json:"status"`
}

func (s *Service) CreateEnrollment(ctx context.Context, in EnrollmentInput) (EnrollmentView, error) {
	if in.EmployeeID == "" || in.PlanCode == "" {
		return EnrollmentView{}, httpx.BadRequest("employee_id and plan_code required")
	}
	if in.CalcType == "" {
		in.CalcType = "fixed"
	}
	switch in.CalcType {
	case "fixed", "pct_gross", "pct_taxable":
	default:
		return EnrollmentView{}, httpx.BadRequest("calc_type must be fixed, pct_gross or pct_taxable")
	}
	if in.EffectiveFrom == "" {
		in.EffectiveFrom = time.Now().UTC().Format("2006-01-02")
	}
	var out EnrollmentView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into benefit_enrollments (tenant_id, employee_id, plan_id, calc_type, employee_cents, employee_bps, employer_cents, employer_bps, annual_cap_cents, waiting_days, effective_from, effective_to)
			select $1,$2,p.id,$3,$4,$5,$6,$7,$8,$12,$9::date,nullif($10,'')::date
			from benefit_plans p where p.tenant_id=$1 and p.code=$11
			returning id`, httpx.TenantID(ctx), in.EmployeeID, in.CalcType, in.EmployeeCents, in.EmployeeBPS,
			in.EmployerCents, in.EmployerBPS, in.AnnualCapCents, in.EffectiveFrom, in.EffectiveTo, in.PlanCode, in.WaitingDays).Scan(&out.ID)
		if qerr != nil {
			return httpx.BadRequest("benefit plan not found: " + in.PlanCode)
		}
		out = EnrollmentView{ID: out.ID, EmployeeID: in.EmployeeID, PlanCode: in.PlanCode, CalcType: in.CalcType,
			EmployeeCents: in.EmployeeCents, EmployeeBPS: in.EmployeeBPS, EmployerCents: in.EmployerCents,
			EmployerBPS: in.EmployerBPS, AnnualCapCents: in.AnnualCapCents, EffectiveFrom: in.EffectiveFrom, Status: "active"}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "benefit.enroll", "benefit_enrollment", out.ID, nil, map[string]any{"plan": in.PlanCode})
	})
	return out, err
}

func (s *Service) ListEnrollments(ctx context.Context, employeeID string) ([]EnrollmentView, error) {
	out := []EnrollmentView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select e.id, e.employee_id, p.code, e.calc_type, e.employee_cents, e.employee_bps,
			       e.employer_cents, e.employer_bps, e.annual_cap_cents, e.effective_from::text, e.status
			from benefit_enrollments e join benefit_plans p on p.id=e.plan_id
			where e.tenant_id=$1 and ($2='' or e.employee_id=$2::uuid)
			order by e.created_at desc limit 200`, httpx.TenantID(ctx), employeeID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v EnrollmentView
			if err := rows.Scan(&v.ID, &v.EmployeeID, &v.PlanCode, &v.CalcType, &v.EmployeeCents, &v.EmployeeBPS, &v.EmployerCents, &v.EmployerBPS, &v.AnnualCapCents, &v.EffectiveFrom, &v.Status); err != nil {
				return err
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

func (s *Service) EndEnrollment(ctx context.Context, enrollmentID, effectiveTo string) error {
	if effectiveTo == "" {
		effectiveTo = time.Now().UTC().Format("2006-01-02")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `
			update benefit_enrollments set status='ended', effective_to=$2::date
			where id=$1 and tenant_id=$3 and status='active'`, enrollmentID, effectiveTo, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.NotFound("active enrollment not found")
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "benefit.enroll.end", "benefit_enrollment", enrollmentID, nil, map[string]any{"effective_to": effectiveTo})
	})
}

// ---------- Garnishments ----------

type GarnishmentInput struct {
	EmployeeID        string `json:"employee_id"`
	Code              string `json:"code"`
	Creditor          string `json:"creditor"`
	Priority          int    `json:"priority"`
	CalcType          string `json:"calc_type"` // fixed|pct_disposable
	AmountCents       int64  `json:"amount_cents"`
	PctBPS            int64  `json:"pct_bps"`
	PerPeriodCapCents int64  `json:"per_period_cap_cents"`
	TotalCapCents     int64  `json:"total_cap_cents"`
	EffectiveFrom     string `json:"effective_from"`
	EffectiveTo       string `json:"effective_to"`
	Note              string `json:"note"`
}

type GarnishmentView struct {
	ID                string `json:"id"`
	EmployeeID        string `json:"employee_id"`
	Code              string `json:"code"`
	Creditor          string `json:"creditor,omitempty"`
	Priority          int    `json:"priority"`
	CalcType          string `json:"calc_type"`
	AmountCents       int64  `json:"amount_cents"`
	PctBPS            int64  `json:"pct_bps"`
	PerPeriodCapCents int64  `json:"per_period_cap_cents"`
	TotalCapCents     int64  `json:"total_cap_cents"`
	Status            string `json:"status"`
}

func (s *Service) CreateGarnishment(ctx context.Context, in GarnishmentInput) (GarnishmentView, error) {
	if in.EmployeeID == "" {
		return GarnishmentView{}, httpx.BadRequest("employee_id required")
	}
	if in.Code == "" {
		in.Code = "garnishment"
	}
	if in.CalcType == "" {
		in.CalcType = "fixed"
	}
	switch in.CalcType {
	case "fixed", "pct_disposable":
	default:
		return GarnishmentView{}, httpx.BadRequest("calc_type must be fixed or pct_disposable")
	}
	if in.EffectiveFrom == "" {
		in.EffectiveFrom = time.Now().UTC().Format("2006-01-02")
	}
	if in.Priority == 0 {
		in.Priority = 100
	}
	var out GarnishmentView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var dup int
		if err := tx.QueryRow(ctx, `select count(*) from garnishments where tenant_id=$1 and employee_id=$2 and code=$3 and status='active'`, httpx.TenantID(ctx), in.EmployeeID, in.Code).Scan(&dup); err != nil {
			return err
		}
		if dup > 0 {
			return httpx.Conflict("garnishment code already exists for this employee")
		}
		qerr := tx.QueryRow(ctx, `
			insert into garnishments (tenant_id, employee_id, code, creditor, priority, calc_type, amount_cents, pct_bps, per_period_cap_cents, total_cap_cents, effective_from, effective_to, note)
			values ($1,$2,$3,nullif($4,''),$5,$6,$7,$8,$9,$10,$11::date,nullif($12,'')::date,nullif($13,''))
			returning id`, httpx.TenantID(ctx), in.EmployeeID, in.Code, in.Creditor, in.Priority, in.CalcType,
			in.AmountCents, in.PctBPS, in.PerPeriodCapCents, in.TotalCapCents, in.EffectiveFrom, in.EffectiveTo, in.Note).Scan(&out.ID)
		if qerr != nil {
			return qerr
		}
		out = GarnishmentView{ID: out.ID, EmployeeID: in.EmployeeID, Code: in.Code, Creditor: in.Creditor, Priority: in.Priority,
			CalcType: in.CalcType, AmountCents: in.AmountCents, PctBPS: in.PctBPS, PerPeriodCapCents: in.PerPeriodCapCents,
			TotalCapCents: in.TotalCapCents, Status: "active"}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "garnishment.create", "garnishment", out.ID, nil, map[string]any{"code": in.Code, "priority": in.Priority})
	})
	return out, err
}

func (s *Service) ListGarnishments(ctx context.Context, employeeID string) ([]GarnishmentView, error) {
	out := []GarnishmentView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, employee_id, code, coalesce(creditor,''), priority, calc_type, amount_cents, pct_bps,
			       per_period_cap_cents, total_cap_cents, status from garnishments
			where tenant_id=$1 and ($2='' or employee_id=$2::uuid)
			order by priority, created_at desc limit 200`, httpx.TenantID(ctx), employeeID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v GarnishmentView
			if err := rows.Scan(&v.ID, &v.EmployeeID, &v.Code, &v.Creditor, &v.Priority, &v.CalcType, &v.AmountCents, &v.PctBPS, &v.PerPeriodCapCents, &v.TotalCapCents, &v.Status); err != nil {
				return err
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

func (s *Service) EndGarnishment(ctx context.Context, garnishmentID, effectiveTo string) error {
	if effectiveTo == "" {
		effectiveTo = time.Now().UTC().Format("2006-01-02")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `
			update garnishments set status='ended', effective_to=$2::date
			where id=$1 and tenant_id=$3 and status='active'`, garnishmentID, effectiveTo, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.NotFound("active garnishment not found")
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "garnishment.end", "garnishment", garnishmentID, nil, map[string]any{"effective_to": effectiveTo})
	})
}

// ---------- Recurring components ----------

type ComponentCreateInput struct {
	EmployeeID     string `json:"employee_id"`
	Code           string `json:"code"`
	Kind           string `json:"kind"` // earning|pretax|deduction|employer_cost
	CalcType       string `json:"calc_type"` // fixed|pct_gross|pct_base
	AmountCents    int64  `json:"amount_cents"`
	PctBPS         int64  `json:"pct_bps"`
	TaxFree        bool   `json:"tax_free,omitempty"`
	EffectiveFrom  string `json:"effective_from"`
	EffectiveTo    string `json:"effective_to"`
	Note           string `json:"note"`
}

type ComponentView struct {
	ID            string `json:"id"`
	EmployeeID    string `json:"employee_id"`
	Code          string `json:"code"`
	Kind          string `json:"kind"`
	CalcType      string `json:"calc_type"`
	AmountCents   int64  `json:"amount_cents"`
	PctBPS        int64  `json:"pct_bps"`
	EffectiveFrom string `json:"effective_from"`
	Status        string `json:"status"`
}

func (s *Service) CreateComponent(ctx context.Context, in ComponentCreateInput) (ComponentView, error) {
	if in.EmployeeID == "" {
		return ComponentView{}, httpx.BadRequest("employee_id required")
	}
	if !validAdjKind[in.Kind] {
		return ComponentView{}, httpx.BadRequest("kind must be earning, pretax, deduction or employer_cost")
	}
	if in.CalcType == "" {
		in.CalcType = "fixed"
	}
	switch in.CalcType {
	case "fixed", "pct_gross", "pct_base":
	default:
		return ComponentView{}, httpx.BadRequest("calc_type must be fixed, pct_gross or pct_base")
	}
	if in.Code == "" {
		in.Code = "component"
	}
	// A component can never declare itself legally tax-exempt; only
	// the country pack (law) exempts pay. No pack-exempt source
	// exists yet, so any user tax_free attempt is refused here.
	if err := guardTaxTreatment(in.Code, in.TaxFree, nil); err != nil {
		return ComponentView{}, httpx.BadRequest(err.Error())
	}
	if in.EffectiveFrom == "" {
		in.EffectiveFrom = time.Now().UTC().Format("2006-01-02")
	}
	var out ComponentView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into pay_components (tenant_id, employee_id, code, kind, calc_type, amount_cents, pct_bps, tax_free, effective_from, effective_to, note)
			values ($1,$2,$3,$4,$5,$6,$7,$8,$9::date,nullif($10,'')::date,nullif($11,''))
			returning id`, httpx.TenantID(ctx), in.EmployeeID, in.Code, in.Kind, in.CalcType, in.AmountCents, in.PctBPS, in.TaxFree, in.EffectiveFrom, in.EffectiveTo, in.Note).Scan(&out.ID)
		if qerr != nil {
			return qerr
		}
		out = ComponentView{ID: out.ID, EmployeeID: in.EmployeeID, Code: in.Code, Kind: in.Kind, CalcType: in.CalcType,
			AmountCents: in.AmountCents, PctBPS: in.PctBPS, EffectiveFrom: in.EffectiveFrom, Status: "active"}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "payroll.component.create", "pay_component", out.ID, nil, map[string]any{"code": in.Code, "kind": in.Kind})
	})
	return out, err
}

func (s *Service) ListComponents(ctx context.Context, employeeID string) ([]ComponentView, error) {
	out := []ComponentView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, employee_id, code, kind, calc_type, amount_cents, pct_bps, effective_from::text, status
			from pay_components where tenant_id=$1 and ($2='' or employee_id=$2::uuid)
			order by code, created_at desc limit 200`, httpx.TenantID(ctx), employeeID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v ComponentView
			if err := rows.Scan(&v.ID, &v.EmployeeID, &v.Code, &v.Kind, &v.CalcType, &v.AmountCents, &v.PctBPS, &v.EffectiveFrom, &v.Status); err != nil {
				return err
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

// ---------- Official files ----------
// Format codes are data held in tenant rule `payment_file_format`
// params {scheme}. Supported values: ach, bacs, sepa, mobile (bulk
// mobile-money file: phone, amount, reference per employee). Default
// ach when the rule is absent. The file itself is generated
// deterministically from posted run lines + employee bank/phone +
// employee number/name. Amounts are integer cents. No real money
// moves in Flow: the file goes to the bank or provider outside Flow.
// Lines that cannot be paid (no net pay, or no account/phone for the
// scheme) are returned in Failed and stored in payroll_payment_failures
// so a person can fix the data and retry (P5.2, scenario 13.21).

type PaymentFile struct {
	Scheme      string            `json:"scheme"`
	Content     string            `json:"content"`
	LineCount   int               `json:"line_count"`
	TotalCents  int64             `json:"total_cents"`
	RunID       string            `json:"run_id"`
	Failed      []PaymentFailure  `json:"failed,omitempty"`
	FailedCents int64             `json:"failed_cents,omitempty"`
	BatchID     string            `json:"batch_id,omitempty"`
	BatchStatus string            `json:"batch_status,omitempty"`
}

type PaymentFailure struct {
	EmployeeID string `json:"employee_id"`
	Name       string `json:"name,omitempty"`
	AmountCents int64 `json:"amount_cents"`
	Reason     string `json:"reason"`
}

type fileLine struct {
	employeeID string
	name       string
	account    string
	routing    string
	phone      string
	netCents   int64
	ref        string
}

// PaymentFileForRun builds the payment file for a posted/paid run.
// Approved-but-not-posted runs are refused (Phase 5 hardening):
// a bank file must only ever come from a posted journal run.
// Every line is accounted for: payable lines go in the file, the rest
// come back in Failed with a plain reason and are stored for retry.
// One live batch per run (migration 0029). Regeneration with
// byte-identical content returns the stored batch (idempotent
// retry); different content is refused until the old batch is voided
// by an approver. Batch lifecycle: generated -> approved -> used
// for confirmations. The assistant (agent actor) can never approve.
func (s *Service) PaymentFileForRun(ctx context.Context, runID string) (PaymentFile, error) {
	if httpx.ActorType(ctx) == "agent" {
		return PaymentFile{}, httpx.BadRequest("the assistant cannot make payment files. A person in your company must do this.")
	}
	tenantID := httpx.TenantID(ctx)
	var scheme string
	var lines []fileLine
	var failed []PaymentFailure
	var total, failedCents int64
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var status string
		qerr := tx.QueryRow(ctx, `select status from pay_runs where id=$1 and tenant_id=$2`, runID, tenantID).Scan(&status)
		if qerr != nil {
			return httpx.NotFound("pay run not found")
		}
		if status != "posted" && status != "paid" {
			return httpx.Conflict("payment file needs a posted or paid run. Post the journal first.")
		}
		scheme = s.paymentScheme(ctx, tx)
		rows, err := tx.Query(ctx, `
			select prl.employee_id, e.first_name||' '||e.last_name,
			       coalesce(b.account_last4,''), coalesce(b.routing_last4,''),
			       coalesce(b.sealed_account,''), coalesce(b.sealed_routing,''),
			       coalesce(e.phone,''),
			       coalesce(e.employee_number,''), prl.net_cents
			from pay_run_lines prl
			join employees e on e.id=prl.employee_id and e.tenant_id=prl.tenant_id
			left join lateral (select account_last4, routing_last4, sealed_account, sealed_routing from employee_bank where employee_id=e.id and tenant_id=e.tenant_id and active order by is_default desc, created_at asc limit 1) b on true
			where prl.pay_run_id=$1 and prl.tenant_id=$2
			order by e.last_name, e.first_name`, runID, tenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var fl fileLine
			var sealedAcc, sealedRou string
			if err := rows.Scan(&fl.employeeID, &fl.name, &fl.account, &fl.routing, &sealedAcc, &sealedRou, &fl.phone, &fl.ref, &fl.netCents); err != nil {
				return err
			}
			// Full numbers exist only sealed; decrypt server-side for
			// the file. Last-4 stays the fallback when no seal exists.
			if sealedAcc != "" {
				if plain, perr := openField(sealedAcc); perr == nil && plain != "" {
					fl.account = plain
				}
			}
			if sealedRou != "" {
				if plain, perr := openField(sealedRou); perr == nil && plain != "" {
					fl.routing = plain
				}
			}
			if reason := paymentFailureReason(scheme, fl); reason != "" {
				amt := fl.netCents
				if amt < 0 {
					amt = 0
				}
				failed = append(failed, PaymentFailure{EmployeeID: fl.employeeID, Name: fl.name, AmountCents: amt, Reason: reason})
				failedCents += amt
				continue
			}
			lines = append(lines, fl)
			total += fl.netCents
		}
		if err := rows.Err(); err != nil {
			return err
		}
		rows.Close()
		for _, f := range failed {
			_, _ = tx.Exec(ctx, `insert into payroll_payment_failures (tenant_id, pay_run_id, employee_id, amount_cents, reason)
				values ($1,$2,$3,$4,$5)
				on conflict do nothing`, tenantID, runID, f.EmployeeID, f.AmountCents, f.Reason)
		}
		return nil
	})
	if err != nil {
		return PaymentFile{}, err
	}
	if len(lines) == 0 {
		return PaymentFile{}, httpx.Conflict("run has no payable lines. Every line needs positive net pay and an account or phone for the payment method.")
	}
	content, err := renderPaymentFile(scheme, runID, lines, total)
	if err != nil {
		return PaymentFile{}, err
	}
	// One live batch per run (Phase 5). Identical content = idempotent
	// retry of the same batch. Different content = refuse; an
	// approver must void the old batch first. This check and the
	// partial unique index in migration 0029 both guard double pay.
	newHash := batchHash(content)
	if existing, found, lerr := s.LatestPaymentBatch(ctx, runID); lerr == nil && found {
		if existing.ContentHash == newHash {
			return PaymentFile{Scheme: scheme, Content: content, LineCount: len(lines), TotalCents: total, RunID: runID, Failed: failed, FailedCents: failedCents, BatchID: existing.ID, BatchStatus: existing.Status}, nil
		}
		return PaymentFile{}, httpx.Conflict("a payment file already exists for this run with different amounts. Ask an approver to void the old batch first, then make a new file.")
	}
	// Store the batch (scheme, totals, hash) for later proof.
	recorded, rerr := s.RecordPaymentBatch(ctx, runID, scheme, len(lines), total, failedCents, content)
	if rerr != nil {
		return PaymentFile{}, httpx.Conflict("payment file could not be stored. The run may already have a live batch. Ask an approver to check it.")
	}
	// Alert approvers about each failed line. Best-effort, once-only
	// through the outbox idempotency key.
	s.alertPaymentFailures(ctx, runID, failed)
	return PaymentFile{Scheme: scheme, Content: content, LineCount: len(lines), TotalCents: total, RunID: runID, Failed: failed, FailedCents: failedCents, BatchID: recorded.ID, BatchStatus: recorded.Status}, nil
}

// paymentFailureReason says in plain words why a line cannot be paid
// by this scheme. Empty reason = payable. Pure; unit-tested.
func paymentFailureReason(scheme string, l fileLine) string {
	if l.netCents <= 0 {
		if l.netCents == 0 {
			return "net pay is zero for this run"
		}
		return "net pay is negative; deductions took more than the pay"
	}
	switch scheme {
	case "mobile":
		if strings.TrimSpace(l.phone) == "" {
			return "no phone number on record for mobile money"
		}
		if strings.TrimSpace(l.ref) == "" {
			return "no employee number for the payment reference"
		}
	case "cash":
		return paymentFailureReasonCash(l.ref, l.netCents)
	case "cheque":
		return paymentFailureReasonCheque(l.account, l.netCents)
	default:
		if strings.TrimSpace(l.account) == "" {
			return "no bank account on record"
		}
	}
	return ""
}

// ListPaymentFailures returns stored failures for a run.
func (s *Service) ListPaymentFailures(ctx context.Context, runID string) ([]PaymentFailure, error) {
	tenantID := httpx.TenantID(ctx)
	out := []PaymentFailure{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select f.employee_id::text, e.first_name||' '||e.last_name, f.amount_cents, f.reason
			from payroll_payment_failures f join employees e on e.id=f.employee_id
			where f.tenant_id=$1 and f.pay_run_id=$2 and f.status='open'
			order by e.last_name`, tenantID, runID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var f PaymentFailure
			if err := rows.Scan(&f.EmployeeID, &f.Name, &f.AmountCents, &f.Reason); err != nil {
				return err
			}
			out = append(out, f)
		}
		return rows.Err()
	})
	return out, err
}

func (s *Service) paymentScheme(ctx context.Context, tx pgx.Tx) string {
	_, params, _, err := s.Rules.ActiveExpression(ctx, tx, "payment_file_format")
	if err == nil && len(params) > 0 {
		var p struct {
			Scheme string `json:"scheme"`
		}
		if json.Unmarshal(params, &p) == nil {
			switch strings.ToLower(p.Scheme) {
			case "ach", "bacs", "sepa", "mobile", "cash", "cheque":
				return strings.ToLower(p.Scheme)
			}
		}
	}
	// Bank scheme comes from pack data (payment_file_format rule above),
	// never a country code in the calc path. Default ach.
	return "ach"
}

func renderPaymentFile(scheme, runID string, lines []fileLine, total int64) (string, error) {
	var b strings.Builder
	switch scheme {
	case "ach":
		// NACHA-style fixed-width text file. v1 generates a complete,
// deterministic file; banks validate with the same rules. Amounts in cents.
		b.WriteString(fmt.Sprintf("ACH-PAYROLL %s LINES=%d TOTAL=%d\n", runID, len(lines), total))
		for _, l := range lines {
			b.WriteString(fmt.Sprintf("22%09s%017d%-22s%-10s\n", leftPad(l.routing, 9), l.netCents, trunc(l.name, 22), trunc(l.ref, 10)))
		}
				b.WriteString("END\n")
		b.WriteString(paymentChecksumTrailer(b.String()))
	case "bacs":
		b.WriteString(fmt.Sprintf("BACS-PAYROLL %s LINES=%d TOTAL=%d\n", runID, len(lines), total))
		for _, l := range lines {
			b.WriteString(fmt.Sprintf("BACS|%s|%s|%d|%s\n", leftPad(l.routing, 6), leftPad(l.account, 8), l.netCents, trunc(l.name, 18)))
		}
		b.WriteString("END\n")
		b.WriteString(paymentChecksumTrailer(b.String()))
	case "sepa":
		b.WriteString(fmt.Sprintf("SEPA-PAYROLL %s LINES=%d TOTAL=%d\n", runID, len(lines), total))
		for _, l := range lines {
			b.WriteString(fmt.Sprintf("SEPA|%s|%d|%s\n", trunc(l.account, 34), l.netCents, trunc(l.name, 70)))
		}
		b.WriteString("END\n")
		b.WriteString(paymentChecksumTrailer(b.String()))
	case "mobile":
		// Bulk mobile-money file: phone | amount_cents | reference | name.
		// Reference is the employee number; providers map their own codes.
		b.WriteString(fmt.Sprintf("MOBILE-PAYROLL %s LINES=%d TOTAL=%d\n", runID, len(lines), total))
		for _, l := range lines {
			b.WriteString(fmt.Sprintf("MOBILE|%s|%d|%s|%s\n", trunc(l.phone, 20), l.netCents, trunc(l.ref, 20), trunc(l.name, 30)))
		}
		b.WriteString("END\n")
		b.WriteString(paymentChecksumTrailer(b.String()))
	case "cash":
		b.WriteString(renderCashFile(runID, lines, total))
		b.WriteString(paymentChecksumTrailer(b.String()))
	case "cheque":
		b.WriteString(renderChequeFile(runID, lines, total))
		b.WriteString(paymentChecksumTrailer(b.String()))
	default:
		return "", httpx.BadRequest("unsupported payment scheme: " + scheme)
	}
	return b.String(), nil
}

func leftPad(s string, n int) string {
	for len(s) < n {
		s = "0" + s
	}
	if len(s) > n {
		return s[len(s)-n:]
	}
	return s
}

func trunc(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

// TaxExport returns a deterministic year-to-date filing export for one
// calendar year: per-employee gross, taxable, federal, state, fica,
// employer, net. This is the filing data source; the official form layout
// is tenant template data.
type TaxExportRow struct {
	EmployeeID       string `json:"employee_id"`
	Name             string `json:"name"`
	GrossCents       int64  `json:"gross_cents"`
	TaxableCents     int64  `json:"taxable_cents"`
	FederalCents     int64  `json:"federal_tax_cents"`
	StateCents       int64  `json:"state_tax_cents"`
	FICACents        int64  `json:"fica_cents"`
	GarnishmentCents int64  `json:"garnishment_cents"`
	EmployerCents    int64  `json:"employer_cost_cents"`
	NetCents         int64  `json:"net_cents"`
}

func (s *Service) TaxExport(ctx context.Context, year int) ([]TaxExportRow, error) {
	out := []TaxExportRow{}
	if year < 2000 || year > 2100 {
		return nil, httpx.BadRequest("year required")
	}
	type agg struct {
		row  TaxExportRow
		name string
	}
	byEmp := map[string]*agg{}
	order := []string{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select prl.employee_id, e.first_name||' '||e.last_name,
			       pr.period_start::text, pr.period_end::text,
			       prl.gross_cents, prl.gross_cents-prl.pretax_cents,
			       prl.federal_tax_cents, prl.state_tax_cents,
			       prl.fica_cents, prl.garnishment_cents,
			       prl.employer_cost_cents, prl.net_cents
			from pay_run_lines prl
			join pay_runs pr on pr.id=prl.pay_run_id
			join employees e on e.id=prl.employee_id
			where prl.tenant_id=$1 and pr.tenant_id=$1
			  and pr.period_start <= make_date($2,12,31) and pr.period_end >= make_date($2,1,1)
			  and pr.status in ('calculated','pending_approval','approved','posted','paid')
			  and pr.reversal_of is null and not exists (select 1 from pay_runs x where x.reversal_of=pr.id and x.tenant_id=pr.tenant_id)
			order by e.last_name, e.first_name`, httpx.TenantID(ctx), year)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var empID, name, ps, pe string
			var gross, taxable, fed, state, fica, garn, employer, net int64
			if err := rows.Scan(&empID, &name, &ps, &pe, &gross, &taxable, &fed, &state, &fica, &garn, &employer, &net); err != nil {
				return err
			}
			var num, den int64 = 1, 1
			if st, err1 := time.Parse("2006-01-02", ps); err1 == nil {
				if en, err2 := time.Parse("2006-01-02", pe); err2 == nil {
					totalDays := int64(en.Sub(st).Hours()/24) + 1
					ys := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC)
					ye := time.Date(year, 12, 31, 0, 0, 0, 0, time.UTC)
					if st.After(ys) {
						ys = st
					}
					if en.Before(ye) {
						ye = en
					}
					if totalDays > 0 && !ye.Before(ys) {
						den = totalDays
						num = int64(ye.Sub(ys).Hours()/24) + 1
					}
				}
			}
			scale := func(v int64) int64 {
				if num == den {
					return v
				}
				return v * num / den
			}
			a, ok := byEmp[empID]
			if !ok {
				a = &agg{row: TaxExportRow{EmployeeID: empID, Name: name}}
				byEmp[empID] = a
				order = append(order, empID)
			}
			a.row.GrossCents += scale(gross)
			a.row.TaxableCents += scale(taxable)
			a.row.FederalCents += scale(fed)
			a.row.StateCents += scale(state)
			a.row.FICACents += scale(fica)
			a.row.GarnishmentCents += scale(garn)
			a.row.EmployerCents += scale(employer)
			a.row.NetCents += scale(net)
		}
		return rows.Err()
	})
	for _, id := range order {
		out = append(out, byEmp[id].row)
	}
	return out, err
}

// YearEndForm returns one employee year-end form data (W-2/P60 fields as data).
func (s *Service) YearEndForm(ctx context.Context, employeeID string, year int) (map[string]any, error) {
	rows, err := s.TaxExport(ctx, year)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		if r.EmployeeID == employeeID {
			return map[string]any{
				"employee_id": r.EmployeeID, "name": r.Name, "year": year,
				"wages_cents": r.TaxableCents, "gross_cents": r.GrossCents,
				"federal_tax_cents": r.FederalCents, "state_tax_cents": r.StateCents,
				"fica_tax_cents": r.FICACents, "employer_cost_cents": r.EmployerCents,
				"net_cents": r.NetCents,
			}, nil
		}
	}
	return nil, httpx.NotFound("no pay in year for employee")
}
