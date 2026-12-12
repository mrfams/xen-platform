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
	case "employee.custom_fields_draft":
		empID := str(pm, "employee_id")
		raw, _ := pm["fields"].(map[string]any)
		if empID == "" || len(raw) == 0 {
			return "", httpx.BadRequest("employee_id and fields required")
		}
		if err := e.HR.UpdateEmployeeCustomFields(ctx, empID, raw); err != nil {
			return "", err
		}
		return "employee_custom_fields:" + empID, nil
	case "employee.tax_profile_draft":
		empID := str(pm, "employee_id")
		if empID == "" {
			return "", httpx.BadRequest("employee_id required")
		}
		_, err := e.HR.SetTaxProfile(ctx, empID, hr.TaxProfileInput{
			FedExempt: boolVal(pm, "fed_exempt", false),
			FicaExempt: boolVal(pm, "fica_exempt", false),
			StateExempt: boolVal(pm, "state_exempt", false),
			FutaExempt: boolVal(pm, "futa_exempt", false),
		})
		if err != nil {
			return "", err
		}
		return "employee_tax_profile:" + empID, nil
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
	case "bill.draft":
		var in struct {
			Number string                    `json:"number"`
			Vendor string                    `json:"vendor_name"`
			Issue  string                    `json:"issue_date"`
			Due    string                    `json:"due_date"`
			Memo   string                    `json:"memo"`
			Lines  []accounting.DocLineInput `json:"lines"`
			Approve bool                     `json:"approve"`
			Post   bool                      `json:"post"`
		}
		raw, _ := json.Marshal(pm)
		if err := json.Unmarshal(raw, &in); err != nil {
			return "", httpx.BadRequest("bad bill payload")
		}
		id, err := e.Acct.CreateBill(ctx, in.Number, in.Vendor, in.Issue, in.Due, in.Memo, in.Lines)
		if err != nil {
			return "", err
		}
		if in.Approve {
			_ = e.Acct.ApproveBill(ctx, id)
		}
		if in.Post {
			if _, perr := e.Acct.PostBill(ctx, id); perr != nil {
				return "bill:" + id, perr
			}
		}
		return "bill:" + id, nil
	case "bill.payment_draft":
		billID := str(pm, "bill_id")
		if billID == "" {
			billID = str(pm, "id")
		}
		amt := intVal(pm, "amount_cents")
		if billID == "" || amt <= 0 {
			return "", httpx.BadRequest("bill_id and amount_cents required")
		}
		if err := e.Acct.RecordBillPayment(ctx, billID, amt, str(pm, "date"), str(pm, "method"), str(pm, "bank_account_code")); err != nil {
			return "", err
		}
		return "bill_payment:" + billID, nil
	case "credit_note.draft":
		raw, _ := json.Marshal(pm)
		var in accounting.CreditNoteInput
		if err := json.Unmarshal(raw, &in); err != nil {
			return "", httpx.BadRequest("bad credit note payload")
		}
		if in.IssueDate == "" && str(pm, "issue_date") != "" {
			in.IssueDate = str(pm, "issue_date")
		}
		id, err := e.Acct.CreateCreditNote(ctx, in)
		if err != nil {
			return "", err
		}
		return "credit_note:" + id, nil
	case "invoice.void_draft":
		id := str(pm, "invoice_id")
		if id == "" {
			id = str(pm, "id")
		}
		if id == "" {
			return "", httpx.BadRequest("invoice_id required")
		}
		if err := e.Acct.VoidInvoice(ctx, id); err != nil {
			return "", err
		}
		return "invoice_void:" + id, nil
	case "party.draft":
		raw, _ := json.Marshal(pm)
		var in accounting.PartyInput
		if err := json.Unmarshal(raw, &in); err != nil {
			return "", httpx.BadRequest("bad party payload")
		}
		p, err := e.Acct.CreateParty(ctx, in)
		if err != nil {
			return "", err
		}
		return "party:" + p.ID, nil
	case "bank.reconcile_draft":
		var in struct {
			BankAccountCode  string                       `json:"bank_account_code"`
			StatementDate    string                       `json:"statement_date"`
			StatementBalance int64                        `json:"statement_balance_cents"`
			Lines            []accounting.BankLineInput `json:"lines"`
		}
		raw, _ := json.Marshal(pm)
		if err := json.Unmarshal(raw, &in); err != nil {
			return "", httpx.BadRequest("bad bank reconciliation payload")
		}
		id, err := e.Acct.CreateReconciliation(ctx, in.BankAccountCode, in.StatementDate, in.StatementBalance, in.Lines)
		if err != nil {
			return "", err
		}
		return "bank_reconciliation:" + id, nil
	case "budget.draft":
		raw, _ := json.Marshal(pm)
		var in struct {
			Name  string                         `json:"name"`
			Year  int                            `json:"year"`
			Lines []accounting.BudgetLineInput `json:"lines"`
		}
		if err := json.Unmarshal(raw, &in); err != nil {
			return "", httpx.BadRequest("bad budget payload")
		}
		id, err := e.Acct.CreateBudget(ctx, in.Name, in.Year, in.Lines)
		if err != nil {
			return "", err
		}
		return "budget:" + id, nil
	case "asset.draft":
		raw, _ := json.Marshal(pm)
		var in accounting.AssetInput
		if err := json.Unmarshal(raw, &in); err != nil {
			return "", httpx.BadRequest("bad asset payload")
		}
		a, err := e.Acct.CreateAsset(ctx, in)
		if err != nil {
			return "", err
		}
		pm2 := str(pm, "period_month")
		if pm2 != "" {
			_, _, _ = e.Acct.PostDepreciation(ctx, a.ID, pm2)
		}
		return "fixed_asset:" + a.ID, nil
	case "recurring.draft":
		raw, _ := json.Marshal(pm)
		var in accounting.RecurringInput
		if err := json.Unmarshal(raw, &in); err != nil {
			return "", httpx.BadRequest("bad recurring payload")
		}
		id, err := e.Acct.CreateRecurring(ctx, in)
		if err != nil {
			return "", err
		}
		return "recurring_journal:" + id, nil
	case "fx.rate_draft":
		raw, _ := json.Marshal(pm)
		var in accounting.FXInput
		if err := json.Unmarshal(raw, &in); err != nil {
			return "", httpx.BadRequest("bad fx payload")
		}
		if err := e.Acct.SetFXRate(ctx, in); err != nil {
			return "", err
		}
		return "fx_rate:" + in.Base + "/" + in.Quote, nil
	case "opening.draft":
		raw, _ := json.Marshal(pm)
		var in struct {
			AsOfDate string                      `json:"as_of_date"`
			Items    []accounting.OpeningInput `json:"items"`
		}
		if err := json.Unmarshal(raw, &in); err != nil {
			return "", httpx.BadRequest("bad opening payload")
		}
		jid, err := e.Acct.SetOpeningBalances(ctx, in.AsOfDate, in.Items)
		if err != nil {
			return "", err
		}
		return "opening:" + jid, nil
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
	case "expense.draft":
		raw, _ := json.Marshal(pm)
		var in accounting.ExpenseInput
		if err := json.Unmarshal(raw, &in); err != nil {
			return "", httpx.BadRequest("bad expense payload")
		}
		id, _, _, err := e.Acct.CreateExpense(ctx, in)
		if err != nil {
			return "", err
		}
		return "expense:" + id, nil
	case "expense.approve_draft":
		id := str(pm, "claim_id")
		if id == "" {
			id = str(pm, "expense_id")
		}
		if id == "" {
			return "", httpx.BadRequest("claim_id required")
		}
		if err := e.Acct.ApproveExpense(ctx, id); err != nil {
			return "", err
		}
		return "expense_approved:" + id, nil
	case "po.draft":
		raw, _ := json.Marshal(pm)
		var in accounting.POInput
		if err := json.Unmarshal(raw, &in); err != nil {
			return "", httpx.BadRequest("bad po payload")
		}
		id, err := e.Acct.CreatePO(ctx, in)
		if err != nil {
			return "", err
		}
		return "purchase_order:" + id, nil
	case "grn.draft":
		raw, _ := json.Marshal(pm)
		var in accounting.GRNInput
		if err := json.Unmarshal(raw, &in); err != nil {
			return "", httpx.BadRequest("bad grn payload")
		}
		id, err := e.Acct.CreateGRN(ctx, in)
		if err != nil {
			return "", err
		}
		return "goods_receipt:" + id, nil
	case "inventory.draft":
		raw, _ := json.Marshal(pm)
		var in accounting.MoveInput
		if err := json.Unmarshal(raw, &in); err != nil {
			return "", httpx.BadRequest("bad inventory payload")
		}
		out, err := e.Acct.RecordMove(ctx, in)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("stock_move:%v", out["id"]), nil
	case "payment_run.draft":
		raw, _ := json.Marshal(pm)
		var in accounting.PayRunInput
		if err := json.Unmarshal(raw, &in); err != nil {
			return "", httpx.BadRequest("bad payment run payload")
		}
		id, total, err := e.Acct.CreatePaymentRun(ctx, in)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("payment_run:%s:%d", id, total), nil
	case "tax_code.draft":
		raw, _ := json.Marshal(pm)
		var in accounting.TaxCode
		if err := json.Unmarshal(raw, &in); err != nil {
			return "", httpx.BadRequest("bad tax code payload")
		}
		id, err := e.Acct.CreateTaxCode(ctx, in)
		if err != nil {
			return "", err
		}
		return "tax_code:" + id, nil
	case "fx.revalue_draft":
		raw, _ := json.Marshal(pm)
		var in accounting.FXRevalInput
		if err := json.Unmarshal(raw, &in); err != nil {
			return "", httpx.BadRequest("bad fx payload")
		}
		out, err := e.Acct.FXRevalue(ctx, in)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("fx_revaluation:%v", out["id"]), nil
	case "asset.dispose_draft":
		id := str(pm, "asset_id")
		if id == "" {
			return "", httpx.BadRequest("asset_id required")
		}
		out, err := e.Acct.DisposeAsset(ctx, id, str(pm, "date"), intVal(pm, "proceeds_cents"), str(pm, "cash_account_code"))
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("asset_disposed:%v", out["id"]), nil
	case "bank.import_draft":
		raw, _ := json.Marshal(pm)
		var in struct {
			BankAccountID string                  `json:"bank_account_id"`
			StmtDate      string                  `json:"statement_date"`
			StmtBalance   int64                   `json:"statement_balance_cents"`
			Lines         []accounting.BankLineInput `json:"lines"`
		}
		if err := json.Unmarshal(raw, &in); err != nil {
			return "", httpx.BadRequest("bad bank import payload")
		}
		id, out, err := e.Acct.ImportBankLines(ctx, in.BankAccountID, in.StmtDate, in.StmtBalance, in.Lines)
		if err != nil {
			return "", err
		}
		_ = out
		return "bank_import:" + id, nil
	case "recurring_invoice.draft":
		raw, _ := json.Marshal(pm)
		var in accounting.RecurringInvInput
		if err := json.Unmarshal(raw, &in); err != nil {
			return "", httpx.BadRequest("bad recurring invoice payload")
		}
		id, err := e.Acct.CreateRecurringInvoice(ctx, in)
		if err != nil {
			return "", err
		}
		return "recurring_invoice:" + id, nil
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

func intVal(m map[string]any, k string) int64 {
	if v, ok := m[k]; ok {
		switch x := v.(type) {
		case float64:
			return int64(x)
		case int64:
			return x
		case int:
			return int64(x)
		case json.Number:
			n, _ := x.Int64()
			return n
		}
	}
	return 0
}

var _ = fmt.Sprintf
