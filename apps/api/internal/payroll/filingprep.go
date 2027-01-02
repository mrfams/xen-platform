package payroll

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/jackc/pgx/v5"

	"xeem/api/internal/audit"
	"xeem/api/internal/httpx"
	"xeem/api/internal/pack"
)

// ---------- Phases 6 + 10 (prep only): filing preparation ----------
// PrepareFiling builds the exact yearly filing data from stored,
// posted pay runs (TaxExport), checks it, hashes it, and stores one
// record per (pack, year). Ready means: pack is published, at least
// one employee has pay, and the export totals tie (gross >= tax and
// net, no negative amounts). The record is the proof copy.
//
// SubmitPreparedFiling NEVER sends anything to an outside office
// in this build. It only records a local submission state with the
// content hash as receipt, and only when the operator has enabled
// XEEM_FILING_ENABLED=true. Live filing stays Phase 10-last work
// after real office formats are confirmed with an accountant.

type FilingPrepView struct {
	ID            string   `json:"id"`
	PackKey       string   `json:"pack_key"`
	Year          int      `json:"tax_year"`
	Status        string   `json:"status"` // prepared|submitted_local|rejected_local
	PackStatus    string   `json:"pack_status"`
	Ready         bool     `json:"ready"`
	Reasons       []string `json:"reasons"`
	EmployeeCount int      `json:"employee_count"`
	GrossCents    int64    `json:"gross_cents"`
	TaxCents      int64    `json:"tax_cents"`
	NetCents      int64    `json:"net_cents"`
	ContentHash   string   `json:"content_hash"`
	Receipt       string   `json:"receipt,omitempty"`
}

// filingReadyReasons is pure: it names every reason a preparation
// is not ready, in plain words. Empty = ready.
func filingReadyReasons(packStatus string, rows []TaxExportRow) []string {
	var out []string
	if packStatus != "published" {
		out = append(out, "country pack is not published yet ("+packStatus+"). An accountant must sign the test numbers first.")
	}
	if len(rows) == 0 {
		out = append(out, "no pay records for this year yet")
	}
	var gross, tax, net int64
	for _, r := range rows {
		gross += r.GrossCents
		tax += r.FederalCents + r.StateCents + r.FICACents
		net += r.NetCents
		if r.GrossCents < 0 || r.NetCents < 0 {
			out = append(out, "a pay record has a negative amount; fix the run before filing")
			break
		}
	}
	if gross > 0 && (tax > gross || net > gross) {
		out = append(out, "totals do not tie: tax or net is more than gross")
	}
	return out
}

func (s *Service) PrepareFiling(ctx context.Context, packKey string, year int) (FilingPrepView, error) {
	if httpx.ActorType(ctx) == "agent" {
		return FilingPrepView{}, httpx.BadRequest("the assistant cannot prepare filings. A person in your company must do this.")
	}
	if year < 2000 || year > 2100 {
		return FilingPrepView{}, httpx.BadRequest("year required")
	}
	pk, err := pack.LoadPack(packKey)
	if err != nil {
		return FilingPrepView{}, httpx.BadRequest("country pack not found: " + packKey)
	}
	rows, err := s.TaxExport(ctx, year)
	if err != nil {
		return FilingPrepView{}, err
	}
	packStatus := pk.Status
	if packStatus == "" {
		packStatus = "draft"
	}
	reasons := filingReadyReasons(packStatus, rows)
	var gross, tax, net int64
	for _, r := range rows {
		gross += r.GrossCents
		tax += r.FederalCents + r.StateCents + r.FICACents
		net += r.NetCents
	}
	// Canonical hash over the exact export rows (order-stable from
	// the SQL ORDER BY). Any later change to totals changes the hash.
	hashInput, _ := json.Marshal(rows)
	contentHash := batchHash(string(hashInput))
	tenantID := httpx.TenantID(ctx)
	reasonsJSON, _ := json.Marshal(reasons)
	var v FilingPrepView
	rerr := s.tenant(ctx, func(tx pgx.Tx) error {
		var id string
		qerr := tx.QueryRow(ctx, `
			insert into filing_preparations
			  (tenant_id, pack_key, tax_year, status, ready, reasons, employee_count,
			   gross_cents, tax_cents, net_cents, content_hash, prepared_by)
			values ($1,$2,$3,'prepared',$4,$5,$6,$7,$8,$9,$10,nullif($11,'')::uuid)
			on conflict (tenant_id, pack_key, tax_year) do update set
			  status='prepared', ready=excluded.ready, reasons=excluded.reasons,
			  employee_count=excluded.employee_count, gross_cents=excluded.gross_cents,
			  tax_cents=excluded.tax_cents, net_cents=excluded.net_cents,
			  content_hash=excluded.content_hash, receipt='', prepared_by=excluded.prepared_by,
			  updated_at=now()
			returning id`, tenantID, packKey, year, len(reasons) == 0, reasonsJSON,
			len(rows), gross, tax, net, contentHash, httpx.UserID(ctx)).Scan(&id)
		if qerr != nil {
			return qerr
		}
		v = FilingPrepView{ID: id, PackKey: packKey, Year: year, Status: "prepared",
			PackStatus: packStatus, Ready: len(reasons) == 0, Reasons: reasons,
			EmployeeCount: len(rows), GrossCents: gross, TaxCents: tax, NetCents: net,
			ContentHash: contentHash}
		return audit.Write(ctx, tx, tenantID, "payroll.filing.prepare", "filing_preparation", id, nil,
			map[string]any{"pack": packKey, "year": year, "ready": v.Ready, "employees": len(rows)})
	})
	return v, rerr
}

