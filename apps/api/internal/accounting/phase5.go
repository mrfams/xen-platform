package accounting

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/audit"
	"flow/api/internal/httpx"
	"flow/api/internal/outbox"
	"flow/api/internal/refdata"
)

// ---------- shared helpers ----------

// pctOfBps is integer cents math: round half up.
func pctOfBps(amount, bps int64) int64 {
	if amount <= 0 || bps <= 0 {
		return 0
	}
	return (amount*bps + 5000) / 10000
}

// taxFor computes (net, tax) from a marked-up or inclusive amount.
// markedUp=true: amount is net, tax = amount*rate.
// markedUp=false (inclusive): amount is gross, tax = amount*rate/(10000+rate),
// rounded half up with integer math only: (a*b + (10000+b)/2) / (10000+b).
func taxFor(amount int64, tc TaxCode) (int64, int64) {
	if amount <= 0 || tc.RateBPS <= 0 {
		return amount, 0
	}
	if tc.Inclusive {
		den := int64(10000) + tc.RateBPS
		tax := (amount*tc.RateBPS + den/2) / den
		return amount - tax, tax
	}
	return amount, pctOfBps(amount, tc.RateBPS)
}

// taxBreakdown returns first tax and compound tax for a net amount.
func taxBreakdown(net int64, tc TaxCode) (t1, t2 int64) {
	_, t1 = taxFor(net, tc)
	if tc.CompoundBPS > 0 {
		base := net
		if tc.CompoundOnTax {
			base = net + t1
		}
		t2 = pctOfBps(base, tc.CompoundBPS)
	}
	return t1, t2
}

func todayStr() string { return time.Now().UTC().Format("2006-01-02") }

func (s *Service) mapping(ctx context.Context) map[string]string {
	m, _ := s.MappingPublic(ctx)
	return m
}

func ac(m map[string]string, key, fb string) string { return codeOr(m, key, fb) }

// ---------- Tax codes ----------

type TaxCode struct {
	ID            string `json:"id,omitempty"`
	Code          string `json:"code"`
	Name          string `json:"name"`
	RateBPS       int64  `json:"rate_bps"`
	CompoundBPS   int64  `json:"compound_bps"`
	CompoundOnTax bool   `json:"compound_on_tax"`
	ReverseCharge bool   `json:"reverse_charge"`
	OutputAccount string `json:"output_account_code"`
	InputAccount  string `json:"input_account_code"`
	Inclusive     bool   `json:"inclusive,omitempty"` // compute-request only; not stored
}

func (s *Service) CreateTaxCode(ctx context.Context, in TaxCode) (string, error) {
	if in.Code == "" {
		return "", httpx.BadRequest("code required")
	}
	tid := httpx.TenantID(ctx)
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into tax_codes (tenant_id, code, name, rate_bps, compound_bps, compound_on_tax, reverse_charge, output_account_code, input_account_code)
			values ($1,$2,$3,$4,$5,$6,$7,$8,$9) returning id`,
			tid, in.Code, in.Name, in.RateBPS, in.CompoundBPS, in.CompoundOnTax, in.ReverseCharge, in.OutputAccount, in.InputAccount).Scan(&id)
		if qerr != nil {
			return httpx.Conflict("tax code exists")
		}
		return audit.Write(ctx, tx, tid, "tax_code.create", "tax_code", id, nil, map[string]any{"code": in.Code, "rate_bps": in.RateBPS})
	})
	return id, err
}

func (s *Service) ListTaxCodes(ctx context.Context) ([]TaxCode, error) {
	tid := httpx.TenantID(ctx)
	var out []TaxCode
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, code, name, rate_bps, compound_bps, compound_on_tax, reverse_charge,
			  coalesce(output_account_code,''), coalesce(input_account_code,'')
			from tax_codes where tenant_id=$1 order by code`, tid)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var t TaxCode
			if err := rows.Scan(&t.ID, &t.Code, &t.Name, &t.RateBPS, &t.CompoundBPS, &t.CompoundOnTax, &t.ReverseCharge, &t.OutputAccount, &t.InputAccount); err != nil {
				return err
			}
			out = append(out, t)
		}
		return rows.Err()
	})
	if out == nil {
		out = []TaxCode{}
	}
	return out, err
}

func (s *Service) getTaxCode(ctx context.Context, tx pgx.Tx, code string) (TaxCode, error) {
	var t TaxCode
	if code == "" {
		return t, nil
	}
	qerr := tx.QueryRow(ctx, `
		select code, name, rate_bps, compound_bps, compound_on_tax, reverse_charge,
		  coalesce(output_account_code,''), coalesce(input_account_code,'')
		from tax_codes where tenant_id=$1 and code=$2`, httpx.TenantID(ctx), code).
		Scan(&t.Code, &t.Name, &t.RateBPS, &t.CompoundBPS, &t.CompoundOnTax, &t.ReverseCharge, &t.OutputAccount, &t.InputAccount)
	if qerr != nil {
		return t, httpx.NotFound("tax code not found: " + code)
	}
	return t, nil
}

// ComputeTax computes net and tax for an amount under a tax code.
type TaxComputeIn struct {
	TaxCodeCode string `json:"tax_code_code"`
	AmountCents int64  `json:"amount_cents"`
	Inclusive   bool   `json:"inclusive"`
}
type TaxComputeOut struct {
	NetCents      int64 `json:"net_cents"`
	TaxCents      int64 `json:"tax_cents"`
	CompoundCents int64 `json:"compound_cents"`
	TotalTaxCents int64 `json:"total_tax_cents"`
	GrossCents    int64 `json:"gross_cents"`
}

func (s *Service) ComputeTax(ctx context.Context, in TaxComputeIn) (TaxComputeOut, error) {
	var out TaxComputeOut
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		tc, err := s.getTaxCode(ctx, tx, in.TaxCodeCode)
		if err != nil {
			return err
		}
		tc.Inclusive = in.Inclusive
		net, tax := taxFor(in.AmountCents, tc)
		t1, t2 := taxBreakdown(net, tc)
		if !tc.Inclusive {
			tax = t1
		}
		out.NetCents = net
		out.TaxCents = tax
		out.CompoundCents = t2
		out.TotalTaxCents = tax + t2
		out.GrossCents = net + tax + t2
		return nil
	})
	return out, err
}

// VATReturn aggregates invoice/bill line tax per tax code for a date range.
// Output tax comes from sent invoices; input tax from posted bills.
type VATRow struct {
	TaxCodeCode string `json:"tax_code_code"`
	OutputCents int64  `json:"output_tax_cents"`
	InputCents  int64  `json:"input_tax_cents"`
	NetCents    int64  `json:"net_cents"` // output - input
}

func (s *Service) VATReturn(ctx context.Context, from, to string) ([]VATRow, error) {
	tid := httpx.TenantID(ctx)
	if from == "" {
		from = "2000-01-01"
	}
	if to == "" {
		to = todayStr()
	}
	rowsMap := map[string]*VATRow{}
	get := func(code string) *VATRow {
		if rowsMap[code] == nil {
			rowsMap[code] = &VATRow{TaxCodeCode: code}
		}
		return rowsMap[code]
	}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		// Output tax: invoice lines on sent/paided invoices in range.
		q, err := tx.Query(ctx, `
			select coalesce(il.tax_code_code,''), coalesce(sum(il.tax_cents),0)
			from invoice_lines il join invoices i on i.id = il.invoice_id
			where il.tenant_id=$1 and i.tenant_id=$1 and i.status in ('sent','partial','paid')
			  and i.issue_date >= $2::date and i.issue_date <= $3::date
			group by 1`, tid, from, to)
		if err != nil {
			return err
		}
		for q.Next() {
			var code string
			var amt int64
			if err := q.Scan(&code, &amt); err != nil {
				q.Close()
				return err
			}
			get(code).OutputCents = amt
		}
		q.Close()
		if err := q.Err(); err != nil {
			return err
		}
		// Input tax: bill lines on posted (approved with journal) bills.
		q2, err := tx.Query(ctx, `
			select coalesce(bl.tax_code_code,''), coalesce(sum(bl.tax_cents),0)
			from bill_lines bl join bills b on b.id = bl.bill_id
			where bl.tenant_id=$1 and b.tenant_id=$1 and b.journal_id is not null and b.status <> 'void'
			  and b.issue_date >= $2::date and b.issue_date <= $3::date
			group by 1`, tid, from, to)
		if err != nil {
			return err
		}
		defer q2.Close()
		for q2.Next() {
			var code string
			var amt int64
			if err := q2.Scan(&code, &amt); err != nil {
				return err
			}
			get(code).InputCents = amt
		}
		return q2.Err()
	})
	if err != nil {
		return nil, err
	}
	out := []VATRow{}
	codes := make([]string, 0, len(rowsMap))
	for c := range rowsMap {
		codes = append(codes, c)
	}
	sort.Strings(codes)
	for _, c := range codes {
		r := rowsMap[c]
		r.NetCents = r.OutputCents - r.InputCents
		out = append(out, *r)
	}
	return out, nil
}

// ---------- AP policies and approvals ----------

type APInput struct {
	Code              string `json:"code"`
	ThresholdCents    int64  `json:"threshold_cents"`
	RequiredApprovals int    `json:"required_approvals"`
	RequireDistinct   bool   `json:"require_distinct"`
	MakerChecker      bool   `json:"maker_checker"`
}

func (s *Service) CreateAPPolicy(ctx context.Context, in APInput) (string, error) {
	if in.Code == "" {
		return "", httpx.BadRequest("code required")
	}
	if in.RequiredApprovals < 1 {
		in.RequiredApprovals = 1
	}
	tid := httpx.TenantID(ctx)
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into ap_policies (tenant_id, code, threshold_cents, required_approvals, require_distinct, maker_checker)
			values ($1,$2,$3,$4,$5,$6)
			on conflict (tenant_id, code) do update set threshold_cents=excluded.threshold_cents,
			  required_approvals=excluded.required_approvals, require_distinct=excluded.require_distinct,
			  maker_checker=excluded.maker_checker, active=true
			returning id`, tid, in.Code, in.ThresholdCents, in.RequiredApprovals, in.RequireDistinct, in.MakerChecker).Scan(&id)
		if qerr != nil {
			return qerr
		}
		return audit.Write(ctx, tx, tid, "ap_policy.create", "ap_policy", id, nil, map[string]any{"code": in.Code})
	})
	return id, err
}

// ApproveBillP5 enforces the AP policy: above-threshold bills need
// required_approvals distinct approvers; maker-checker blocks the creator.
func (s *Service) ApproveBillP5(ctx context.Context, billID string) (map[string]any, error) {
	if httpx.ActorType(ctx) == "agent" {
		return nil, httpx.Forbidden("the agent cannot approve, post or pay money. A person must do it.")
	}
	tid := httpx.TenantID(ctx)
	uid := httpx.UserID(ctx)
	res := map[string]any{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var status, policyCode string
		var createdBy, approvedBy *string
		var total int64
		qerr := tx.QueryRow(ctx, `
			select status, coalesce(approval_policy_code,''), created_by::text, approved_by::text,
			  coalesce((select sum(bl.quantity*bl.unit_cents)::bigint + sum(bl.tax_cents) from bill_lines bl where bl.bill_id=b.id and bl.tenant_id=$1),0)
			from bills b where id=$2 and tenant_id=$1`, tid, billID).
			Scan(&status, &policyCode, &createdBy, &approvedBy, &total)
		if qerr != nil {
			return httpx.NotFound("bill not found")
		}
		if status == "void" || status == "paid" {
			return httpx.Conflict("bill cannot be approved from status " + status)
		}
		// Find applicable policy: explicit code, else highest threshold <= total,
		// else the active policy with the lowest threshold that total reaches.
		var pol APInput
		var polCode string
		var makerChecker, requireDistinct bool
		havePol := false
		if policyCode != "" {
			qerr := tx.QueryRow(ctx, `
				select code, threshold_cents, required_approvals, require_distinct, maker_checker
				from ap_policies where tenant_id=$1 and code=$2 and active`, tid, policyCode).
				Scan(&polCode, &pol.ThresholdCents, &pol.RequiredApprovals, &pol.RequireDistinct, &pol.MakerChecker)
			if qerr == nil {
				havePol = true
			}
		}
		if !havePol {
			qerr := tx.QueryRow(ctx, `
				select code, threshold_cents, required_approvals, require_distinct, maker_checker
				from ap_policies where tenant_id=$1 and active order by threshold_cents desc, created_at desc limit 1`, tid).
				Scan(&polCode, &pol.ThresholdCents, &pol.RequiredApprovals, &pol.RequireDistinct, &pol.MakerChecker)
			if qerr == nil && total >= pol.ThresholdCents {
				havePol = true
			}
		}
		required := 1
		if havePol {
			required = pol.RequiredApprovals
			makerChecker = pol.MakerChecker
			requireDistinct = pol.RequireDistinct
			if makerChecker && createdBy != nil && *createdBy == uid && uid != "" {
				return httpx.Forbidden("maker-checker: creator cannot approve own bill")
			}
			_ = requireDistinct
		}
		// Count existing distinct approvals (excluding this user handled below).
		var existing []string
		rows, err := tx.Query(ctx, `select approver_id::text from bill_approvals where bill_id=$1 and tenant_id=$2`, billID, tid)
		if err != nil {
			return err
		}
		for rows.Next() {
			var a string
			if err := rows.Scan(&a); err != nil {
				rows.Close()
				return err
			}
			existing = append(existing, a)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		already := false
		for _, a := range existing {
			if a == uid {
				already = true
			}
		}
		count := len(existing)
		if !already {
			if _, err := tx.Exec(ctx, `insert into bill_approvals (tenant_id, bill_id, approver_id, policy_code) values ($1,$2,nullif($3,'')::uuid,$4)`, tid, billID, uid, polCode); err != nil {
				return err
			}
			count++
		}
		res["approvals"] = count
		res["required"] = required
		res["policy_code"] = polCode
		if count >= required {
			if _, err := tx.Exec(ctx, `update bills set status='approved', approved_by=nullif($2,'')::uuid, approval_policy_code=$3 where id=$1 and tenant_id=$4 and status in ('draft','approved')`, billID, uid, polCode, tid); err != nil {
				return err
			}
			res["status"] = "approved"
			return audit.Write(ctx, tx, tid, "bill.approve", "bill", billID, nil, map[string]any{"policy_code": polCode, "approvals": count})
		}
		res["status"] = "partial_approval"
		return audit.Write(ctx, tx, tid, "bill.approve_partial", "bill", billID, nil, map[string]any{"policy_code": polCode, "approvals": count, "required": required})
	})
	return res, err
}

// ---------- Purchasing ----------

type POLineInput struct {
	Description        string `json:"description"`
	Quantity           string `json:"quantity"` // decimal string
	QuantityHundredths int64  `json:"quantity_hundredths"`
	UnitCents          int64  `json:"unit_cents"`
	TaxCodeCode        string `json:"tax_code_code"`
	AccountCode        string `json:"account_code"`
}
type POInput struct {
	Number     string        `json:"number"`
	VendorName string        `json:"vendor_name"`
	PartyID    string        `json:"party_id"`
	IssueDate  string        `json:"issue_date"`
	Currency   string        `json:"currency"`
	Lines      []POLineInput `json:"lines"`
}

func qtyHundredths(l POLineInput) int64 {
	if l.QuantityHundredths > 0 {
		return l.QuantityHundredths
	}
	return parseDecimal100(l.Quantity)
}

func (s *Service) CreatePO(ctx context.Context, in POInput) (string, error) {
	if in.Number == "" || len(in.Lines) == 0 {
		return "", httpx.BadRequest("number and lines required")
	}
	if in.IssueDate == "" {
		in.IssueDate = todayStr()
	}
	tid := httpx.TenantID(ctx)
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		if in.Currency == "" {
			in.Currency = orgCurrency(ctx, tx)
		}
		cur, cerr := refdata.CheckCurrency(in.Currency, false)
		if cerr != nil {
			return httpx.BadRequest(cerr.Error())
		}
		in.Currency = cur
		qerr := tx.QueryRow(ctx, `
			insert into purchase_orders (tenant_id, number, vendor_name, party_id, issue_date, status, currency, created_by)
			values ($1,$2,$3,nullif($4,'')::uuid,$5,'ordered',$6,nullif($7,'')::uuid) returning id`,
			tid, in.Number, in.VendorName, in.PartyID, in.IssueDate, in.Currency, httpx.UserID(ctx)).Scan(&id)
		if qerr != nil {
			return httpx.Conflict("PO number exists")
		}
		for _, l := range in.Lines {
			q := qtyHundredths(l)
			if q <= 0 {
				return httpx.BadRequest("line quantity must be positive")
			}
			if _, err := tx.Exec(ctx, `
								insert into purchase_order_lines (tenant_id, purchase_order_id, description, quantity_hundredths, unit_cents, tax_code_code, account_code)
				values ($1,$2,$3,$4,$5,$6,$7)`,
				tid, id, l.Description, q, l.UnitCents, l.TaxCodeCode, l.AccountCode); err != nil {
				return err
			}
		}
		return audit.Write(ctx, tx, tid, "po.create", "purchase_order", id, nil, map[string]any{"number": in.Number})
	})
	return id, err
}

type POLineView struct {
	ID          string `json:"id"`
	Description string `json:"description"`
	QtyH        int64  `json:"quantity_hundredths"`
	UnitCents   int64  `json:"unit_cents"`
	ReceivedH   int64  `json:"received_hundredths"`
	RemainingH  int64  `json:"remaining_hundredths"`
	AmountCents int64  `json:"amount_cents"`
}

func (s *Service) ListPO(ctx context.Context, poID string) ([]POLineView, error) {
	tid := httpx.TenantID(ctx)
	var out []POLineView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, description, quantity_hundredths, unit_cents, received_hundredths
			from purchase_order_lines where tenant_id=$1 and purchase_order_id=$2 order by id`, tid, poID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var l POLineView
			if err := rows.Scan(&l.ID, &l.Description, &l.QtyH, &l.UnitCents, &l.ReceivedH); err != nil {
				return err
			}
			l.RemainingH = l.QtyH - l.ReceivedH
			l.AmountCents = (l.UnitCents * l.QtyH) / 100
			out = append(out, l)
		}
		return rows.Err()
	})
	if out == nil {
		out = []POLineView{}
	}
	return out, err
}

