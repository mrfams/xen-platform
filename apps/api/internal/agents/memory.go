package agents

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/audit"
	"flow/api/internal/httpx"
)

// Memory is one learned fact for a tenant. User id may be empty for a
// tenant-wide memory. Agent id may be empty for a user memory.
type Memory struct {
	ID        string `json:"id"`
	UserID    string `json:"user_id,omitempty"`
	AgentID   string `json:"agent_id,omitempty"`
	Kind      string `json:"kind"`
	Subject   string `json:"subject,omitempty"`
	Body      string `json:"body"`
	Source    string `json:"source"`
	CreatedAt string `json:"created_at"`
}

func validMemoryKind(k string) bool {
	return k == "preference" || k == "correction" || k == "fact"
}

// CreateMemory stores one memory for the current tenant. Audited.
func (s *Service) CreateMemory(ctx context.Context, in Memory) (Memory, error) {
	if strings.TrimSpace(in.Body) == "" {
		return Memory{}, httpx.BadRequest("body required")
	}
	if len(in.Body) > 4000 {
		return Memory{}, httpx.BadRequest("body too long")
	}
	if in.Kind == "" {
		in.Kind = "fact"
	}
	if !validMemoryKind(in.Kind) {
		return Memory{}, httpx.BadRequest("kind must be preference, correction or fact")
	}
	if in.Source == "" {
		in.Source = "chat"
	}
	tenantID := httpx.TenantID(ctx)
	var out Memory
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into agent_memories (tenant_id, user_id, agent_id, kind, subject, body, source)
			values ($1, nullif($2,'')::uuid, nullif($3,'')::uuid, $4, $5, $6, $7)
			returning id, created_at::text`,
			tenantID, in.UserID, in.AgentID, in.Kind, in.Subject, in.Body, in.Source).Scan(&out.ID, &out.CreatedAt)
		if qerr != nil {
			return qerr
		}
		out.UserID, out.AgentID, out.Kind, out.Subject, out.Body, out.Source = in.UserID, in.AgentID, in.Kind, in.Subject, in.Body, in.Source
		return audit.Write(ctx, tx, tenantID, "agent.memory.create", "agent_memory", out.ID, nil,
			map[string]any{"kind": in.Kind, "subject": in.Subject})
	})
	return out, err
}

// ListMemories returns memories for the tenant. userFilter empty = all users.
func (s *Service) ListMemories(ctx context.Context, userFilter string, limit int) ([]Memory, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	tenantID := httpx.TenantID(ctx)
	out := []Memory{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, coalesce(user_id::text,''), coalesce(agent_id::text,''), kind, subject, body, source, created_at::text
			from agent_memories
			where tenant_id=$1 and ($2='' or user_id=$2::uuid or user_id is null)
			order by created_at desc limit $3`, tenantID, userFilter, limit)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var m Memory
			if err := rows.Scan(&m.ID, &m.UserID, &m.AgentID, &m.Kind, &m.Subject, &m.Body, &m.Source, &m.CreatedAt); err != nil {
				return err
			}
			out = append(out, m)
		}
		return rows.Err()
	})
	return out, err
}

// SearchMemories finds memories whose body or subject contains query.
// This is a plain substring search. No embeddings. Per tenant only.
func (s *Service) SearchMemories(ctx context.Context, query string, limit int) ([]Memory, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	tenantID := httpx.TenantID(ctx)
	like := "%" + query + "%"
	out := []Memory{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, coalesce(user_id::text,''), coalesce(agent_id::text,''), kind, subject, body, source, created_at::text
			from agent_memories
			where tenant_id=$1 and (lower(body) like lower($2) or lower(subject) like lower($2))
			order by created_at desc limit $3`, tenantID, like, limit)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var m Memory
			if err := rows.Scan(&m.ID, &m.UserID, &m.AgentID, &m.Kind, &m.Subject, &m.Body, &m.Source, &m.CreatedAt); err != nil {
				return err
			}
			out = append(out, m)
		}
		return rows.Err()
	})
	return out, err
}

// DeleteMemory removes one memory. Audited. Tenant scoped by RLS and by filter.
func (s *Service) DeleteMemory(ctx context.Context, id string) error {
	tenantID := httpx.TenantID(ctx)
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `delete from agent_memories where tenant_id=$1 and id=$2`, tenantID, id)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.NotFound("memory not found")
		}
		return audit.Write(ctx, tx, tenantID, "agent.memory.delete", "agent_memory", id, nil, nil)
	})
}
