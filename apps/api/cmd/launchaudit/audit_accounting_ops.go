package main

import (
	"fmt"
	"net/http"
)

// auditAccountingOps covers the money-operations routes: bank accounts and
// imports, reconciliation and matching, deferred revenue, payment runs,
// fiscal calendars, saved reports, attachments, bank change requests, AP
// policies, dunning levels and recurring invoices.

func (e *env) auditAccountingOps() error {
	var failures []string
	fail := func(format string, args ...any) {
		msg := fmt.Sprintf(format, args...)
		failures = append(failures, msg)
		fmt.Println("  FAIL " + msg)
	}

	tid, owner, token, err := e.newOrgLogin("Accounting Ops", "GM", "GMD")
	if err != nil {
		return fmt.Errorf("org: %w", err)
	}
	if err := e.installPack(tid, owner, "gm/2026"); err != nil {
		return fmt.Errorf("install pack: %w", err)
	}
	_, _, adminToken, err := e.addMember(tid, "admin", "Ops Approver")
	if err != nil {
		return fmt.Errorf("approver: %w", err)
	}
	do := func(label, method, path, tok string, body any, want int) (int, map[string]any, string) {
		code, out, raw := e.api(tok, method, path, body)
		if code != want {
			fail("%s status=%d body=%s; want %d", label, code, trunc(raw, 200), want)
		}
		return code, out, raw
	}

	// A bank account plus a posted journal for reconciliation.
	do("create bank account", "POST", "/v1/bank-accounts", token, map[string]any{
		"code": "1011", "name": "Audit Bank", "currency": "GMD", "account_code": "1010",
	}, http.StatusCreated)
	if rows, ok := decodeArray(e, token, "/v1/bank-accounts"); !ok {
		fail("list bank accounts failed")
	} else if !hasStr(rows, "code", "1011") {
		fail("bank account 1011 missing from list")
	}
	do("create bank rule", "POST", "/v1/bank-import-rules", token, map[string]any{
		"code": "RULE-AUDIT", "contains_text": "Customer A", "account_code": "4010",
	}, http.StatusCreated)

	code, j, raw := do("journal for match", "POST", "/v1/journals", token, map[string]any{
		"date": "2026-03-10", "memo": "Bank deposit",
		"lines": []map[string]any{
			{"account_code": "1010", "debit_cents": 75000, "credit_cents": 0},
			{"account_code": "4010", "debit_cents": 0, "credit_cents": 75000},
		},
	}, http.StatusCreated)
	if code == 201 && jstr(j, "id") == "" {
		fail("journal id missing: %s", trunc(raw, 160))
	}

	// Reconciliation with one line, then auto-match it.
	code, rec, raw := do("create reconciliation", "POST", "/v1/bank-reconciliations", token, map[string]any{
		"bank_account_code": "1010", "statement_date": "2026-03-10", "statement_balance_cents": 75000,
		"lines": []map[string]any{{"txn_date": "2026-03-10", "description": "Customer A", "amount_cents": 75000}},
	}, http.StatusCreated)
	recID := jstr(rec, "id")
	if code == 201 && recID == "" {
		fail("reconciliation id missing: %s", trunc(raw, 160))
	}
	_, detail, raw := do("get reconciliation", "GET", "/v1/bank-reconciliations/"+recID, token, nil, http.StatusOK)
	lineID := ""
	if lines := decodeArrFrom(detail["lines"]); len(lines) > 0 {
		lineID = jstr(lines[0], "id")
	}
	if recID != "" && lineID == "" {
		fail("reconciliation line id missing: %s", trunc(raw, 240))
	}
	if lineID != "" {
		do("match bank line", "POST", "/v1/bank-reconciliations/"+recID+"/lines/"+lineID+"/match", token, map[string]any{}, http.StatusOK)
		_, after, raw := do("get reconciliation matched", "GET", "/v1/bank-reconciliations/"+recID, token, nil, http.StatusOK)
		if r, ok := after["reconciliation"].(map[string]any); ok && jnum(r, "matched_lines") != 1 {
			fail("matched_lines=%d; want 1 body=%s", jnum(r, "matched_lines"), trunc(raw, 240))
		}
	}

	// CSV bank import and unmatched queue.
	csv := "date,description,amount_cents\n2026-03-12,Customer A,50000\n2026-03-13,Unknown Payee,-2500\n"
	code, imp, raw := do("import bank csv", "POST", "/v1/bank-imports/csv", token, map[string]any{
		"csv": csv, "bank_account_id": "", "statement_date": "2026-03-13", "statement_balance_cents": 47500,
	}, http.StatusCreated)
	if code == 201 && jstr(imp, "id") == "" {
		fail("bank import id missing: %s", trunc(raw, 160))
	}
	if code == 201 {
		if result, ok := imp["result"].(map[string]any); ok {
			if jnum(result, "parsed_rows") != 2 {
				fail("parsed_rows=%d; want 2", jnum(result, "parsed_rows"))
			}
		}
	}
	if rows, ok := decodeArray(e, token, "/v1/bank-imports/unmatched"); !ok {
		fail("unmatched queue failed")
	} else if !hasStr(rows, "description", "Customer A") {
		fail("imported bank line missing from unmatched queue")
	}

	// Deferred revenue: invoice, schedule, list, post due.
	invNo := "DEF-" + e.uniq()
	_, inv, raw := do("invoice for deferred", "POST", "/v1/invoices", token, map[string]any{
		"number": invNo, "customer_name": "Deferred Customer", "issue_date": "2026-01-01", "due_date": "2026-02-01",
		"lines": []map[string]any{{"description": "Annual service", "quantity": "1", "unit_cents": 300000, "tax_cents": 0}},
	}, http.StatusCreated)
	invID := jstr(inv, "id")
	if invID == "" {
		fail("deferred invoice id missing: %s", trunc(raw, 160))
	}
	code, sched, raw := do("create deferred schedule", "POST", "/v1/deferred-revenue", token, map[string]any{
		"invoice_id": invID, "start_date": "2026-01-01", "months": 3,
	}, http.StatusCreated)
	if code == 201 && (jstr(sched, "id") == "" || jnum(sched, "total_cents") != 300000) {
		fail("deferred schedule wrong: %s", trunc(raw, 240))
	}
	if rows, ok := decodeArray(e, token, "/v1/deferred-revenue?invoice_id="+invID); !ok || len(rows) == 0 {
		fail("deferred list empty or failed")
	}
	code, due, raw := do("post due revenue", "POST", "/v1/deferred-revenue/post-due", token, map[string]any{"as_of": "2026-03-31"}, http.StatusOK)
	if code == 200 && (jnum(due, "posted_months") != 3 || jnum(due, "posted_cents") != 300000) {
		fail("deferred posted months=%d cents=%d; want 3 / 300000 body=%s", jnum(due, "posted_months"), jnum(due, "posted_cents"), trunc(raw, 200))
	}

	// Payment run: bill -> approve -> post, then execute by another user.
	billNo := "PRB-" + e.uniq()
	_, bill, raw := do("bill for payment run", "POST", "/v1/bills", token, map[string]any{
		"number": billNo, "vendor_name": "Ops Vendor", "issue_date": "2026-03-01", "due_date": "2026-03-31",
		"lines": []map[string]any{{"description": "Supplies", "quantity": "1", "unit_cents": 40000, "tax_cents": 0, "account_code": "5030"}},
	}, http.StatusCreated)
	billID := jstr(bill, "id")
	if billID == "" {
		fail("bill id missing: %s", trunc(raw, 160))
	} else {
		do("approve bill for run", "POST", "/v1/bills/"+billID+"/approve", token, map[string]any{}, http.StatusOK)
		do("post bill for run", "POST", "/v1/bills/"+billID+"/post", token, map[string]any{}, http.StatusOK)
	}
	code, run, raw := do("create payment run", "POST", "/v1/payment-runs", token, map[string]any{
		"number": "RUN-" + e.uniq(), "run_date": "2026-03-31",
		"lines": []map[string]any{{"bill_id": billID, "amount_cents": 40000}},
	}, http.StatusCreated)
	runID := jstr(run, "id")
	if code == 201 && (runID == "" || jnum(run, "total_cents") != 40000) {
		fail("payment run wrong: %s", trunc(raw, 200))
	}
	if rows, ok := decodeArray(e, token, "/v1/payment-runs"); !ok || len(rows) == 0 {
		fail("payment runs list empty or failed")
	}
	code, exec, raw := do("execute payment run", "POST", "/v1/payment-runs/"+runID+"/execute", adminToken, map[string]any{}, http.StatusOK)
	if code == 200 && (jstr(exec, "status") != "executed" || jnum(exec, "total_cents") != 40000) {
		fail("payment run execute wrong: %s", trunc(raw, 200))
	}

	// Fiscal calendar: create, generate periods, close the year.
	code, cal, raw := do("create fiscal calendar", "POST", "/v1/fiscal-calendars", token, map[string]any{
		"name": "Audit Calendar", "year_start_month": 1, "year_start_day": 1,
	}, http.StatusCreated)
	calID := jstr(cal, "id")
	if calID == "" {
		fail("calendar id missing: %s", trunc(raw, 160))
	} else {
		code, periods, raw := do("generate periods", "POST", "/v1/fiscal-calendars/"+calID+"/generate-periods", token, map[string]any{"fiscal_year": 2027}, http.StatusOK)
		if code == 200 {
			if arr, ok := periods["periods"].([]any); ok && len(arr) != 12 {
				fail("generated periods=%d; want 12", len(arr))
			}
		}
		code, closed, raw := do("year end close", "POST", "/v1/fiscal-calendars/"+calID+"/year-end-close", token, map[string]any{
			"fiscal_year_label": "2027", "close_date": "2027-06-30",
		}, http.StatusOK)
		if code == 200 && jstr(closed, "journal_id") == "" && jnum(closed, "net_cents") == 0 {
			fail("year end close returned no journal and no net: %s", trunc(raw, 200))
		}
	}

	// Saved reports.
	savedName := "Audit TB " + e.uniq()
	do("save report", "POST", "/v1/saved-reports", token, map[string]any{
		"name": savedName, "report_key": "trial-balance", "params": map[string]any{"as_of": "2026-12-31"},
	}, http.StatusCreated)
	if rows, ok := decodeArray(e, token, "/v1/saved-reports"); !ok || !hasStr(rows, "name", savedName) {
		fail("saved report missing from list")
	}

	// Attachment on the deferred invoice.
	do("add attachment", "POST", "/v1/attachments", token, map[string]any{
		"entity_type": "invoice", "entity_id": invID, "name": "receipt.pdf",
		"content_type": "application/pdf", "data_base64": "aGVsbG8=",
	}, http.StatusCreated)
	if rows, ok := decodeArray(e, token, "/v1/attachments?entity_type=invoice&entity_id="+invID); !ok || !hasStr(rows, "name", "receipt.pdf") {
		fail("attachment missing from list")
	}

	// AP policy and dunning level.
	do("create ap policy", "POST", "/v1/ap-policies", token, map[string]any{
		"code": "AP-" + e.uniq(), "threshold_cents": 100000, "required_approvals": 2,
		"require_distinct": true, "maker_checker": true,
	}, http.StatusCreated)
	do("create dunning level", "POST", "/v1/dunning-levels", token, map[string]any{
		"code": "D1-" + e.uniq(), "level": 1, "min_days_overdue": 7, "message": "Please pay",
	}, http.StatusCreated)

	// Recurring invoice post due.
	code, ri, raw := do("create recurring invoice", "POST", "/v1/recurring-invoices", token, map[string]any{
		"code": "RI-" + e.uniq(), "customer_name": "Retainer Customer", "frequency": "monthly", "next_date": "2026-01-15",
		"lines": []map[string]any{{"description": "Retainer", "quantity": "1", "unit_cents": 30000, "tax_cents": 0}},
	}, http.StatusCreated)
	if code == 201 && jstr(ri, "id") == "" {
		fail("recurring invoice id missing: %s", trunc(raw, 160))
	}
	code, rdue, raw := do("run due recurring invoices", "POST", "/v1/recurring-invoices/run-due", token, map[string]any{"as_of": "2026-01-31"}, http.StatusOK)
	if code == 200 && jnum(rdue, "posted") != 1 {
		fail("recurring invoices posted=%d; want 1 body=%s", jnum(rdue, "posted"), trunc(raw, 160))
	}

	// Bank change request: create, list, approve.
	_, empID, raw := e.journeyCreateEmployee(token, "Ops", "Worker", "2026-01-01")
	if empID == "" {
		fail("employee for bank change missing: %s", trunc(raw, 160))
	} else {
		code, chg, raw := do("create bank change", "POST", "/v1/bank-change-requests", token, map[string]any{
			"employee_id": empID, "holder": "Ops Worker", "routing_last4": "4321", "account_last4": "8765",
		}, http.StatusCreated)
		chgID := jstr(chg, "id")
		if code == 201 && chgID == "" {
			fail("bank change id missing: %s", trunc(raw, 160))
		}
		if rows, ok := decodeArray(e, token, "/v1/bank-change-requests"); !ok || len(rows) == 0 {
			fail("bank change list empty or failed")
		}
		if chgID != "" {
			do("decide bank change", "POST", "/v1/bank-change-requests/"+chgID+"/decide", adminToken, map[string]any{"approve": true}, http.StatusOK)
		}
	}

	if len(failures) > 0 {
		return fmt.Errorf("%d accounting ops checks failed", len(failures))
	}
	return nil
}

// decodeArrFrom accepts the interface slice that a JSON decoder returns.
func decodeArrFrom(v any) []map[string]any {
	arr, ok := v.([]any)
	if !ok {
		return nil
	}
	out := make([]map[string]any, 0, len(arr))
	for _, item := range arr {
		if m, ok := item.(map[string]any); ok {
			out = append(out, m)
		}
	}
	return out
}
