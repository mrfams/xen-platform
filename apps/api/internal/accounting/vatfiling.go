package accounting

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/audit"
	"flow/api/internal/httpx"
)

// VATTotals sums the per-code VAT rows: output tax, input tax, and the net
// that is paid to the tax office (negative means a refund is due). Pure.
func VATTotals(rows []VATRow) (output, input, net int64) {
	for _, r := range rows {
		output += r.OutputCents
		input += r.InputCents
		net += r.OutputCents - r.InputCents
	}
	return output, input, net
}

// VATFilingView is one VAT return period and its saved numbers.
type VATFilingView struct {
	ID          string   `json:"id"`
	From        string   `json:"from"`
	To          string   `json:"to"`
	Status      string   `json:"status"`
	Rows        []VATRow `json:"rows"`
	OutputCents int64    `json:"output_cents"`
	InputCents  int64    `json:"input_cents"`
	NetCents    int64    `json:"net_cents"`
	Reference   string   `json:"reference,omitempty"`
	Note        string   `json:"note,omitempty"`
	FiledAt     string   `json:"filed_at,omitempty"`
	CreatedAt   string   `json:"created_at"`
}

// CreateDraftVATFiling saves a draft VAT return for a date range. The numbers
// come from VATReturn at that moment. The same range cannot be filed twice.
func (s *Service) CreateDraftVATFiling(ctx context.Context, from, to, note string) (VATFilingView, error) {
	var out VATFilingView
	if httpx.ActorType(ctx) == "agent" {
		return out, httpx.Forbidden("the agent cannot prepare tax filings. A person must do it.")
	}
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return out, err
	}
	from, to = strings.TrimSpace(from), strings.TrimSpace(to)
	if _, err := time.Parse("2006-01-02", from); err != nil {
		return out, httpx.BadRequest("from must be a date like 2026-01-01")
	}
	if _, err := time.Parse("2006-01-02", to); err != nil {
		return out, httpx.BadRequest("to must be a date like 2026-01-31")
	}
	if to < from {
		return out, httpx.BadRequest("to must not be before from")
	}
	rows, err := s.VATReturn(ctx, from, to)
	if err != nil {
		return out, err
	}
	output, input, net := VATTotals(rows)
	raw, err := json.Marshal(rows)
	if err != nil {
		return out, err
	}
	tid := httpx.TenantID(ctx)
	err = s.tenant(ctx, func(tx pgx.Tx) error {
		var dup int
		if err := tx.QueryRow(ctx, `select count(*) from vat_filings where tenant_id=$1 and from_date=$2::date and to_date=$3::date and status='filed'`, tid, from, to).Scan(&dup); err != nil {
			return err
		}
		if dup > 0 {
			return httpx.Conflict("a VAT return is already filed for this range")
		}
		if qerr := tx.QueryRow(ctx, `
			insert into vat_filings (tenant_id, from_date, to_date, rows, output_cents, input_cents, net_cents, note, created_by)
			values ($1,$2::date,$3::date,$4,$5,$6,$7,coalesce(nullif($8,''),''),nullif($9,'')::uuid)
			returning id::text, created_at::text`, tid, from, to, raw, output, input, net, strings.TrimSpace(note), httpx.UserID(ctx)).Scan(&out.ID, &out.CreatedAt); qerr != nil {
			return qerr
		}
		return audit.Write(ctx, tx, tid, "vat_filing.draft", "vat_filing", out.ID, nil, map[string]any{
			"from": from, "to": to, "output_cents": output, "input_cents": input, "net_cents": net,
		})
	})
	if err != nil {
		return out, err
	}
	out.From, out.To, out.Status, out.Rows = from, to, "draft", rows
	out.OutputCents, out.InputCents, out.NetCents, out.Note = output, input, net, strings.TrimSpace(note)
	return out, nil
}

