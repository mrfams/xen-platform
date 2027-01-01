package app

import (
	"context"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/audit"
	"flow/api/internal/httpx"
)

// WorkerTypeView is one row of the tenant's worker type list.
type WorkerTypeView struct {
	ID               string `json:"id"`
	Code             string `json:"code"`
	Name             string `json:"name"`
	BenefitsEligible bool   `json:"benefits_eligible"`
}

type WorkerTypeInput struct {
	Code             string `json:"code"`
	Name             string `json:"name"`
	BenefitsEligible *bool  `json:"benefits_eligible,omitempty"`
}

var workerTypeCodeRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,39}$`)

// ListWorkerTypes returns the worker types of the active organization.
func (s *Service) ListWorkerTypes(ctx context.Context) ([]WorkerTypeView, error) {
	if err := httpx.RequirePermission(ctx, "org.read"); err != nil {
		return nil, err
	}
	out := []WorkerTypeView{}
	err := s.Store.WithTenant(ctx, httpx.TenantID(ctx), httpx.UserID(ctx), func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id::text, code, name, benefits_eligible
			from worker_types where tenant_id=$1 order by name`, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var w WorkerTypeView
			if err := rows.Scan(&w.ID, &w.Code, &w.Name, &w.BenefitsEligible); err != nil {
				return err
			}
			out = append(out, w)
		}
		return rows.Err()
	})
	return out, err
}

// CreateWorkerType adds a worker type, or renames one with the same code.
func (s *Service) CreateWorkerType(ctx context.Context, in WorkerTypeInput) (WorkerTypeView, error) {
	if err := httpx.RequirePermission(ctx, "people.manage"); err != nil {
		return WorkerTypeView{}, err
	}
	code := strings.ToLower(strings.TrimSpace(in.Code))
	name := strings.TrimSpace(in.Name)
	if !workerTypeCodeRe.MatchString(code) {
		return WorkerTypeView{}, httpx.BadRequest("worker type code must use lowercase letters, numbers, dashes or underscores")
	}
	if name == "" {
		return WorkerTypeView{}, httpx.BadRequest("worker type name is required")
	}
	if len(name) > 80 {
		return WorkerTypeView{}, httpx.BadRequest("worker type name is too long")
	}
	benefits := true
	if in.BenefitsEligible != nil {
		benefits = *in.BenefitsEligible
	}
	var out WorkerTypeView
	err := s.Store.WithTenant(ctx, httpx.TenantID(ctx), httpx.UserID(ctx), func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
			insert into worker_types (tenant_id, code, name, benefits_eligible)
			values ($1,$2,$3,$4)
			on conflict (tenant_id, code) do update
			  set name=excluded.name, benefits_eligible=excluded.benefits_eligible
			returning id::text, code, name, benefits_eligible`,
			httpx.TenantID(ctx), code, name, benefits).Scan(&out.ID, &out.Code, &out.Name, &out.BenefitsEligible)
		if err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "worker_type.save", "worker_type", out.ID, nil,
			map[string]any{"code": out.Code, "name": out.Name})
	})
	return out, err
}
