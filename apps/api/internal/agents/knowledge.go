package agents

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/audit"
	"flow/api/internal/httpx"
)

// KnowledgeDoc is one tenant document the agent may search.
type KnowledgeDoc struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Kind      string `json:"source_kind"`
	URL       string `json:"source_url,omitempty"`
	Body      string `json:"body,omitempty"`
	CreatedAt string `json:"created_at"`
}

// CreateKnowledge stores a document. Body max 200k chars. Audited.
func (s *Service) CreateKnowledge(ctx context.Context, in KnowledgeDoc) (KnowledgeDoc, error) {
	if strings.TrimSpace(in.Title) == "" {
		return KnowledgeDoc{}, httpx.BadRequest("title required")
	}
	if in.Kind == "" {
		in.Kind = "text"
	}
	if in.Kind != "text" && in.Kind != "url" {
		return KnowledgeDoc{}, httpx.BadRequest("source_kind must be text or url")
	}
	if len(in.Body) > 200000 {
		return KnowledgeDoc{}, httpx.BadRequest("body too large")
	}
	tenantID := httpx.TenantID(ctx)
	var out KnowledgeDoc
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into knowledge_documents (tenant_id, title, source_kind, source_url, body, created_by)
			values ($1,$2,$3,nullif($4,''),$5,nullif($6,'')::uuid)
			returning id, created_at::text`,
			tenantID, in.Title, in.Kind, in.URL, in.Body, httpx.UserID(ctx)).Scan(&out.ID, &out.CreatedAt)
		if qerr != nil {
			return qerr
		}
		out.Title, out.Kind, out.URL, out.Body = in.Title, in.Kind, in.URL, in.Body
		return audit.Write(ctx, tx, tenantID, "knowledge.create", "knowledge_document", out.ID, nil,
			map[string]any{"title": in.Title})
	})
	return out, err
}

// ListKnowledge returns documents without body by default for the list view.
func (s *Service) ListKnowledge(ctx context.Context, limit int) ([]KnowledgeDoc, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	tenantID := httpx.TenantID(ctx)
	out := []KnowledgeDoc{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, title, source_kind, coalesce(source_url,''), created_at::text
			from knowledge_documents where tenant_id=$1
			order by created_at desc limit $2`, tenantID, limit)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var d KnowledgeDoc
			if err := rows.Scan(&d.ID, &d.Title, &d.Kind, &d.URL, &d.CreatedAt); err != nil {
				return err
			}
			out = append(out, d)
		}
		return rows.Err()
	})
	return out, err
}

// SearchKnowledge finds documents whose title or body contain query.
// Returns short excerpts, not whole documents. Per tenant only.
func (s *Service) SearchKnowledge(ctx context.Context, query string, limit int) ([]map[string]any, error) {
	if limit <= 0 || limit > 50 {
		limit = 10
	}
	tenantID := httpx.TenantID(ctx)
	out := []map[string]any{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, title, coalesce(source_url,''), body
			from knowledge_documents where tenant_id=$1
			  and (lower(title) like lower($2) or lower(body) like lower($2))
			order by created_at desc limit $3`, tenantID, "%"+query+"%", limit)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, title, url, body string
			if err := rows.Scan(&id, &title, &url, &body); err != nil {
				return err
			}
			out = append(out, map[string]any{
				"id": id, "title": title, "source_url": url, "excerpt": excerpt(body, query),
			})
		}
		return rows.Err()
	})
	return out, err
}

func excerpt(body, query string) string {
	lowerBody := strings.ToLower(body)
	idx := strings.Index(lowerBody, strings.ToLower(query))
	if idx < 0 {
		if len(body) > 300 {
			return body[:300]
		}
		return body
	}
	start := idx - 120
	if start < 0 {
		start = 0
	}
	end := idx + len(query) + 180
	if end > len(body) {
		end = len(body)
	}
	return body[start:end]
}

// DeleteKnowledge removes one document. Audited.
func (s *Service) DeleteKnowledge(ctx context.Context, id string) error {
	tenantID := httpx.TenantID(ctx)
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `delete from knowledge_documents where tenant_id=$1 and id=$2`, tenantID, id)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.NotFound("document not found")
		}
		return audit.Write(ctx, tx, tenantID, "knowledge.delete", "knowledge_document", id, nil, nil)
	})
}

// LogGap records a knowledge gap. Kinds mirror the gap_log table check.
func (s *Service) LogGap(ctx context.Context, capability, detail, kind string) error {
	if kind == "" {
		kind = "configure"
	}
	switch kind {
	case "configure", "compose", "extend", "core_bug":
	default:
		return httpx.BadRequest("kind must be configure, compose, extend or core_bug")
	}
	if strings.TrimSpace(detail) == "" {
		return httpx.BadRequest("detail required")
	}
	tenantID := httpx.TenantID(ctx)
	return s.tenant(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			insert into gap_log (tenant_id, capability, detail, kind)
			values ($1,nullif($2,''),$3,$4)`, tenantID, capability, detail, kind); err != nil {
			return err
		}
		return audit.Write(ctx, tx, tenantID, "agent.gap.log", "gap_log", "", nil,
			map[string]any{"capability": capability, "kind": kind})
	})
}

// ListGaps returns open gaps for the tenant.
func (s *Service) ListGaps(ctx context.Context, limit int) ([]map[string]any, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	tenantID := httpx.TenantID(ctx)
	out := []map[string]any{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, coalesce(capability,''), detail, kind, status, created_at::text
			from gap_log where tenant_id=$1 and status='open'
			order by created_at desc limit $2`, tenantID, limit)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, cap, detail, kind, status, created string
			if err := rows.Scan(&id, &cap, &detail, &kind, &status, &created); err != nil {
				return err
			}
			out = append(out, map[string]any{
				"id": id, "capability": cap, "detail": detail, "kind": kind, "status": status, "created_at": created,
			})
		}
		return rows.Err()
	})
	return out, err
}
