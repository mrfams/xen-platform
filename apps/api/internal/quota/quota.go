// Package quota holds per-company limits and the usage counts behind them.
// Limits are soft guards against one company filling the shared database;
// they are not billing. A company with no row uses DefaultLimits.
package quota

import (
	"context"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5"

	"xeem/api/internal/httpx"
)

// Limits is the cap set for one company.
type Limits struct {
	MaxMembers        int `json:"max_members"`
	MaxEmployees      int `json:"max_employees"`
	MaxAgentRunsMonth int `json:"max_agent_runs_month"`
}

// DefaultLimits apply when a company has no row of its own.
func DefaultLimits() Limits {
	return Limits{MaxMembers: 50, MaxEmployees: 500, MaxAgentRunsMonth: 2000}
}

// Usage is the current count for one company.
type Usage struct {
	Members        int `json:"members"`
	Employees      int `json:"employees"`
	AgentRunsMonth int `json:"agent_runs_month"`
}

// Get reads the limits for a company inside a tenant transaction.
func Get(ctx context.Context, tx pgx.Tx, tenantID string) (Limits, error) {
	out := DefaultLimits()
	qerr := tx.QueryRow(ctx, `
		select max_members, max_employees, max_agent_runs_month
		from tenant_quotas where tenant_id=$1`, tenantID).
		Scan(&out.MaxMembers, &out.MaxEmployees, &out.MaxAgentRunsMonth)
	if qerr != nil && qerr != pgx.ErrNoRows {
		return out, qerr
	}
	return out, nil
}

// Set stores limits for a company. A field left at zero keeps its current
// value, so a caller may change one cap without knowing the others.
// Caller checks the role first.
func Set(ctx context.Context, tx pgx.Tx, tenantID, userID string, in Limits) error {
	cur, err := Get(ctx, tx, tenantID)
	if err != nil {
		return err
	}
	if in.MaxMembers == 0 {
		in.MaxMembers = cur.MaxMembers
	}
	if in.MaxEmployees == 0 {
		in.MaxEmployees = cur.MaxEmployees
	}
	if in.MaxAgentRunsMonth == 0 {
		in.MaxAgentRunsMonth = cur.MaxAgentRunsMonth
	}
	if in.MaxMembers < 1 || in.MaxMembers > 100000 ||
		in.MaxEmployees < 1 || in.MaxEmployees > 100000 ||
		in.MaxAgentRunsMonth < 1 || in.MaxAgentRunsMonth > 1000000 {
		return httpx.BadRequest("limits are out of range")
	}
	_, err = tx.Exec(ctx, `
		insert into tenant_quotas (tenant_id, max_members, max_employees, max_agent_runs_month, updated_by, updated_at)
		values ($1,$2,$3,$4,nullif($5,'')::uuid, now())
		on conflict (tenant_id) do update
		set max_members=excluded.max_members,
		    max_employees=excluded.max_employees,
		    max_agent_runs_month=excluded.max_agent_runs_month,
		    updated_by=excluded.updated_by,
		    updated_at=now()`,
		tenantID, in.MaxMembers, in.MaxEmployees, in.MaxAgentRunsMonth, userID)
	return err
}

// Count returns the current usage for a company. Agent runs count the user
// messages in chats since the first minute of this month (UTC).
func Count(ctx context.Context, tx pgx.Tx, tenantID string) (Usage, error) {
	var u Usage
	if err := tx.QueryRow(ctx, `select count(*)::int from memberships where tenant_id=$1 and status='active'`, tenantID).Scan(&u.Members); err != nil {
		return u, err
	}
	if err := tx.QueryRow(ctx, `select count(*)::int from employees where tenant_id=$1 and coalesce(status,'active') <> 'terminated'`, tenantID).Scan(&u.Employees); err != nil {
		return u, err
	}
	if err := tx.QueryRow(ctx, `
		select count(*)::int from agent_chat_messages
		where tenant_id=$1 and role='user' and created_at >= date_trunc('month', now() at time zone 'utc')`, tenantID).Scan(&u.AgentRunsMonth); err != nil {
		return u, err
	}
	return u, nil
}

// CheckMembers refuses the change when it would pass the member cap.
func CheckMembers(ctx context.Context, tx pgx.Tx, tenantID string, adding int) error {
	if adding < 1 {
		adding = 1
	}
	limits, err := Get(ctx, tx, tenantID)
	if err != nil {
		return err
	}
	u, err := Count(ctx, tx, tenantID)
	if err != nil {
		return err
	}
	if u.Members+adding > limits.MaxMembers {
		return exceeded("member", limits.MaxMembers)
	}
	return nil
}

// CheckEmployees refuses the change when it would pass the employee cap.
func CheckEmployees(ctx context.Context, tx pgx.Tx, tenantID string, adding int) error {
	if adding < 1 {
		adding = 1
	}
	limits, err := Get(ctx, tx, tenantID)
	if err != nil {
		return err
	}
	u, err := Count(ctx, tx, tenantID)
	if err != nil {
		return err
	}
	if u.Employees+adding > limits.MaxEmployees {
		return exceeded("employee", limits.MaxEmployees)
	}
	return nil
}

func exceeded(kind string, limit int) error {
	return &httpx.Error{
		Code:    "quota_exceeded",
		Status:  http.StatusForbidden,
		Message: "this company reached its " + kind + " limit (" + strconv.Itoa(limit) + "). An owner can raise the limit.",
	}
}
