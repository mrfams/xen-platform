package hr

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"xeem/api/internal/audit"
	"xeem/api/internal/httpx"
	"xeem/api/internal/meta"
)

// TaxProfileView is the per-person tax exemption profile API shape.
// True means this worker pays zero of that tax; other workers unchanged.
type TaxProfileView struct {
	EmployeeID                string `json:"employee_id"`
	FedExempt                 bool   `json:"fed_exempt"`
	FicaExempt                bool   `json:"fica_exempt"`
	StateExempt               bool   `json:"state_exempt"`
	FutaExempt                bool   `json:"futa_exempt"`
	FilingStatus              string `json:"filing_status"`
	Allowances                int    `json:"allowances"`
	ExtraWithholdingCents     int64  `json:"extra_withholding_cents"`
	StateCode                 string `json:"state_code"`
	GuaranteedNetCents        int64  `json:"guaranteed_net_cents"`
	TaxCode                   string `json:"tax_code"`
	StudentLoanPlan           string `json:"student_loan_plan"`
	StudentLoanThresholdCents int64  `json:"student_loan_threshold_cents"`
	TaxThresholdCents         int64  `json:"tax_threshold_cents"`
}

type TaxProfileInput struct {
	FedExempt                 bool   `json:"fed_exempt"`
	FicaExempt                bool   `json:"fica_exempt"`
	StateExempt               bool   `json:"state_exempt"`
	FutaExempt                bool   `json:"futa_exempt"`
	FilingStatus              string `json:"filing_status"`
	Allowances                int    `json:"allowances"`
	ExtraWithholdingCents     int64  `json:"extra_withholding_cents"`
	StateCode                 string `json:"state_code"`
	GuaranteedNetCents        int64  `json:"guaranteed_net_cents"`
	TaxCode                   string `json:"tax_code"`
	StudentLoanPlan           string `json:"student_loan_plan"`
	StudentLoanThresholdCents int64  `json:"student_loan_threshold_cents"`
	TaxThresholdCents         int64  `json:"tax_threshold_cents"`
}

// GetTaxProfile returns the profile for one employee. No row = all false.
func (s *Service) GetTaxProfile(ctx context.Context, employeeID string) (TaxProfileView, error) {
	out := TaxProfileView{EmployeeID: employeeID, FilingStatus: "single"}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var exists bool
		if err := tx.QueryRow(ctx, `select exists(select 1 from employees where id=$1 and tenant_id=$2)`,
			employeeID, httpx.TenantID(ctx)).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return httpx.NotFound("employee not found")
		}
		err := tx.QueryRow(ctx, `
			select fed_exempt, fica_exempt, state_exempt, futa_exempt,
			       filing_status, allowances, extra_withholding_cents, state_code, guaranteed_net_cents,
			       coalesce(tax_code,''), coalesce(student_loan_plan,''), student_loan_threshold_cents, tax_threshold_cents
			from employee_tax_profiles where tenant_id=$1 and employee_id=$2`,
			httpx.TenantID(ctx), employeeID).Scan(&out.FedExempt, &out.FicaExempt, &out.StateExempt, &out.FutaExempt,
			&out.FilingStatus, &out.Allowances, &out.ExtraWithholdingCents, &out.StateCode, &out.GuaranteedNetCents,
			&out.TaxCode, &out.StudentLoanPlan, &out.StudentLoanThresholdCents, &out.TaxThresholdCents)
		if err == pgx.ErrNoRows {
			return nil
		}
		return err
	})
	return out, err
}

