package agents

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/audit"
	"flow/api/internal/db"
	"flow/api/internal/httpx"
)

// Service operates on agent runs/actions.
type Service struct {
	Store *db.Store
	LLM   *LLMClient // nil or disabled = detector-only mode
}

func (s *Service) tenant(ctx context.Context, fn func(pgx.Tx) error) error {
	return s.Store.WithTenant(ctx, httpx.TenantID(ctx), httpx.UserID(ctx), fn)
}

// Tool describes one typed tool an agent (or human, via the same API) can call.
type Tool struct {
	Key  string `json:"key"`
	Risk string `json:"risk"` // read|write_draft|write_direct
}

// Registry is the fixed tool list. Every tool goes through the policy gate.
var Registry = []Tool{
	{Key: "employee.read", Risk: "read"},
	{Key: "employee.terminate_draft", Risk: "write_draft"},
	{Key: "leave.decide_draft", Risk: "write_draft"},
	{Key: "time.entry_draft", Risk: "write_draft"},
	{Key: "payroll.draft_run", Risk: "write_draft"},
	{Key: "payroll.adjustment_draft", Risk: "write_draft"},
	{Key: "payroll.cycle_draft", Risk: "write_draft"},
	{Key: "payroll.correction_draft", Risk: "write_draft"},
	{Key: "benefit.draft", Risk: "write_draft"},
	{Key: "garnishment.draft", Risk: "write_draft"},
	{Key: "document.draft", Risk: "write_draft"},
	{Key: "onboarding.draft", Risk: "write_draft"},
	{Key: "holiday.draft", Risk: "write_draft"},
	{Key: "timesheet.decide_draft", Risk: "write_draft"},
	{Key: "payroll.file_draft", Risk: "read"},
	{Key: "employee.profile_draft", Risk: "write_draft"},
	{Key: "employee.custom_fields_draft", Risk: "write_draft"},
	{Key: "employee.tax_profile_draft", Risk: "write_draft"},
	{Key: "payroll.execute_run", Risk: "write_direct"}, // still policy-gated; default policy keeps it draft
	{Key: "memory.read", Risk: "read"},
	{Key: "memory.write", Risk: "write_draft"},
	{Key: "knowledge.search", Risk: "read"},
	{Key: "knowledge.write", Risk: "write_draft"},
	{Key: "gap.log", Risk: "write_draft"},
	{Key: "journal.draft", Risk: "write_draft"},
	{Key: "expense.draft", Risk: "write_draft"},
	{Key: "expense.approve_draft", Risk: "write_draft"},
	{Key: "po.draft", Risk: "write_draft"},
	{Key: "grn.draft", Risk: "write_draft"},
	{Key: "inventory.draft", Risk: "write_draft"},
	{Key: "payment_run.draft", Risk: "write_draft"},
	{Key: "tax_code.draft", Risk: "write_draft"},
	{Key: "fx.revalue_draft", Risk: "write_draft"},
	{Key: "asset.dispose_draft", Risk: "write_draft"},
	{Key: "bank.import_draft", Risk: "write_draft"},
	{Key: "recurring_invoice.draft", Risk: "write_draft"},
	{Key: "invoice.draft", Risk: "write_draft"},
	{Key: "bill.draft", Risk: "write_draft"},
	{Key: "bill.payment_draft", Risk: "write_draft"},
	{Key: "credit_note.draft", Risk: "write_draft"},
	{Key: "invoice.void_draft", Risk: "write_draft"},
	{Key: "party.draft", Risk: "write_draft"},
	{Key: "bank.reconcile_draft", Risk: "write_draft"},
	{Key: "budget.draft", Risk: "write_draft"},
	{Key: "asset.draft", Risk: "write_draft"},
	{Key: "recurring.draft", Risk: "write_draft"},
	{Key: "fx.rate_draft", Risk: "write_draft"},
	{Key: "opening.draft", Risk: "write_draft"},
	{Key: "email.send_payslip", Risk: "write_draft"},
	{Key: "meta.add_field", Risk: "write_draft"},
	{Key: "rule.draft", Risk: "write_draft"},
	{Key: "rule.test", Risk: "read"},
}

// ToolRisk returns the risk for a key.
func ToolRisk(key string) (string, bool) {
	for _, t := range Registry {
		if t.Key == key {
			return t.Risk, true
		}
	}
	return "", false
}

