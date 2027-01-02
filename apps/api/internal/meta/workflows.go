package meta

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/jackc/pgx/v5"

	"xeem/api/internal/audit"
	"xeem/api/internal/httpx"
)

// StepDef is one step in a workflow definition (as data).
type StepDef struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Role  string `json:"role,omitempty"`
}

// WorkflowDefView is a versioned workflow definition.
type WorkflowDefView struct {
	ID        string    `json:"id"`
	Key       string    `json:"key"`
	Label     string    `json:"label"`
	Steps     []StepDef `json:"steps"`
	Version   int       `json:"version"`
	CreatedAt string    `json:"created_at,omitempty"`
}

func (s *Service) mapRows(ctx context.Context, query string, args ...any) ([]map[string]any, error) {
	tenantID := httpx.TenantID(ctx)
	userID := httpx.UserID(ctx)
	out := []map[string]any{}
	err := s.Store.WithTenant(ctx, tenantID, userID, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, query, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		fds := rows.FieldDescriptions()
		for rows.Next() {
			vals, err := rows.Values()
			if err != nil {
				return err
			}
			m := make(map[string]any, len(fds))
			for i, fd := range fds {
				m[fd.Name] = vals[i]
			}
			out = append(out, m)
		}
		return rows.Err()
	})
	return out, err
}

// ListWorkflowDefs returns every workflow definition version, newest first.
func (s *Service) ListWorkflowDefs(ctx context.Context) ([]map[string]any, error) {
	return s.mapRows(ctx, `
		select id::text as id, key, label, steps, version, created_at::text as created_at
		from workflow_defs where tenant_id=$1 order by key, version desc limit 200`, httpx.TenantID(ctx))
}

// SaveWorkflowDef writes a new version of a workflow definition. Existing
// versions stay for instances that started on them.
func (s *Service) SaveWorkflowDef(ctx context.Context, key, label string, steps []StepDef) (WorkflowDefView, error) {
	if httpx.ActorType(ctx) == "agent" {
		return WorkflowDefView{}, httpx.Forbidden("the agent cannot publish workflows. A person must do it.")
	}
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return WorkflowDefView{}, err
	}
	key = strings.TrimSpace(key)
	label = strings.TrimSpace(label)
	if key == "" || label == "" {
		return WorkflowDefView{}, httpx.BadRequest("key and label required")
	}
	if len(steps) == 0 {
		return WorkflowDefView{}, httpx.BadRequest("a workflow needs at least one step")
	}
	seen := map[string]bool{}
	for i := range steps {
		steps[i].Key = strings.TrimSpace(steps[i].Key)
		steps[i].Label = strings.TrimSpace(steps[i].Label)
		if steps[i].Key == "" || steps[i].Label == "" {
			return WorkflowDefView{}, httpx.BadRequest("every step needs a key and a label")
		}
		if seen[steps[i].Key] {
			return WorkflowDefView{}, httpx.BadRequest("step keys must be unique")
		}
		seen[steps[i].Key] = true
	}
	if len(key) > 60 {
		return WorkflowDefView{}, httpx.BadRequest("key is too long")
	}
	raw, err := json.Marshal(steps)
	if err != nil {
		return WorkflowDefView{}, httpx.BadRequest("steps are not valid")
	}
	tenantID := httpx.TenantID(ctx)
	userID := httpx.UserID(ctx)
	out := WorkflowDefView{Key: key, Label: label, Steps: steps}
	err = s.Store.WithTenant(ctx, tenantID, userID, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `
			select coalesce(max(version),0)+1 from workflow_defs where tenant_id=$1 and key=$2`,
			tenantID, key).Scan(&out.Version); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			insert into workflow_defs (tenant_id, key, label, steps, version)
			values ($1,$2,$3,$4::jsonb,$5) returning id::text, created_at::text`,
			tenantID, key, label, string(raw), out.Version).Scan(&out.ID, &out.CreatedAt); err != nil {
			return httpx.Conflict("workflow definition could not be saved: " + err.Error())
		}
		return audit.Write(ctx, tx, tenantID, "workflow.def.save", "workflow_def", out.ID, nil,
			map[string]any{"key": key, "version": out.Version})
	})
	return out, err
}

// ListDocumentTemplates returns document templates, newest version first.
func (s *Service) ListDocumentTemplates(ctx context.Context, key string) ([]map[string]any, error) {
	return s.mapRows(ctx, `
		select id::text as id, key, kind, body, version, active, created_at::text as created_at
		from document_templates where tenant_id=$1 and ($2='' or key=$2)
		order by key, version desc limit 200`, httpx.TenantID(ctx), key)
}

// SaveDocumentTemplate writes a new version of a document template and marks
// older versions inactive so rendering picks the new one.
func (s *Service) SaveDocumentTemplate(ctx context.Context, key, kind, body string, active bool) (map[string]any, error) {
	if httpx.ActorType(ctx) == "agent" {
		return nil, httpx.Forbidden("the agent cannot publish document templates. A person must do it.")
	}
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return nil, err
	}
	key = strings.TrimSpace(key)
	kind = strings.TrimSpace(kind)
	if key == "" || kind == "" || strings.TrimSpace(body) == "" {
		return nil, httpx.BadRequest("key, kind and body required")
	}
	if len(key) > 60 || len(kind) > 60 {
		return nil, httpx.BadRequest("key or kind is too long")
	}
	tenantID := httpx.TenantID(ctx)
	userID := httpx.UserID(ctx)
	out := map[string]any{}
	err := s.Store.WithTenant(ctx, tenantID, userID, func(tx pgx.Tx) error {
		var version int
		if err := tx.QueryRow(ctx, `
			select coalesce(max(version),0)+1 from document_templates where tenant_id=$1 and key=$2`,
			tenantID, key).Scan(&version); err != nil {
			return err
		}
		if active {
			if _, err := tx.Exec(ctx, `update document_templates set active=false where tenant_id=$1 and key=$2 and active=true`,
				tenantID, key); err != nil {
				return err
			}
		}
		var id, created string
		if err := tx.QueryRow(ctx, `
			insert into document_templates (tenant_id, key, kind, body, version, active)
			values ($1,$2,$3,$4,$5,$6) returning id::text, created_at::text`,
			tenantID, key, kind, body, version, active).Scan(&id, &created); err != nil {
			return httpx.Conflict("document template could not be saved")
		}
		out = map[string]any{"id": id, "key": key, "kind": kind, "body": body, "version": version, "active": active, "created_at": created}
		return audit.Write(ctx, tx, tenantID, "document_template.save", "document_template", id, nil,
			map[string]any{"key": key, "kind": kind, "version": version, "active": active})
	})
	return out, err
}