type GRNLineInput struct {
	POLineID           string `json:"po_line_id"`
	Quantity           string `json:"quantity"`
	QuantityHundredths int64  `json:"quantity_hundredths"`
}
type GRNInput struct {
	Number      string         `json:"number"`
	POID        string         `json:"purchase_order_id"`
	ReceiptDate string         `json:"receipt_date"`
	Lines       []GRNLineInput `json:"lines"`
}

func (s *Service) CreateGRN(ctx context.Context, in GRNInput) (string, error) {
	if in.Number == "" || in.POID == "" || len(in.Lines) == 0 {
		return "", httpx.BadRequest("number, purchase_order_id and lines required")
	}
	if in.ReceiptDate == "" {
		in.ReceiptDate = todayStr()
	}
	tid := httpx.TenantID(ctx)
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into goods_receipts (tenant_id, purchase_order_id, number, receipt_date, status, created_by)
			values ($1,$2,$3,$4,'posted',nullif($5,'')::uuid) returning id`,
			tid, in.POID, in.Number, in.ReceiptDate, httpx.UserID(ctx)).Scan(&id)
		if qerr != nil {
			return httpx.Conflict("GRN number exists or PO not found")
		}
		for _, l := range in.Lines {
			q := l.QuantityHundredths
			if q <= 0 {
				q = parseDecimal100(l.Quantity)
			}
			if q <= 0 {
				return httpx.BadRequest("GRN line quantity must be positive")
			}
			if _, err := tx.Exec(ctx, `
				insert into goods_receipt_lines (tenant_id, goods_receipt_id, po_line_id, quantity_hundredths)
				values ($1,$2,$3,$4)`, tid, id, l.POLineID, q); err != nil {
				return err
			}
			var recv int64
			if err := tx.QueryRow(ctx, `
				select coalesce(sum(grl.quantity_hundredths),0) from goods_receipt_lines grl
				join goods_receipts gr on gr.id = grl.goods_receipt_id
				where grl.po_line_id=$1 and grl.tenant_id=$2 and gr.status='posted'`, l.POLineID, tid).Scan(&recv); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `update purchase_order_lines set received_hundredths=$2 where id=$1 and tenant_id=$3`, l.POLineID, recv, tid); err != nil {
				return err
			}
		}
		return audit.Write(ctx, tx, tid, "grn.create", "goods_receipt", id, nil, map[string]any{"number": in.Number})
	})
	return id, err
}

// ThreeWayMatch compares billed quantities to received quantities per PO line.
// diffH = billed - received (positive means billed more than received).
type MatchRow struct {
	POLineID       string `json:"po_line_id"`
	Description    string `json:"description"`
	OrderedH       int64  `json:"ordered_hundredths"`
	ReceivedH      int64  `json:"received_hundredths"`
	BilledH        int64  `json:"billed_hundredths"`
	DiffH          int64  `json:"diff_hundredths"`
	UnitCents      int64  `json:"unit_cents"`
	DiffCents      int64  `json:"diff_cents"`
	IsPriceDiff    bool   `json:"is_price_diff,omitempty"`
	PriceDiffCents int64  `json:"price_diff_cents,omitempty"`
}

func (s *Service) ThreeWayMatch(ctx context.Context, poID string) ([]MatchRow, error) {
	tid := httpx.TenantID(ctx)
	var out []MatchRow
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		// Exact linkage first: bill lines carry po_line_id (0018). Legacy
		// bills without it fall back to description match within this PO
		// only, so the check stays scoped and never crosses orders.
		rows, err := tx.Query(ctx, `
			select pol.id, pol.description, pol.quantity_hundredths, pol.received_hundredths, pol.unit_cents,
			  coalesce((select sum(bl.quantity*100)::bigint from bill_lines bl join bills b on b.id=bl.bill_id
			    where b.purchase_order_id=$1 and b.tenant_id=$2 and b.status<>'void'
			      and (bl.po_line_id = pol.id or (bl.po_line_id is null and bl.description = pol.description))),0)
			from purchase_order_lines pol
			where pol.tenant_id=$2 and pol.purchase_order_id=$1
			order by pol.id`, poID, tid)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var r MatchRow
			if err := rows.Scan(&r.POLineID, &r.Description, &r.OrderedH, &r.ReceivedH, &r.UnitCents, &r.BilledH); err != nil {
				return err
			}
			r.DiffH = r.BilledH - r.ReceivedH
			r.DiffCents = (r.UnitCents * r.DiffH) / 100
			out = append(out, r)
		}
		return rows.Err()
	})
	if out == nil {
		out = []MatchRow{}
	}
	return out, err
}

// ---------- Expenses ----------

type ExpenseLineInput struct {
	Description string `json:"description"`
	NetCents    int64  `json:"net_cents"`
	TaxCodeCode string `json:"tax_code_code"`
	AccountCode string `json:"account_code"`
	ReceiptRef  string `json:"receipt_ref"`
}
type ExpenseInput struct {
	Number       string             `json:"number"`
	EmployeeID   string             `json:"employee_id"`
	ClaimantName string             `json:"claimant_name"`
	ClaimDate    string             `json:"claim_date"`
	Lines        []ExpenseLineInput `json:"lines"`
}

func (s *Service) CreateExpense(ctx context.Context, in ExpenseInput) (string, int64, int64, error) {
	if len(in.Lines) == 0 {
		return "", 0, 0, httpx.BadRequest("lines required")
	}
	if in.Number == "" {
		in.Number = ""
	}
	if in.ClaimDate == "" {
		in.ClaimDate = todayStr()
	}
	tid := httpx.TenantID(ctx)
	var id string
	var netTotal, taxTotal int64
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		type computed struct {
			el  ExpenseLineInput
			tax int64
		}
		comps := []computed{}
		for _, l := range in.Lines {
			tax := int64(0)
			if l.TaxCodeCode != "" {
				tc, err := s.getTaxCode(ctx, tx, l.TaxCodeCode)
				if err != nil {
					return err
				}
				_, t := taxFor(l.NetCents, tc)
				_, t2 := taxBreakdown(l.NetCents, tc)
				tax = t + t2
			}
			comps = append(comps, computed{l, tax})
			netTotal += l.NetCents
			taxTotal += tax
		}
		if in.Number == "" {
			var gen string
			_ = tx.QueryRow(ctx, `select 'EXP-' || lpad((count(*)+1)::text, 6, '0') from expense_claims where tenant_id=$1`, tid).Scan(&gen)
			if gen != "" {
				in.Number = gen
			}
		}
		qerr := tx.QueryRow(ctx, `
			insert into expense_claims (tenant_id, number, employee_id, claimant_name, claim_date, status, net_cents, tax_cents, total_cents, created_by)
			values ($1,$2,nullif($3,'')::uuid,$4,$5,'draft',$6,$7,$8,nullif($9,'')::uuid) returning id`,
			tid, in.Number, in.EmployeeID, in.ClaimantName, in.ClaimDate, netTotal, taxTotal, netTotal+taxTotal, httpx.UserID(ctx)).Scan(&id)
		if qerr != nil {
			return httpx.Conflict("expense number exists")
		}
		for _, c := range comps {
			if _, err := tx.Exec(ctx, `
				insert into expense_lines (tenant_id, claim_id, description, net_cents, tax_cents, tax_code_code, account_code, receipt_ref)
				values ($1,$2,$3,$4,$5,$6,$7,$8)`,
				tid, id, c.el.Description, c.el.NetCents, c.tax, c.el.TaxCodeCode, c.el.AccountCode, c.el.ReceiptRef); err != nil {
				return err
			}
		}
		return audit.Write(ctx, tx, tid, "expense.create", "expense_claim", id, nil, map[string]any{"number": in.Number, "total_cents": netTotal + taxTotal})
	})
	return id, netTotal, taxTotal, err
}

func (s *Service) ApproveExpense(ctx context.Context, claimID string) error {
	if httpx.ActorType(ctx) == "agent" {
		return httpx.Forbidden("the agent cannot approve, post or pay money. A person must do it.")
	}
	tid := httpx.TenantID(ctx)
	uid := httpx.UserID(ctx)
	return s.tenant(ctx, func(tx pgx.Tx) error {
		var status string
		var createdBy *string
		qerr := tx.QueryRow(ctx, `select status, created_by::text from expense_claims where id=$1 and tenant_id=$2`, claimID, tid).Scan(&status, &createdBy)
		if qerr != nil {
			return httpx.NotFound("expense claim not found")
		}
		if status != "draft" {
			return httpx.Conflict("expense cannot be approved from status " + status)
		}
		if createdBy != nil && *createdBy == uid && uid != "" {
			return httpx.Forbidden("maker-checker: creator cannot approve own expense")
		}
		var missingReceipt int
		_ = tx.QueryRow(ctx, `select count(*) from expense_lines where tenant_id=$1 and claim_id=$2 and coalesce(receipt_ref,'')=''`, tid, claimID).Scan(&missingReceipt)
		if missingReceipt > 0 {
			return httpx.BadRequest("expense claim needs a receipt/document reference for every line")
		}
		if _, err := tx.Exec(ctx, `update expense_claims set status='approved', approved_by=nullif($2,'')::uuid where id=$1 and tenant_id=$3`, claimID, uid, tid); err != nil {
			return err
		}
		return audit.Write(ctx, tx, tid, "expense.approve", "expense_claim", claimID, nil, nil)
	})
}

// PayExpense posts Dr expense lines + Dr input tax (per line tax code) /
// Cr cash total, and marks the claim paid. Pays once: a second call errors.
func (s *Service) PayExpense(ctx context.Context, claimID, date, method, bankCode string) error {
	if httpx.ActorType(ctx) == "agent" {
		return httpx.Forbidden("the agent cannot approve, post or pay money. A person must do it.")
	}
	tid := httpx.TenantID(ctx)
	if date == "" {
		date = todayStr()
	}
	var status string
	var total int64
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `select status, total_cents from expense_claims where id=$1 and tenant_id=$2`, claimID, tid).Scan(&status, &total)
		if qerr != nil {
			return httpx.NotFound("expense claim not found")
		}
		if status == "paid" {
			return httpx.Conflict("expense already paid")
		}
		if status != "approved" {
			return httpx.Conflict("expense must be approved before payment")
		}
		return nil
	})
	if err != nil {
		return err
	}
	type el struct {
		desc, acct, taxCode string
		net, tax            int64
	}
	var lines []el
	err = s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select description, net_cents, tax_cents, coalesce(tax_code_code,''), coalesce(account_code,'')
			from expense_lines where claim_id=$1 and tenant_id=$2 order by id`, claimID, tid)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var e el
			if err := rows.Scan(&e.desc, &e.net, &e.tax, &e.taxCode, &e.acct); err != nil {
				return err
			}
			lines = append(lines, e)
		}
		return rows.Err()
	})
	if err != nil {
		return err
	}
	m := s.mapping(ctx)
	jlines := []JournalLineInput{}
	taxByCode := map[string]int64{}
	for _, l := range lines {
		acct := l.acct
		if acct == "" {
			acct = ac(m, "default_expense", "5030")
		}
		if l.net > 0 {
			jlines = append(jlines, JournalLineInput{AccountCode: acct, DebitCents: l.net, Memo: l.desc})
		}
		taxByCode[l.taxCode] += l.tax
	}
	keys := make([]string, 0, len(taxByCode))
	for k := range taxByCode {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, code := range keys {
		if taxByCode[code] <= 0 {
			continue
		}
		taxAcct := ac(m, "tax_receivable", "1150")
		if code != "" {
			err = s.tenant(ctx, func(tx pgx.Tx) error {
				tc, terr := s.getTaxCode(ctx, tx, code)
				if terr != nil {
					return terr
				}
				if tc.InputAccount != "" {
					taxAcct = tc.InputAccount
				}
				return nil
			})
			if err != nil {
				return err
			}
		}
		jlines = append(jlines, JournalLineInput{AccountCode: taxAcct, DebitCents: taxByCode[code]})
	}
	cash := bankCode
	if cash == "" {
		cash = ac(m, "cash", "1010")
	}
	jlines = append(jlines, JournalLineInput{AccountCode: cash, CreditCents: total})
	jid, _, err := s.PostJournal(ctx, date, "Expense "+claimID, "expense", claimID, "expense:"+claimID, jlines)
	if err != nil {
		return err
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `update expense_claims set status='paid', paid_date=$2, payment_method=$3, bank_account_code=$4, journal_id=$5 where id=$1 and tenant_id=$6`, claimID, date, method, bankCode, jid, tid); err != nil {
			return err
		}
		return audit.Write(ctx, tx, tid, "expense.pay", "expense_claim", claimID, nil, map[string]any{"total_cents": total})
	})
}

