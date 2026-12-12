package agents

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"flow/api/internal/accounting"
	"flow/api/internal/hr"
	"flow/api/internal/httpx"
	"flow/api/internal/meta"
	"flow/api/internal/payroll"
	"flow/api/internal/rules"
)

// Executor runs approved draft actions against real services.
// Every branch validates input. Money math stays in payroll.
type Executor struct {
	Agents  *Service
	HR      *hr.Service
	Payroll *payroll.Service
	Acct    *accounting.Service
	Rules   *rules.Service
	Meta    *meta.Service
}

// Execute applies one approved action payload. Returns a result ref.
func (e *Executor) Execute(ctx context.Context, toolKey string, payload any) (string, error) {
	pm := asMap(payload)
	if pm == nil {
		return "", httpx.BadRequest("payload must be an object")
	}
	switch toolKey {
	case "employee.read":
		return "", httpx.BadRequest("read tools need no execution")
	case "employee.terminate_draft":
		empID := str(pm, "employee_id")
		end := str(pm, "end_date")
		if empID == "" {
			return "", httpx.BadRequest("employee_id required")
		}
		if err := e.HR.TerminateEmployee(ctx, empID, end); err != nil {
			return "", err
		}
		return "employee:" + empID, nil
	case "employee.profile_draft":
		empID := str(pm, "employee_id")
		field := str(pm, "field")
		val := str(pm, "new_value")
		if field == "" {
			field = str(pm, "value")
		}
		if empID == "" || field == "" {
			return "", httpx.BadRequest("employee_id, field and new_value required")
		}
		v, err := e.HR.CreateProfileChange(ctx, empID, field, val)
		if err != nil {
			return "", err
		}
		return "profile_change:" + v.ID, nil
	case "leave.decide_draft":
		id := str(pm, "leave_id")
		if id == "" {
			id = str(pm, "id")
		}
		if id == "" {
			return "", httpx.BadRequest("leave_id required")
		}
		if err := e.HR.DecideLeave(ctx, id, boolVal(pm, "approve", true)); err != nil {
			return "", err
		}
		return "leave:" + id, nil
	case "timesheet.decide_draft":
		id := str(pm, "entry_id")
		if id == "" {
			id = str(pm, "id")
		}
		if id == "" {
			return "", httpx.BadRequest("entry_id required")
		}
		if err := e.HR.DecideTimeEntry(ctx, id, boolVal(pm, "approve", true)); err != nil {
			return "", err
		}
		return "time_entry:" + id, nil
	case "time.entry_draft":
		empID := str(pm, "employee_id")
		if empID == "" {
			return "", httpx.BadRequest("employee_id required")
		}
		err := e.HR.AddTimeEntry(ctx, empID, str(pm, "work_date"), str(pm, "kind"), str(pm, "hours"), str(pm, "note"), str(pm, "status"))
		if err != nil {
			return "", err
		}
		return "time_entry:" + empID, nil
	case "document.draft":
		in := hr.DocumentInput{
			EmployeeID: str(pm, "employee_id"), DocType: str(pm, "doc_type"),
			Title: str(pm, "title"), Issuer: str(pm, "issuer"),
			IssueDate: str(pm, "issue_date"), ExpiryDate: str(pm, "expiry_date"),
			Reference: str(pm, "reference"), Note: str(pm, "note"),
		}
		v, err := e.HR.CreateDocument(ctx, in)
		if err != nil {
			return "", err
		}
		return "document:" + v.ID, nil
	case "onboarding.draft":
		empID := str(pm, "employee_id")
		if empID == "" {
			return "", httpx.BadRequest("employee_id required")
		}
		err := e.HR.SetOnboardingStep(ctx, empID, str(pm, "step_key"), str(pm, "label"),
			str(pm, "due_date"), str(pm, "status"), str(pm, "note"))
		if err != nil {
			return "", err
		}
		return "onboarding:" + empID, nil
	case "holiday.draft":
		v, err := e.HR.CreateHoliday(ctx, str(pm, "country"), str(pm, "region"),
			str(pm, "name"), str(pm, "holiday_date"), boolVal(pm, "recurring", false))
		if err != nil {
			return "", err
		}
		return "holiday:" + v.ID, nil
	case "payroll.draft_run":
		id, err := e.Payroll.CreateRun(ctx, str(pm, "label"), str(pm, "period_start"),
			str(pm, "period_end"), str(pm, "pay_date"), str(pm, "run_type"))
		if err != nil {
			return "", err
		}
		if boolVal(pm, "calculate", false) {
			if _, cerr := e.Payroll.Calculate(ctx, id); cerr != nil {
				return "", cerr
			}
		}
		return "pay_run:" + id, nil
	case "payroll.adjustment_draft":
		raw, _ := json.Marshal(pm)
		var in payroll.AdjustmentInput
		if err := json.Unmarshal(raw, &in); err != nil {
			return "", httpx.BadRequest("bad adjustment payload")
		}
		v, err := e.Payroll.CreateAdjustment(ctx, in)
		if err != nil {
			return "", err
		}
		return "adjustment:" + v.ID, nil
	case "payroll.cycle_draft":
		v, err := e.Payroll.CreateCycle(ctx, str(pm, "frequency"), str(pm, "anchor_date"), str(pm, "label"))
		if err != nil {
			return "", err
		}
		return "pay_cycle:" + v.ID, nil
	case "payroll.correction_draft":
		runID := str(pm, "run_id")
		if runID == "" {
			return "", httpx.BadRequest("run_id required")
		}
		run, err := e.Payroll.GetRun(ctx, runID)
		if err != nil {
			return "", err
		}
		if run.Status != "posted" {
			return "", httpx.Conflict("only a posted run can be corrected")
		}
		if run.JournalID == "" {
			return "", httpx.Conflict("posted run has no journal to reverse")
		}
		revID, err := e.Acct.ReverseJournal(ctx, run.JournalID)
		if err != nil {
			return "", err
		}
		corrID, err := e.Payroll.CreateCorrectionRun(ctx, run, revID)
		if err != nil {
			return "", err
		}
		return "correction_run:" + corrID, nil
	case "payroll.execute_run":
		runID := str(pm, "run_id")
		if runID == "" {
			return "", httpx.BadRequest("run_id required")
		}
		if _, err := e.Payroll.Calculate(ctx, runID); err != nil {
			return "", err
		}
		if boolVal(pm, "approve", false) {
			if err := e.Payroll.Approve(ctx, runID); err != nil {
				return "", err
			}
		}
		return "pay_run:" + runID, nil
	case "benefit.draft":
		raw, _ := json.Marshal(pm)
		var in payroll.EnrollmentInput
		if err := json.Unmarshal(raw, &in); err != nil {
			return "", httpx.BadRequest("bad benefit payload")
		}
		if in.PlanCode == "" && !boolVal(pm, "create_plan", false) {
			return "", httpx.BadRequest("plan_code required")
		}
		if boolVal(pm, "create_plan", false) {
			if _, err := e.Payroll.CreateBenefitPlan(ctx, in.PlanCode, str(pm, "plan_name"), str(pm, "plan_kind")); err != nil {
				return "", err
			}
		}
		v, err := e.Payroll.CreateEnrollment(ctx, in)
		if err != nil {
			return "", err
		}
		return "enrollment:" + v.ID, nil
	case "garnishment.draft":
		raw, _ := json.Marshal(pm)
		var in payroll.GarnishmentInput
		if err := json.Unmarshal(raw, &in); err != nil {
			return "", httpx.BadRequest("bad garnishment payload")
		}
		v, err := e.Payroll.CreateGarnishment(ctx, in)
		if err != nil {
			return "", err
		}
		return "garnishment:" + v.ID, nil
	case "journal.draft":
		var in struct {
			Date        string                        `json:"date"`
			Memo        string                        `json:"memo"`
			SourceType  string                        `json:"source_type"`
			SourceID    string                        `json:"source_id"`
			Idempotency string                        `json:"idempotency_key"`
			Lines       []accounting.JournalLineInput `json:"lines"`
		}
		raw, _ := json.Marshal(pm)
		if err := json.Unmarshal(raw, &in); err != nil {
			return "", httpx.BadRequest("bad journal payload")
		}
		id, _, err := e.Acct.PostJournal(ctx, in.Date, in.Memo, in.SourceType, in.SourceID, in.Idempotency, in.Lines)
		if err != nil {
			return "", err
		}
		return "journal:" + id, nil
	case "invoice.draft":
		var in struct {
			Number   string                    `json:"number"`
			Customer string                    `json:"customer_name"`
			Email    string                    `json:"customer_email"`
			Issue    string                    `json:"issue_date"`
			Due      string                    `json:"due_date"`
			Memo     string                    `json:"memo"`
			Send     bool                      `json:"send"`
			Lines    []accounting.DocLineInput `json:"lines"`
		}
		raw, _ := json.Marshal(pm)
		if err := json.Unmarshal(raw, &in); err != nil {
			return "", httpx.BadRequest("bad invoice payload")
		}
		id, err := e.Acct.CreateInvoice(ctx, in.Number, in.Customer, in.Email, in.Issue, in.Due, in.Memo, in.Lines, in.Send)
		if err != nil {
			return "", err
		}
		return "invoice:" + id, nil
	case "memory.write":
		m, err := e.Agents.CreateMemory(ctx, Memory{
			UserID: str(pm, "user_id"), AgentID: str(pm, "agent_id"),
			Kind: str(pm, "kind"), Subject: str(pm, "subject"),
			Body: str(pm, "body"), Source: str(pm, "source"),
		})
		if err != nil {
			return "", err
		}
		return "memory:" + m.ID, nil
	case "knowledge.write":
		d, err := e.Agents.CreateKnowledge(ctx, KnowledgeDoc{
			Title: str(pm, "title"), Kind: str(pm, "source_kind"),
			URL: str(pm, "source_url"), Body: str(pm, "body"),
		})
		if err != nil {
			return "", err
		}
		return "knowledge:" + d.ID, nil
	case "gap.log":
		err := e.Agents.LogGap(ctx, str(pm, "capability"), str(pm, "detail"), str(pm, "kind"))
		if err != nil {
			return "", err
		}
		return "gap:logged", nil
	case "rule.draft":
		raw, _ := json.Marshal(pm)
		var in rules.CreateInput
		if err := json.Unmarshal(raw, &in); err != nil {
			return "", httpx.BadRequest("bad rule payload")
		}
		v, err := e.Rules.Create(ctx, in)
		if err != nil {
			return "", err
		}
		return "rule:" + v.ID, nil
	case "meta.add_field":
		err := e.Meta.AddField(ctx, str(pm, "object_key"), str(pm, "key"), str(pm, "label"), str(pm, "type"), boolVal(pm, "required", false))
		if err != nil {
			return "", err
		}
		return "field:" + str(pm, "object_key") + "." + str(pm, "key"), nil
	case "email.send_payslip":
		runID := str(pm, "run_id")
		if runID == "" {
			return "", httpx.BadRequest("run_id required")
		}
		run, err := e.Payroll.GetRun(ctx, runID)
		if err != nil {
			return "", err
		}
		if err := e.Payroll.QueuePayslipEmails(ctx, runID, run.Lines); err != nil {
			return "", err
		}
		return "outbox:queued", nil
	default:
		return "", httpx.BadRequest("tool " + toolKey + " has no executor yet")
	}
}

func asMap(v any) map[string]any {
	if v == nil {
		return nil
	}
	switch t := v.(type) {
	case map[string]any:
		return t
	case json.RawMessage:
		var m map[string]any
		if err := json.Unmarshal(t, &m); err != nil {
			return nil
		}
		return m
	case []byte:
		var m map[string]any
		if err := json.Unmarshal(t, &m); err != nil {
			return nil
		}
		return m
	default:
		raw, err := json.Marshal(t)
		if err != nil {
			return nil
		}
		var m map[string]any
		if json.Unmarshal(raw, &m) != nil {
			return nil
		}
		return m
	}
}

func str(m map[string]any, k string) string {
	if v, ok := m[k]; ok {
		if s, ok := v.(string); ok {
			return strings.TrimSpace(s)
		}
	}
	return ""
}

func boolVal(m map[string]any, k string, def bool) bool {
	if v, ok := m[k]; ok {
		if b, ok := v.(bool); ok {
			return b
		}
	}
	return def
}

var _ = fmt.Sprintf
