package accounting

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/audit"
	"flow/api/internal/httpx"
)

// ---------- Phase 9: deferred revenue (revenue recognition) ----------
// An invoice total is split evenly over N months. The split is
// integer-exact: the last month takes the remainder, so posted
// amounts always sum to the invoice subtotal to the cent.
// Posting a month moves money: Dr deferred revenue, Cr revenue.
// Each (schedule, month) posts at most once (unique index +
// idempotency key on the journal).

type DeferredScheduleInput struct {
	InvoiceID    string `json:"invoice_id"`
	StartDate    string `json:"start_date"` // first month, YYYY-MM-DD (day ignored beyond month)
	Months       int    `json:"months"`
	RevenueCode  string `json:"revenue_code,omitempty"`
	DeferredCode string `json:"deferred_code,omitempty"`
	TotalCents   int64  `json:"total_cents,omitempty"` // 0 = invoice subtotal from stored lines
}

type DeferredScheduleView struct {
	ID           string `json:"id"`
	InvoiceID    string `json:"invoice_id"`
	TotalCents   int64  `json:"total_cents"`
	Months       int    `json:"months"`
	StartDate    string `json:"start_date"`
	PostedMonths int    `json:"posted_months"`
	PostedCents  int64  `json:"posted_cents"`
}

// splitDeferred is pure: n-month split of total, last month takes
// the remainder. Unit-tested without a database.
func splitDeferred(total int64, months int) ([]int64, error) {
	if months < 1 || months > 120 {
		return nil, fmt.Errorf("months must be 1..120")
	}
	if total <= 0 {
		return nil, fmt.Errorf("total must be positive")
	}
	base := total / int64(months)
	out := make([]int64, months)
	var sum int64
	for i := 0; i < months-1; i++ {
		out[i] = base
		sum += base
	}
	out[months-1] = total - sum
	return out, nil
}

func monthOf(date string) (year, month int, err error) {
	t, perr := time.Parse("2006-01-02", strings.TrimSpace(date))
	if perr != nil {
		return 0, 0, fmt.Errorf("start_date must be YYYY-MM-DD")
	}
	return t.Year(), int(t.Month()), nil
}

func monthDate(year, month int) string {
	return fmt.Sprintf("%04d-%02d-01", year, month)
}

