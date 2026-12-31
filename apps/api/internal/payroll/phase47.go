package payroll

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/httpx"
	"flow/api/internal/pack"
)

// ---------- Payslip body + PDF (P6.1) ----------
// The default body names every money figure on the payslip plus the
// pack version and any tax-group warning, so PDF, email and screen
// always show the same stored text. Tenant templates still win when set.

// payslipBodyText is pure: same inputs, same text, every time.
func payslipBodyText(run RunView, l LineView, breakdown map[string]any) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Payslip for %s\n", l.Name)
	fmt.Fprintf(&b, "Period: %s to %s\nPay date: %s\n", run.PeriodStart, run.PeriodEnd, run.PayDate)
	fmt.Fprintf(&b, "Gross pay: %d\n", l.GrossCents)
	if l.PretaxCents != 0 {
		fmt.Fprintf(&b, "Before-tax deductions: %d\n", l.PretaxCents)
	}
	if l.FederalCents != 0 {
		fmt.Fprintf(&b, "Income tax: %d\n", l.FederalCents)
	}
	if l.StateCents != 0 {
		fmt.Fprintf(&b, "State tax: %d\n", l.StateCents)
	}
	if l.FICACents != 0 {
		fmt.Fprintf(&b, "Social security and health: %d\n", l.FICACents)
	}
	if l.OtherCents != 0 {
		fmt.Fprintf(&b, "Other deductions: %d\n", l.OtherCents)
	}
	if l.GarnishmentCents != 0 {
		fmt.Fprintf(&b, "Court-ordered deductions: %d\n", l.GarnishmentCents)
	}
	fmt.Fprintf(&b, "Net pay: %d\n", l.NetCents)
	if breakdown != nil {
		if ytd, ok := breakdown["ytd_gross_cents"]; ok {
			fmt.Fprintf(&b, "Year-to-date gross: %v\n", ytd)
		}
		if ytd, ok := breakdown["ytd_tax_cents"]; ok {
			fmt.Fprintf(&b, "Year-to-date tax: %v\n", ytd)
		}
		if ytd, ok := breakdown["ytd_net_cents"]; ok {
			fmt.Fprintf(&b, "Year-to-date net: %v\n", ytd)
		}
	}
	if l.EmployerCents != 0 {
		fmt.Fprintf(&b, "Employer contributions (company cost, not taken from your pay): %d\n", l.EmployerCents)
	}
	if breakdown != nil {
		if w, ok := breakdown["tax_group_warning"].(string); ok && w != "" {
			fmt.Fprintf(&b, "Note: %s\n", w)
		}
		if sl, ok := breakdown["statutory_lines"].([]any); ok && len(sl) > 0 {
			if first, ok := sl[0].(map[string]any); ok {
				if pv, ok := first["pack_version"].(string); ok && pv != "" {
					fmt.Fprintf(&b, "Tax rules version: %s\n", pv)
				} else if pk, ok := first["pack_key"].(string); ok && pk != "" {
					fmt.Fprintf(&b, "Tax rules version: %s\n", pk)
				}
			}
		}
	}
	b.WriteString("All amounts are in minor currency units (cents).")
	return b.String()
}

