package hr

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/audit"
	"flow/api/internal/httpx"
	"flow/api/internal/meta"
)

// TaxProfileView is the per-person tax exemption profile API shape.
// True means this worker pays zero of that tax; other workers unchanged.
type TaxProfileView struct {
	EmployeeID  string `json:"employee_id"`
	FedExempt   bool   `json:"fed_exempt"`
	FicaExempt  bool   `json:"fica_exempt"`
	StateExempt bool   `json:"state_exempt"`
	FutaExempt  bool   `json:"futa_exempt"`
}

type TaxProfileInput struct {
	FedExempt   bool `json:"fed_exempt"`
	FicaExempt  bool `json:"fica_exempt"`
	StateExempt bool `json:"state_exempt"`
	FutaExempt  bool `json:"futa_exempt"`
}

// GetTaxProfile returns the profile for one employee. No row = all false.
func (s *Service) GetTaxProfile(ctx context.Context, employeeID string) (TaxProfileView, error) {
	out := TaxProfileView{EmployeeID: employeeID}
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
			select fed_exempt, fica_exempt, state_exempt, futa_exempt
			from employee_tax_profiles where tenant_id=$1 and employee_id=$2`,
			httpx.TenantID(ctx), employeeID).Scan(&out.FedExempt, &out.FicaExempt, &out.StateExempt, &out.FutaExempt)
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
	out := TaxProfileView{EmployeeID: employeeID, FedExempt: in.FedExempt,
		FicaExempt: in.FicaExempt, StateExempt: in.StateExempt, FutaExempt: in.FutaExempt}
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
			insert into employee_tax_profiles (tenant_id, employee_id, fed_exempt, fica_exempt, state_exempt, futa_exempt)
			values ($1,$2,$3,$4,$5,$6)
			on conflict (tenant_id, employee_id) do update set
			  fed_exempt=excluded.fed_exempt, fica_exempt=excluded.fica_exempt,
			  state_exempt=excluded.state_exempt, futa_exempt=excluded.futa_exempt`,
			httpx.TenantID(ctx), employeeID, in.FedExempt, in.FicaExempt, in.StateExempt, in.FutaExempt)
		if err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "employee.tax_profile.set", "employee", employeeID, nil,
			map[string]any{"fed_exempt": in.FedExempt, "fica_exempt": in.FicaExempt,
				"state_exempt": in.StateExempt, "futa_exempt": in.FutaExempt})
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