// CreateDeferredSchedule stores one schedule for an invoice. The
// invoice must exist in this tenant. Total defaults to the stored
// invoice subtotal (lines only, tax excluded: deferred revenue is
// revenue, tax sits in the tax payable account from invoicing).
func (s *Service) CreateDeferredSchedule(ctx context.Context, in DeferredScheduleInput) (DeferredScheduleView, error) {
	if in.InvoiceID == "" {
		return DeferredScheduleView{}, httpx.BadRequest("invoice_id required")
	}
	if in.Months < 1 || in.Months > 120 {
		return DeferredScheduleView{}, httpx.BadRequest("months must be 1..120")
	}
	year, month, merr := monthOf(in.StartDate)
	if merr != nil {
		return DeferredScheduleView{}, httpx.BadRequest(merr.Error())
	}
	startDate := monthDate(year, month)
	tenantID := httpx.TenantID(ctx)
	m, _ := s.MappingPublic(ctx)
	revCode := codeOr(m, "revenue", "4010")
	if in.RevenueCode != "" {
		revCode = in.RevenueCode
	}
	defCode := codeOr(m, "deferred_revenue", "2090")
	if in.DeferredCode != "" {
		defCode = in.DeferredCode
	}
	var v DeferredScheduleView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		total := in.TotalCents
		if total == 0 {
			qerr := tx.QueryRow(ctx, `
				select coalesce(sum(il.quantity*il.unit_cents),0)::bigint
				from invoices i
				left join invoice_lines il on il.invoice_id=i.id
				where i.tenant_id=$1 and i.id=$2
				group by i.id`, tenantID, in.InvoiceID).Scan(&total)
			if qerr != nil {
				return httpx.NotFound("invoice not found")
			}
		} else {
			var exists bool
			if qerr := tx.QueryRow(ctx, `select exists(select 1 from invoices where tenant_id=$1 and id=$2)`,
				tenantID, in.InvoiceID).Scan(&exists); qerr != nil || !exists {
				return httpx.NotFound("invoice not found")
			}
		}
		if total <= 0 {
			return httpx.BadRequest("invoice has no amount to split")
		}
		if _, serr := splitDeferred(total, in.Months); serr != nil {
			return httpx.BadRequest(serr.Error())
		}
		qerr := tx.QueryRow(ctx, `
			insert into deferred_revenue_schedules
			  (tenant_id, invoice_id, total_cents, months, start_date, revenue_code, deferred_code, created_by)
			values ($1,$2,$3,$4,$5::date,$6,$7,nullif($8,'')::uuid)
			on conflict (tenant_id, invoice_id, start_date) do nothing
			returning id::text`, tenantID, in.InvoiceID, total, in.Months, startDate, revCode, defCode, httpx.UserID(ctx)).
			Scan(&v.ID)
		if qerr != nil {
			// Conflict path: fetch the existing schedule row.
			ferr := tx.QueryRow(ctx, `
				select id::text, total_cents, months, start_date::text
				from deferred_revenue_schedules
				where tenant_id=$1 and invoice_id=$2 and start_date=$3::date`,
				tenantID, in.InvoiceID, startDate).Scan(&v.ID, &v.TotalCents, &v.Months, &v.StartDate)
			if ferr != nil {
				return qerr
			}
			v.InvoiceID = in.InvoiceID
			return nil
		}
		v.InvoiceID, v.TotalCents, v.Months, v.StartDate = in.InvoiceID, total, in.Months, startDate
		return audit.Write(ctx, tx, tenantID, "deferred_revenue.create", "deferred_schedule", v.ID, nil,
			map[string]any{"invoice_id": in.InvoiceID, "months": in.Months, "total_cents": total})
	})
	return v, err
}