// PayslipPDF renders the stored payslip body as a one-page text PDF.
// Access: any manager in the tenant (route-guarded), or the employee
// themself through the HR self-service route. Tenant-scoped by query.
func (s *Service) PayslipPDF(ctx context.Context, lineID string) ([]byte, error) {
	tenantID := httpx.TenantID(ctx)
	var body, name string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			select p.body, e.first_name||' '||e.last_name
			from payslips p join employees e on e.id=p.employee_id and e.tenant_id=p.tenant_id
			where p.tenant_id=$1 and p.pay_run_line_id=$2`, tenantID, lineID).Scan(&body, &name)
		if qerr != nil {
			return httpx.NotFound("payslip not found")
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return textPDF("Payslip - "+name, strings.Split(body, "\n")), nil
}

// textPDF builds a minimal valid PDF with Helvetica text lines.
// Same approach as the HR self-service payslip: exact stored lines,
// nothing rounded or recomputed.
func textPDF(title string, lines []string) []byte {
	esc := func(t string) string {
		r := strings.NewReplacer("\\", "\\\\", "(", "\\(", ")", "\\)")
		return r.Replace(t)
	}
	var content strings.Builder
	content.WriteString("BT /F1 14 Tf 50 800 Td (" + esc(title) + ") Tj ET\n")
	y := 770
	content.WriteString(fmt.Sprintf("BT /F1 10 Tf 50 %d Td 14 TL\n", y))
	for _, ln := range lines {
		content.WriteString("(" + esc(ln) + ") Tj T*\n")
	}
	content.WriteString("ET\n")
	body := content.String()
	objs := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%s endstream", len(body), body),
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
	}
	var b strings.Builder
	b.WriteString("%PDF-1.4\n")
	offsets := []int{}
	for i, o := range objs {
		offsets = append(offsets, b.Len())
		b.WriteString(fmt.Sprintf("%d 0 obj\n%s\nendobj\n", i+1, o))
	}
	xref := b.Len()
	b.WriteString(fmt.Sprintf("xref\n0 %d\n0000000000 65535 f \n", len(objs)+1))
	for _, off := range offsets {
		b.WriteString(fmt.Sprintf("%010d 00000 n \n", off))
	}
	b.WriteString(fmt.Sprintf("trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objs)+1, xref))
	return []byte(b.String())
}

// ---------- Cost reports by department and category (P6.2) ----------

type DimCostRow struct {
	Dimension     string `json:"dimension"`
	GrossCents    int64  `json:"gross_cents"`
	EmployerCents int64  `json:"employer_cost_cents"`
	NetCents      int64  `json:"net_cents"`
	Lines         int    `json:"lines"`
}

// PayrollCostByDepartment groups posted-period lines by the snapshot
// department on each line. Ties to PayrollCostReport totals.
func (s *Service) PayrollCostByDepartment(ctx context.Context, from, to string) ([]DimCostRow, error) {
	return s.costByDimension(ctx, `
		select coalesce(d.name,'(none)'), coalesce(sum(prl.gross_cents),0), coalesce(sum(prl.employer_cost_cents),0), coalesce(sum(prl.net_cents),0), count(*)
		from pay_run_lines prl
		join pay_runs pr on pr.id=prl.pay_run_id
		left join departments d on d.id=prl.department_id
		where prl.tenant_id=$1 and pr.tenant_id=$1
		  and pr.status in ('calculated','pending_approval','approved','posted','paid')
		  and pr.reversal_of is null and not exists (select 1 from pay_runs x where x.reversal_of=pr.id and x.tenant_id=pr.tenant_id)
		  and ($2='' or pr.period_start >= $2::date) and ($3='' or pr.period_end <= $3::date)
		group by d.name order by d.name`, from, to)
}

// PayrollCostByCategory groups by worker category (worker_type).
func (s *Service) PayrollCostByCategory(ctx context.Context, from, to string) ([]DimCostRow, error) {
	return s.costByDimension(ctx, `
		select coalesce(nullif(e.worker_type,''),'(not set)'), coalesce(sum(prl.gross_cents),0), coalesce(sum(prl.employer_cost_cents),0), coalesce(sum(prl.net_cents),0), count(*)
		from pay_run_lines prl
		join pay_runs pr on pr.id=prl.pay_run_id
		join employees e on e.id=prl.employee_id and e.tenant_id=prl.tenant_id
		where prl.tenant_id=$1 and pr.tenant_id=$1
		  and pr.status in ('calculated','pending_approval','approved','posted','paid')
		  and pr.reversal_of is null and not exists (select 1 from pay_runs x where x.reversal_of=pr.id and x.tenant_id=pr.tenant_id)
		  and ($2='' or pr.period_start >= $2::date) and ($3='' or pr.period_end <= $3::date)
		group by e.worker_type order by e.worker_type`, from, to)
}

func (s *Service) costByDimension(ctx context.Context, q, from, to string) ([]DimCostRow, error) {
	tenantID := httpx.TenantID(ctx)
	out := []DimCostRow{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, q, tenantID, from, to)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var r DimCostRow
			if err := rows.Scan(&r.Dimension, &r.GrossCents, &r.EmployerCents, &r.NetCents, &r.Lines); err != nil {
				return err
			}
			out = append(out, r)
		}
		return rows.Err()
	})
	return out, err
}

// ---------- Filing status (P6.3) ----------
// Honest labels only: installed packs are export-only until an
// accountant verifies them. Flow never claims a filing it has not made.

type FilingStatusRow struct {
	PackKey    string `json:"pack_key"`
	Status     string `json:"status"` // draft|export_only
	Filing     string `json:"filing"` // export_only (never "verified filing" from code alone)
	Note       string `json:"note"`
	RemitCents int64  `json:"remittance_cents"`
}

func (s *Service) FilingStatus(ctx context.Context, year int) ([]FilingStatusRow, error) {
	out := []FilingStatusRow{}
	// Remittance total for the year, tied to TaxExport sums.
	var remit int64
	if year >= 2000 && year <= 2100 {
		if rows, err := s.TaxRemittanceReport(ctx, year); err == nil {
			for _, r := range rows {
				remit += r.Cents
			}
		}
	}
	keys := []string{"gm/2026", "us/2024", "gb/2024", "ke/2026"}
	for _, k := range keys {
		pkPack, err := pack.LoadPack(k)
		if err != nil {
			continue
		}
		status := pkPack.Status
		if status == "" {
			status = "draft"
		}
		label := "export_only"
		note := "Flow prepares the export. Send it to the authority outside Flow. No direct filing."
		if status == "verified" {
			note = "Rules verified by an accountant. Filing is still an export: send it to the authority outside Flow."
		}
		out = append(out, FilingStatusRow{PackKey: k, Status: status, Filing: label, Note: note, RemitCents: remit})
	}
	return out, nil
}

// ---------- Anomaly checks before approval (P4.3/P7.2) ----------

type Anomaly struct {
	EmployeeID string `json:"employee_id"`
	Name       string `json:"name,omitempty"`
	Kind       string `json:"kind"`
	Detail     string `json:"detail"`
}

// anomalyKinds is the fixed set, checked before a person approves.
var anomalyKinds = map[string]bool{
	"pay_change": true, "missing_tax_group": true, "expired_permit": true,
	"negative_net": true, "duplicate_line": true, "no_pay": true,
}

// checkAnomalies is pure: priorNet is the employee's last paid net
// (0 = none). Flags unusual change (>30%), warnings stored on the
// line, expired-permit and tax-group warnings, negative net, zero
// pay, and duplicate lines. Unit-tested without a database.
func checkAnomalies(lines []LineView, priorNet map[string]int64, warnings map[string]string) []Anomaly {
	var out []Anomaly
	seen := map[string]int{}
	for _, l := range lines {
		seen[l.EmployeeID]++
		if l.NetCents < 0 {
			out = append(out, Anomaly{l.EmployeeID, l.Name, "negative_net",
				"net pay is negative. Deductions took more than the pay. Fix before approval."})
		}
		if l.GrossCents == 0 && l.NetCents == 0 {
			out = append(out, Anomaly{l.EmployeeID, l.Name, "no_pay",
				"no pay calculated for this person in this run."})
		}
		if w := warnings[l.EmployeeID]; w != "" {
			kind := "missing_tax_group"
			if strings.Contains(strings.ToLower(w), "permit") || strings.Contains(strings.ToLower(w), "expired") {
				kind = "expired_permit"
			}
			out = append(out, Anomaly{l.EmployeeID, l.Name, kind, w})
		}
		if prev, ok := priorNet[l.EmployeeID]; ok && prev > 0 && l.NetCents > 0 {
			change := l.NetCents - prev
			if change < 0 {
				change = -change
			}
			// >30% change: change*100 > prev*30
			if change*100 > prev*30 {
				out = append(out, Anomaly{l.EmployeeID, l.Name, "pay_change",
					fmt.Sprintf("net pay changed by more than 30%% since the last paid run (was %d, now %d).", prev, l.NetCents)})
			}
		}
	}
	for id, n := range seen {
		if n > 1 {
			out = append(out, Anomaly{id, "", "duplicate_line",
				"this person appears twice in the same run; check for a duplicate payment."})
		}
	}
	return out
}

// RunAnomalies checks a calculated run before approval. Read-only:
// it never changes the run.
func (s *Service) RunAnomalies(ctx context.Context, runID string) ([]Anomaly, error) {
	run, err := s.GetRun(ctx, runID)
	if err != nil {
		return nil, err
	}
	tenantID := httpx.TenantID(ctx)
	prior := map[string]int64{}
	warnings := map[string]string{}
	err = s.tenant(ctx, func(tx pgx.Tx) error {
		// Last paid net per employee before this run.
		rows, err := tx.Query(ctx, `
			select prl.employee_id::text, prl.net_cents from pay_run_lines prl
			join pay_runs pr on pr.id=prl.pay_run_id
			where prl.tenant_id=$1 and pr.tenant_id=$1 and pr.id <> $2
			  and pr.status in ('posted','paid') and pr.period_start < $3::date
			order by pr.period_start desc`, tenantID, runID, run.PeriodStart)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var emp string
			var net int64
			if err := rows.Scan(&emp, &net); err != nil {
				return err
			}
			if _, ok := prior[emp]; !ok {
				prior[emp] = net
			}
		}
		if err := rows.Err(); err != nil {
			return err
		}
		rows.Close()
		// Permit gate facts per employee for this period permanent.
		for _, l := range run.Lines {
			hasValid, hasExpired := s.permitFacts(ctx, tx, tenantID, l.EmployeeID, run.PeriodStart, run.PeriodEnd)
			_, warn := TaxGroupFor(hasValid, hasExpired)
			if warn != "" {
				warnings[l.EmployeeID] = warn
			}
		}
		// Stored payslip warnings from calculation.
		for _, l := range run.Lines {
			if m, ok := l.Breakdown.(map[string]any); ok {
				if w, ok := m["tax_group_warning"].(string); ok && w != "" {
					if _, exists := warnings[l.EmployeeID]; !exists {
						warnings[l.EmployeeID] = w
					}
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	out := checkAnomalies(run.Lines, prior, warnings)
	if out == nil {
		out = []Anomaly{}
	}
	return out, nil
}
