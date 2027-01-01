package payroll

import (
	"context"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/audit"
	"flow/api/internal/httpx"
	"flow/api/internal/refdata"
)

// ---------- Tax groups and permit gate (P3.2, P3.3) ----------
//
// Eligibility rule: the person form never decides the rate. A
// non-resident rate applies only with a confirmed valid residence/
// permit document for the period. Expired document -> resident rate
// + warning on the payslip. Missing document -> resident rate.
// Nationality is never used. The filter is pure (unit-tested).

var permitStatuses = map[string]bool{
	"valid": true, "expiring": true, "expired": true, "unknown": true,
}

var permitDocTypes = map[string]bool{
	"residence": true, "residency": true, "tax_residence": true,
	"work_permit": true, "permit": true, "visa": true,
}

// FilterLinesByGroup returns the lines for one tax group. Lines with
// no group or group "resident" are the default set. Named-group lines
// replace default lines with the same slot+side. If the requested
// group has no lines installed, default lines are kept and a warning
// is returned. The input slice is never mutated (paid amounts come
// from stored lines; filtering for one person cannot change another).
func FilterLinesByGroup(lines []StatutoryLine, group string) ([]StatutoryLine, string) {
	if group == "" || group == "resident" {
		out := []StatutoryLine{}
		for _, l := range lines {
			if l.TaxGroup == "" || l.TaxGroup == "resident" || l.TaxGroup == "default" {
				out = append(out, l)
			}
		}
		return out, ""
	}
	// Self-serve (tenant) non-resident rules override pack non-resident
	// rules for the same slot and side, so an org does not stack two
	// non-resident rates when it adds its own rule on top of a pack.
	selfKeys := map[string]bool{}
	for _, l := range lines {
		if l.TaxGroup == group && l.PackVersionID == "" {
			selfKeys[l.Slot+"|"+l.Side] = true
		}
	}
	filtered := lines
	if len(selfKeys) > 0 {
		filtered = []StatutoryLine{}
		for _, l := range lines {
			if l.TaxGroup == group && l.PackVersionID != "" && selfKeys[l.Slot+"|"+l.Side] {
				continue
			}
			filtered = append(filtered, l)
		}
	}
	lines = filtered

	hasGroup := false
	keys := map[string]bool{}
	for _, l := range lines {
		if l.TaxGroup == group {
			hasGroup = true
			keys[l.Slot+"|"+l.Side] = true
		}
	}
	if !hasGroup {
		out, _ := FilterLinesByGroup(lines, "resident")
		return out, group + " rate not installed; resident rate used"
	}
	out := []StatutoryLine{}
	for _, l := range lines {
		if l.TaxGroup == group {
			out = append(out, l)
			continue
		}
		if (l.TaxGroup == "" || l.TaxGroup == "resident" || l.TaxGroup == "default") && !keys[l.Slot+"|"+l.Side] {
			out = append(out, l)
		}
	}
	return out, ""
}

// TaxGroupFor decides the group from permit facts only.
func TaxGroupFor(hasValid, hasExpired bool) (group, warning string) {
	if hasValid {
		return "nonresident", ""
	}
	if hasExpired {
		return "resident", "residence document expired; resident rate used"
	}
	return "resident", ""
}

// permitDocState decides whether one permit document makes the worker a
// valid non-resident for a pay period (ps..pe). Dates decide first: a permit
// that expired before the period is expired, and one valid during the period
// is valid even if it has expired since (historical payslips must not change).
// The stored status is only a fallback when the document has no expiry date.
func permitDocState(status, exp, iss, ps, pe string) (valid, expired bool) {
	if iss != "" && iss > pe {
		// Not issued yet at the end of the period.
		return false, false
	}
	if exp != "" {
		if exp < ps {
			return false, true
		}
		return true, false
	}
	switch status {
	case "valid", "expiring":
		return true, false
	case "expired":
		return false, true
	}
	return false, false
}

// permitFacts reads valid/expired residence-type documents for a
// period. If the table is missing (old database), falls back to
// resident with no warning: facts stay facts, never invented.
func (s *Service) permitFacts(ctx context.Context, tx pgx.Tx, tenantID, employeeID, ps, pe string) (valid, expired bool) {
	rows, err := tx.Query(ctx, `
		select status, coalesce(expires_on::text,''), coalesce(issued_on::text,'')
		from employee_permit_documents
		where tenant_id=$1 and employee_id=$2
		  and lower(doc_type) in ('residence','residency','tax_residence','work_permit','permit','visa')`,
		tenantID, employeeID)
	if err != nil {
		return false, false
	}
	defer rows.Close()
	for rows.Next() {
		var status, exp, iss string
		if err := rows.Scan(&status, &exp, &iss); err != nil {
			continue
		}
		v, e := permitDocState(status, exp, iss, ps, pe)
		if v {
			valid = true
		}
		if e {
			expired = true
		}
	}
	if valid {
		expired = false
	}
	return valid, expired
}