// PostDueRevenueRecognition posts every unposted month that is due
// on or before asOf (default today). Journals: Dr deferred, Cr
// revenue, dated the 1st of the month being recognised. Locked
// periods refuse through the normal journal path, per schedule.
func (s *Service) PostDueRevenueRecognition(ctx context.Context, asOf string) (map[string]any, error) {
	if httpx.ActorType(ctx) == "agent" {
		return nil, httpx.Forbidden("the agent cannot approve, post or pay money. A person must do it.")
	}
	tenantID := httpx.TenantID(ctx)
	if asOf == "" {
		asOf = time.Now().UTC().Format("2006-01-02")
	}
	ay, am, merr := monthOf(asOf)
	if merr != nil {
		return nil, httpx.BadRequest(merr.Error())
	}
	type sched struct {
		id, invoiceID, revCode, defCode string
		total                           int64
		months                          int
		startYear, startMonth           int
		startDate                       string
	}
	var schedules []sched
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id::text, invoice_id::text, total_cents, months,
			       extract(year from start_date)::int, extract(month from start_date)::int,
			       start_date::text, revenue_code, deferred_code
			from deferred_revenue_schedules where tenant_id=$1 order by created_at`, tenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var sc sched
			if err := rows.Scan(&sc.id, &sc.invoiceID, &sc.total, &sc.months,
				&sc.startYear, &sc.startMonth, &sc.startDate, &sc.revCode, &sc.defCode); err != nil {
				return err
			}
			schedules = append(schedules, sc)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	posted, postedCents := 0, int64(0)
	skipped := []string{}
	for _, sc := range schedules {
		amounts, serr := splitDeferred(sc.total, sc.months)
		if serr != nil {
			continue
		}
		for i := 0; i < sc.months; i++ {
			y := sc.startYear + (sc.startMonth-1+i)/12
			mo := (sc.startMonth-1+i)%12 + 1
			if y > ay || (y == ay && mo > am) {
				continue // not due yet
			}
			var already bool
			qerr := s.tenant(ctx, func(tx pgx.Tx) error {
				return tx.QueryRow(ctx, `
					select exists(select 1 from deferred_revenue_postings
					where tenant_id=$1 and schedule_id=$2 and period_year=$3 and period_month=$4)`,
					tenantID, sc.id, y, mo).Scan(&already)
			})
			if qerr != nil || already {
				continue
			}
			amt := amounts[i]
			if amt == 0 {
				// Zero month (tiny total): record without a journal.
				_ = s.tenant(ctx, func(tx pgx.Tx) error {
					_, err := tx.Exec(ctx, `
						insert into deferred_revenue_postings (tenant_id, schedule_id, period_year, period_month, amount_cents)
						values ($1,$2,$3,$4,0) on conflict do nothing`, tenantID, sc.id, y, mo)
					return err
				})
				continue
			}
			date := monthDate(y, mo)
			jlines := []JournalLineInput{
				{AccountCode: sc.defCode, DebitCents: amt},
				{AccountCode: sc.revCode, CreditCents: amt},
			}
			idem := fmt.Sprintf("revrec:%s:%04d-%02d", sc.id, y, mo)
			jid, _, jerr := s.PostJournal(ctx, date, "Revenue recognition "+sc.invoiceID, "deferred_revenue", sc.id, idem, jlines)
			if jerr != nil {
				// Locked period or missing account: name it, keep going.
				skipped = append(skipped, fmt.Sprintf("%s %04d-%02d: %s", sc.id, y, mo, jerr.Error()))
				continue
			}
			_ = jid
			rerr := s.tenant(ctx, func(tx pgx.Tx) error {
				_, err := tx.Exec(ctx, `
					insert into deferred_revenue_postings (tenant_id, schedule_id, period_year, period_month, amount_cents, journal_id, posted_at)
					values ($1,$2,$3,$4,$5,nullif($6,'')::uuid,now())
					on conflict do nothing`, tenantID, sc.id, y, mo, amt, jid)
				return err
			})
			if rerr == nil {
				posted++
				postedCents += amt
			}
		}
	}
	return map[string]any{"posted_months": posted, "posted_cents": postedCents, "skipped": skipped}, nil
}

func (s *Service) ListDeferredSchedules(ctx context.Context, invoiceID string) ([]map[string]any, error) {
	tenantID := httpx.TenantID(ctx)
	out := []map[string]any{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select s.id::text, s.invoice_id::text, s.total_cents, s.months, s.start_date::text,
			       (select count(*) from deferred_revenue_postings p where p.schedule_id=s.id and p.posted_at is not null),
			       (select coalesce(sum(amount_cents),0) from deferred_revenue_postings p where p.schedule_id=s.id and p.posted_at is not null)
			from deferred_revenue_schedules s
			where s.tenant_id=$1 and ($2='' or s.invoice_id=$2::uuid)
			order by s.created_at desc limit 100`, tenantID, invoiceID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, inv, start string
			var total, postedCents int64
			var months, postedMonths int
			if err := rows.Scan(&id, &inv, &total, &months, &start, &postedMonths, &postedCents); err != nil {
				return err
			}
			out = append(out, map[string]any{"id": id, "invoice_id": inv, "total_cents": total,
				"months": months, "start_date": start, "posted_months": postedMonths, "posted_cents": postedCents})
		}
		return rows.Err()
	})
	return out, err
}

// ---------- Phase 9: e-invoice preparation ----------
// Builds a canonical JSON payload from the stored invoice and
// lines, hashes it, and marks the invoice. NOTHING is sent to an
// outside office in this build: the payload is returned for the
// company/accountant to submit through the official channel.