func (s *Service) ListExpenses(ctx context.Context) ([]map[string]any, error) {
	tid := httpx.TenantID(ctx)
	var out []map[string]any
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, number, claimant_name, status, claim_date::text, net_cents, tax_cents, total_cents
			from expense_claims where tenant_id=$1 order by claim_date desc, number`, tid)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, num, name, status, date string
			var net, tax, tot int64
			if err := rows.Scan(&id, &num, &name, &status, &date, &net, &tax, &tot); err != nil {
				return err
			}
			out = append(out, map[string]any{"id": id, "number": num, "claimant_name": name, "status": status, "claim_date": date, "net_cents": net, "tax_cents": tax, "total_cents": tot})
		}
		return rows.Err()
	})
	if out == nil {
		out = []map[string]any{}
	}
	return out, err
}

// ---------- Inventory ----------

type ItemInput struct {
	Code   string `json:"code"`
	Name   string `json:"name"`
	Method string `json:"valuation_method"`
	Unit   string `json:"unit"`
}

func (s *Service) CreateItem(ctx context.Context, in ItemInput) (string, error) {
	if in.Code == "" {
		return "", httpx.BadRequest("code required")
	}
	if in.Method != "weighted_avg" {
		in.Method = "fifo"
	}
	tid := httpx.TenantID(ctx)
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into inventory_items (tenant_id, code, name, valuation_method, unit)
			values ($1,$2,$3,$4,$5)
			on conflict (tenant_id, code) do update set name=excluded.name, valuation_method=excluded.valuation_method, unit=excluded.unit
			returning id`, tid, in.Code, in.Name, in.Method, in.Unit).Scan(&id)
		if qerr != nil {
			return qerr
		}
		return audit.Write(ctx, tx, tid, "item.create", "inventory_item", id, nil, map[string]any{"code": in.Code})
	})
	return id, err
}

type MoveInput struct {
	ItemID             string `json:"item_id"`
	ItemCode           string `json:"item_code"`
	Kind               string `json:"kind"`
	Quantity           string `json:"quantity"`
	QuantityHundredths int64  `json:"quantity_hundredths"`
	UnitCents          int64  `json:"unit_cents"`
	MoveDate           string `json:"move_date"`
	SourceType         string `json:"source_type"`
	SourceID           string `json:"source_id"`
}

func (s *Service) RecordMove(ctx context.Context, in MoveInput) (map[string]any, error) {
	if httpx.ActorType(ctx) == "agent" {
		return nil, httpx.Forbidden("the agent cannot approve, post or pay money. A person must do it.")
	}
	if in.Kind != "receipt" && in.Kind != "issue" && in.Kind != "adjustment" {
		return nil, httpx.BadRequest("kind must be receipt, issue or adjustment")
	}
	q := in.QuantityHundredths
	if q <= 0 {
		q = parseDecimal100(in.Quantity)
	}
	if q <= 0 {
		return nil, httpx.BadRequest("quantity must be positive")
	}
	if in.MoveDate == "" {
		in.MoveDate = todayStr()
	}
	tid := httpx.TenantID(ctx)
	// Resolve item.
	var itemID, method string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			select id, valuation_method from inventory_items
			where tenant_id=$1 and (id=nullif($2,'')::uuid or code=$3) limit 1`, tid, in.ItemID, in.ItemCode).Scan(&itemID, &method)
		if qerr != nil {
			return httpx.NotFound("inventory item not found")
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	// Compute COGS/value effect BEFORE insert (from existing moves).
	res := map[string]any{}
	if in.Kind == "issue" {
		val, err := s.InventoryValuation(ctx, itemID)
		if err != nil {
			return nil, err
		}
		res["before"] = val
	}
	// Persist the move.
	var moveID string
	signed := q
	if in.Kind == "issue" {
		signed = -q
	}
	err = s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into stock_moves (tenant_id, item_id, kind, quantity_hundredths, unit_cents, move_date, source_type, source_id, created_by)
			values ($1,$2,$3,$4,$5,$6,$7,$8,nullif($9,'')::uuid) returning id`,
			tid, itemID, in.Kind, signed, in.UnitCents, in.MoveDate, in.SourceType, in.SourceID, httpx.UserID(ctx)).Scan(&moveID)
		if qerr != nil {
			return qerr
		}
		return audit.Write(ctx, tx, tid, "stock.move", "inventory_item", itemID, nil, map[string]any{"kind": in.Kind, "qty_hundredths": signed})
	})
	if err != nil {
		return nil, err
	}
	after, err := s.InventoryValuation(ctx, itemID)
	if err != nil {
		return nil, err
	}
	res["after"] = after
	res["move_id"] = moveID
	// COGS = value_before - value_after for an issue, when no receipt at new price.
	if in.Kind == "issue" {
		bv := res["before"].(map[string]any)["value_cents"].(int64)
		av := after["value_cents"].(int64)
		res["cogs_cents"] = bv - av
	}
	return res, nil
}

func (s *Service) InventoryValuation(ctx context.Context, itemID string) (map[string]any, error) {
	tid := httpx.TenantID(ctx)
	out := map[string]any{}
	var method string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `select valuation_method from inventory_items where id=$1 and tenant_id=$2`, itemID, tid).Scan(&method)
		if qerr != nil {
			return httpx.NotFound("inventory item not found")
		}
		type mv struct {
			kind string
			qtyH int64
			unit int64
			date string
		}
		var moves []mv
		rows, err := tx.Query(ctx, `
			select kind, quantity_hundredths, unit_cents, move_date::text from stock_moves
			where tenant_id=$1 and item_id=$2 order by move_date, created_at`, tid, itemID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var m mv
			if err := rows.Scan(&m.kind, &m.qtyH, &m.unit, &m.date); err != nil {
				return err
			}
			moves = append(moves, m)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		if method == "weighted_avg" {
			var onHand, totalVal int64
			for _, m := range moves {
				if m.kind == "receipt" {
					onHand += m.qtyH
					totalVal += (m.unit*m.qtyH + 50) / 100
				} else if m.kind == "issue" {
					var avg int64
					if onHand > 0 {
						avg = (totalVal * 100) / onHand
					}
					issueVal := (avg*(-m.qtyH) + 50) / 100
					onHand += m.qtyH
					totalVal -= issueVal
					if totalVal < 0 {
						totalVal = 0
					}
				} else { // adjustment
					onHand += m.qtyH
					totalVal += (m.unit*m.qtyH + 50) / 100
				}
			}
			out["item_id"] = itemID
			out["method"] = method
			out["on_hand_hundredths"] = onHand
			out["value_cents"] = totalVal
			return nil
		}
		// FIFO: lots in arrival order.
		type lot struct{ qtyH, unit int64 }
		var lots []lot
		for _, m := range moves {
			if m.kind == "receipt" || m.kind == "adjustment" {
				lots = append(lots, lot{m.qtyH, m.unit})
			} else if m.kind == "issue" {
				need := -m.qtyH
				for need > 0 && len(lots) > 0 {
					if lots[0].qtyH <= need {
						need -= lots[0].qtyH
						lots = lots[1:]
					} else {
						lots[0].qtyH -= need
						need = 0
					}
				}
			}
		}
		var onHand, val int64
		for _, l := range lots {
			onHand += l.qtyH
			val += (l.unit*l.qtyH + 50) / 100
		}
		out["item_id"] = itemID
		out["method"] = method
		out["on_hand_hundredths"] = onHand
		out["value_cents"] = val
		return nil
	})
	return out, err
}

func (s *Service) ListMoves(ctx context.Context, itemID string) ([]map[string]any, error) {
	tid := httpx.TenantID(ctx)
	var out []map[string]any
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, kind, quantity_hundredths, unit_cents, move_date::text, source_type
			from stock_moves where tenant_id=$1 and (item_id=nullif($2,'')::uuid) order by move_date, created_at`, tid, itemID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, kind, date, src string
			var q, u int64
			if err := rows.Scan(&id, &kind, &q, &u, &date, &src); err != nil {
				return err
			}
			out = append(out, map[string]any{"id": id, "kind": kind, "quantity_hundredths": q, "unit_cents": u, "move_date": date, "source_type": src})
		}
		return rows.Err()
	})
	if out == nil {
		out = []map[string]any{}
	}
	return out, err
}

// PostCOGS posts the COGS journal for an issue move's computed value change.
// Returns journal id, number and COGS cents.
func (s *Service) PostCOGS(ctx context.Context, itemID, date string) (int64, string, string, error) {
	if httpx.ActorType(ctx) == "agent" {
		return 0, "", "", httpx.Forbidden("the agent cannot approve, post or pay money. A person must do it.")
	}
	// Replay-based COGS for all unposted issue moves of this item.
	// pendingCOGS uses exactly the same rounding as InventoryValuation
	// (FIFO lot (unit*qtyH+50)/100; WA (totalVal*100)/onHand then
	// (avg*qtyH+50)/100), so the posted COGS ties to the cent with the
	// movement in valuation. Idempotency: moves are marked journalled
	// after posting, so a second call finds cogs=0 and conflicts.
	tid := httpx.TenantID(ctx)
	cogs, issueIDs, err := s.pendingCOGS(ctx, itemID)
	if err != nil {
		return 0, "", "", err
	}
	if cogs <= 0 {
		return 0, "", "", httpx.Conflict("no unposted COGS")
	}
	if date == "" {
		date = todayStr()
	}
	m := s.mapping(ctx)
	jid, num, err := s.PostJournal(ctx, date, "COGS "+itemID, "inventory_cogs", itemID, "cogs:"+itemID+":"+date+":"+fmt.Sprint(cogs), []JournalLineInput{
		{AccountCode: ac(m, "cogs", "5045"), DebitCents: cogs},
		{AccountCode: ac(m, "inventory", "1300"), CreditCents: cogs},
	})
	if err != nil {
		return 0, "", "", err
	}
	err = s.tenant(ctx, func(tx pgx.Tx) error {
		for _, id := range issueIDs {
			if _, err := tx.Exec(ctx, `update stock_moves set journal_id=$2 where id=$1 and tenant_id=$3`, id, jid, tid); err != nil {
				return err
			}
		}
		return nil
	})
	return cogs, jid, num, err
}

func (s *Service) pendingCOGS(ctx context.Context, itemID string) (int64, []string, error) {
	tid := httpx.TenantID(ctx)
	var method string
	var cogs int64
	var pending []string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `select valuation_method from inventory_items where id=$1 and tenant_id=$2`, itemID, tid).Scan(&method)
		if qerr != nil {
			return httpx.NotFound("inventory item not found")
		}
		type mv struct {
			id    string
			kind  string
			qtyH  int64
			unit  int64
			journ bool
		}
		var moves []mv
		rows, err := tx.Query(ctx, `
			select id, kind, quantity_hundredths, unit_cents, journal_id is not null
			from stock_moves where tenant_id=$1 and item_id=$2 order by move_date, created_at`, tid, itemID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var m mv
			if err := rows.Scan(&m.id, &m.kind, &m.qtyH, &m.unit, &m.journ); err != nil {
				return err
			}
			moves = append(moves, m)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		if method == "weighted_avg" {
			var onHand, totalVal int64
			for _, m := range moves {
				if m.kind == "receipt" || m.kind == "adjustment" {
					onHand += m.qtyH
					totalVal += (m.unit*m.qtyH + 50) / 100
				} else if m.kind == "issue" {
					var avg int64
					if onHand > 0 {
						avg = (totalVal * 100) / onHand
					}
					iv := (avg*(-m.qtyH) + 50) / 100
					onHand += m.qtyH
					totalVal -= iv
					if totalVal < 0 {
						totalVal = 0
					}
					if !m.journ {
						cogs += iv
						pending = append(pending, m.id)
					}
				}
			}
			return nil
		}
		type lot struct{ qtyH, unit int64 }
		var lots []lot
		for _, m := range moves {
			if m.kind == "receipt" || m.kind == "adjustment" {
				lots = append(lots, lot{m.qtyH, m.unit})
			} else if m.kind == "issue" {
				need := -m.qtyH
				var iv int64
				for need > 0 && len(lots) > 0 {
					take := lots[0].qtyH
					if take > need {
						take = need
					}
					iv += (lots[0].unit*take + 50) / 100
					lots[0].qtyH -= take
					if lots[0].qtyH == 0 {
						lots = lots[1:]
					}
					need -= take
				}
				if !m.journ {
					cogs += iv
					pending = append(pending, m.id)
				}
			}
		}
		return nil
	})
	return cogs, pending, err
}

// ---------- Payment runs ----------

type PayRunLineInput struct {
	BillID      string `json:"bill_id"`
	AmountCents int64  `json:"amount_cents"`
}
type PayRunInput struct {
	Number   string            `json:"number"`
	RunDate  string            `json:"run_date"`
	BankCode string            `json:"bank_account_code"`
	Lines    []PayRunLineInput `json:"lines"`
}

func (s *Service) CreatePaymentRun(ctx context.Context, in PayRunInput) (string, int64, error) {
	if httpx.ActorType(ctx) == "agent" {
		return "", 0, httpx.Forbidden("the agent cannot approve, post or pay money. A person must do it.")
	}
	if in.Number == "" || len(in.Lines) == 0 {
		return "", 0, httpx.BadRequest("number and lines required")
	}
	if in.RunDate == "" {
		in.RunDate = todayStr()
	}
	tid := httpx.TenantID(ctx)
	var id string
	var total int64
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into payment_runs (tenant_id, number, run_date, bank_account_code, status, created_by)
			values ($1,$2,$3,$4,'draft',nullif($5,'')::uuid) returning id`,
			tid, in.Number, in.RunDate, in.BankCode, httpx.UserID(ctx)).Scan(&id)
		if qerr != nil {
			return httpx.Conflict("payment run number exists")
		}
		for _, l := range in.Lines {
			if l.AmountCents <= 0 {
				return httpx.BadRequest("line amount must be positive")
			}
			if _, err := tx.Exec(ctx, `
				insert into payment_run_lines (tenant_id, payment_run_id, bill_id, amount_cents)
				values ($1,$2,$3,$4)`, tid, id, l.BillID, l.AmountCents); err != nil {
				return httpx.Conflict("duplicate bill in payment run")
			}
			total += l.AmountCents
		}
		if _, err := tx.Exec(ctx, `update payment_runs set total_cents=$2 where id=$1 and tenant_id=$3`, id, total, tid); err != nil {
			return err
		}
		return audit.Write(ctx, tx, tid, "payment_run.create", "payment_run", id, nil, map[string]any{"number": in.Number, "total_cents": total})
	})
	return id, total, err
}

