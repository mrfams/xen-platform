package main

import (
	"fmt"
	"net/http"
)

// auditAccountingExtras covers the remaining customer and ledger routes:
// e-invoice, invoice void, send-with-limit, credit notes list/issue, parties
// list, chart accounts, tax codes, opening balances, recurring journals and
// document templates.

func hasStr(rows []map[string]any, key, want string) bool {
	for _, r := range rows {
		if jstr(r, key) == want {
			return true
		}
	}
	return false
}

func (e *env) auditAccountingExtras() error {
	var failures []string
	fail := func(format string, args ...any) {
		msg := fmt.Sprintf(format, args...)
		failures = append(failures, msg)
		fmt.Println("  FAIL " + msg)
	}
	tid, owner, token, err := e.newOrgLogin("Accounting Extras", "GM", "GMD")
	if err != nil {
		return fmt.Errorf("org: %w", err)
	}
	if err := e.installPack(tid, owner, "gm/2026"); err != nil {
		return fmt.Errorf("install pack: %w", err)
	}
	do := func(label, method, path string, body any, want int) (int, map[string]any, string) {
		code, out, raw := e.api(token, method, path, body)
		if code != want {
			fail("%s status=%d body=%s; want %d", label, code, trunc(raw, 200), want)
		}
		return code, out, raw
	}

	// Chart of accounts.
	do("create account", "POST", "/v1/accounts", map[string]any{
		"code": "1999", "name": "Audit Clearing", "type": "asset", "normal": "debit",
	}, http.StatusCreated)
	if rows, ok := decodeArray(e, token, "/v1/accounts"); !ok {
		fail("list accounts failed")
	} else if !hasStr(rows, "code", "1999") {
		fail("account 1999 missing from list")
	}

	// Tax code.
	do("create tax code", "POST", "/v1/tax-codes", map[string]any{
		"code": "VAT9", "name": "Audit VAT 9%", "rate_bps": 900,
		"output_account_code": "2010", "input_account_code": "5010",
	}, http.StatusCreated)
	if rows, ok := decodeArray(e, token, "/v1/tax-codes"); !ok {
		fail("list tax codes failed")
	} else if !hasStr(rows, "code", "VAT9") {
		fail("tax code VAT9 missing from list")
	}

	// Party with a credit limit.
	do("create party", "POST", "/v1/parties", map[string]any{
		"kind": "customer", "name": "Extras Customer", "credit_limit_cents": 5000000,
	}, http.StatusCreated)
	if rows, ok := decodeArray(e, token, "/v1/parties?kind=customer"); !ok {
		fail("list parties failed")
	} else if !hasStr(rows, "name", "Extras Customer") {
		fail("party missing from list")
	}

	// Invoice for e-invoice and credit note.
	invNo := "EXT-" + e.uniq()
	code, inv, raw := do("create invoice", "POST", "/v1/invoices", map[string]any{
		"number": invNo, "customer_name": "Extras Customer", "issue_date": "2026-03-02", "due_date": "2026-04-01",
		"lines": []map[string]any{{"description": "Service", "quantity": "1", "unit_cents": 100000, "tax_cents": 8000}},
	}, http.StatusCreated)
	invID := jstr(inv, "id")
	if code == 201 && invID == "" {
		fail("invoice id missing: %s", trunc(raw, 160))
	}
	code, eout, raw := do("e-invoice", "POST", "/v1/invoices/"+invID+"/e-invoice", map[string]any{}, http.StatusOK)
	if code == 200 && (jstr(eout, "number") != invNo || jstr(eout, "hash") == "" || jstr(eout, "format") == "") {
		fail("e-invoice wrong: %s", trunc(raw, 240))
	}

	// Send under credit limit.
	limNo := "LIM-" + e.uniq()
	do("send with limit", "POST", "/v1/invoices/send-with-limit", map[string]any{
		"number": limNo, "customer_name": "Extras Customer", "issue_date": "2026-03-03", "due_date": "2026-04-02",
		"lines": []map[string]any{{"description": "Retainer", "quantity": "1", "unit_cents": 200000, "tax_cents": 0}},
	}, http.StatusCreated)

	// Void a separate draft invoice.
	voidNo := "VOD-" + e.uniq()
	_, voidInv, raw := do("create invoice to void", "POST", "/v1/invoices", map[string]any{
		"number": voidNo, "customer_name": "Extras Customer", "issue_date": "2026-03-04", "due_date": "2026-04-03",
		"lines": []map[string]any{{"description": "Mistake", "quantity": "1", "unit_cents": 5000, "tax_cents": 0}},
	}, http.StatusCreated)
	voidID := jstr(voidInv, "id")
	if voidID == "" {
		fail("void invoice id missing: %s", trunc(raw, 160))
	} else {
		do("void invoice", "POST", "/v1/invoices/"+voidID+"/void", map[string]any{}, http.StatusOK)
		if rows, ok := decodeArray(e, token, "/v1/invoices"); ok {
			found := false
			for _, r := range rows {
				if jstr(r, "number") == voidNo {
					found = true
					if jstr(r, "status") != "void" {
						fail("voided invoice status=%q; want void", jstr(r, "status"))
					}
				}
			}
			if !found {
				fail("voided invoice missing from list")
			}
		}
	}

	// Credit note: create as draft, list, then issue.
	cnNo := "CNX-" + e.uniq()
	code, cn, raw := do("create credit note", "POST", "/v1/credit-notes", map[string]any{
		"number": cnNo, "invoice_id": invID, "reason": "return", "issue_date": "2026-03-05",
		"lines": []map[string]any{{"description": "Return", "quantity": "1", "unit_cents": 10000, "tax_cents": 0}},
	}, http.StatusCreated)
	cnID := jstr(cn, "id")
	if code == 201 && cnID == "" {
		fail("credit note id missing: %s", trunc(raw, 160))
	}
	if rows, ok := decodeArray(e, token, "/v1/credit-notes"); !ok {
		fail("list credit notes failed")
	} else if !hasStr(rows, "number", cnNo) {
		fail("credit note missing from list")
	}
	code, issued, raw := do("issue credit note", "POST", "/v1/credit-notes/"+cnID+"/issue", map[string]any{}, http.StatusOK)
	if code == 200 && (jstr(issued, "journal_id") == "" || jstr(issued, "status") != "issued") {
		fail("credit note issue wrong: %s", trunc(raw, 200))
	}

	// Opening balances: balanced items post one journal.
	code, ob, raw := do("set opening balances", "POST", "/v1/opening-balances", map[string]any{
		"as_of_date": "2026-01-01",
		"items": []map[string]any{
			{"account_code": "1010", "balance_cents": 100000},
			{"account_code": "3010", "balance_cents": -100000},
		},
	}, http.StatusCreated)
	if code == 201 && jstr(ob, "journal_id") == "" {
		fail("opening balance journal missing: %s", trunc(raw, 160))
	}
	if rows, ok := decodeArray(e, token, "/v1/opening-balances"); !ok || len(rows) == 0 {
		fail("opening balances list empty or failed")
	}

	// Recurring journal: create, list, run due.
	rjName := "Rent " + e.uniq()
	code, rj, raw := do("create recurring journal", "POST", "/v1/recurring-journals", map[string]any{
		"name": rjName, "memo": "Monthly rent", "frequency": "monthly", "next_date": "2026-01-31", "active": true,
		"lines": []map[string]any{
			{"account_code": "5030", "debit_cents": 50000, "credit_cents": 0},
			{"account_code": "1010", "debit_cents": 0, "credit_cents": 50000},
		},
	}, http.StatusCreated)
	if code == 201 && jstr(rj, "id") == "" {
		fail("recurring journal id missing: %s", trunc(raw, 160))
	}
	if rows, ok := decodeArray(e, token, "/v1/recurring-journals"); !ok {
		fail("list recurring journals failed")
	} else if !hasStr(rows, "name", rjName) {
		fail("recurring journal missing from list")
	}
	code, ran, raw := do("run recurring journals", "POST", "/v1/recurring-journals/run-due", map[string]any{"as_of": "2026-01-31"}, http.StatusOK)
	if code == 200 && jnum(ran, "posted") != 1 {
		fail("recurring posted=%d; want 1 body=%s", jnum(ran, "posted"), trunc(raw, 160))
	}

	// Document template: create, list, render exact text.
	tplCode := "audit-letter-" + e.uniq()
	do("create doc template", "POST", "/v1/doc-templates", map[string]any{
		"code": tplCode, "name": "Audit Letter", "kind": "letter",
		"body": "Dear {{.name}}, your net pay is {{.net}}.",
	}, http.StatusCreated)
	if rows, ok := decodeArray(e, token, "/v1/doc-templates"); !ok {
		fail("list doc templates failed")
	} else if !hasStr(rows, "code", tplCode) {
		fail("doc template missing from list")
	}
	code, rendered, raw := do("render doc template", "POST", "/v1/doc-templates/"+tplCode+"/render", map[string]any{
		"vars": map[string]string{"name": "Awa", "net": "3,616,730"},
	}, http.StatusOK)
	if code == 200 {
		if jstr(rendered, "text") != "Dear Awa, your net pay is 3,616,730." ||
			jstr(rendered, "code") != tplCode || jstr(rendered, "kind") != "letter" {
			fail("rendered doc wrong: %s", trunc(raw, 240))
		}
	}

	if len(failures) > 0 {
		return fmt.Errorf("%d accounting extras checks failed", len(failures))
	}
	return nil
}