// ---------- Permit document service (P3.3) ----------

// PermitInput is one permit/residence document fact.
type PermitInput struct {
	EmployeeID     string `json:"employee_id"`
	DocType        string `json:"doc_type"`
	DocNumber      string `json:"doc_number"`
	IssuingCountry string `json:"issuing_country"`
	IssuedOn       string `json:"issued_on"`
	ExpiresOn      string `json:"expires_on"`
	// Status is accepted for compatibility but ignored. The stored status is
	// derived from the expiry date, and payroll uses the pay period dates.
	Status string `json:"status,omitempty"`
}

// PermitView is one stored document.
type PermitView struct {
	EmployeeID     string `json:"employee_id"`
	DocType        string `json:"doc_type"`
	DocNumber      string `json:"doc_number"`
	IssuingCountry string `json:"issuing_country"`
	Status         string `json:"status"`
	IssuedOn       string `json:"issued_on,omitempty"`
	ExpiresOn      string `json:"expires_on,omitempty"`
}

// CreatePermit saves one document fact. Dates must be sane.
func (s *Service) CreatePermit(ctx context.Context, in PermitInput) (PermitView, error) {
	if strings.TrimSpace(in.EmployeeID) == "" {
		return PermitView{}, httpx.BadRequest("employee_id required")
	}
	dt := strings.ToLower(strings.TrimSpace(in.DocType))
	if dt == "" {
		dt = "residence"
	}
	if !permitDocTypes[dt] {
		return PermitView{}, httpx.BadRequest("doc_type must be residence, work_permit, permit or visa")
	}
	// Status is system-managed: derived from the expiry date.
	st := "valid"
	if in.ExpiresOn != "" {
		if t, err := time.Parse("2006-01-02", in.ExpiresOn); err == nil {
			now := time.Now().UTC().Truncate(24 * time.Hour)
			if t.Before(now) {
				st = "expired"
			} else if t.Before(now.AddDate(0, 0, 30)) {
				st = "expiring"
			}
		}
	}
	if in.ExpiresOn == "" && in.IssuedOn == "" {
		st = "unknown"
	}
	if in.IssuedOn != "" && in.ExpiresOn != "" && in.ExpiresOn < in.IssuedOn {
		return PermitView{}, httpx.BadRequest("expires_on must not be before issued_on")
	}
	var cerr error
	if in.IssuingCountry, cerr = refdata.CheckCountry(in.IssuingCountry, true); cerr != nil {
		return PermitView{}, httpx.BadRequest(cerr.Error())
	}
	out := PermitView{EmployeeID: in.EmployeeID, DocType: dt, DocNumber: in.DocNumber,
		IssuingCountry: in.IssuingCountry, Status: st, IssuedOn: in.IssuedOn, ExpiresOn: in.ExpiresOn}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			insert into employee_permit_documents
			  (tenant_id, employee_id, doc_type, doc_number, issuing_country, status, issued_on, expires_on)
			values ($1,$2,$3,$4,$5,$6,nullif($7,'')::date,nullif($8,'')::date)
			on conflict (tenant_id, employee_id, doc_type, doc_number) do update set
			  issuing_country=excluded.issuing_country, status=excluded.status,
			  issued_on=excluded.issued_on, expires_on=excluded.expires_on, updated_at=now()`,
			httpx.TenantID(ctx), in.EmployeeID, dt, in.DocNumber, in.IssuingCountry, st, in.IssuedOn, in.ExpiresOn); err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "payroll.permit.create", "employee", in.EmployeeID, nil,
			map[string]any{"doc_type": dt, "status": st, "expires_on": in.ExpiresOn})
	})
	return out, err
}

// ListPermits returns stored documents for one person.
func (s *Service) ListPermits(ctx context.Context, employeeID string) ([]PermitView, error) {
	if strings.TrimSpace(employeeID) == "" {
		return nil, httpx.BadRequest("employee_id required")
	}
	out := []PermitView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select employee_id::text, doc_type, doc_number, issuing_country, status,
			       coalesce(issued_on::text,''), coalesce(expires_on::text,'')
			from employee_permit_documents
			where tenant_id=$1 and employee_id=$2
			order by expires_on nulls last, doc_type`,
			httpx.TenantID(ctx), employeeID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v PermitView
			if err := rows.Scan(&v.EmployeeID, &v.DocType, &v.DocNumber, &v.IssuingCountry, &v.Status, &v.IssuedOn, &v.ExpiresOn); err != nil {
				return err
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}