// FileVATFiling marks a draft as filed with the tax office reference. A filed
// return never changes; a correction needs a new filing. Recomputes nothing:
// the saved numbers are what was filed.
func (s *Service) FileVATFiling(ctx context.Context, id, reference string) (VATFilingView, error) {
	var out VATFilingView
	if httpx.ActorType(ctx) == "agent" {
		return out, httpx.Forbidden("the agent cannot file taxes. A person must do it.")
	}
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return out, err
	}
	reference = strings.TrimSpace(reference)
	if reference == "" {
		return out, httpx.BadRequest("a reference (the tax office receipt or filing id) is required")
	}
	if len(reference) > 200 {
		return out, httpx.BadRequest("reference is too long (max 200 characters)")
	}
	tid := httpx.TenantID(ctx)
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var before any
		if err := tx.QueryRow(ctx, `select jsonb_build_object('status', status, 'reference', reference) from vat_filings where id=$1 and tenant_id=$2`, id, tid).Scan(&before); err != nil {
			return httpx.NotFound("VAT filing not found")
		}
		tag, err := tx.Exec(ctx, `
			update vat_filings set status='filed', reference=$3, filed_by=nullif($4,'')::uuid, filed_at=now()
			where id=$1 and tenant_id=$2 and status='draft'`, id, tid, reference, httpx.UserID(ctx))
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.Conflict("VAT filing is already filed")
		}
		return audit.Write(ctx, tx, tid, "vat_filing.file", "vat_filing", id, before, map[string]any{"status": "filed", "reference": reference})
	})
	if err != nil {
		return out, err
	}
	return s.GetVATFiling(ctx, id)
}

// GetVATFiling returns one filing with its saved rows.
func (s *Service) GetVATFiling(ctx context.Context, id string) (VATFilingView, error) {
	var out VATFilingView
	var raw []byte
	tid := httpx.TenantID(ctx)
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			select id::text, from_date::text, to_date::text, status, rows, output_cents, input_cents, net_cents,
			       reference, note, coalesce(filed_at::text,''), created_at::text
			from vat_filings where id=$1 and tenant_id=$2`, id, tid).Scan(
			&out.ID, &out.From, &out.To, &out.Status, &raw, &out.OutputCents, &out.InputCents, &out.NetCents,
			&out.Reference, &out.Note, &out.FiledAt, &out.CreatedAt)
		if qerr != nil {
			return httpx.NotFound("VAT filing not found")
		}
		return nil
	})
	if err != nil {
		return out, err
	}
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &out.Rows)
	}
	if out.Rows == nil {
		out.Rows = []VATRow{}
	}
	return out, nil
}

// ListVATFilings returns every filing for the company, newest period first.
func (s *Service) ListVATFilings(ctx context.Context) ([]VATFilingView, error) {
	out := []VATFilingView{}
	tid := httpx.TenantID(ctx)
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id::text, from_date::text, to_date::text, status, rows, output_cents, input_cents, net_cents,
			       reference, note, coalesce(filed_at::text,''), created_at::text
			from vat_filings where tenant_id=$1 order by to_date desc, created_at desc`, tid)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v VATFilingView
			var raw []byte
			if err := rows.Scan(&v.ID, &v.From, &v.To, &v.Status, &raw, &v.OutputCents, &v.InputCents, &v.NetCents,
				&v.Reference, &v.Note, &v.FiledAt, &v.CreatedAt); err != nil {
				return err
			}
			if len(raw) > 0 {
				_ = json.Unmarshal(raw, &v.Rows)
			}
			if v.Rows == nil {
				v.Rows = []VATRow{}
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

// VATFilingCSV renders one filing as a CSV file for the accountant or the tax
// portal. Amounts are cents, one row per tax code, then a net line.
func VATFilingCSV(v VATFilingView) string {
	var b strings.Builder
	b.WriteString("from,to,status,reference\n")
	b.WriteString(fmt.Sprintf("%s,%s,%s,%s\n", v.From, v.To, v.Status, csvSafe(v.Reference)))
	b.WriteString("\ntax_code,output_tax_cents,input_tax_cents,net_cents\n")
	for _, r := range v.Rows {
		b.WriteString(fmt.Sprintf("%s,%d,%d,%d\n", csvSafe(r.TaxCodeCode), r.OutputCents, r.InputCents, r.NetCents))
	}
	b.WriteString(fmt.Sprintf("net,%d,%d,%d\n", v.OutputCents, v.InputCents, v.NetCents))
	return b.String()
}

func csvSafe(s string) string {
	if strings.ContainsAny(s, ",\"\n\r") {
		return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
	}
	return s
}