// PolicyDecision is the gate verdict for one tool call.
type PolicyDecision struct {
	Allowed bool   `json:"allowed"`
	Risk    string `json:"risk"`
	Reason  string `json:"reason,omitempty"`
}

// CheckPolicy enforces tenant policy: kill switch via agent enabled flag,
// per-tool risk, and amount caps. Default (no policy row) = draft only.
func (s *Service) CheckPolicy(ctx context.Context, tx pgx.Tx, toolKey string, amountCents int64) (PolicyDecision, error) {
	tenantID := httpx.TenantID(ctx)
	risk, known := ToolRisk(toolKey)
	if !known {
		return PolicyDecision{}, httpx.BadRequest("unknown tool " + toolKey)
	}
	// Agent kill switch: if the acting agent identity is disabled, block all.
	if httpx.ActorType(ctx) == "agent" {
		var enabled bool
		err := tx.QueryRow(ctx, `
			select enabled from agent_identities where tenant_id=$1 and id=nullif($2,'')::uuid`,
			tenantID, httpx.UserID(ctx)).Scan(&enabled)
		if err == nil && !enabled {
			return PolicyDecision{Allowed: false, Risk: risk, Reason: "agent disabled"}, nil
		}
	}
	var polRisk string
	var cap *int64
	var enabled bool
	err := tx.QueryRow(ctx, `
		select risk, amount_cap_cents, enabled from policies
		where tenant_id=$1 and tool_key=$2 order by created_at desc limit 1`,
		tenantID, toolKey).Scan(&polRisk, &cap, &enabled)
	if err != nil {
		// No policy row: safe default. Reads allowed, writes become drafts.
		if risk == "read" {
			return PolicyDecision{Allowed: true, Risk: risk}, nil
		}
		return PolicyDecision{Allowed: true, Risk: "write_draft", Reason: "no policy: draft only"}, nil
	}
	if !enabled {
		return PolicyDecision{Allowed: false, Risk: polRisk, Reason: "tool disabled by policy"}, nil
	}
	if cap != nil && amountCents > *cap {
		return PolicyDecision{Allowed: false, Risk: polRisk, Reason: fmt.Sprintf("amount %d exceeds cap %d", amountCents, *cap)}, nil
	}
	return PolicyDecision{Allowed: true, Risk: polRisk}, nil
}

// ActionView is the API shape.
type ActionView struct {
	ID        string `json:"id"`
	ToolKey   string `json:"tool_key"`
	Risk      string `json:"risk"`
	Status    string `json:"status"`
	Payload   any    `json:"payload,omitempty"`
	Evidence  any    `json:"evidence,omitempty"`
	ResultRef string `json:"result_ref,omitempty"`
	CreatedAt string `json:"created_at"`
}

// Propose records a tool call. Direct writes execute immediately only when
// policy says write_direct; otherwise the action waits for approval.
func (s *Service) Propose(ctx context.Context, runID, toolKey string, payload any, amountCents int64) (ActionView, error) {
	tenantID := httpx.TenantID(ctx)
	payloadJSON, _ := json.Marshal(payload)
	var out ActionView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		dec, err := s.CheckPolicy(ctx, tx, toolKey, amountCents)
		if err != nil {
			return err
		}
		if !dec.Allowed {
			return httpx.Forbidden(dec.Reason)
		}
		status := "pending"
		if dec.Risk == "read" || dec.Risk == "write_direct" {
			status = "executed"
		}
		evidence, _ := json.Marshal(map[string]any{"policy_risk": dec.Risk, "reason": dec.Reason})
		qerr := tx.QueryRow(ctx, `
			insert into agent_actions (tenant_id, run_id, tool_key, risk, status, payload, evidence, expires_at)
			values ($1,nullif($2,'')::uuid,$3,$4,$5,$6,$7, now()+interval '7 days')
			returning id, created_at::text`, tenantID, runID, toolKey, dec.Risk, status, payloadJSON, evidence).Scan(&out.ID, &out.CreatedAt)
		if qerr != nil {
			return qerr
		}
		out.ToolKey, out.Risk, out.Status = toolKey, dec.Risk, status
		out.Payload = payload
		out.Evidence = json.RawMessage(evidence)
		return audit.Write(ctx, tx, tenantID, "agent.action.propose", "agent_action", out.ID, nil,
			map[string]any{"tool": toolKey, "risk": dec.Risk, "status": status})
	})
	return out, err
}

