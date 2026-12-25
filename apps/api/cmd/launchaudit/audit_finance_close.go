package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// auditFinanceClose covers the buying and reporting edges of accounting:
// purchase orders, goods receipts, three-way match, tax compute, asset
// disposal and components, budget dimensions and forecast, bank import
// lines, CSV import/export, consolidated reports and intercompany
// elimination.

func (e *env) auditFinanceClose() error {
	var failures []string
	fail := func(format string, args ...any) {
		msg := fmt.Sprintf(format, args...)
		failures = append(failures, msg)
		fmt.Println("  FAIL " + msg)
	}

	tid, owner, token, err := e.newOrgLogin("Finance Close", "GM", "GMD")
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

	// Tax compute on a fresh VAT code created through the API.
	vatCode := "VAT9-" + e.uniq()
	do("create vat code", "POST", "/v1/tax-codes", map[string]any{
		"code": vatCode, "name": "VAT 9%", "rate_bps": 900,
	}, http.StatusCreated)
	code, tax, raw := do("tax compute", "POST", "/v1/tax/compute", map[string]any{
		"tax_code_code": vatCode, "amount_cents": 100000,
	}, http.StatusOK)
	if code == 200 && (jnum(tax, "net_cents") != 100000 || jnum(tax, "tax_cents") != 9000 ||
		jnum(tax, "total_tax_cents") != 9000 || jnum(tax, "gross_cents") != 109000) {
		fail("tax compute wrong: %s", trunc(raw, 200))
	}

	// Purchase order, lines, goods receipt, three-way match.
	poNo := "PO-" + e.uniq()
	code, po, raw := do("create purchase order", "POST", "/v1/purchase-orders", map[string]any{
		"number": poNo, "vendor_name": "Close Vendor", "issue_date": "2026-03-01",
		"lines": []map[string]any{{"description": "Widgets", "quantity": "2", "unit_cents": 10000, "account_code": "5030"}},
	}, http.StatusCreated)
	poID := jstr(po, "id")
	if code == 201 && poID == "" {
		fail("purchase order id missing: %s", trunc(raw, 160))
	}
	code, _, raw = do("purchase order lines", "GET", "/v1/purchase-orders/"+poID+"/lines", nil, http.StatusOK)
	poLineID := ""
	// ListPO returns a bare array.
	if rawLines := decodeArrRaw(raw); len(rawLines) > 0 {
		poLineID = jstr(rawLines[0], "id")
	}
	if code == 200 && poLineID == "" {
		fail("purchase order line id missing: %s", trunc(raw, 240))
	}
	if poLineID != "" {
		do("goods receipt", "POST", "/v1/goods-receipts", map[string]any{
			"number": "GRN-" + e.uniq(), "purchase_order_id": poID, "receipt_date": "2026-03-05",
			"lines": []map[string]any{{"po_line_id": poLineID, "quantity": "2"}},
		}, http.StatusCreated)
	}
	code, _, raw = do("three way match", "GET", "/v1/purchase-orders/"+poID+"/three-way-match", nil, http.StatusOK)
	if code == 200 {
		rows := decodeArrRaw(raw)
		if len(rows) != 1 {
			fail("three-way match rows=%d; want 1 body=%s", len(rows), trunc(raw, 200))
		} else if jnum(rows[0], "received_hundredths") != 200 {
			fail("three-way match received=%d; want 200", jnum(rows[0], "received_hundredths"))
		}
	}

	// Fixed asset list, component, disposal.
	code, asset, raw := do("create asset", "POST", "/v1/fixed-assets", map[string]any{
		"name": "Close Laptop", "cost_cents": 600000, "salvage_cents": 0,
		"useful_life_months": 36, "acquired_date": "2026-03-01",
	}, http.StatusCreated)
	assetID := jstr(asset, "id")
	if code == 201 && assetID == "" {
		fail("asset id missing: %s", trunc(raw, 160))
	}
	if rows, ok := decodeArray(e, token, "/v1/fixed-assets"); !ok || !hasStr(rows, "name", "Close Laptop") {
		fail("asset missing from fixed-assets list")
	}
	if assetID != "" {
		do("create asset component", "POST", "/v1/assets/components", map[string]any{
			"asset_id": assetID, "name": "Battery", "cost_cents": 100000, "salvage_cents": 0,
			"useful_life_months": 24, "acquired_date": "2026-03-01",
		}, http.StatusCreated)
		code, dis, raw := do("dispose asset", "POST", "/v1/assets/"+assetID+"/dispose", map[string]any{
			"date": "2026-03-31", "proceeds_cents": 300000, "cash_account_code": "1010",
		}, http.StatusOK)
		if code == 200 && (jnum(dis, "proceeds_cents") != 300000 || jnum(dis, "gain_cents") != -300000 || jstr(dis, "journal_id") == "") {
			fail("asset disposal wrong: %s", trunc(raw, 200))
		}
	}
	if rows, ok := decodeArray(e, token, "/v1/assets/register"); !ok || !hasStr(rows, "name", "Close Laptop") {
		fail("asset missing from register")
	}

	// Budget dimensions and rolling forecast.
	code, bud, raw := do("create dimension budget", "POST", "/v1/budgets/dimensions", map[string]any{
		"name": "Close Budget " + e.uniq(), "year": 2026,
		"lines": []map[string]any{{"account_code": "5030", "month": 3, "amount_cents": 100000, "entity_code": "MAIN"}},
	}, http.StatusCreated)
	budID := jstr(bud, "id")
	if code == 201 && budID == "" {
		fail("dimension budget id missing: %s", trunc(raw, 160))
	}
	if budID != "" {
		if _, _, raw := do("budget vs actual dim", "GET", "/v1/budgets/"+budID+"/vs-actual-dim?entity_code=MAIN", nil, http.StatusOK); raw == "" {
			fail("budget vs actual dim empty body")
		}
		code, fc, raw := do("rolling forecast", "POST", "/v1/budgets/"+budID+"/rolling-forecast", map[string]any{"months": 3, "growth_bps": 0}, http.StatusOK)
		if code == 200 && len(decodeArrFrom(fc["months"])) != 3 && len(decodeArrRaw(raw)) != 3 {
			fail("rolling forecast months wrong: %s", trunc(raw, 200))
		}
	}

	// Bank import lines route (not CSV).
	code, ba, raw := do("create bank account", "POST", "/v1/bank-accounts", map[string]any{
		"code": "1011", "name": "Close Bank", "currency": "GMD", "account_code": "1010",
	}, http.StatusCreated)
	bankID := jstr(ba, "id")
	if code != 201 || bankID == "" {
		fail("bank account id missing: %s", trunc(raw, 160))
	}
	code, imp, raw := do("import bank lines", "POST", "/v1/bank-imports", map[string]any{
		"bank_account_id": bankID, "statement_date": "2026-03-20", "statement_balance_cents": 250000,
		"lines": []map[string]any{{"txn_date": "2026-03-20", "description": "Deposit", "amount_cents": 250000}},
	}, http.StatusCreated)
	if code == 201 && jstr(imp, "id") == "" {
		fail("bank lines import id missing: %s", trunc(raw, 160))
	}

	// CSV import for parties, then its errors list.
	code, res, raw := do("import parties csv", "POST", "/v1/imports/csv", map[string]any{
		"kind": "parties", "csv": "name,kind\nImported Co,customer\n",
	}, http.StatusOK)
	batchID := jstr(res, "batch_id")
	if code == 200 && (batchID == "" || jnum(res, "total_rows") != 1 || jnum(res, "ok_rows") != 1) {
		fail("import result wrong: %s", trunc(raw, 200))
	}
	if batchID != "" {
		do("import errors", "GET", "/v1/imports/"+batchID+"/errors", nil, http.StatusOK)
	}

	// CSV exports: employees and trial balance.
	code, body := e.doHTTP(token, "GET", "/v1/exports/employees.csv", "")
	if code != http.StatusOK || !strings.HasPrefix(body, "id,first_name,last_name") {
		fail("employees export status=%d body=%s", code, trunc(body, 120))
	}
	code, body = e.doHTTP(token, "GET", "/v1/exports/trial-balance.csv?as_of=2026-12-31", "")
	if code != http.StatusOK || !strings.HasPrefix(body, "code,account,debit_cents,credit_cents") {
		fail("trial balance export status=%d body=%s", code, trunc(body, 120))
	}

	// Consolidated trial balance and intercompany elimination. The
	// elimination needs a posted journal with an intercompany leg.
	do("intercompany journal", "POST", "/v1/journals", map[string]any{
		"date": "2026-03-31", "memo": "Intercompany loan",
		"lines": []map[string]any{
			{"account_code": "1100", "debit_cents": 50000, "credit_cents": 0, "memo": "intercompany due", "entity_code": "MAIN"},
			{"account_code": "4010", "debit_cents": 0, "credit_cents": 50000, "memo": "intercompany due"},
		},
	}, http.StatusCreated)
	code, ctb, raw := do("consolidated trial balance", "POST", "/v1/reports/consolidated-tb", map[string]any{
		"as_of": "2026-12-31", "base_currency": "GMD",
	}, http.StatusOK)
	if code == 200 && jnum(ctb, "total_debit_cents") != jnum(ctb, "total_credit_cents") {
		fail("consolidated TB unbalanced: %s", trunc(raw, 200))
	}
	code, elim, raw := do("intercompany elimination", "POST", "/v1/reports/consolidate", map[string]any{
		"date": "2026-03-31", "entity_code": "MAIN", "account_code": "1100", "memo": "Eliminate intercompany",
	}, http.StatusCreated)
	if code == 201 && (jstr(elim, "id") == "" || jstr(elim, "number") == "") {
		fail("elimination ids missing: %s", trunc(raw, 160))
	}

	if len(failures) > 0 {
		return fmt.Errorf("%d finance close checks failed", len(failures))
	}
	return nil
}

func decodeArrRaw(raw string) []map[string]any {
	var rows []map[string]any
	if err := json.Unmarshal([]byte(raw), &rows); err != nil {
		return nil
	}
	return rows
}