type EInvoiceView struct {
	InvoiceID string         `json:"invoice_id"`
	Number    string         `json:"number"`
	Status    string         `json:"status"`
	Format    string         `json:"format"`
	Hash      string         `json:"hash"`
	Payload   map[string]any `json:"payload"`
}

func (s *Service) PrepareEInvoice(ctx context.Context, invoiceID string) (EInvoiceView, error) {
	if httpx.ActorType(ctx) == "agent" {
		return EInvoiceView{}, httpx.BadRequest("the assistant cannot issue e-invoices. A person in your company must do this.")
	}
	tenantID := httpx.TenantID(ctx)
	var number, customer, issue, due, currency, status string
	type line struct {
		Description string `json:"description"`
		Quantity    string `json:"quantity"`
		UnitCents   int64  `json:"unit_cents"`
		TaxCents    int64  `json:"tax_cents"`
		AccountCode string `json:"account_code,omitempty"`
	}
	var lines []line
	var subtotal, taxTotal int64
	header := map[string]any{}
	var headerJSON []byte
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			select number, customer_name, issue_date::text, due_date::text, currency, status
			from invoices where tenant_id=$1 and id=$2`, tenantID, invoiceID).
			Scan(&number, &customer, &issue, &due, &currency, &status)
		if qerr != nil {
			return httpx.NotFound("invoice not found")
		}
		rows, err := tx.Query(ctx, `
			select description, quantity::text, unit_cents, tax_cents, coalesce(account_code,''), coalesce(tax_code_code,'')
			from invoice_lines where tenant_id=$1 and invoice_id=$2 order by id`, tenantID, invoiceID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var l line
			var taxCode string
			if err := rows.Scan(&l.Description, &l.Quantity, &l.UnitCents, &l.TaxCents, &l.AccountCode, &taxCode); err != nil {
				return err
			}
			q := parseDecimal100(l.Quantity)
			subtotal += (l.UnitCents * q) / 100
			taxTotal += l.TaxCents
			lines = append(lines, l)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		rows.Close()
		if len(lines) == 0 {
			return httpx.BadRequest("invoice has no lines")
		}
		if status == "void" {
			return httpx.Conflict("void invoice cannot become an e-invoice")
		}
		payloadLines := make([]any, len(lines))
		for i, l := range lines {
			payloadLines[i] = map[string]any{"description": l.Description, "quantity": l.Quantity,
				"unit_cents": l.UnitCents, "tax_cents": l.TaxCents}
		}
		header = map[string]any{
			"format": "flow-einvoice-v1", "invoice_id": invoiceID, "number": number,
			"customer_name": customer, "issue_date": issue, "due_date": due,
			"currency": currency, "subtotal_cents": subtotal, "tax_cents": taxTotal,
			"total_cents": subtotal + taxTotal, "lines": payloadLines,
		}
		headerJSON, _ = json.Marshal(header)
		h := sha256.Sum256(headerJSON)
		hash := hex.EncodeToString(h[:])
		_, err = tx.Exec(ctx, `
			update invoices set einvoice_status='prepared', einvoice_format='flow-einvoice-v1',
			  einvoice_hash=$3, einvoice_payload=$4::jsonb
			where tenant_id=$1 and id=$2`, tenantID, invoiceID, hash, string(headerJSON))
		if err != nil {
			return err
		}
		header["_hash"] = hash
		return audit.Write(ctx, tx, tenantID, "invoice.einvoice_prepare", "invoice", invoiceID, nil,
			map[string]any{"hash": hash, "total_cents": subtotal + taxTotal})
	})
	if err != nil {
		return EInvoiceView{}, err
	}
	payload := header
	if payload == nil {
		payload = map[string]any{}
	}
	return EInvoiceView{InvoiceID: invoiceID, Number: number, Status: "prepared",
		Format: "flow-einvoice-v1", Hash: fmt.Sprint(payload["_hash"]), Payload: payload}, nil
}