// ExecutePaymentRun pays each bill in the run once (RecordBillPayment per
// line), then posts one combined bank journal is avoided: RecordBillPayment
// already posts Dr payable / Cr cash per payment. Maker-checker: the run
// creator cannot execute it.
func (s *Service) ExecutePaymentRun(ctx context.Context, runID string) (map[string]any, error) {
	if httpx.ActorType(ctx) == "agent" {
		return nil, httpx.Forbidden("the agent cannot approve, post or pay money. A person must do it.")
	}
	tid := httpx.TenantID(ctx)
	uid := httpx.UserID(ctx)
	var status, bankCode, runDate string
	var createdBy *string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `select status, bank_account_code, run_date::text, created_by::text from payment_runs where id=$1 and tenant_id=$2`, runID, tid).Scan(&status, &bankCode, &runDate, &createdBy)
		if qerr != nil {
			return httpx.NotFound("payment run not found")
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if status != "draft" {
		return nil, httpx.Conflict("payment run already executed or void")
	}
	if createdBy != nil && *createdBy == uid && uid != "" {
		return nil, httpx.Forbidden("maker-checker: creator cannot execute own payment run")
	}
	var lines []PayRunLineInput
	err = s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `select bill_id, amount_cents from payment_run_lines where payment_run_id=$1 and tenant_id=$2 order by id`, runID, tid)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var l PayRunLineInput
			if err := rows.Scan(&l.BillID, &l.AmountCents); err != nil {
				return err
			}
			lines = append(lines, l)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		// A bill on hold (a supplier dispute) must not be paid by mistake.
		var held int
		if err := tx.QueryRow(ctx, `
			select count(*) from payment_run_lines l join bills b on b.id=l.bill_id
			where l.payment_run_id=$1 and l.tenant_id=$2 and b.held_at is not null`, runID, tid).Scan(&held); err != nil {
			return err
		}
		if held > 0 {
			return httpx.Conflict("a bill in this run is on hold; release the hold or remove the bill first")
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	var total int64
	for _, l := range lines {
		if err := s.RecordBillPayment(ctx, l.BillID, l.AmountCents, runDate, "payment_run", bankCode); err != nil {
			return nil, err
		}
		total += l.AmountCents
	}
	err = s.tenant(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `update payment_runs set status='executed', total_cents=$2 where id=$1 and tenant_id=$3`, runID, total, tid); err != nil {
			return err
		}
		return audit.Write(ctx, tx, tid, "payment_run.execute", "payment_run", runID, nil, map[string]any{"total_cents": total, "lines": len(lines)})
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"id": runID, "status": "executed", "total_cents": total, "lines": len(lines)}, nil
}

func (s *Service) ListPaymentRuns(ctx context.Context) ([]map[string]any, error) {
	tid := httpx.TenantID(ctx)
	var out []map[string]any
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, number, run_date::text, bank_account_code, status, total_cents
			from payment_runs where tenant_id=$1 order by run_date desc, number`, tid)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, num, date, bank, status string
			var tot int64
			if err := rows.Scan(&id, &num, &date, &bank, &status, &tot); err != nil {
				return err
			}
			out = append(out, map[string]any{"id": id, "number": num, "run_date": date, "bank_account_code": bank, "status": status, "total_cents": tot})
		}
		return rows.Err()
	})
	if out == nil {
		out = []map[string]any{}
	}
	return out, err
}

// PaymentFileLine is one payment instruction for the bank file.
type PaymentFileLine struct {
	BillNumber  string `json:"bill_number"`
	VendorName  string `json:"vendor_name"`
	AmountCents int64  `json:"amount_cents"`
	Reference   string `json:"reference"`
}

// PaymentRunFile returns the instructions for one payment run, in the order
// the lines were added. The file is what a person uploads to the bank; Flow
// does not send money by itself. Amounts are whole cents, never floats.
func (s *Service) PaymentRunFile(ctx context.Context, runID string) (map[string]any, []PaymentFileLine, error) {
	tid := httpx.TenantID(ctx)
	run := map[string]any{}
	lines := []PaymentFileLine{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var number, runDate, bankCode, status string
		var total int64
		if err := tx.QueryRow(ctx, `
			select number, run_date::text, coalesce(bank_account_code,''), status, total_cents
			from payment_runs where id=$1 and tenant_id=$2`, runID, tid).Scan(&number, &runDate, &bankCode, &status, &total); err != nil {
			return httpx.NotFound("payment run not found")
		}
		run["id"] = runID
		run["number"] = number
		run["run_date"] = runDate
		run["bank_account_code"] = bankCode
		run["status"] = status
		run["total_cents"] = total

		rows, err := tx.Query(ctx, `
			select b.number, b.vendor_name, l.amount_cents
			from payment_run_lines l join bills b on b.id=l.bill_id
			where l.payment_run_id=$1 and l.tenant_id=$2 order by l.id`, runID, tid)
		if err != nil {
			return err
		}
		defer rows.Close()
		var sum int64
		for rows.Next() {
			var l PaymentFileLine
			if err := rows.Scan(&l.BillNumber, &l.VendorName, &l.AmountCents); err != nil {
				return err
			}
			l.Reference = number + "/" + l.BillNumber
			lines = append(lines, l)
			sum += l.AmountCents
		}
		if err := rows.Err(); err != nil {
			return err
		}
		// The lines must add up to the stored total, or the file would move a
		// different amount than the run says.
		if sum != total {
			return httpx.Conflict("payment run lines do not add up to its total")
		}
		return nil
	})
	return run, lines, err
}

// ---------- Recurring invoices, credit limits, dunning ----------

type RecurringInvInput struct {
	Code         string         `json:"code"`
	CustomerName string         `json:"customer_name"`
	PartyID      string         `json:"party_id"`
	Frequency    string         `json:"frequency"`
	NextDate     string         `json:"next_date"`
	TermsDays    *int           `json:"terms_days"`
	Memo         string         `json:"memo"`
	Lines        []DocLineInput `json:"lines"`
}

func (s *Service) CreateRecurringInvoice(ctx context.Context, in RecurringInvInput) (string, error) {
	if in.Code == "" || len(in.Lines) == 0 {
		return "", httpx.BadRequest("code and lines required")
	}
	if in.NextDate == "" {
		return "", httpx.BadRequest("next_date required")
	}
	if in.Frequency == "" {
		in.Frequency = "monthly"
	}
	terms := 30
	if in.TermsDays != nil {
		terms = *in.TermsDays
	}
	linesJSON, _ := json.Marshal(in.Lines)
	tid := httpx.TenantID(ctx)
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into recurring_invoices (tenant_id, code, customer_name, party_id, frequency, next_date, terms_days, memo, lines)
			values ($1,$2,$3,nullif($4,'')::uuid,$5,$6,$7,nullif($8,''),$9) returning id`,
			tid, in.Code, in.CustomerName, in.PartyID, in.Frequency, in.NextDate, terms, in.Memo, linesJSON).Scan(&id)
		if qerr != nil {
			return httpx.Conflict("recurring invoice code exists")
		}
		return audit.Write(ctx, tx, tid, "recurring_invoice.create", "recurring_invoice", id, nil, map[string]any{"code": in.Code})
	})
	return id, err
}

// RunDueRecurringInvoices issues one invoice per due template. Numbers are
// deterministic: CODE-YYYYMMDD. Idempotent per date by invoice number.
func (s *Service) RunDueRecurringInvoices(ctx context.Context, asOf string) (int, error) {
	if httpx.ActorType(ctx) == "agent" {
		return 0, httpx.Forbidden("the agent cannot approve, post or pay money. A person must do it.")
	}
	tid := httpx.TenantID(ctx)
	if asOf == "" {
		asOf = todayStr()
	}
	type due struct {
		id, code, customer, partyID, freq, next, memo string
		terms                                         int
		raw                                           []byte
	}
	var dues []due
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, code, customer_name, coalesce(party_id::text,''), frequency, next_date::text, coalesce(memo,''), terms_days, lines
			from recurring_invoices where tenant_id=$1 and active and next_date <= $2::date order by next_date, code`, tid, asOf)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var d due
			if err := rows.Scan(&d.id, &d.code, &d.customer, &d.partyID, &d.freq, &d.next, &d.memo, &d.terms, &d.raw); err != nil {
				return err
			}
			dues = append(dues, d)
		}
		return rows.Err()
	})
	if err != nil {
		return 0, err
	}
	posted := 0
	for _, d := range dues {
		var lines []DocLineInput
		if err := json.Unmarshal(d.raw, &lines); err != nil {
			continue
		}
		number := d.code + "-" + strings.ReplaceAll(d.next, "-", "")
		dueDate := addDays(d.next, d.terms)
		// Credit limit check (party linked).
		if d.partyID != "" {
			if err := s.checkCreditLimit(ctx, d.partyID, lines); err != nil {
				continue
			}
		}
		invID, err := s.CreateInvoiceParty(ctx, number, d.customer, "", d.partyID, d.next, dueDate, d.memo, lines, true)
		if err != nil && invID == "" {
			continue
		}
		// CreateInvoice with send=true may return invID + journal error on
		// duplicate idem; treat created invoice as issued.
		next := advanceDate(d.next, d.freq)
		_ = s.tenant(ctx, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `update recurring_invoices set last_run_date=$3, next_date=$4 where id=$1 and tenant_id=$2`, d.id, tid, d.next, next)
			return err
		})
		posted++
	}
	return posted, nil
}

func addDays(dateStr string, days int) string {
	t, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return dateStr
	}
	return t.AddDate(0, 0, days).Format("2006-01-02")
}

func (s *Service) checkCreditLimit(ctx context.Context, partyID string, lines []DocLineInput) error {
	tid := httpx.TenantID(ctx)
	_, tax, total := docTotal(lines)
	_ = tax
	var limit int64
	var hold bool
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `select credit_limit_cents, credit_hold from parties where id=$1 and tenant_id=$2`, partyID, tid).Scan(&limit, &hold)
		if qerr != nil {
			return httpx.NotFound("party not found")
		}
		return nil
	})
	if err != nil {
		return err
	}
	if hold {
		return httpx.Conflict("party on credit hold")
	}
	if limit <= 0 {
		return nil
	}
	var outstanding int64
	err = s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			select coalesce(sum((select coalesce(sum(il.quantity*il.unit_cents)::bigint + sum(il.tax_cents),0) from invoice_lines il where il.invoice_id=i.id)
				- (select coalesce(sum(amount_cents),0) from payments p where p.invoice_id=i.id and p.kind in ('invoice_payment','write_off'))),0)
			from invoices i where i.tenant_id=$1 and i.party_id=$2 and i.status in ('sent','partial','overdue')`, tid, partyID).Scan(&outstanding)
		return qerr
	})
	if err != nil {
		return err
	}
	if outstanding+total > limit {
		return httpx.Conflict(fmt.Sprintf("credit limit exceeded: outstanding %d + new %d > limit %d", outstanding, total, limit))
	}
	return nil
}

// SendInvoiceWithLimit creates+sends an invoice after a credit-limit check.
func (s *Service) SendInvoiceWithLimit(ctx context.Context, number, customer, partyID, issue, due, memo string, lines []DocLineInput) (string, error) {
	if httpx.ActorType(ctx) == "agent" {
		return "", httpx.Forbidden("the agent cannot approve, post or pay money. A person must do it.")
	}
	if partyID != "" {
		if err := s.checkCreditLimit(ctx, partyID, lines); err != nil {
			return "", err
		}
	}
	// Create with the party link at insert (never patched afterwards).
	id, err := s.CreateInvoiceParty(ctx, number, customer, "", partyID, issue, due, memo, lines, true)
	return id, err
}

