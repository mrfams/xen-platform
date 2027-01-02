package payroll

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"text/template"

	"github.com/jackc/pgx/v5"

	"xeem/api/internal/audit"
	"xeem/api/internal/httpx"
)

// ---------- Phase 7: document templates ----------
// Company letters, contracts and certificates as tenant data.
// Rendering uses strict missing-key errors: a missing field stops
// the document with a plain message instead of printing a blank.
// Variables come from the caller (company, worker, dates, amounts);
// unknown template actions are refused at save time by parsing.

type DocTemplateInput struct {
	Code string `json:"code"`
	Name string `json:"name"`
	Kind string `json:"kind"` // document|letter|contract|certificate
	Body string `json:"body"`
}

type DocTemplateView struct {
	ID        string `json:"id"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	Kind      string `json:"kind"`
	Body      string `json:"body,omitempty"`
	Active    bool   `json:"active"`
	CreatedAt string `json:"created_at,omitempty"`
}

// renderDocTemplate is pure: strict missing keys, no functions.
// Unit-tested without a database.
func renderDocTemplate(body string, vars map[string]string) (string, error) {
	tpl, err := template.New("doc").Option("missingkey=error").Parse(body)
	if err != nil {
		return "", fmt.Errorf("template is not valid")
	}
	var buf bytes.Buffer
	data := map[string]string{}
	for k, v := range vars {
		data[k] = v
	}
	if err := tpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("missing value for a field in the template")
	}
	return buf.String(), nil
}

func validateDocTemplateBody(body string) error {
	if strings.TrimSpace(body) == "" {
		return httpx.BadRequest("template body required")
	}
	if _, err := template.New("doc").Option("missingkey=error").Parse(body); err != nil {
		return httpx.BadRequest("template body is not valid; check the fields in {{ }}")
	}
	return nil
}

func (s *Service) UpsertDocTemplate(ctx context.Context, in DocTemplateInput) (DocTemplateView, error) {
	if in.Code == "" {
		return DocTemplateView{}, httpx.BadRequest("code required")
	}
	kind := in.Kind
	if kind == "" {
		kind = "document"
	}
	switch kind {
	case "document", "letter", "contract", "certificate":
	default:
		return DocTemplateView{}, httpx.BadRequest("kind must be document, letter, contract or certificate")
	}
	if err := validateDocTemplateBody(in.Body); err != nil {
		return DocTemplateView{}, err
	}
	tenantID := httpx.TenantID(ctx)
	var v DocTemplateView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into doc_templates (tenant_id, code, name, kind, body, active, created_by)
			values ($1,$2,$3,$4,$5,true,nullif($6,'')::uuid)
			on conflict (tenant_id, code) do update set
			  name=excluded.name, kind=excluded.kind, body=excluded.body,
			  active=true, updated_at=now()
			returning id::text, created_at::date::text`, tenantID, in.Code, in.Name, kind, in.Body, httpx.UserID(ctx)).
			Scan(&v.ID, &v.CreatedAt)
		if qerr != nil {
			return qerr
		}
		v.Code, v.Name, v.Kind, v.Body, v.Active = in.Code, in.Name, kind, in.Body, true
		return audit.Write(ctx, tx, tenantID, "doc_template.upsert", "doc_template", v.ID, nil,
			map[string]any{"code": in.Code, "kind": kind})
	})
	return v, err
}

func (s *Service) ListDocTemplates(ctx context.Context) ([]DocTemplateView, error) {
	tenantID := httpx.TenantID(ctx)
	out := []DocTemplateView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id::text, code, name, kind, active, created_at::date::text
			from doc_templates where tenant_id=$1 order by code`, tenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v DocTemplateView
			if err := rows.Scan(&v.ID, &v.Code, &v.Name, &v.Kind, &v.Active, &v.CreatedAt); err != nil {
				return err
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

// RenderDocument renders one active template with caller values.
// The caller supplies plain values (names, dates, amounts as
// strings already formatted). Nothing is fetched or recomputed.
func (s *Service) RenderDocument(ctx context.Context, code string, vars map[string]string) (string, map[string]any, error) {
	if code == "" {
		return "", nil, httpx.BadRequest("template code required")
	}
	if vars == nil {
		vars = map[string]string{}
	}
	tenantID := httpx.TenantID(ctx)
	var body, kind string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			select body, kind from doc_templates
			where tenant_id=$1 and code=$2 and active`, tenantID, code).Scan(&body, &kind)
		if qerr != nil {
			return httpx.NotFound("document template not found or inactive: " + code)
		}
		return nil
	})
	if err != nil {
		return "", nil, err
	}
	rendered, rerr := renderDocTemplate(body, vars)
	if rerr != nil {
		return "", nil, httpx.BadRequest("could not make the document: " + rerr.Error() + ". Check the values you sent.")
	}
	return rendered, map[string]any{"code": code, "kind": kind}, nil
}