func (s *Service) ListFilingPreparations(ctx context.Context, year int) ([]FilingPrepView, error) {
	tenantID := httpx.TenantID(ctx)
	out := []FilingPrepView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select f.id, f.pack_key, f.tax_year, f.status, f.ready, f.reasons,
			       f.employee_count, f.gross_cents, f.tax_cents, f.net_cents,
			       f.content_hash, f.receipt
			from filing_preparations f
			where f.tenant_id=$1 and ($2=0 or f.tax_year=$2)
			order by f.tax_year desc, f.pack_key`, tenantID, year)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v FilingPrepView
			var reasonsJSON []byte
			if err := rows.Scan(&v.ID, &v.PackKey, &v.Year, &v.Status, &v.Ready, &reasonsJSON,
				&v.EmployeeCount, &v.GrossCents, &v.TaxCents, &v.NetCents, &v.ContentHash, &v.Receipt); err != nil {
				return err
			}
			_ = json.Unmarshal(reasonsJSON, &v.Reasons)
			if v.Reasons == nil {
				v.Reasons = []string{}
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

// SubmitPreparedFiling records a LOCAL submission only. It refuses
// unless XEEM_FILING_ENABLED=true, the preparation is ready, and
// the caller is a person (not the assistant). No network call is
// ever made here; the receipt is the stored content hash.
func (s *Service) SubmitPreparedFiling(ctx context.Context, prepID string) (FilingPrepView, error) {
	if httpx.ActorType(ctx) == "agent" {
		return FilingPrepView{}, httpx.BadRequest("the assistant cannot submit filings. A person in your company must do this.")
	}
	if !strings.EqualFold(strings.TrimSpace(os.Getenv("XEEM_FILING_ENABLED")), "true") {
		return FilingPrepView{}, httpx.Conflict("filing submission is not switched on (XEEM_FILING_ENABLED). Prepare the file, check it with your accountant, and send it to the tax office outside Xeem for now.")
	}
	tenantID := httpx.TenantID(ctx)
	var v FilingPrepView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var ready bool
		var status, hash string
		qerr := tx.QueryRow(ctx, `
			select ready, status, content_hash from filing_preparations
			where id=$1 and tenant_id=$2`, prepID, tenantID).Scan(&ready, &status, &hash)
		if qerr != nil {
			return httpx.NotFound("filing preparation not found")
		}
		if !ready {
			return httpx.Conflict("filing is not ready. Fix the reasons first, then prepare again.")
		}
		if status != "prepared" {
			return httpx.Conflict("filing already submitted locally (status " + status + ")")
		}
		receipt := "LOCAL-" + hash
		tag, err := tx.Exec(ctx, `
			update filing_preparations
			set status='submitted_local', receipt=$3, submitted_by=nullif($4,'')::uuid, updated_at=now()
			where id=$1 and tenant_id=$2 and status='prepared'`, prepID, tenantID, receipt, httpx.UserID(ctx))
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.Conflict("filing state changed; refresh and try again")
		}
		v = FilingPrepView{ID: prepID, Status: "submitted_local", Ready: true, ContentHash: hash, Receipt: receipt}
		var reasonsJSON []byte
		_ = tx.QueryRow(ctx, `select pack_key, tax_year, reasons, employee_count, gross_cents, tax_cents, net_cents
			from filing_preparations where id=$1 and tenant_id=$2`, prepID, tenantID).
			Scan(&v.PackKey, &v.Year, &reasonsJSON, &v.EmployeeCount, &v.GrossCents, &v.TaxCents, &v.NetCents)
		_ = json.Unmarshal(reasonsJSON, &v.Reasons)
		return audit.Write(ctx, tx, tenantID, "payroll.filing.submit_local", "filing_preparation", prepID, nil,
			map[string]any{"receipt": receipt})
	})
	return v, err
}

// ValidPackKey reports whether a pack key is embedded in this build.
// Kept next to the loader so a new pack file is one line here.
func ValidPackKey(k string) bool { return validPackKeys[k] }

var validPackKeys = map[string]bool{
	"gm/2026": true, "us/2024": true, "gb/2024": true,
	"ke/2026": true, "tz/2026": true, "ng/2026": true,
}

var _ = fmt.Sprintf