type DunningInput struct {
	Code    string `json:"code"`
	Level   int    `json:"level"`
	MinDays int    `json:"min_days_overdue"`
	Message string `json:"message"`
}

func (s *Service) CreateDunningLevel(ctx context.Context, in DunningInput) (string, error) {
	if in.Code == "" {
		return "", httpx.BadRequest("code required")
	}
	tid := httpx.TenantID(ctx)
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into dunning_levels (tenant_id, code, level, min_days_overdue, message) values ($1,$2,$3,$4,$5)
			on conflict (tenant_id, code) do update set level=excluded.level, min_days_overdue=excluded.min_days_overdue, message=excluded.message
			returning id`, tid, in.Code, in.Level, in.MinDays, in.Message).Scan(&id)
		if qerr != nil {
			return qerr
		}
		return audit.Write(ctx, tx, tid, "dunning.create", "dunning_level", id, nil, map[string]any{"code": in.Code})
	})
	return id, err
}

// DunningRunResult says what a dunning run would do, or did.
type DunningRunResult struct {
	AsOf    string           `json:"as_of"`
	DryRun  bool             `json:"dry_run"`
	Queued  int              `json:"queued"`
	Skipped int              `json:"skipped"`
	Rows    []map[string]any `json:"rows"`
}

// RunDunning queues one reminder email per overdue invoice, at the highest
// dunning level whose waiting time has passed. It never sends twice for the
// same invoice, level and day: the outbox key includes all three. A dry run
// reports what it would do and writes nothing.
func (s *Service) RunDunning(ctx context.Context, asOf string, dryRun bool) (DunningRunResult, error) {
	out := DunningRunResult{AsOf: asOf, DryRun: dryRun, Rows: []map[string]any{}}
	if httpx.ActorType(ctx) == "agent" {
		return out, httpx.Forbidden("the agent cannot send dunning emails. A person must do it.")
	}
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return out, err
	}
	if asOf == "" {
		asOf = todayStr()
	} else if _, err := time.Parse("2006-01-02", asOf); err != nil {
		return out, httpx.BadRequest("as_of must be a date like 2026-01-31")
	}
	out.AsOf = asOf
	tid := httpx.TenantID(ctx)

	type level struct {
		Level   int
		MinDays int
		Message string
	}
	var levels []level
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `select level, min_days_overdue, coalesce(message,'') from dunning_levels where tenant_id=$1 order by min_days_overdue`, tid)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var l level
			if err := rows.Scan(&l.Level, &l.MinDays, &l.Message); err != nil {
				return err
			}
			levels = append(levels, l)
		}
		return rows.Err()
	})
	if err != nil {
		return out, err
	}

	err = s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select i.id, i.number, i.customer_name, i.currency,
			  coalesce(nullif(i.customer_email,''), p.email, ''), i.due_date::text,
			  coalesce((select sum(il.quantity*il.unit_cents)::bigint + sum(il.tax_cents) from invoice_lines il where il.invoice_id=i.id and il.tenant_id=$1),0)
			  - coalesce((select sum(amount_cents) from payments p2 where p2.invoice_id=i.id and p2.kind in ('invoice_payment','write_off') and p2.tenant_id=$1),0)
			  - coalesce((select sum(cl.quantity*cl.unit_cents)::bigint + sum(cl.tax_cents) from credit_note_lines cl join credit_notes cn on cn.id=cl.credit_note_id where cn.invoice_id=i.id and cn.status='issued'),0)
			from invoices i left join parties p on p.id=i.party_id
			where i.tenant_id=$1 and i.status in ('sent','partial','overdue') and i.due_date < $2::date
			  and i.held_at is null
			order by i.due_date`, tid, asOf)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, number, customer, currency, email, due string
			var remaining int64
			if err := rows.Scan(&id, &number, &customer, &currency, &email, &due, &remaining); err != nil {
				return err
			}
			if remaining <= 0 {
				continue
			}
			days := daysBetween(due, asOf)
			if currency == "" {
				currency = "USD"
			}
			lvl := 0
			msg := ""
			for _, l := range levels {
				if days >= l.MinDays {
					lvl, msg = l.Level, l.Message
				}
			}
			row := map[string]any{
				"invoice_id": id, "number": number, "customer_name": customer, "currency": currency,
				"email": email, "due_date": due, "remaining_cents": remaining,
				"days_overdue": days, "dunning_level": lvl,
			}
			if lvl == 0 {
				row["status"] = "skipped"
				row["reason"] = "no dunning level applies yet"
				out.Skipped++
				out.Rows = append(out.Rows, row)
				continue
			}
			if email == "" {
				row["status"] = "skipped"
				row["reason"] = "no email address on the customer"
				out.Skipped++
				out.Rows = append(out.Rows, row)
				continue
			}
			if dryRun {
				row["status"] = "would_send"
				out.Queued++
				out.Rows = append(out.Rows, row)
				continue
			}
			body := msg
			if strings.TrimSpace(body) == "" {
				body = "Our records show this invoice is still open. Please pay it, or tell us about a problem."
			}
			minor := refdata.CurrencyMinorUnits(currency)
			body = fmt.Sprintf("%s\n\nInvoice: %s\nDue date: %s\nStill open: %s %."+strconv.Itoa(minor)+"f\n\nIf you have already paid, ignore this message.",
				body, number, due, currency, float64(remaining)/math.Pow(10, float64(minor)))
			if err := outbox.Enqueue(ctx, tx, tid, "email", map[string]any{
				"to": email, "subject": "Reminder: invoice " + number + " is overdue", "body": body,
			}, fmt.Sprintf("dunning:%s:%d:%s", id, lvl, asOf)); err != nil {
				return err
			}
			row["status"] = "queued"
			out.Queued++
			out.Rows = append(out.Rows, row)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		if dryRun || out.Queued == 0 {
			return nil
		}
		return audit.Write(ctx, tx, tid, "dunning.run", "invoice", "", nil, map[string]any{
			"as_of": asOf, "queued": out.Queued, "skipped": out.Skipped,
		})
	})
	return out, err
}

// DunningReport lists overdue receivables with their dunning level.
func (s *Service) DunningReport(ctx context.Context, asOf string) ([]map[string]any, error) {
	tid := httpx.TenantID(ctx)
	if asOf == "" {
		asOf = todayStr()
	}
	var levels []DunningInput
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `select level, min_days_overdue from dunning_levels where tenant_id=$1 order by min_days_overdue`, tid)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var l DunningInput
			if err := rows.Scan(&l.Level, &l.MinDays); err != nil {
				return err
			}
			levels = append(levels, l)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	var out []map[string]any
	err = s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select i.id, i.number, i.customer_name, i.due_date::text,
			  coalesce((select sum(il.quantity*il.unit_cents)::bigint + sum(il.tax_cents) from invoice_lines il where il.invoice_id=i.id and il.tenant_id=$1),0)
			  - coalesce((select sum(amount_cents) from payments p where p.invoice_id=i.id and p.kind in ('invoice_payment','write_off') and p.tenant_id=$1),0)
			  - coalesce((select sum(cl.quantity*cl.unit_cents)::bigint + sum(cl.tax_cents) from credit_note_lines cl join credit_notes cn on cn.id=cl.credit_note_id where cn.invoice_id=i.id and cn.status='issued'),0)
			from invoices i where i.tenant_id=$1 and i.status in ('sent','partial','overdue') and i.due_date < $2::date
			  and i.held_at is null
			order by i.due_date`, tid, asOf)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, num, cust, due string
			var rem int64
			if err := rows.Scan(&id, &num, &cust, &due, &rem); err != nil {
				return err
			}
			if rem <= 0 {
				continue
			}
			days := daysBetween(due, asOf)
			level := 0
			for _, l := range levels {
				if days >= l.MinDays {
					level = l.Level
				}
			}
			out = append(out, map[string]any{"invoice_id": id, "number": num, "customer_name": cust, "due_date": due, "remaining_cents": rem, "days_overdue": days, "dunning_level": level})
		}
		return rows.Err()
	})
	if out == nil {
		out = []map[string]any{}
	}
	return out, err
}

func daysBetween(from, to string) int {
	a, err1 := time.Parse("2006-01-02", from)
	b, err2 := time.Parse("2006-01-02", to)
	if err1 != nil || err2 != nil {
		return 0
	}
	return int(b.Sub(a).Hours() / 24)
}

// ---------- Bank deep ----------

type BankAccountInput struct {
	Code         string `json:"code"`
	Name         string `json:"name"`
	EntityCode   string `json:"entity_code"`
	Currency     string `json:"currency"`
	AccountCode  string `json:"account_code"`
	OpeningCents int64  `json:"opening_cents"`
}

func (s *Service) CreateBankAccount(ctx context.Context, in BankAccountInput) (string, error) {
	if in.Code == "" {
		return "", httpx.BadRequest("code required")
	}
	tid := httpx.TenantID(ctx)
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		if in.Currency == "" {
			in.Currency = orgCurrency(ctx, tx)
		}
		cur, cerr := refdata.CheckCurrency(in.Currency, false)
		if cerr != nil {
			return httpx.BadRequest(cerr.Error())
		}
		in.Currency = cur
		qerr := tx.QueryRow(ctx, `
			insert into bank_accounts (tenant_id, code, name, entity_code, currency, account_code, opening_cents)
			values ($1,$2,$3,$4,$5,nullif($6,''),$7)
			on conflict (tenant_id, code) do update set name=excluded.name, entity_code=excluded.entity_code,
			  currency=excluded.currency, account_code=excluded.account_code, opening_cents=excluded.opening_cents, active=true
			returning id`, tid, in.Code, in.Name, in.EntityCode, in.Currency, in.AccountCode, in.OpeningCents).Scan(&id)
		if qerr != nil {
			return qerr
		}
		return audit.Write(ctx, tx, tid, "bank_account.create", "bank_account", id, nil, map[string]any{"code": in.Code})
	})
	return id, err
}

func (s *Service) ListBankAccounts(ctx context.Context) ([]map[string]any, error) {
	tid := httpx.TenantID(ctx)
	var out []map[string]any
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, code, name, entity_code, currency, coalesce(account_code,''), opening_cents
			from bank_accounts where tenant_id=$1 order by code`, tid)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, code, name, ent, cur, acct string
			var open int64
			if err := rows.Scan(&id, &code, &name, &ent, &cur, &acct, &open); err != nil {
				return err
			}
			out = append(out, map[string]any{"id": id, "code": code, "name": name, "entity_code": ent, "currency": cur, "account_code": acct, "opening_cents": open})
		}
		return rows.Err()
	})
	if out == nil {
		out = []map[string]any{}
	}
	return out, err
}

type BankRuleInput struct {
	Code         string `json:"code"`
	ContainsText string `json:"contains_text"`
	AccountCode  string `json:"account_code"`
}

func (s *Service) CreateBankRule(ctx context.Context, in BankRuleInput) (string, error) {
	if in.Code == "" {
		return "", httpx.BadRequest("code required")
	}
	tid := httpx.TenantID(ctx)
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into bank_import_rules (tenant_id, code, contains_text, account_code)
			values ($1,$2,$3,nullif($4,''))
			on conflict (tenant_id, code) do update set contains_text=excluded.contains_text, account_code=excluded.account_code, active=true
			returning id`, tid, in.Code, in.ContainsText, in.AccountCode).Scan(&id)
		if qerr != nil {
			return qerr
		}
		return audit.Write(ctx, tx, tid, "bank_rule.create", "bank_import_rule", id, nil, map[string]any{"code": in.Code})
	})
	return id, err
}

// ImportBankLines imports statement lines into a reconciliation, applies
// import rules (memo contains -> suggested account), and auto-matches by
// exact amount through the existing matcher. Returns counts.
func (s *Service) ImportBankLines(ctx context.Context, bankAccountID, stmtDate string, stmtBalance int64, lines []BankLineInput) (string, map[string]any, error) {
	tid := httpx.TenantID(ctx)
	// Resolve bank account code.
	var bankCode string
	var acctID string
	if bankAccountID != "" {
		err := s.tenant(ctx, func(tx pgx.Tx) error {
			var code, acct string
			qerr := tx.QueryRow(ctx, `select code, coalesce(account_code,'') from bank_accounts where id=$1 and tenant_id=$2`, bankAccountID, tid).Scan(&code, &acct)
			if qerr != nil {
				return httpx.NotFound("bank account not found")
			}
			bankCode = code
			acctID = acct
			return nil
		})
		if err != nil {
			return "", nil, err
		}
	}
	if bankCode == "" {
		bankCode = "1010"
	}
	_ = acctID
	if stmtDate == "" {
		stmtDate = todayStr()
	}
	recID, err := s.CreateReconciliation(ctx, bankCode, stmtDate, stmtBalance, lines)
	if err != nil {
		return "", nil, err
	}
	// Apply rules + link bank account.
	type rule struct{ code, contains, acct string }
	var rules []rule
	_ = s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `select code, contains_text, coalesce(account_code,'') from bank_import_rules where tenant_id=$1 and active`, tid)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var r rule
			if err := rows.Scan(&r.code, &r.contains, &r.acct); err != nil {
				return err
			}
			rules = append(rules, r)
		}
		return rows.Err()
	})
	// Get the created line ids in order.
	type bl struct {
		id, text string
		amt      int64
	}
	var bls []bl
	_ = s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `select id, description, amount_cents from bank_lines where reconciliation_id=$1 and tenant_id=$2 order by txn_date, id`, recID, tid)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var b bl
			if err := rows.Scan(&b.id, &b.text, &b.amt); err != nil {
				return err
			}
			bls = append(bls, b)
		}
		return rows.Err()
	})
	matched, ruled := 0, 0
	for _, b := range bls {
		// Rule suggestion.
		suggCode, suggAcct := "", ""
		for _, r := range rules {
			if r.contains != "" && strings.Contains(strings.ToLower(b.text), strings.ToLower(r.contains)) {
				suggCode, suggAcct = r.code, r.acct
				break
			}
		}
		_ = s.tenant(ctx, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `update bank_lines set bank_account_id=nullif($2,'')::uuid, matched_rule_code=$3, suggested_account_code=$4 where id=$1 and tenant_id=$5`,
				b.id, bankAccountID, suggCode, suggAcct, tid)
			return err
		})
		if suggCode != "" {
			ruled++
		}
		if err := s.MatchBankLine(ctx, recID, b.id, ""); err == nil {
			matched++
		}
	}
	return recID, map[string]any{"imported": len(lines), "matched": matched, "ruled": ruled, "unmatched": len(lines) - matched}, nil
}

// UnmatchedQueue lists bank_lines without a match across reconciliations.
func (s *Service) UnmatchedQueue(ctx context.Context) ([]map[string]any, error) {
	tid := httpx.TenantID(ctx)
	var out []map[string]any
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select bl.id, bl.reconciliation_id, bl.txn_date::text, bl.description, bl.amount_cents,
			  bl.matched_rule_code, bl.suggested_account_code
			from bank_lines bl where bl.tenant_id=$1 and not bl.matched
			order by bl.txn_date, bl.id`, tid)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, rec, date, desc, rule, sugg string
			var amt int64
			if err := rows.Scan(&id, &rec, &date, &desc, &amt, &rule, &sugg); err != nil {
				return err
			}
			out = append(out, map[string]any{"id": id, "reconciliation_id": rec, "txn_date": date, "description": desc, "amount_cents": amt, "matched_rule_code": rule, "suggested_account_code": sugg})
		}
		return rows.Err()
	})
	if out == nil {
		out = []map[string]any{}
	}
	return out, err
}

