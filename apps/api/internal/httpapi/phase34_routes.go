package httpapi

import (
	"net/http"
	"strconv"
	"strings"

	"flow/api/internal/accounting"
	"flow/api/internal/httpx"
)

// phase34 registers Phase 3 (trust) and Phase 4 (daily tools) routes:
// customer audit log, bill capture with duplicate check, and bank CSV
// import with suggested matches.
func (s *Server) phase34(mux *http.ServeMux) {

	// Customer-visible audit trail: any tenant member, newest first,
	// paginated, with before/after values and the actor's email.
	mux.HandleFunc("GET /v1/audit-log", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "viewer"); err != nil {
			hx(w, err)
			return
		}
		limit, offset := httpx.ParsePagination(r)
		out, err := s.Payroll.ListAuditLog(r.Context(), limit, offset)
		if err != nil {
			hx(w, err)
			return
		}
		hx2(w, 200, out)
	})

	// Possible duplicates for a bill being captured: same supplier and
	// number, or same supplier, same total, close dates.
	mux.HandleFunc("GET /v1/bills/duplicates", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			hx(w, err)
			return
		}
		q := r.URL.Query()
		total, _ := strconv.ParseInt(q.Get("total_cents"), 10, 64)
		out, err := s.Acct.FindDuplicateBills(r.Context(), q.Get("vendor_name"), q.Get("number"), total, q.Get("issue_date"))
		if err != nil {
			hx(w, err)
			return
		}
		hx2(w, 200, out)
	})

	// Bill capture: creates a draft bill from form values (the photo or
	// file is attached after, with POST /v1/attachments). When a
	// possible duplicate exists and force is false, nothing is created
	// and the duplicates are returned for a person to decide.
	mux.HandleFunc("POST /v1/bills/capture", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			hx(w, err)
			return
		}
		var in struct {
			Number      string `json:"number"`
			VendorName  string `json:"vendor_name"`
			IssueDate   string `json:"issue_date"`
			DueDate     string `json:"due_date"`
			TotalCents  int64  `json:"total_cents"`
			Memo        string `json:"memo"`
			AccountCode string `json:"account_code"`
			Force       bool   `json:"force"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			hx(w, err)
			return
		}
		if strings.TrimSpace(in.VendorName) == "" || strings.TrimSpace(in.Number) == "" {
			hx(w, httpx.BadRequest("vendor_name and number required"))
			return
		}
		if in.TotalCents <= 0 {
			hx(w, httpx.BadRequest("total_cents must be positive"))
			return
		}
		if in.IssueDate == "" {
			in.IssueDate = in.DueDate
		}
		if in.DueDate == "" {
			in.DueDate = in.IssueDate
		}
		if !in.Force {
			dups, derr := s.Acct.FindDuplicateBills(r.Context(), in.VendorName, in.Number, in.TotalCents, in.IssueDate)
			if derr == nil && len(dups) > 0 {
				hx2(w, 200, map[string]any{"created": false, "duplicates": dups})
				return
			}
		}
		desc := in.Memo
		if desc == "" {
			desc = "Bill " + in.Number
		}
		id, err := s.Acct.CreateBillPO(r.Context(), in.Number, in.VendorName, "", in.IssueDate, in.DueDate, in.Memo,
			[]accounting.DocLineInput{{Description: desc, Quantity: "1", UnitCents: in.TotalCents, AccountCode: in.AccountCode}})
		if err != nil {
			hx(w, err)
			return
		}
		_ = s.Acct.AlertBillDueSoon(r.Context(), id)
		hx2(w, 201, map[string]any{"id": id, "created": true, "status": "draft"})
	})

	// Bank statement CSV import: parses the file, creates the
	// reconciliation, applies import rules and exact-amount matching,
	// and returns what matched and what still needs a person.
	mux.HandleFunc("POST /v1/bank-imports/csv", func(w http.ResponseWriter, r *http.Request) {
		if err := s.Acct.GuardModule(r.Context(), "accounting", true); err != nil {
			hx(w, err)
			return
		}
		var in struct {
			CSV                string `json:"csv"`
			BankAccountID      string `json:"bank_account_id"`
			StatementDate      string `json:"statement_date"`
			StatementBalance   int64  `json:"statement_balance_cents"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			hx(w, err)
			return
		}
		id, out, err := s.Acct.ImportBankCSV(r.Context(), in.BankAccountID, in.StatementDate, in.StatementBalance, in.CSV)
		if err != nil {
			hx(w, err)
			return
		}
		hx2(w, 201, map[string]any{"id": id, "result": out})
	})
}