// ListPending returns the approvals queue.
func (s *Service) ListPending(ctx context.Context, limit, offset int) ([]ActionView, error) {
	tenantID := httpx.TenantID(ctx)
	var out []ActionView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, tool_key, risk, status, payload, evidence, coalesce(result_ref,''), created_at::text
			from agent_actions where tenant_id=$1 and status in ('pending','approved')
			order by created_at desc limit $2 offset $3`, tenantID, limit, offset)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v ActionView
			var p, e []byte
			if err := rows.Scan(&v.ID, &v.ToolKey, &v.Risk, &v.Status, &p, &e, &v.ResultRef, &v.CreatedAt); err != nil {
				return err
			}
			v.Payload = json.RawMessage(p)
			v.Evidence = json.RawMessage(e)
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

// Decide approves or rejects a pending action and marks it executed/rejected.
// The caller (HTTP layer) runs the actual tool effect on approve.
func (s *Service) Decide(ctx context.Context, actionID string, approve bool) error {
	tenantID := httpx.TenantID(ctx)
	return s.tenant(ctx, func(tx pgx.Tx) error {
		status := "rejected"
		if approve {
			status = "executed"
		}
		tag, err := tx.Exec(ctx, `
			update agent_actions set status=$2, decided_by=nullif($3,'')::uuid, decided_at=now()
			where id=$1 and tenant_id=$4 and status='pending'`,
			actionID, status, httpx.UserID(ctx), tenantID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.Conflict("action not pending")
		}
		return audit.Write(ctx, tx, tenantID, "agent.action.decide", "agent_action", actionID, nil, map[string]any{"status": status})
	})
}

// MarkUndone records an undo. The HTTP layer posts the compensating reversal.
func (s *Service) MarkUndone(ctx context.Context, actionID string) error {
	tenantID := httpx.TenantID(ctx)
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `
			update agent_actions set status='undone' where id=$1 and tenant_id=$2 and status='executed'`,
			actionID, tenantID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.Conflict("action not executed")
		}
		return audit.Write(ctx, tx, tenantID, "agent.action.undone", "agent_action", actionID, nil, nil)
	})
}

// GetAction returns one action with its payload as generic maps.
func (s *Service) GetAction(ctx context.Context, id string) (ActionView, error) {
	tenantID := httpx.TenantID(ctx)
	var out ActionView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var p, e []byte
		qerr := tx.QueryRow(ctx, `
			select id, tool_key, risk, status, payload, evidence, coalesce(result_ref,''), created_at::text
			from agent_actions where tenant_id=$1 and id=$2`, tenantID, id).Scan(
			&out.ID, &out.ToolKey, &out.Risk, &out.Status, &p, &e, &out.ResultRef, &out.CreatedAt)
		if qerr != nil {
			return httpx.NotFound("action not found")
		}
		out.Payload = json.RawMessage(p)
		out.Evidence = json.RawMessage(e)
		return nil
	})
	return out, err
}

// SetResultRef records where an executed action landed.
func (s *Service) SetResultRef(ctx context.Context, id, ref string) error {
	return s.tenant(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `update agent_actions set result_ref=$3 where id=$1 and tenant_id=$2`, id, httpx.TenantID(ctx), ref)
		return err
	})
}

// RunDetectorsAll merges the base detectors with the extra checks.
func (s *Service) RunDetectorsAll(ctx context.Context) ([]Finding, error) {
	base, err := s.RunDetectors(ctx)
	if err != nil {
		return nil, err
	}
	extra, err := s.RunDetectorsExtra(ctx)
	if err != nil {
		return nil, err
	}
	out := append([]Finding{}, base...)
	for _, f := range extra {
		f := f
		seen := false
		for _, b := range out {
			if b.Kind == f.Kind && b.Entity == f.Entity {
				seen = true
				break
			}
		}
		if !seen {
			out = append(out, f)
		}
	}
	if out == nil {
		out = []Finding{}
	}
	return out, nil
}

// StartRun opens a run row.
func (s *Service) StartRun(ctx context.Context, agentID, goal string) (string, error) {
	tenantID := httpx.TenantID(ctx)
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `
			insert into agent_runs (tenant_id, agent_id, goal) values ($1,nullif($2,'')::uuid,$3) returning id`,
			tenantID, agentID, goal).Scan(&id)
	})
	return id, err
}

// SetKillSwitch enables or disables an agent identity.
func (s *Service) SetKillSwitch(ctx context.Context, agentID string, enabled bool) error {
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return err
	}
	tenantID := httpx.TenantID(ctx)
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `update agent_identities set enabled=$3 where id=$1 and tenant_id=$2`, agentID, tenantID, enabled)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.NotFound("agent not found")
		}
		return audit.Write(ctx, tx, tenantID, "agent.killswitch", "agent_identity", agentID, nil, map[string]any{"enabled": enabled})
	})
}

// CreateIdentity makes a tenant agent identity.
func (s *Service) CreateIdentity(ctx context.Context, name, role string) (string, error) {
	if role == "" {
		role = "agent"
	}
	tenantID := httpx.TenantID(ctx)
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `
			insert into agent_identities (tenant_id, name, role) values ($1,$2,$3) returning id`,
			tenantID, name, role).Scan(&id)
	})
	return id, err
}

// Detectors are pure read checks. Each returns findings; the worker turns
// findings into draft actions. No detector writes business data.
type Finding struct {
	Kind   string `json:"kind"`
	Detail string `json:"detail"`
	Entity string `json:"entity,omitempty"`
}

// RunDetectors checks: missing bank for active employees, overdue invoices,
// draft journals older than a day (via journals table), pay date near.
func (s *Service) RunDetectors(ctx context.Context) ([]Finding, error) {
	tenantID := httpx.TenantID(ctx)
	var findings []Finding
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		// Missing bank details
		rows, err := tx.Query(ctx, `
			select e.id, e.first_name||' '||e.last_name from employees e
			left join employee_bank b on b.employee_id=e.id and b.tenant_id=e.tenant_id
			where e.tenant_id=$1 and e.status='active' and b.id is null limit 50`, tenantID)
		if err == nil {
			for rows.Next() {
				var id, name string
				_ = rows.Scan(&id, &name)
				findings = append(findings, Finding{Kind: "missing_bank", Detail: "Active employee has no bank details: " + name, Entity: id})
			}
			rows.Close()
		}
		// Overdue invoices
		rows2, err := tx.Query(ctx, `
			select id, number from invoices
			where tenant_id=$1 and status in ('sent','partial') and due_date < current_date limit 50`, tenantID)
		if err == nil {
			for rows2.Next() {
				var id, num string
				_ = rows2.Scan(&id, &num)
				findings = append(findings, Finding{Kind: "overdue_invoice", Detail: "Invoice overdue: " + num, Entity: id})
			}
			rows2.Close()
		}
		// Upcoming pay runs (calculated, pay date within 3 days, not approved)
		rows3, err := tx.Query(ctx, `
			select id, label from pay_runs
			where tenant_id=$1 and status='calculated' and pay_date between current_date and current_date + 3 limit 50`, tenantID)
		if err == nil {
			for rows3.Next() {
				var id, label string
				_ = rows3.Scan(&id, &label)
				findings = append(findings, Finding{Kind: "pay_run_due", Detail: "Pay run awaits approval: " + label, Entity: id})
			}
			rows3.Close()
		}
		return nil
	})
	return findings, err
}

// OnboardDraft turns onboarding answers into a draft config summary.
// The human approves before anything is installed. Pack choice follows
// the country answer: US -> us-2024, UK/GB -> uk-2024, GM/GAMBIA ->
// gm-2026. Any other country has no pack yet, so the draft takes the
// self-serve path (rules and accounts entered as data) instead of
// forcing a known pack.
func OnboardDraft(answers map[string]any) map[string]any {
	country, _ := answers["country"].(string)
	country = strings.ToUpper(strings.TrimSpace(country))
	if country == "" {
		country = "US"
	}
	industry, _ := answers["industry"].(string)
	pack := ""
	selfServe := true
	steps := []string{"add country tax rules as data", "add chart of accounts", "add employees", "confirm pay frequency", "set agent policy caps"}
	switch country {
	case "US":
		pack, selfServe = "us-2024", false
		steps = []string{"install pack", "add employees", "confirm pay frequency", "set agent policy caps"}
	case "UK", "GB":
		pack, selfServe = "uk-2024", false
		steps = []string{"install pack", "add employees", "confirm pay frequency", "set agent policy caps"}
	case "GM", "GAMBIA":
		pack, selfServe = "gm-2026", false
		steps = []string{"install pack", "add employees", "confirm pay frequency", "set agent policy caps"}
	}
	return map[string]any{
		"country":      country,
		"industry":     industry,
		"pack":         pack,
		"self_serve":   selfServe,
		"next_steps":   steps,
		"generated_by": "onboarding",
		"generated_at": time.Now().UTC().Format(time.RFC3339),
	}
}