// ---------- FX revaluation ----------

type FXRevalInput struct {
	EventDate          string `json:"event_date"`
	BaseCurrency       string `json:"base_currency"`
	FunctionalCurrency string `json:"functional_currency"`
	AccountCode        string `json:"account_code"`
	ForeignAmountCents int64  `json:"foreign_amount_cents"`
	OldRateMicros      int64  `json:"old_rate_micros"`
	NewRateMicros      int64  `json:"new_rate_micros"`
	FXGainAccount      string `json:"fx_gain_account_code"`
	FXLossAccount      string `json:"fx_loss_account_code"`
}

func convMicros(amount, rate int64) int64 {
	if rate <= 0 {
		return 0
	}
	// Half-up integer conversion to match oracle: (a*r + 500000)/1000000 for positive.
	if amount >= 0 {
		return (amount*rate + 500000) / 1000000
	}
	return -(((-amount)*rate + 500000) / 1000000)
}

func (s *Service) FXRevalue(ctx context.Context, in FXRevalInput) (map[string]any, error) {
	if in.AccountCode == "" || in.OldRateMicros <= 0 || in.NewRateMicros <= 0 {
		return nil, httpx.BadRequest("account_code, old_rate_micros and new_rate_micros required")
	}
	if in.EventDate == "" {
		in.EventDate = todayStr()
	}
	tid := httpx.TenantID(ctx)
	oldBase := convMicros(in.ForeignAmountCents, in.OldRateMicros)
	newBase := convMicros(in.ForeignAmountCents, in.NewRateMicros)
	gain := newBase - oldBase
	// Insert event first (unique per event/account/amount) for idempotency.
	var eventID string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		if in.BaseCurrency == "" {
			in.BaseCurrency = orgCurrency(ctx, tx)
		}
		if in.FunctionalCurrency == "" {
			in.FunctionalCurrency = in.BaseCurrency
		}
		base, cerr := refdata.CheckCurrency(in.BaseCurrency, false)
		if cerr != nil {
			return httpx.BadRequest(cerr.Error())
		}
		funcCur, cerr := refdata.CheckCurrency(in.FunctionalCurrency, false)
		if cerr != nil {
			return httpx.BadRequest(cerr.Error())
		}
		in.BaseCurrency, in.FunctionalCurrency = base, funcCur
		qerr := tx.QueryRow(ctx, `
			insert into fx_revaluation_events (tenant_id, event_date, base_currency, account_code, foreign_amount_cents, functional_currency, old_rate_micros, new_rate_micros, old_base_cents, new_base_cents, gain_cents)
			values ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
			on conflict (tenant_id, event_date, account_code, base_currency, foreign_amount_cents) do nothing
			returning id`, tid, in.EventDate, in.BaseCurrency, in.AccountCode, in.ForeignAmountCents, in.FunctionalCurrency, in.OldRateMicros, in.NewRateMicros, oldBase, newBase, gain).Scan(&eventID)
		if qerr != nil {
			if qerr.Error() == "no rows in result set" {
				return httpx.Conflict("revaluation already posted for this event")
			}
			return qerr
		}
		return audit.Write(ctx, tx, tid, "fx.revalue", "fx_revaluation", eventID, nil, map[string]any{"gain_cents": gain, "account_code": in.AccountCode})
	})
	if err != nil {
		return nil, err
	}
	if gain == 0 {
		return map[string]any{"id": eventID, "gain_cents": gain, "journal_id": ""}, nil
	}
	m := s.mapping(ctx)
	gainAcct := in.FXGainAccount
	if gainAcct == "" {
		gainAcct = ac(m, "fx_gain", "4090")
	}
	lossAcct := in.FXLossAccount
	if lossAcct == "" {
		lossAcct = ac(m, "fx_loss", "5050")
	}
	var jlines []JournalLineInput
	if gain > 0 {
		jlines = []JournalLineInput{
			{AccountCode: in.AccountCode, DebitCents: gain},
			{AccountCode: gainAcct, CreditCents: gain},
		}
	} else {
		amt := -gain
		jlines = []JournalLineInput{
			{AccountCode: lossAcct, DebitCents: amt},
			{AccountCode: in.AccountCode, CreditCents: amt},
		}
	}
	jid, _, err := s.PostJournal(ctx, in.EventDate, "FX revaluation "+in.AccountCode, "fx_revaluation", eventID, "fxreval:"+eventID, jlines)
	if err != nil {
		return nil, err
	}
	_ = s.tenant(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `update fx_revaluation_events set journal_id=$2 where id=$1 and tenant_id=$3`, eventID, jid, tid)
		return err
	})
	return map[string]any{"id": eventID, "gain_cents": gain, "old_base_cents": oldBase, "new_base_cents": newBase, "journal_id": jid}, nil
}

// ---------- Fixed assets deep ----------

func (s *Service) DisposeAsset(ctx context.Context, assetID, date string, proceeds int64, cashAccount string) (map[string]any, error) {
	tid := httpx.TenantID(ctx)
	if date == "" {
		date = todayStr()
	}
	var cost, accum int64
	var assetAcct, accumAcct, status string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			select asset_account_code, accum_account_code, cost_cents, status,
			  coalesce((select sum(amount_cents) from depreciation_entries de where de.asset_id=fa.id),0)
			from fixed_assets fa where id=$1 and tenant_id=$2`, assetID, tid).Scan(&assetAcct, &accumAcct, &cost, &status, &accum)
		if qerr != nil {
			return httpx.NotFound("asset not found")
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if status != "active" {
		return nil, httpx.Conflict("asset is not active")
	}
	book := cost - accum
	gain := proceeds - book
	m := s.mapping(ctx)
	cash := cashAccount
	if cash == "" {
		cash = ac(m, "cash", "1010")
	}
	gainAcct := ac(m, "disposal_gain", "4070")
	lossAcct := ac(m, "disposal_loss", "5048")
	jlines := []JournalLineInput{}
	if proceeds > 0 {
		jlines = append(jlines, JournalLineInput{AccountCode: cash, DebitCents: proceeds})
	}
	if accum > 0 {
		jlines = append(jlines, JournalLineInput{AccountCode: accumAcct, DebitCents: accum})
	}
	if gain >= 0 {
		jlines = append(jlines, JournalLineInput{AccountCode: assetAcct, CreditCents: cost})
		if gain > 0 {
			jlines = append(jlines, JournalLineInput{AccountCode: gainAcct, CreditCents: gain})
		}
	} else {
		jlines = append(jlines, JournalLineInput{AccountCode: lossAcct, DebitCents: -gain})
		jlines = append(jlines, JournalLineInput{AccountCode: assetAcct, CreditCents: cost})
	}
	// Edge: proceeds 0 and gain negative: lines are accum Dr, loss Dr, asset Cr. Balanced.
	jid, num, err := s.PostJournal(ctx, date, "Asset disposal "+assetID, "asset_disposal", assetID, "dispose:"+assetID, jlines)
	if err != nil {
		return nil, err
	}
	err = s.tenant(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `update fixed_assets set status='disposed', disposed_date=$2, disposal_proceeds_cents=$3, disposal_gain_cents=$4, disposal_journal_id=$5 where id=$1 and tenant_id=$6`, assetID, date, proceeds, gain, jid, tid); err != nil {
			return err
		}
		return audit.Write(ctx, tx, tid, "asset.dispose", "fixed_asset", assetID, nil, map[string]any{"proceeds_cents": proceeds, "gain_cents": gain, "book_cents": book})
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"id": assetID, "proceeds_cents": proceeds, "gain_cents": gain, "book_value_cents": book, "journal_id": jid, "number": num}, nil
}

type ComponentInput struct {
	AssetID      string `json:"asset_id"`
	Name         string `json:"name"`
	CostCents    int64  `json:"cost_cents"`
	SalvageCents int64  `json:"salvage_cents"`
	LifeMonths   int    `json:"useful_life_months"`
	Acquired     string `json:"acquired_date"`
}

func (s *Service) CreateComponent(ctx context.Context, in ComponentInput) (string, error) {
	if in.AssetID == "" || in.LifeMonths <= 0 {
		return "", httpx.BadRequest("asset_id and useful_life_months required")
	}
	if in.Acquired == "" {
		in.Acquired = todayStr()
	}
	tid := httpx.TenantID(ctx)
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into asset_components (tenant_id, asset_id, name, cost_cents, salvage_cents, useful_life_months, acquired_date)
			values ($1,$2,$3,$4,$5,$6,$7) returning id`, tid, in.AssetID, in.Name, in.CostCents, in.SalvageCents, in.LifeMonths, in.Acquired).Scan(&id)
		if qerr != nil {
			return qerr
		}
		return audit.Write(ctx, tx, tid, "asset_component.create", "asset_component", id, nil, map[string]any{"asset_id": in.AssetID})
	})
	return id, err
}

func (s *Service) AssetRegister(ctx context.Context) ([]map[string]any, error) {
	tid := httpx.TenantID(ctx)
	var out []map[string]any
	var totalCost, totalAccum, totalNBV int64
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select fa.id, fa.name, fa.cost_cents, fa.salvage_cents, fa.acquired_date::text, fa.useful_life_months, fa.status,
			  coalesce((select sum(amount_cents) from depreciation_entries de where de.asset_id=fa.id),0),
			  coalesce(fa.disposal_proceeds_cents,0), coalesce(fa.disposal_gain_cents,0),
			  coalesce((select sum(ac.cost_cents) from asset_components ac where ac.asset_id=fa.id and ac.status='active'),0)
			from fixed_assets fa where fa.tenant_id=$1 order by fa.acquired_date, fa.name`, tid)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, name, acq, status string
			var cost, salv, accum, proceeds, gain, compCost int64
			var life int
			if err := rows.Scan(&id, &name, &cost, &salv, &acq, &life, &status, &accum, &proceeds, &gain, &compCost); err != nil {
				return err
			}
			nbv := cost - accum
			out = append(out, map[string]any{
				"id": id, "name": name, "cost_cents": cost, "salvage_cents": salv,
				"acquired_date": acq, "useful_life_months": life, "status": status,
				"accumulated_cents": accum, "book_value_cents": nbv,
				"disposal_proceeds_cents": proceeds, "disposal_gain_cents": gain,
				"components_cost_cents": compCost,
			})
			// Register totals include active assets only; disposed leave NBV at 0 via journal.
			if status == "active" {
				totalCost += cost
				totalAccum += accum
				totalNBV += nbv
			}
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	if out == nil {
		out = []map[string]any{}
	}
	out = append(out, map[string]any{"__totals__": true, "total_cost_cents": totalCost, "total_accumulated_cents": totalAccum, "total_nbv_cents": totalNBV, "count": len(out)})
	return out, nil
}

// ---------- Fiscal calendars + year-end close ----------

type CalendarInput struct {
	EntityCode string `json:"entity_code"`
	Name       string `json:"name"`
	StartMonth int    `json:"year_start_month"`
	StartDay   int    `json:"year_start_day"`
}

func (s *Service) CreateCalendar(ctx context.Context, in CalendarInput) (string, error) {
	if in.Name == "" {
		return "", httpx.BadRequest("name required")
	}
	if in.StartMonth < 1 || in.StartMonth > 12 {
		in.StartMonth = 1
	}
	if in.StartDay < 1 || in.StartDay > 28 {
		in.StartDay = 1
	}
	tid := httpx.TenantID(ctx)
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into fiscal_calendars (tenant_id, entity_code, name, year_start_month, year_start_day)
			values ($1,$2,$3,$4,$5)
			on conflict (tenant_id, entity_code, name) do update set year_start_month=excluded.year_start_month, year_start_day=excluded.year_start_day
			returning id`, tid, in.EntityCode, in.Name, in.StartMonth, in.StartDay).Scan(&id)
		if qerr != nil {
			return qerr
		}
		return audit.Write(ctx, tx, tid, "fiscal_calendar.create", "fiscal_calendar", id, nil, map[string]any{"name": in.Name})
	})
	return id, err
}

