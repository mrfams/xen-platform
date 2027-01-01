package httpapi

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"strconv"

	"flow/api/internal/accounting"
	"flow/api/internal/httpx"
)

// acctP5 registers Phase 5 accounting routes. Called at the end of acct().
// Mutating routes are guarded by the data-driven module permissions;
// owner/admin always pass, so proven factory tenants are unaffected.
func (s *Server) acctP5(mux *http.ServeMux) {
	guard := func(w http.ResponseWriter, r *http.Request, write bool) bool {
		if err := s.Acct.GuardModule(r.Context(), "accounting", write); err != nil {
			httpx.WriteError(w, err)
			return false
		}
		return true
	}
	mux.HandleFunc("POST /v1/tax-codes", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, true) {
			return
		}
		var in accounting.TaxCode
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.Acct.CreateTaxCode(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})
	mux.HandleFunc("GET /v1/tax-codes", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, false) {
			return
		}
		out, err := s.Acct.ListTaxCodes(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/tax/compute", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, false) {
			return
		}
		var in accounting.TaxComputeIn
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.Acct.ComputeTax(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/reports/vat-return", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, false) {
			return
		}
		out, err := s.Acct.VATReturn(r.Context(), r.URL.Query().Get("from_date"), r.URL.Query().Get("to_date"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/ap-policies", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Acct.ListAPPolicies(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/ap-policies", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, true) {
			return
		}
		var in accounting.APInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.Acct.CreateAPPolicy(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})
	mux.HandleFunc("POST /v1/bills/{id}/approve-policy", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, true) {
			return
		}
		out, err := s.Acct.ApproveBillP5(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/purchase-orders", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Acct.ListPurchaseOrders(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/purchase-orders", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, true) {
			return
		}
		var in accounting.POInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.Acct.CreatePO(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})
	mux.HandleFunc("GET /v1/purchase-orders/{id}/lines", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, false) {
			return
		}
		out, err := s.Acct.ListPO(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/goods-receipts", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Acct.ListGoodsReceipts(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/goods-receipts", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, true) {
			return
		}
		var in accounting.GRNInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.Acct.CreateGRN(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})
	mux.HandleFunc("GET /v1/purchase-orders/{id}/three-way-match", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, false) {
			return
		}
		out, err := s.Acct.ThreeWayMatch(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/expenses", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, true) {
			return
		}
		var in accounting.ExpenseInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, net, tax, err := s.Acct.CreateExpense(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]any{"id": id, "net_cents": net, "tax_cents": tax, "total_cents": net + tax})
	})
	mux.HandleFunc("GET /v1/expenses", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, false) {
			return
		}
		out, err := s.Acct.ListExpenses(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/expenses/{id}/approve", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, true) {
			return
		}
		if err := s.Acct.ApproveExpense(r.Context(), r.PathValue("id")); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "approved"})
	})
	mux.HandleFunc("POST /v1/expenses/{id}/pay", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, true) {
			return
		}
		var in struct {
			Date     string `json:"date"`
			Method   string `json:"method"`
			BankCode string `json:"bank_account_code"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.Acct.PayExpense(r.Context(), r.PathValue("id"), in.Date, in.Method, in.BankCode); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "paid"})
	})
	mux.HandleFunc("GET /v1/inventory/items", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Acct.ListInventoryItems(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/inventory/items", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, true) {
			return
		}
		var in accounting.ItemInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.Acct.CreateItem(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})
	mux.HandleFunc("POST /v1/inventory/moves", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, true) {
			return
		}
		var in accounting.MoveInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.Acct.RecordMove(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, out)
	})
	mux.HandleFunc("GET /v1/inventory/items/{id}/valuation", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, false) {
			return
		}
		out, err := s.Acct.InventoryValuation(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/inventory/items/{id}/moves", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, false) {
			return
		}
		out, err := s.Acct.ListMoves(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/inventory/items/{id}/post-cogs", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, true) {
			return
		}
		var in struct {
			Date string `json:"date"`
		}
		_ = httpx.DecodeJSON(r, &in)
		cogs, jid, num, err := s.Acct.PostCOGS(r.Context(), r.PathValue("id"), in.Date)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]any{"cogs_cents": cogs, "journal_id": jid, "number": num})
	})
	mux.HandleFunc("POST /v1/payment-runs", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, true) {
			return
		}
		var in accounting.PayRunInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, total, err := s.Acct.CreatePaymentRun(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]any{"id": id, "total_cents": total})
	})
	mux.HandleFunc("GET /v1/payment-runs", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, false) {
			return
		}
		out, err := s.Acct.ListPaymentRuns(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/payment-runs/{id}/execute", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, true) {
			return
		}
		out, err := s.Acct.ExecutePaymentRun(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	// Bank file for one payment run: what a person uploads to the bank. Flow
	// never sends money by itself.
	mux.HandleFunc("GET /v1/payment-runs/{id}/file.csv", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, false) {
			return
		}
		run, lines, err := s.Acct.PaymentRunFile(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=payment-run-%v.csv", run["number"]))
		cw := csv.NewWriter(w)
		_ = cw.Write([]string{"run", "run_date", "bank_account", "status", "total_cents"})
		total, _ := run["total_cents"].(int64)
		_ = cw.Write([]string{
			fmt.Sprint(run["number"]), fmt.Sprint(run["run_date"]), fmt.Sprint(run["bank_account_code"]),
			fmt.Sprint(run["status"]), strconv.FormatInt(total, 10),
		})
		_ = cw.Write([]string{})
		_ = cw.Write([]string{"bill", "vendor", "amount_cents", "reference"})
		for _, l := range lines {
			_ = cw.Write([]string{l.BillNumber, l.VendorName, strconv.FormatInt(l.AmountCents, 10), l.Reference})
		}
		cw.Flush()
	})

	// Dunning run: queue one reminder per overdue invoice at the level that
	// applies. A dry run writes nothing.
	mux.HandleFunc("POST /v1/dunning/run", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, true) {
			return
		}
		var in struct {
			AsOf   string `json:"as_of"`
			DryRun bool   `json:"dry_run"`
		}
		_ = httpx.DecodeJSON(r, &in)
		out, err := s.Acct.RunDunning(r.Context(), in.AsOf, in.DryRun)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	mux.HandleFunc("GET /v1/recurring-invoices", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Acct.ListRecurringInvoices(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/recurring-invoices", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, true) {
			return
		}
		var in accounting.RecurringInvInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.Acct.CreateRecurringInvoice(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})
	mux.HandleFunc("POST /v1/recurring-invoices/run-due", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, true) {
			return
		}
		var in struct {
			AsOf string `json:"as_of"`
			Date string `json:"date"`
		}
		_ = httpx.DecodeJSON(r, &in)
		asOf := in.AsOf
		if asOf == "" {
			asOf = in.Date
		}
		n, err := s.Acct.RunDueRecurringInvoices(r.Context(), asOf)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]any{"posted": n})
	})
	mux.HandleFunc("POST /v1/invoices/send-with-limit", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, true) {
			return
		}
		var in struct {
			Number   string                    `json:"number"`
			Customer string                    `json:"customer_name"`
			PartyID  string                    `json:"party_id"`
			Issue    string                    `json:"issue_date"`
			Due      string                    `json:"due_date"`
			Memo     string                    `json:"memo"`
			Lines    []accounting.DocLineInput `json:"lines"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.Acct.SendInvoiceWithLimit(r.Context(), in.Number, in.Customer, in.PartyID, in.Issue, in.Due, in.Memo, in.Lines)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})
	mux.HandleFunc("GET /v1/dunning-levels", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Acct.ListDunningLevels(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/dunning-levels", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, true) {
			return
		}
		var in accounting.DunningInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.Acct.CreateDunningLevel(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})
	mux.HandleFunc("GET /v1/reports/dunning", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, false) {
			return
		}
		out, err := s.Acct.DunningReport(r.Context(), r.URL.Query().Get("as_of"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/bank-accounts", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, true) {
			return
		}
		var in accounting.BankAccountInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.Acct.CreateBankAccount(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})
	mux.HandleFunc("GET /v1/bank-accounts", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, false) {
			return
		}
		out, err := s.Acct.ListBankAccounts(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/bank-import-rules", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Acct.ListBankImportRules(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/bank-import-rules", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, true) {
			return
		}
		var in accounting.BankRuleInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.Acct.CreateBankRule(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})
	mux.HandleFunc("POST /v1/bank-imports", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, true) {
			return
		}
		var in struct {
			BankAccountID    string                     `json:"bank_account_id"`
			StatementDate    string                     `json:"statement_date"`
			StatementBalance int64                      `json:"statement_balance_cents"`
			Lines            []accounting.BankLineInput `json:"lines"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, out, err := s.Acct.ImportBankLines(r.Context(), in.BankAccountID, in.StatementDate, in.StatementBalance, in.Lines)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]any{"id": id, "result": out})
	})
	mux.HandleFunc("GET /v1/bank-imports/unmatched", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, false) {
			return
		}
		out, err := s.Acct.UnmatchedQueue(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/fx/revalue", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, true) {
			return
		}
		var in accounting.FXRevalInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.Acct.FXRevalue(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/assets/{id}/dispose", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, true) {
			return
		}
		var in struct {
			Date          string `json:"date"`
			ProceedsCents int64  `json:"proceeds_cents"`
			CashAccount   string `json:"cash_account_code"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.Acct.DisposeAsset(r.Context(), r.PathValue("id"), in.Date, in.ProceedsCents, in.CashAccount)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/assets/components", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, true) {
			return
		}
		var in accounting.ComponentInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.Acct.CreateComponent(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})
	mux.HandleFunc("GET /v1/assets/register", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, false) {
			return
		}
		out, err := s.Acct.AssetRegister(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/fiscal-calendars", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, true) {
			return
		}
		var in accounting.CalendarInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.Acct.CreateCalendar(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})
	mux.HandleFunc("POST /v1/fiscal-calendars/{id}/generate-periods", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, true) {
			return
		}
		var in struct {
			FiscalYear int `json:"fiscal_year"`
			Year       int `json:"year"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		yr := in.FiscalYear
		if yr == 0 {
			yr = in.Year
		}
		out, err := s.Acct.GenerateFiscalPeriods(r.Context(), r.PathValue("id"), yr)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/fiscal-calendars/{id}/year-end-close", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, true) {
			return
		}
		var in struct {
			FiscalYearLabel string `json:"fiscal_year_label"`
			CloseDate       string `json:"close_date"`
			RetainedAccount string `json:"retained_account_code"`
			GainAccount     string `json:"gain_account_code"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.Acct.YearEndClose(r.Context(), r.PathValue("id"), in.FiscalYearLabel, in.CloseDate, in.RetainedAccount, in.GainAccount)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/reports/consolidated-tb", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, false) {
			return
		}
		var in struct {
			AsOf             string            `json:"as_of"`
			BaseCurrency     string            `json:"base_currency"`
			EntityCurrencies map[string]string `json:"entity_currencies"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		rows, td, tc, cta, err := s.Acct.ConsolidatedTB(r.Context(), in.AsOf, in.BaseCurrency, in.EntityCurrencies)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]any{"rows": rows, "total_debit_cents": td, "total_credit_cents": tc, "cta_cents": cta})
	})
	mux.HandleFunc("POST /v1/saved-reports", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, true) {
			return
		}
		var in accounting.SavedReportInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.Acct.SaveReport(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})
	mux.HandleFunc("GET /v1/saved-reports", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, false) {
			return
		}
		out, err := s.Acct.ListSavedReports(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/attachments", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, true) {
			return
		}
		var in accounting.AttachmentInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.Acct.AddAttachment(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})
	mux.HandleFunc("GET /v1/attachments", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, false) {
			return
		}
		out, err := s.Acct.ListAttachments(r.Context(), r.URL.Query().Get("entity_type"), r.URL.Query().Get("entity_id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/reports/pl-by-dimension", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, false) {
			return
		}
		q := r.URL.Query()
		out, err := s.Acct.PLByDimension(r.Context(), q.Get("as_of"), q.Get("entity_code"), q.Get("cost_center_code"), q.Get("project_code"), q.Get("department_code"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/reports/cashflow-forecast", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, false) {
			return
		}
		out, err := s.Acct.CashflowForecast(r.Context(), r.URL.Query().Get("from_date"), r.URL.Query().Get("to_date"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/budgets/dimensions", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, true) {
			return
		}
		var in struct {
			Name  string                          `json:"name"`
			Year  int                             `json:"year"`
			Lines []accounting.BudgetLineDimInput `json:"lines"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.Acct.CreateBudgetDim(r.Context(), in.Name, in.Year, in.Lines)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})
	mux.HandleFunc("GET /v1/budgets/{id}/vs-actual-dim", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, false) {
			return
		}
		q := r.URL.Query()
		out, err := s.Acct.BudgetVsActualDim(r.Context(), r.PathValue("id"), q.Get("entity_code"), q.Get("cost_center_code"), q.Get("project_code"), q.Get("department_code"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/budgets/{id}/rolling-forecast", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, false) {
			return
		}
		var in struct {
			Months    int   `json:"months"`
			GrowthBPS int64 `json:"growth_bps"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.Acct.RollingForecast(r.Context(), r.PathValue("id"), in.Months, in.GrowthBPS)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/intercompany-loans", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Acct.ListIntercompanyLoans(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/intercompany-loans", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, true) {
			return
		}
		var in accounting.ICLoanInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, out, err := s.Acct.CreateICLoan(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]any{"id": id, "result": out})
	})
	mux.HandleFunc("POST /v1/intercompany-loans/{id}/accrue-interest", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, true) {
			return
		}
		var in struct {
			ToDate string `json:"to_date"`
			Date   string `json:"date"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		d := in.ToDate
		if d == "" {
			d = in.Date
		}
		out, err := s.Acct.AccrueICInterest(r.Context(), r.PathValue("id"), d)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/bank-change-requests", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, true) {
			return
		}
		var in struct {
			EmployeeID   string `json:"employee_id"`
			Holder       string `json:"holder"`
			RoutingLast4 string `json:"routing_last4"`
			AccountLast4 string `json:"account_last4"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.Acct.CreateBankChange(r.Context(), in.EmployeeID, in.Holder, in.RoutingLast4, in.AccountLast4)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})
	mux.HandleFunc("GET /v1/bank-change-requests", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, false) {
			return
		}
		out, err := s.Acct.ListBankChanges(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/bank-change-requests/{id}/decide", func(w http.ResponseWriter, r *http.Request) {
		if !guard(w, r, true) {
			return
		}
		var in struct {
			Approve bool `json:"approve"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.Acct.DecideBankChange(r.Context(), r.PathValue("id"), in.Approve); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})
}