// SetTaxProfile upserts the exemption flags. Manager role or above only:
// these flags change pay, so member/viewer cannot set them.
func (s *Service) SetTaxProfile(ctx context.Context, employeeID string, in TaxProfileInput) (TaxProfileView, error) {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return TaxProfileView{}, err
	}
	filing := in.FilingStatus
	switch filing {
	case "":
		filing = "single"
	case "single", "married_joint", "married_separate", "head":
	default:
		return TaxProfileView{}, httpx.BadRequest("filing_status must be single, married_joint, married_separate or head")
	}
	if in.Allowances < 0 || in.Allowances > 20 {
		return TaxProfileView{}, httpx.BadRequest("allowances must be between 0 and 20")
	}
	if in.ExtraWithholdingCents < 0 || in.GuaranteedNetCents < 0 {
		return TaxProfileView{}, httpx.BadRequest("extra_withholding_cents and guaranteed_net_cents cannot be negative")
	}
	stateCode := strings.ToUpper(strings.TrimSpace(in.StateCode))
	if len(stateCode) > 10 {
		return TaxProfileView{}, httpx.BadRequest("state_code is too long")
	}
	out := TaxProfileView{EmployeeID: employeeID, FedExempt: in.FedExempt,
		FicaExempt: in.FicaExempt, StateExempt: in.StateExempt, FutaExempt: in.FutaExempt,
		FilingStatus: filing, Allowances: in.Allowances, ExtraWithholdingCents: in.ExtraWithholdingCents,
		StateCode: stateCode, GuaranteedNetCents: in.GuaranteedNetCents,
		TaxCode:                   strings.ToUpper(strings.TrimSpace(in.TaxCode)),
		StudentLoanPlan:           strings.ToLower(strings.TrimSpace(in.StudentLoanPlan)),
		StudentLoanThresholdCents: in.StudentLoanThresholdCents,
		TaxThresholdCents:         in.TaxThresholdCents}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var exists bool
		if err := tx.QueryRow(ctx, `select exists(select 1 from employees where id=$1 and tenant_id=$2)`,
			employeeID, httpx.TenantID(ctx)).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return httpx.NotFound("employee not found")
		}
		_, err := tx.Exec(ctx, `
			insert into employee_tax_profiles (tenant_id, employee_id, fed_exempt, fica_exempt, state_exempt, futa_exempt,
			                                   filing_status, allowances, extra_withholding_cents, state_code, guaranteed_net_cents,
			                                   tax_code, student_loan_plan, student_loan_threshold_cents, tax_threshold_cents)
			values ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)
			on conflict (tenant_id, employee_id) do update set
			  fed_exempt=excluded.fed_exempt, fica_exempt=excluded.fica_exempt,
			  state_exempt=excluded.state_exempt, futa_exempt=excluded.futa_exempt,
			  filing_status=excluded.filing_status, allowances=excluded.allowances,
			  extra_withholding_cents=excluded.extra_withholding_cents, state_code=excluded.state_code,
			  guaranteed_net_cents=excluded.guaranteed_net_cents,
			  tax_code=excluded.tax_code, student_loan_plan=excluded.student_loan_plan,
			  student_loan_threshold_cents=excluded.student_loan_threshold_cents,
			  tax_threshold_cents=excluded.tax_threshold_cents`,
			httpx.TenantID(ctx), employeeID, in.FedExempt, in.FicaExempt, in.StateExempt, in.FutaExempt,
			filing, in.Allowances, in.ExtraWithholdingCents, stateCode, in.GuaranteedNetCents,
			strings.ToUpper(strings.TrimSpace(in.TaxCode)), strings.ToLower(strings.TrimSpace(in.StudentLoanPlan)),
			in.StudentLoanThresholdCents, in.TaxThresholdCents)
		if err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "employee.tax_profile.set", "employee", employeeID, nil,
			map[string]any{"fed_exempt": in.FedExempt, "fica_exempt": in.FicaExempt,
				"state_exempt": in.StateExempt, "futa_exempt": in.FutaExempt,
				"filing_status": filing, "allowances": in.Allowances,
				"extra_withholding_cents": in.ExtraWithholdingCents, "state_code": stateCode,
				"guaranteed_net_cents": in.GuaranteedNetCents})
	})
	return out, err
}

// UpdateEmployeeCustomFields merges validated custom fields into the
// employee record. Core columns (first/last name) stay on the core PATCH.
// Every changed key is validated against meta field_defs and written to
// role history with the old value, so nothing changes silently.
func (s *Service) UpdateEmployeeCustomFields(ctx context.Context, employeeID string, patch map[string]any) error {
	if len(patch) == 0 {
		return httpx.BadRequest("no custom fields given")
	}
	for _, core := range []string{"first_name", "last_name"} {
		if _, bad := patch[core]; bad {
			return httpx.BadRequest("core field not allowed here: " + core)
		}
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		if err := meta.EnsureCoreTx(ctx, tx, httpx.TenantID(ctx)); err != nil {
			return err
		}
		var custom []byte
		if err := tx.QueryRow(ctx, `select custom_fields from employees where id=$1 and tenant_id=$2`,
			employeeID, httpx.TenantID(ctx)).Scan(&custom); err != nil {
			return httpx.NotFound("employee not found")
		}
		merged := map[string]any{}
		_ = json.Unmarshal(custom, &merged)
		if merged == nil {
			merged = map[string]any{}
		}
		changed := map[string]string{}
		for k, v := range patch {
			oldStr := ""
			if ov, ok := merged[k]; ok && ov != nil {
				oldStr = fmt.Sprintf("%v", ov)
			}
			merged[k] = v
			changed[k] = oldStr + "->" + fmt.Sprintf("%v", v)
		}
		if err := meta.ValidateCustom(ctx, tx, httpx.TenantID(ctx), "employee", merged); err != nil {
			return err
		}
		mergedJSON, _ := json.Marshal(merged)
		if _, err := tx.Exec(ctx, `update employees set custom_fields=$3 where id=$1 and tenant_id=$2`,
			employeeID, httpx.TenantID(ctx), mergedJSON); err != nil {
			return err
		}
		for k, v := range patch {
			parts := strings.SplitN(changed[k], "->", 2)
			oldVal, newVal := parts[0], fmt.Sprintf("%v", v)
			if _, err := tx.Exec(ctx, `
				insert into employee_role_history (tenant_id, employee_id, field, old_value, new_value, changed_by)
				values ($1,$2,$3,nullif($4,''),nullif($5,''),nullif($6,'')::uuid)`,
				httpx.TenantID(ctx), employeeID, k, oldVal, newVal, httpx.UserID(ctx)); err != nil {
				return err
			}
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "employee.update_fields", "employee", employeeID, nil, changed)
	})
}