// GenerateFiscalPeriods creates monthly periods for a fiscal year starting
// at (year, month, day) per the calendar. Returns labels created.
func (s *Service) GenerateFiscalPeriods(ctx context.Context, calendarID string, fiscalYear int) ([]map[string]any, error) {
	tid := httpx.TenantID(ctx)
	var startMonth, startDay int
	var entityCode string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `select coalesce(entity_code,''), year_start_month, year_start_day from fiscal_calendars where id=$1 and tenant_id=$2`, calendarID, tid).Scan(&entityCode, &startMonth, &startDay)
		if qerr != nil {
			return httpx.NotFound("calendar not found")
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	start := time.Date(fiscalYear, time.Month(startMonth), startDay, 0, 0, 0, 0, time.UTC)
	var out []map[string]any
	err = s.tenant(ctx, func(tx pgx.Tx) error {
		for i := 0; i < 12; i++ {
			ps := start.AddDate(0, i, 0)
			pe := ps.AddDate(0, 1, -1)
			label := fmt.Sprintf("%d-%02d", ps.Year(), int(ps.Month()))
			// Period 12 is the year-end period.
			isYE := i == 11
			if _, err := tx.Exec(ctx, `
				insert into fiscal_periods (tenant_id, calendar_id, entity_code, label, period_number, is_year_end, start_date, end_date)
				values ($1,$2,$3,$4,$5,$6,$7,$8)
				on conflict (tenant_id, calendar_id, label) do nothing`,
				tid, calendarID, entityCode, label, i+1, isYE, ps.Format("2006-01-02"), pe.Format("2006-01-02")); err != nil {
				return err
			}
			// Mirror into periods (entity scoped) for the journal lock.
			if _, err := tx.Exec(ctx, `
				insert into periods (tenant_id, label, start_date, end_date, entity_code, calendar_id)
				values ($1,$2,$3,$4,$5,$6)
				on conflict (tenant_id, label) do nothing`,
				tid, label, ps.Format("2006-01-02"), pe.Format("2006-01-02"), entityCode, calendarID); err != nil {
				// periods unique is (tenant_id,label); day-crossing years can
				// collide on label if two calendars overlap. Ignore.
				_ = err
			}
			out = append(out, map[string]any{"label": label, "period_number": i + 1, "is_year_end": isYE, "start_date": ps.Format("2006-01-02"), "end_date": pe.Format("2006-01-02")})
		}
		return audit.Write(ctx, tx, tid, "fiscal_periods.generate", "fiscal_calendar", calendarID, nil, map[string]any{"fiscal_year": fiscalYear})
	})
	return out, err
}

// YearEndClose posts the closing journal: revenue/expense balances to
// retained earnings, on the fiscal year-end date, then locks the year-end
// period. Idempotent per fiscal year label.
func (s *Service) YearEndClose(ctx context.Context, calendarID, fiscalYearLabel, closeDate string, retainedAccount, gainAccount string) (map[string]any, error) {
	tid := httpx.TenantID(ctx)
	if closeDate == "" {
		closeDate = todayStr()
	}
	// Gather income/expense balances up to closeDate.
	type bal struct {
		code, typ string
		debit     int64
		credit    int64
	}
	var bals []bal
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select a.code, a.type, coalesce(sum(jl.debit_cents),0), coalesce(sum(jl.credit_cents),0)
			from accounts a
			left join journal_lines jl on jl.account_id=a.id and jl.tenant_id=a.tenant_id
			  and jl.journal_id in (select id from journals where tenant_id=a.tenant_id and status in ('posted','reversed') and journal_date <= $2::date)
			where a.tenant_id=$1 and a.type in ('income','expense')
			group by a.code, a.type order by a.code`, tid, closeDate)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var b bal
			if err := rows.Scan(&b.code, &b.typ, &b.debit, &b.credit); err != nil {
				return err
			}
			bals = append(bals, b)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	m := s.mapping(ctx)
	retained := retainedAccount
	if retained == "" {
		retained = ac(m, "retained_earnings", "3010")
	}
	jlines := []JournalLineInput{}
	var netPL int64 // credit-positive profit
	for _, b := range bals {
		if b.typ == "income" {
			amt := b.credit - b.debit
			netPL += amt
			if amt > 0 {
				jlines = append(jlines, JournalLineInput{AccountCode: b.code, DebitCents: amt})
			} else if amt < 0 {
				jlines = append(jlines, JournalLineInput{AccountCode: b.code, CreditCents: -amt})
			}
		} else {
			amt := b.debit - b.credit
			netPL -= amt
			if amt > 0 {
				jlines = append(jlines, JournalLineInput{AccountCode: b.code, CreditCents: amt})
			} else if amt < 0 {
				jlines = append(jlines, JournalLineInput{AccountCode: b.code, DebitCents: -amt})
			}
		}
	}
	idem := "yearend:" + calendarID + ":" + fiscalYearLabel
	if netPL > 0 {
		jlines = append(jlines, JournalLineInput{AccountCode: retained, CreditCents: netPL})
	} else if netPL < 0 {
		jlines = append(jlines, JournalLineInput{AccountCode: retained, DebitCents: -netPL})
	}
	// Zero P&L with no lines: still record via same retained offset if nonzero.
	if len(jlines) < 2 {
		return map[string]any{"status": "nothing_to_close", "net_cents": netPL}, nil
	}
	jid, num, err := s.PostJournal(ctx, closeDate, "Year-end close "+fiscalYearLabel, "year_end_close", calendarID, idem, jlines)
	if err != nil {
		return nil, err
	}
	// Lock the year-end fiscal period.
	_ = s.tenant(ctx, func(tx pgx.Tx) error {
		_, _ = tx.Exec(ctx, `update fiscal_periods set status='locked' where tenant_id=$1 and calendar_id=$2 and end_date <= $3::date`, tid, calendarID, closeDate)
		_, err := tx.Exec(ctx, `update periods set status='locked' where tenant_id=$1 and calendar_id=$2 and end_date <= $3::date`, tid, calendarID, closeDate)
		return err
	})
	_ = s.tenant(ctx, func(tx pgx.Tx) error {
		return audit.Write(ctx, tx, tid, "period.year_end_close", "fiscal_calendar", calendarID, nil, map[string]any{"label": fiscalYearLabel, "net_cents": netPL, "journal": num})
	})
	return map[string]any{"id": jid, "number": num, "net_cents": netPL, "lines": len(jlines), "status": "closed"}, nil
}

// ---------- Consolidation with FX translation ----------

type ConsolRow struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	Type        string `json:"type"`
	DebitCents  int64  `json:"debit_cents"`
	CreditCents int64  `json:"credit_cents"`
	Balance     int64  `json:"balance_cents"`
}

// ConsolidatedTB translates each entity's TB into a base currency at the
// rate on asOf, then sums. CTA is the plug so debits equal credits.
func (s *Service) ConsolidatedTB(ctx context.Context, asOf, baseCurrency string, entityCurrencies map[string]string) ([]ConsolRow, int64, int64, int64, error) {
	tid := httpx.TenantID(ctx)
	if asOf == "" {
		asOf = todayStr()
	}
	if baseCurrency == "" {
		_ = s.tenant(ctx, func(tx pgx.Tx) error {
			baseCurrency = orgCurrency(ctx, tx)
			return nil
		})
	}
	// Entity currency per entity_code from request or legal_entities.
	currencyOf := func(ent string) string {
		if c, ok := entityCurrencies[ent]; ok && c != "" {
			return c
		}
		return ""
	}
	var rows []ConsolRow
	var td, tc int64
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		// Gather per-account per-entity balances.
		q, err := tx.Query(ctx, `
			select a.code, a.name, a.type, jl.entity_code,
			  coalesce(sum(jl.debit_cents),0), coalesce(sum(jl.credit_cents),0)
			from accounts a
			join journal_lines jl on jl.account_id=a.id and jl.tenant_id=a.tenant_id
			join journals j on j.id=jl.journal_id
			where a.tenant_id=$1 and j.tenant_id=$1 and j.status in ('posted','reversed') and j.journal_date <= $2::date
			group by a.code, a.name, a.type, jl.entity_code
			order by a.code, jl.entity_code`, tid, asOf)
		if err != nil {
			return err
		}
		defer q.Close()
		type agg struct {
			name, typ string
			d, c      int64
		}
		byCode := map[string]*agg{}
		var order []string
		for q.Next() {
			var code, name, typ, ent string
			var d, c int64
			if err := q.Scan(&code, &name, &typ, &ent, &d, &c); err != nil {
				return err
			}
			cur := currencyOf(ent)
			if cur == "" {
				cur = baseCurrency
			}
			if cur != baseCurrency {
				// Fetch rate inside tx (rate_micros, latest <= asOf).
				rate, direct, ok := fetchRate(ctx, tx, tid, cur, baseCurrency, asOf)
				if !ok {
					return httpx.NotFound("no FX rate for entity currency " + cur)
				}
				if direct {
					d = (d*rate + 500000) / 1000000
					c = (c*rate + 500000) / 1000000
				} else {
					if rate != 0 {
						d = (d * 1000000) / rate
						c = (c * 1000000) / rate
					}
				}
			}
			a, ok := byCode[code]
			if !ok {
				a = &agg{name: name, typ: typ}
				byCode[code] = a
				order = append(order, code)
			}
			a.d += d
			a.c += c
		}
		if err := q.Err(); err != nil {
			return err
		}
		for _, code := range order {
			a := byCode[code]
			rows = append(rows, ConsolRow{Code: code, Name: a.name, Type: a.typ, DebitCents: a.d, CreditCents: a.c, Balance: a.d - a.c})
			td += a.d
			tc += a.c
		}
		return nil
	})
	if err != nil {
		return nil, 0, 0, 0, err
	}
	cta := td - tc // positive means debits exceed credits; CTA credit = cta
	return rows, td, tc, cta, nil
}

func fetchRate(ctx context.Context, tx pgx.Tx, tid, from, to, date string) (int64, bool, bool) {
	var r int64
	qerr := tx.QueryRow(ctx, `
		select rate_micros from fx_rates where tenant_id=$1 and base_currency=$2 and quote_currency=$3 and effective_date <= $4::date
		order by effective_date desc limit 1`, tid, from, to, date).Scan(&r)
	if qerr == nil {
		return r, true, true
	}
	qerr = tx.QueryRow(ctx, `
		select rate_micros from fx_rates where tenant_id=$1 and base_currency=$2 and quote_currency=$3 and effective_date <= $4::date
		order by effective_date desc limit 1`, tid, to, from, date).Scan(&r)
	if qerr == nil {
		return r, false, true
	}
	return 0, false, false
}

// ---------- Reports library + saved filters + attachments ----------

type SavedReportInput struct {
	Name      string          `json:"name"`
	ReportKey string          `json:"report_key"`
	Params    json.RawMessage `json:"params"`
}

func (s *Service) SaveReport(ctx context.Context, in SavedReportInput) (string, error) {
	if in.Name == "" || in.ReportKey == "" {
		return "", httpx.BadRequest("name and report_key required")
	}
	if len(in.Params) == 0 {
		in.Params = json.RawMessage("{}")
	}
	tid := httpx.TenantID(ctx)
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into saved_reports (tenant_id, name, report_key, params, created_by)
			values ($1,$2,$3,$4,nullif($5,'')::uuid)
			on conflict (tenant_id, name) do update set report_key=excluded.report_key, params=excluded.params
			returning id`, tid, in.Name, in.ReportKey, in.Params, httpx.UserID(ctx)).Scan(&id)
		if qerr != nil {
			return qerr
		}
		return audit.Write(ctx, tx, tid, "report.save", "saved_report", id, nil, map[string]any{"name": in.Name, "report_key": in.ReportKey})
	})
	return id, err
}

func (s *Service) ListSavedReports(ctx context.Context) ([]map[string]any, error) {
	tid := httpx.TenantID(ctx)
	var out []map[string]any
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, name, report_key, params::text from saved_reports where tenant_id=$1 order by name`, tid)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, name, key, params string
			if err := rows.Scan(&id, &name, &key, &params); err != nil {
				return err
			}
			var p json.RawMessage
			_ = json.Unmarshal([]byte(params), &p)
			out = append(out, map[string]any{"id": id, "name": name, "report_key": key, "params": p})
		}
		return rows.Err()
	})
	if out == nil {
		out = []map[string]any{}
	}
	return out, err
}

func ReportsLibrary() []map[string]any {
	return []map[string]any{
		{"key": "trial-balance", "name": "Trial Balance", "path": "/v1/reports/trial-balance"},
		{"key": "pl", "name": "Profit and Loss", "path": "/v1/reports/pl"},
		{"key": "balance-sheet", "name": "Balance Sheet", "path": "/v1/reports/balance-sheet"},
		{"key": "cash-flow", "name": "Cash Flow", "path": "/v1/reports/cash-flow"},
		{"key": "aging", "name": "AR/AP Aging", "path": "/v1/reports/aging"},
		{"key": "vat-return", "name": "VAT Return Data", "path": "/v1/reports/vat-return"},
		{"key": "budget-vs-actual", "name": "Budget vs Actual", "path": "/v1/budgets/{id}/vs-actual"},
		{"key": "inventory-valuation", "name": "Inventory Valuation", "path": "/v1/inventory/valuation"},
		{"key": "asset-register", "name": "Asset Register", "path": "/v1/reports/asset-register"},
		{"key": "general-ledger", "name": "General Ledger", "path": "/v1/reports/general-ledger"},
		{"key": "payroll-cost", "name": "Payroll Cost", "path": "/v1/reports/payroll-cost"},
		{"key": "consolidated", "name": "Consolidated Trial Balance", "path": "/v1/reports/consolidated"},
	}
}

type AttachmentInput struct {
	EntityType  string `json:"entity_type"`
	EntityID    string `json:"entity_id"`
	Name        string `json:"name"`
	ContentType string `json:"content_type"`
	DataBase64  string `json:"data_base64"`
}

func (s *Service) AddAttachment(ctx context.Context, in AttachmentInput) (string, error) {
	if in.EntityType == "" || in.EntityID == "" || in.Name == "" {
		return "", httpx.BadRequest("entity_type, entity_id and name required")
	}
	if in.ContentType == "" {
		in.ContentType = "application/octet-stream"
	}
	// Size from base64 length (approx decoded size) without import cycles.
	size := int64(len(in.DataBase64) * 3 / 4)
	tid := httpx.TenantID(ctx)
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into attachments (tenant_id, entity_type, entity_id, name, content_type, size_bytes, data_base64, created_by)
			values ($1,$2,$3,$4,$5,$6,$7,nullif($8,'')::uuid) returning id`,
			tid, in.EntityType, in.EntityID, in.Name, in.ContentType, size, in.DataBase64, httpx.UserID(ctx)).Scan(&id)
		if qerr != nil {
			return qerr
		}
		return audit.Write(ctx, tx, tid, "attachment.create", "attachment", id, nil, map[string]any{"entity_type": in.EntityType, "entity_id": in.EntityID, "name": in.Name})
	})
	return id, err
}

func (s *Service) ListAttachments(ctx context.Context, entityType, entityID string) ([]map[string]any, error) {
	tid := httpx.TenantID(ctx)
	var out []map[string]any
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, entity_type, entity_id, name, content_type, size_bytes, created_at::text
			from attachments where tenant_id=$1 and ($2='' or entity_type=$2) and ($3='' or entity_id=$3)
			order by created_at`, tid, entityType, entityID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, et, eid, name, ct, created string
			var size int64
			if err := rows.Scan(&id, &et, &eid, &name, &ct, &size, &created); err != nil {
				return err
			}
			out = append(out, map[string]any{"id": id, "entity_type": et, "entity_id": eid, "name": name, "content_type": ct, "size_bytes": size, "created_at": created})
		}
		return rows.Err()
	})
	if out == nil {
		out = []map[string]any{}
	}
	return out, err
}

// ---------- Dimension-filtered TB + PL by dimension + forecasts ----------

func (s *Service) TrialBalanceDims(ctx context.Context, asOf, entityCode, ccCode, projectCode, deptCode string) ([]ReportRow, int64, int64, error) {
	tid := httpx.TenantID(ctx)
	if asOf == "" {
		asOf = todayStr()
	}
	var rows []ReportRow
	var td, tc int64
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		q, err := tx.Query(ctx, `
			select a.code, a.name, a.type, coalesce(sum(jl.debit_cents),0), coalesce(sum(jl.credit_cents),0)
			from accounts a
			left join journal_lines jl on jl.account_id=a.id and jl.tenant_id=a.tenant_id
				and jl.journal_id in (select id from journals where tenant_id=a.tenant_id and status in ('posted','reversed') and journal_date <= $2::date)
				and ($3='' or jl.entity_code=$3) and ($4='' or jl.cost_center_code=$4)
				and ($5='' or jl.project_code=$5) and ($6='' or jl.department_code=$6)
			where a.tenant_id=$1
			group by a.code, a.name, a.type order by a.code`, tid, asOf, entityCode, ccCode, projectCode, deptCode)
		if err != nil {
			return err
		}
		defer q.Close()
		for q.Next() {
			var r ReportRow
			if err := q.Scan(&r.Code, &r.Name, &r.Type, &r.Debit, &r.Credit); err != nil {
				return err
			}
			r.Balance = r.Debit - r.Credit
			td += r.Debit
			tc += r.Credit
			rows = append(rows, r)
		}
		return q.Err()
	})
	if rows == nil {
		rows = []ReportRow{}
	}
	return rows, td, tc, err
}

func (s *Service) PLByDimension(ctx context.Context, asOf, entityCode, ccCode, projectCode, deptCode string) (map[string]any, error) {
	rows, _, _, err := s.TrialBalanceDims(ctx, asOf, entityCode, ccCode, projectCode, deptCode)
	if err != nil {
		return nil, err
	}
	var revenue, expense int64
	for _, r := range rows {
		switch r.Type {
		case "income":
			revenue += r.Credit - r.Debit
		case "expense":
			expense += r.Debit - r.Credit
		}
	}
	return map[string]any{"revenue_cents": revenue, "expense_cents": expense, "net_cents": revenue - expense, "rows": rows}, nil
}

// CashflowForecast sums open AR (inflows) and AP (outflows) by due month.
func (s *Service) CashflowForecast(ctx context.Context, from, to string) ([]map[string]any, error) {
	tid := httpx.TenantID(ctx)
	if from == "" {
		from = todayStr()
	}
	if to == "" {
		to = addDays(from, 180)
	}
	byMonth := map[string]map[string]int64{}
	ensure := func(m string) map[string]int64 {
		if byMonth[m] == nil {
			byMonth[m] = map[string]int64{"inflow_cents": 0, "outflow_cents": 0}
		}
		return byMonth[m]
	}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		// AR inflows
		q, err := tx.Query(ctx, `
			select to_char(i.due_date,'YYYY-MM'),
			  coalesce(sum((select coalesce(sum(il.quantity*il.unit_cents)::bigint + sum(il.tax_cents),0) from invoice_lines il where il.invoice_id=i.id)
			    - (select coalesce(sum(amount_cents),0) from payments p where p.invoice_id=i.id and p.kind in ('invoice_payment','write_off'))),0)
			from invoices i where i.tenant_id=$1 and i.status in ('sent','partial','overdue')
			  and i.due_date >= $2::date and i.due_date <= $3::date
			group by 1`, tid, from, to)
		if err != nil {
			return err
		}
		for q.Next() {
			var m string
			var amt int64
			if err := q.Scan(&m, &amt); err != nil {
				q.Close()
				return err
			}
			if amt > 0 {
				ensure(m)["inflow_cents"] += amt
			}
		}
		q.Close()
		if err := q.Err(); err != nil {
			return err
		}
		q2, err := tx.Query(ctx, `
			select to_char(b.due_date,'YYYY-MM'),
			  coalesce(sum((select coalesce(sum(bl.quantity*bl.unit_cents)::bigint + sum(bl.tax_cents),0) from bill_lines bl where bl.bill_id=b.id)
			    - (select coalesce(sum(amount_cents),0) from payments p where p.bill_id=b.id and p.kind='bill_payment')),0)
			from bills b where b.tenant_id=$1 and b.journal_id is not null and b.status in ('approved','partial')
			  and b.due_date >= $2::date and b.due_date <= $3::date
			group by 1`, tid, from, to)
		if err != nil {
			return err
		}
		defer q2.Close()
		for q2.Next() {
			var m string
			var amt int64
			if err := q2.Scan(&m, &amt); err != nil {
				return err
			}
			if amt > 0 {
				ensure(m)["outflow_cents"] += amt
			}
		}
		return q2.Err()
	})
	if err != nil {
		return nil, err
	}
	months := make([]string, 0, len(byMonth))
	for m := range byMonth {
		months = append(months, m)
	}
	sort.Strings(months)
	out := []map[string]any{}
	var running int64
	for _, m := range months {
		v := byMonth[m]
		net := v["inflow_cents"] - v["outflow_cents"]
		running += net
		out = append(out, map[string]any{"month": m, "inflow_cents": v["inflow_cents"], "outflow_cents": v["outflow_cents"], "net_cents": net, "cumulative_cents": running})
	}
	return out, nil
}

// ---------- Intercompany loans ----------

type ICLoanInput struct {
	Code      string `json:"code"`
	Lender    string `json:"lender_entity_code"`
	Borrower  string `json:"borrower_entity_code"`
	Currency  string `json:"currency"`
	Principal int64  `json:"principal_cents"`
	RateBPS   int64  `json:"rate_bps"`
	StartDate string `json:"start_date"`
	DueDate   string `json:"due_date"`
	ICAccount string `json:"account_code"`
}

func (s *Service) CreateICLoan(ctx context.Context, in ICLoanInput) (string, map[string]any, error) {
	if in.Code == "" || in.Principal <= 0 {
		return "", nil, httpx.BadRequest("code and positive principal required")
	}
	if in.StartDate == "" {
		in.StartDate = todayStr()
	}
	tid := httpx.TenantID(ctx)
	if in.Currency == "" {
		_ = s.tenant(ctx, func(tx pgx.Tx) error {
			in.Currency = orgCurrency(ctx, tx)
			return nil
		})
	}
	curCode, cerr := refdata.CheckCurrency(in.Currency, false)
	if cerr != nil {
		return "", nil, httpx.BadRequest(cerr.Error())
	}
	in.Currency = curCode
	m := s.mapping(ctx)
	icAcct := in.ICAccount
	if icAcct == "" {
		icAcct = ac(m, "intercompany", "1150")
	}
	cashAcct := ac(m, "cash", "1010")
	jid, num, err := s.PostJournal(ctx, in.StartDate, "Intercompany loan "+in.Code, "ic_loan", in.Code, "icloan:"+in.Code, []JournalLineInput{
		{AccountCode: icAcct, DebitCents: in.Principal, EntityCode: in.Lender},
		{AccountCode: cashAcct, CreditCents: in.Principal, EntityCode: in.Lender},
	})
	if err != nil {
		return "", nil, err
	}
	var id string
	err = s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into intercompany_loans (tenant_id, code, lender_entity_code, borrower_entity_code, currency, principal_cents, rate_bps, start_date, due_date, status, disbursement_journal_id, created_by)
			values ($1,$2,$3,$4,$5,$6,$7,$8,nullif($9,'')::date,'active',$10,nullif($11,'')::uuid) returning id`,
			tid, in.Code, in.Lender, in.Borrower, in.Currency, in.Principal, in.RateBPS, in.StartDate, in.DueDate, jid, httpx.UserID(ctx)).Scan(&id)
		if qerr != nil {
			return httpx.Conflict("loan code exists or bad dates")
		}
		return audit.Write(ctx, tx, tid, "ic_loan.create", "intercompany_loan", id, nil, map[string]any{"code": in.Code, "principal_cents": in.Principal})
	})
	if err != nil {
		return "", nil, err
	}
	return id, map[string]any{"id": id, "journal_id": jid, "number": num, "principal_cents": in.Principal}, nil
}

// AccrueICInterest posts one period of interest: days since start (or last
// accrual marker) * rate_bps/365. Simple exact integer math, half-up.
func (s *Service) AccrueICInterest(ctx context.Context, loanID, toDate string) (map[string]any, error) {
	tid := httpx.TenantID(ctx)
	if toDate == "" {
		toDate = todayStr()
	}
	var principal, rateBPS int64
	var startDate, lender, borrower, status string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			select principal_cents, rate_bps, start_date::text, lender_entity_code, borrower_entity_code, status
			from intercompany_loans where id=$1 and tenant_id=$2`, loanID, tid).Scan(&principal, &rateBPS, &startDate, &lender, &borrower, &status)
		if qerr != nil {
			return httpx.NotFound("loan not found")
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if status != "active" {
		return nil, httpx.Conflict("loan is not active")
	}
	days := daysBetween(startDate, toDate)
	if days <= 0 || rateBPS <= 0 {
		return map[string]any{"interest_cents": int64(0), "days": days}, nil
	}
	// Round half up: (principal * rate * days) / (10000 * 365).
	interest := (principal*rateBPS*int64(days) + (10000*365)/2) / (10000 * 365)
	m := s.mapping(ctx)
	intAcct := ac(m, "interest_income", "4020")
	icAcct := ac(m, "intercompany", "1150")
	jid, num, err := s.PostJournal(ctx, toDate, "IC loan interest "+loanID, "ic_loan_interest", loanID, fmt.Sprintf("icinterest:%s:%s:%d", loanID, toDate, interest), []JournalLineInput{
		{AccountCode: icAcct, DebitCents: interest, EntityCode: lender},
		{AccountCode: intAcct, CreditCents: interest, EntityCode: lender},
	})
	if err != nil {
		return nil, err
	}
	_ = s.tenant(ctx, func(tx pgx.Tx) error {
		return audit.Write(ctx, tx, tid, "ic_loan.interest", "intercompany_loan", loanID, nil, map[string]any{"interest_cents": interest, "days": days})
	})
	return map[string]any{"interest_cents": interest, "days": days, "journal_id": jid, "number": num}, nil
}

// ---------- Bank change requests ----------

func (s *Service) CreateBankChange(ctx context.Context, employeeID, holder, routingLast4, accountLast4 string) (string, error) {
	if employeeID == "" {
		return "", httpx.BadRequest("employee_id required")
	}
	tid := httpx.TenantID(ctx)
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into bank_change_requests (tenant_id, employee_id, holder, routing_last4, account_last4, status, created_by)
			values ($1,$2,$3,$4,$5,'pending',nullif($6,'')::uuid) returning id`,
			tid, employeeID, holder, routingLast4, accountLast4, httpx.UserID(ctx)).Scan(&id)
		if qerr != nil {
			return qerr
		}
		return audit.Write(ctx, tx, tid, "bank_change.create", "bank_change_request", id, nil, map[string]any{"employee_id": employeeID})
	})
	return id, err
}

func (s *Service) DecideBankChange(ctx context.Context, reqID string, approve bool) error {
	tid := httpx.TenantID(ctx)
	uid := httpx.UserID(ctx)
	var status, empID, holder, routing, acct string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `select status, employee_id::text, holder, routing_last4, account_last4 from bank_change_requests where id=$1 and tenant_id=$2`, reqID, tid).Scan(&status, &empID, &holder, &routing, &acct)
		if qerr != nil {
			return httpx.NotFound("bank change request not found")
		}
		if status != "pending" {
			return httpx.Conflict("request already decided")
		}
		newStatus := "rejected"
		if approve {
			newStatus = "approved"
			tag, err := tx.Exec(ctx, `
				update employee_bank set account_holder=$3, routing_last4=$4, account_last4=$5
				where tenant_id=$1 and employee_id=$2 and is_default and active`, tid, empID, holder, routing, acct)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				if _, err := tx.Exec(ctx, `
					insert into employee_bank (tenant_id, employee_id, account_holder, routing_last4, account_last4, is_default, active)
					values ($1,$2,$3,$4,$5,true,true)`, tid, empID, holder, routing, acct); err != nil {
					return err
				}
			}
		}
		if _, err := tx.Exec(ctx, `update bank_change_requests set status=$2, decided_by=nullif($3,'')::uuid where id=$1 and tenant_id=$4`, reqID, newStatus, uid, tid); err != nil {
			return err
		}
		return audit.Write(ctx, tx, tid, "bank_change.decide", "bank_change_request", reqID, nil, map[string]any{"status": newStatus})
	})
	return err
}

func (s *Service) ListBankChanges(ctx context.Context) ([]map[string]any, error) {
	tid := httpx.TenantID(ctx)
	var out []map[string]any
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, employee_id::text, holder, routing_last4, account_last4, status, created_at::text
			from bank_change_requests where tenant_id=$1 order by created_at desc`, tid)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, emp, holder, routing, acct, status, created string
			if err := rows.Scan(&id, &emp, &holder, &routing, &acct, &status, &created); err != nil {
				return err
			}
			out = append(out, map[string]any{"id": id, "employee_id": emp, "holder": holder, "routing_last4": routing, "account_last4": acct, "status": status, "created_at": created})
		}
		return rows.Err()
	})
	if out == nil {
		out = []map[string]any{}
	}
	return out, err
}

// PeriodLocked reports whether the tenant has a locked fiscal period that
// covers the given date.
func (s *Service) PeriodLocked(ctx context.Context, date string) (bool, error) {
	tid := httpx.TenantID(ctx)
	var locked bool
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select exists(select 1 from fiscal_periods where tenant_id=$1 and status='locked' and $2::date between start_date and end_date)`, tid, date).Scan(&locked)
	})
	return locked, err
}
