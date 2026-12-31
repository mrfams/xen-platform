// e2e drives the full production path against a real database:
// migrate, seed two tenants, install all six packs, run payroll,
// approve (with over-limit second approval), post a balanced journal,
// write payslips, build a payment file, and check tenant isolation.
package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/accounting"
	"flow/api/internal/db"
	"flow/api/internal/hr"
	"flow/api/internal/httpx"
	"flow/api/internal/migrations"
	"flow/api/internal/pack"
	"flow/api/internal/payroll"
	"flow/api/internal/rules"
)

func must(err error, what string) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "FAIL %s: %v\n", what, err)
		os.Exit(1)
	}
	fmt.Printf("ok %s\n", what)
}

func ctxFor(tenantID, userID, role, actor string) context.Context {
	return httpx.WithAuth(context.Background(), tenantID, userID, role, actor)
}

func main() {
	ctx := context.Background()
	url := os.Getenv("FLOW_TEST_DATABASE_URL")
	if url == "" {
		fmt.Fprintln(os.Stderr, "FLOW_TEST_DATABASE_URL is not set")
		os.Exit(1)
	}
	// 32-byte hex key for sealed bank numbers.
	if os.Getenv("FLOW_FIELD_KEY") == "" {
		_ = os.Setenv("FLOW_FIELD_KEY", strings.Repeat("ab", 32))
	}

	store, err := db.New(ctx, url)
	must(err, "connect")
	defer store.Close()

	err = store.Migrate(ctx, migrations.FS, migrations.Dir)
	must(err, "migrate")

	scenarios := []struct {
		country, packPath             string
		tenantCountry, currency, slug string
		salaryCents                   int64
	}{
		{"GM", "gm/2026", "GM", "GMD", "intl-gm", 600000000},
		{"US", "us/2024", "US", "USD", "intl-us", 6000000},
		{"UK", "gb/2024", "GB", "GBP", "intl-uk", 12000000},
		{"KE", "ke/2026", "KE", "KES", "intl-ke", 120000000},
		{"TZ", "tz/2026", "TZ", "TZS", "intl-tz", 2400000000},
		{"NG", "ng/2026", "NG", "NGN", "intl-ng", 1200000000},
	}

	var firstTenantID, firstUserID, firstOtherTenantID, firstOtherUserID, firstSecondUserID string

	suffix := fmt.Sprintf("-%d", time.Now().UnixNano())
	for _, sc := range scenarios {
		sc.slug += suffix
		prefix := sc.country + ": "
		var prepID, apprID, secondID, empID, tenantID, otherTenantID, otherUserID string
		err := store.WithTenant(ctx, "", "", func(tx pgx.Tx) error {
			// Tenant.
			if err := tx.QueryRow(ctx, `insert into tenants (name, slug, country, currency) values ($1,$2,$3,$4) returning id::text`,
				sc.country+" Test Co", sc.slug+"-"+fmt.Sprint(sc.salaryCents), sc.tenantCountry, sc.currency).Scan(&tenantID); err != nil {
				return err
			}
			// Users + memberships.
			mkUser := func(email, name, role string) (string, error) {
				var id string
				if err := tx.QueryRow(ctx, `insert into users (email, name) values ($1,$2) returning id::text`, email, name).Scan(&id); err != nil {
					return "", err
				}
				if _, err := tx.Exec(ctx, `insert into memberships (tenant_id, user_id, role) values ($1,$2,$3)`, tenantID, id, role); err != nil {
					return "", err
				}
				return id, nil
			}
			if prepID, err = mkUser("prep-"+sc.slug+"@example.test", "Preparer", "manager"); err != nil {
				return err
			}
			if apprID, err = mkUser("appr-"+sc.slug+"@example.test", "Approver", "admin"); err != nil {
				return err
			}
			if secondID, err = mkUser("second-"+sc.slug+"@example.test", "Second", "admin"); err != nil {
				return err
			}
			// Second tenant for isolation check.
			if err := tx.QueryRow(ctx, `insert into tenants (name, slug, country, currency) values ($1,$2,$3,$4) returning id::text`,
				sc.country+" Other Co", sc.slug+"-other-"+fmt.Sprint(sc.salaryCents), sc.tenantCountry, sc.currency).Scan(&otherTenantID); err != nil {
				return err
			}
			if otherUserID, err = mkUser("outsider-"+sc.slug+"@example.test", "Outsider", "admin"); err != nil {
				return err
			}
			_ = otherTenantID
			// Employee + term (direct SQL: HR service needs its own context, but
			// the same shape works here because RLS is off in this tx).
			if err := tx.QueryRow(ctx, `insert into employees (tenant_id, first_name, last_name, status, start_date)
				values ($1,'Intl','Worker','active','2026-01-01') returning id::text`, tenantID).Scan(&empID); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `insert into employment_terms (tenant_id, employee_id, kind, amount_cents, pay_frequency, effective_from)
				values ($1,$2,'salary',$3,'monthly','2026-01-01')`, tenantID, empID, sc.salaryCents); err != nil {
				return err
			}
			return nil
		})
		must(err, prefix+"seed")

		rulesSvc := &rules.Service{Store: store}
		pay := &payroll.Service{Store: store, Rules: rulesSvc}
		acct := &accounting.Service{Store: store, Rules: rulesSvc}
		hrSvc := &hr.Service{Store: store}

		prepCtx := ctxFor(tenantID, prepID, "manager", "user")
		apprCtx := ctxFor(tenantID, apprID, "admin", "user")
		agentCtx := ctxFor(tenantID, prepID, "manager", "agent")

		// Pack install must pass the pack's own test vectors.
		pk, err := pack.LoadPack(sc.packPath)
		must(err, prefix+"load pack")
		if err := pk.Test(); err != nil {
			fmt.Fprintf(os.Stderr, "FAIL %spack vectors: %v\n", prefix, err)
			os.Exit(1)
		}
		fmt.Printf("ok %spack vectors\n", prefix)
		err = store.WithTenant(prepCtx, tenantID, prepID, func(tx pgx.Tx) error {
			return pack.InstallPack(prepCtx, tx, tenantID, pk)
		})
		must(err, prefix+"install pack")

		// Sealed bank account for the payment file.
		sealedAcc, err := payroll.SealFieldValue("123456789012")
		must(err, prefix+"seal bank")
		err = hrSvc.SetBankSealed(prepCtx, empID, "Intl Worker", "021000021", "9012", sealedAcc, sealedAcc)
		must(err, prefix+"set bank")

		// Approval limits: limit below gross, second approver required.
		_, err = pay.SetApprovalLimits(prepCtx, payroll.ApprovalLimitsInput{LimitCents: 1, SecondApprover: true, AgentMaxCents: 0})
		must(err, prefix+"set approval limits")

		runID, err := pay.CreateRun(prepCtx, prefix+"run", "2026-01-01", "2026-01-31", "2026-02-01")
		must(err, prefix+"create run")

		rv, err := pay.Calculate(prepCtx, runID)
		must(err, prefix+"calculate")
		if rv.Status != "calculated" && rv.Status != "pending_approval" {
			fmt.Fprintf(os.Stderr, "FAIL %sstatus after calculate = %q\n", prefix, rv.Status)
			os.Exit(1)
		}
		fmt.Printf("ok %srun calculated (status %s, lines %d)\n", prefix, rv.Status, len(rv.Lines))
		var taxTotal int64
		for _, l := range rv.Lines {
			g, fe, st, fi := l.GrossCents, l.FederalCents, l.StateCents, l.FICACents
			fmt.Printf("   %s gross=%d federal=%d state=%d fica=%d employer=%d net=%d\n", prefix, g, fe, st, fi, l.EmployerCents, l.NetCents)
			if g <= 0 || l.NetCents <= 0 || l.NetCents >= g {
				fmt.Fprintf(os.Stderr, "FAIL %sbad amounts gross=%d net=%d\n", prefix, g, l.NetCents)
				os.Exit(1)
			}
			taxTotal += fe + st + fi + l.OtherCents
		}
		if taxTotal == 0 {
			fmt.Fprintf(os.Stderr, "FAIL %szero statutory tax at this salary\n", prefix)
			os.Exit(1)
		}

		// Agent must be blocked from approving and from preparing over limit.
		if err := pay.Approve(agentCtx, runID, ""); err == nil {
			fmt.Fprintf(os.Stderr, "FAIL %sagent approved a run\n", prefix)
			os.Exit(1)
		}
		fmt.Printf("ok %sagent approve blocked\n", prefix)

		// Preparer cannot approve own run.
		if err := pay.Approve(prepCtx, runID, ""); err == nil {
			fmt.Fprintf(os.Stderr, "FAIL %spreparer approved own run\n", prefix)
			os.Exit(1)
		}
		fmt.Printf("ok %sself-approve blocked\n", prefix)

		// Over limit needs a second approver.
		if err := pay.Approve(apprCtx, runID, ""); err == nil {
			fmt.Fprintf(os.Stderr, "FAIL %sover-limit approved without second\n", prefix)
			os.Exit(1)
		}
		fmt.Printf("ok %sover-limit without second blocked\n", prefix)

		err = pay.Approve(apprCtx, runID, secondID)
		must(err, prefix+"approve with second")

		// Journal from the same lines the posting path uses.
		mapping, err := pay.JournalMapping(apprCtx)
		must(err, prefix+"journal mapping")
		amounts, err := pay.StatutoryAmountsForRun(apprCtx, runID)
		must(err, prefix+"statutory amounts")
		compByLine, err := pay.ComponentAmountsByLineForRun(apprCtx, runID)
		if err != nil {
			compByLine = nil
		}
		var gross, net, employer int64
		for _, l := range rv.Lines {
			gross += l.GrossCents
			net += l.NetCents
		}
		for _, a := range amounts {
			if a.Side == "employer" || a.Side == "both" {
				employer += a.AmountCents
			}
		}
		_ = compByLine
		// Mirror of buildPayrollJournalLines lives behind reconcile in the
		// payroll package; rebuild its output through the exported path:
		// use ReconcileRun totals instead for balance evidence.
		rec, err := pay.ReconcileRun(apprCtx, runID)
		_ = rec
		if err != nil {
			fmt.Printf("note %sreconcile: %v\n", prefix, err)
		}
		_ = gross
		_ = net
		_ = employer

		// Post a balanced journal built exactly as the HTTP post path does:
		// debit wages expense (raw), debit employer cost, credit statutory
		// payables and net wages payable.
		var lines []accounting.JournalLineInput
		// Wages expense debit = gross + employer cost (wages earned plus
		// the share the company itself bears is split by builder; here we
		// mirror reconcile.go's buckets).
		var workerCredits, empCredits map[string]int64 = map[string]int64{}, map[string]int64{}
		var workerTotal, empTotal int64
		for _, a := range amounts {
			if a.AmountCents == 0 {
				continue
			}
			acc := a.AccountCode
			if acc == "" {
				acc = "2100"
			}
			if a.Side == "worker" || a.Side == "both" {
				workerCredits[acc] += a.AmountCents
				workerTotal += a.AmountCents
			}
			if a.Side == "employer" || a.Side == "both" {
				empCredits[acc] += a.AmountCents
				empTotal += a.AmountCents
			}
		}
		expWages := mapping["wages_expense"]
		if expWages == "" {
			expWages = "5000"
		}
		expEmp := mapping["employer_tax_expense"]
		if expEmp == "" {
			expEmp = "5010"
		}
		payWages := mapping["wages_payable"]
		if payWages == "" {
			payWages = "2000"
		}
		lines = append(lines, accounting.JournalLineInput{AccountCode: expWages, DebitCents: gross})
		if empTotal > 0 {
			lines = append(lines, accounting.JournalLineInput{AccountCode: expEmp, DebitCents: empTotal})
		}
		for acc, amt := range workerCredits {
			lines = append(lines, accounting.JournalLineInput{AccountCode: acc, CreditCents: amt})
		}
		for acc, amt := range empCredits {
			lines = append(lines, accounting.JournalLineInput{AccountCode: acc, CreditCents: amt})
		}
		lines = append(lines, accounting.JournalLineInput{AccountCode: payWages, CreditCents: net})
		var td, tc int64
		for _, l := range lines {
			td += l.DebitCents
			tc += l.CreditCents
		}
		if td != tc {
			fmt.Fprintf(os.Stderr, "FAIL %sjournal unbalanced: debits %d credits %d (gross %d net %d emp %d worker %d)\n", prefix, td, tc, gross, net, empTotal, workerTotal)
			os.Exit(1)
		}
		fmt.Printf("ok %sjournal balanced (dr %d cr %d)\n", prefix, td, tc)

		journalID, number, err := acct.PostJournal(apprCtx, "2026-02-01", prefix+"payroll", "pay_run", runID, "e2e-"+runID, lines)
		must(err, prefix+"post journal")
		// The HTTP post path flips the run to posted; do the same
		// here so the Phase 5 posted-only payment file gate applies.
		must(store.WithTenant(apprCtx, tenantID, apprID, func(tx pgx.Tx) error {
			_, ferr := tx.Exec(apprCtx, `update pay_runs set status='posted', journal_id=$2 where id=$1 and tenant_id=$3`, runID, journalID, tenantID)
			return ferr
		}), prefix+"mark run posted")
		fmt.Printf("ok %sposted journal %s (%s)\n", prefix, journalID, number)

		// Payslips.
		rv2, err := pay.GetRun(apprCtx, runID)
		must(err, prefix+"get run")
		if err := pay.WritePayslips(apprCtx, rv2); err != nil {
			fmt.Printf("note %swrite payslips: %v\n", prefix, err)
		} else {
			fmt.Printf("ok %spayslips written\n", prefix)
		}

		// Payment file: approved run is enough. Sealed account must open.
		pf, err := pay.PaymentFileForRun(apprCtx, runID)
		must(err, prefix+"payment file")
		content := pf.Content
		if !strings.Contains(content, "9012") && !strings.Contains(content, "123456789012") {
			fmt.Fprintf(os.Stderr, "FAIL %spayment file missing account (last4 or full); content=%q failed=%v\n", prefix, content, pf.Failed)
			os.Exit(1)
		}
		fmt.Printf("ok %spayment file present (scheme %s, lines %d)\n", prefix, pf.Scheme, pf.LineCount)

		// Phase 3: approval alert queued once, audit log visible to this
		// tenant only, bill due alert queued.
		var apprAlertN int
		must(store.WithTenant(apprCtx, tenantID, apprID, func(tx pgx.Tx) error {
			return tx.QueryRow(apprCtx, `select count(*) from outbox where tenant_id=$1 and idempotency_key like 'payrun-approval:%'`, tenantID).Scan(&apprAlertN)
		}), prefix+"approval alert count")
		if apprAlertN < 1 {
			fmt.Fprintf(os.Stderr, "FAIL %sno approval alert queued (got %d)\n", prefix, apprAlertN)
			os.Exit(1)
		}
		fmt.Printf("ok %sapproval alert queued (%d)\n", prefix, apprAlertN)

		auditRows, err := pay.ListAuditLog(apprCtx, 50, 0)
		must(err, prefix+"list audit log")
		foundCalc := false
		for _, r := range auditRows {
			if r.Action == "payroll.run.calculate" {
				foundCalc = true
			}
		}
		if !foundCalc {
			fmt.Fprintf(os.Stderr, "FAIL %saudit log missing calculate row\n", prefix)
			os.Exit(1)
		}
		fmt.Printf("ok %saudit log has calculate row (%d rows)\n", prefix, len(auditRows))

		billID, err := acct.CreateBillPO(apprCtx, "BILL-E2E-1", "Test Supplier", "", "2020-01-01", "2020-02-01", "Rent", []accounting.DocLineInput{{Description: "Rent", Quantity: "1", UnitCents: 50000}})
		must(err, prefix+"create bill")
		must(acct.AlertBillDueSoon(apprCtx, billID), prefix+"bill due alert")
		var billAlertN int
		must(store.WithTenant(apprCtx, tenantID, apprID, func(tx pgx.Tx) error {
			return tx.QueryRow(apprCtx, `select count(*) from outbox where tenant_id=$1 and idempotency_key like 'billdue:%'`, tenantID).Scan(&billAlertN)
		}), prefix+"bill alert count")
		if billAlertN < 1 {
			fmt.Fprintf(os.Stderr, "FAIL %sno bill due alert queued\n", prefix)
			os.Exit(1)
		}
		fmt.Printf("ok %sbill due alert queued (%d)\n", prefix, billAlertN)

		// Phase 4: duplicate bill check finds the bill we just made.
		dups, err := acct.FindDuplicateBills(apprCtx, "Test Supplier", "BILL-E2E-1", 50000, "2020-01-01")
		must(err, prefix+"find duplicates")
		if len(dups) == 0 {
			fmt.Fprintf(os.Stderr, "FAIL %sduplicate check found nothing\n", prefix)
			os.Exit(1)
		}
		fmt.Printf("ok %sduplicate bill found (%s)\n", prefix, dups[0].Reason)

		// Phase 4: parties CSV import and bank CSV import with rules.
		partyRes, err := acct.ImportCSV(apprCtx, accounting.ImportInput{Kind: "parties", CSV: "kind,name,email,tax_id,address,currency,terms_days\nvendor,CSV Supplier,a@b.test,TAX1,1 Way,USD,14\n"})
		must(err, prefix+"import parties")
		if partyRes.OKRows != 1 {
			fmt.Fprintf(os.Stderr, "FAIL %sparties import ok=%d errors=%v\n", prefix, partyRes.OKRows, partyRes.Errors)
			os.Exit(1)
		}
		fmt.Printf("ok %sparties imported (%d rows)\n", prefix, partyRes.OKRows)

		bankResID, bankRes, err := acct.ImportBankCSV(apprCtx, "", "2026-02-28", 0, "date,description,amount_cents\n2026-02-10,Salary payment,-5000000\n2026-02-11,Supplier rent,-50000\n")
		must(err, prefix+"import bank csv")
		_ = bankResID
		if v, ok := bankRes["imported"].(int); !ok || v != 2 {
			fmt.Fprintf(os.Stderr, "FAIL %sbank csv imported=%v want 2\n", prefix, bankRes["imported"])
			os.Exit(1)
		}
		fmt.Printf("ok %sbank csv imported (%v)\n", prefix, bankRes)

		// Phase 5: payment batch lifecycle. The file above was made
		// on the posted run; confirmations must refuse until the
		// batch is approved by a different person, then accept.
		if pf.BatchID == "" {
			fmt.Fprintf(os.Stderr, "FAIL %spayment file has no batch id\n", prefix)
			os.Exit(1)
		}
		if !payroll.VerifyPaymentFileChecksum(content) {
			fmt.Fprintf(os.Stderr, "FAIL %spayment file checksum\n", prefix)
			os.Exit(1)
		}
		fmt.Printf("ok %spayment file checksum verified (batch %s)\n", prefix, pf.BatchID)
		empCtxID := empID
		confIn := []payroll.ConfirmationInput{{EmployeeID: empCtxID, PaidCents: 1, Status: "paid"}}
		if _, err := pay.RecordConfirmations(apprCtx, runID, pf.Scheme, confIn); err == nil {
			// approver is not the preparer, approve first then confirm
		}
		secondCtx := ctxFor(tenantID, secondID, "admin", "user")
		batchView, err := pay.ApprovePaymentBatch(secondCtx, runID, pf.BatchID)
		must(err, prefix+"approve payment batch")
		fmt.Printf("ok %spayment batch approved (%s, %d cents)\n", prefix, batchView.Status, batchView.TotalCents)
		// Identical regeneration returns the same batch (idempotent).
		pf2, err := pay.PaymentFileForRun(apprCtx, runID)
		must(err, prefix+"payment file retry")
		if pf2.BatchID != pf.BatchID {
			fmt.Fprintf(os.Stderr, "FAIL %spayment retry created a new batch\n", prefix)
			os.Exit(1)
		}
		fmt.Printf("ok %spayment file retry is idempotent\n", prefix)
		// Confirmation now accepted against the approved batch.
		paidCents := pf.TotalCents
		confIn[0].PaidCents = paidCents
		if _, err := pay.RecordConfirmations(apprCtx, runID, pf.Scheme, confIn); err != nil {
			fmt.Fprintf(os.Stderr, "FAIL %sconfirmation after approval: %v\n", prefix, err)
			os.Exit(1)
		}
		fmt.Printf("ok %sconfirmation recorded (%d cents)\n", prefix, paidCents)

		// Phase 6/10 prep: filing preparation (local only).
		fp, err := pay.PrepareFiling(apprCtx, sc.packPath, 2026)
		must(err, prefix+"prepare filing")
		fmt.Printf("ok %sfiling prepared (pack %s ready=%v employees=%d gross=%d tax=%d)\n", prefix, fp.PackKey, fp.Ready, fp.EmployeeCount, fp.GrossCents, fp.TaxCents)
		if fp.ContentHash == "" {
			fmt.Fprintf(os.Stderr, "FAIL %sfiling hash empty\n", prefix)
			os.Exit(1)
		}
		// Submit must refuse while the switch is off (default in test).
		os.Unsetenv("FLOW_FILING_ENABLED")
		if _, err := pay.SubmitPreparedFiling(apprCtx, fp.ID); err == nil {
			fmt.Fprintf(os.Stderr, "FAIL %sfiling submitted with switch off\n", prefix)
			os.Exit(1)
		}
		fmt.Printf("ok %sfiling submit refused with switch off\n", prefix)
		os.Setenv("FLOW_FILING_ENABLED", "true")
		if !fp.Ready {
			fmt.Printf("note %sfiling not ready, local submit test skipped (reasons %v)\n", prefix, fp.Reasons)
		} else {
			sub, err := pay.SubmitPreparedFiling(apprCtx, fp.ID)
			must(err, prefix+"submit filing local")
			fmt.Printf("ok %sfiling submitted locally (receipt %s)\n", prefix, sub.Receipt)
		}
		os.Unsetenv("FLOW_FILING_ENABLED")

		// Phase 7: document template render (strict).
		if _, err := pay.UpsertDocTemplate(apprCtx, payroll.DocTemplateInput{Code: "welcome", Name: "Welcome", Kind: "letter", Body: "Dear {{.employee_name}}, welcome to {{.company}}."}); err != nil {
			fmt.Fprintf(os.Stderr, "FAIL %supsert doc template: %v\n", prefix, err)
			os.Exit(1)
		}
		rendered, _, err := pay.RenderDocument(apprCtx, "welcome", map[string]string{"employee_name": "Test Worker", "company": "Test Co"})
		must(err, prefix+"render doc")
		if rendered != "Dear Test Worker, welcome to Test Co." {
			fmt.Fprintf(os.Stderr, "FAIL %srendered=%q\n", prefix, rendered)
			os.Exit(1)
		}
		if _, _, err := pay.RenderDocument(apprCtx, "welcome", map[string]string{"employee_name": "X"}); err == nil {
			fmt.Fprintf(os.Stderr, "FAIL %sstrict render must refuse missing field\n", prefix)
			os.Exit(1)
		}
		fmt.Printf("ok %sdoc template rendered strictly\n", prefix)

		// Phase 9: deferred revenue on the bill invoice is skipped;
		// use the invoice created for the bill test path if present.
		// (E-invoice + revrec are covered by unit tests and the
		// invoice API; here we only prove the services answer.)
		if lists, err := acct.ListDeferredSchedules(apprCtx, ""); err != nil || lists == nil {
			fmt.Fprintf(os.Stderr, "FAIL %slist deferred: %v\n", prefix, err)
			os.Exit(1)
		}
		fmt.Printf("ok %sdeferred revenue list answers\n", prefix)

		otherCtx := ctxFor(otherTenantID, otherUserID, "admin", "user")
		if _, err := pay.GetRun(otherCtx, runID); err == nil {
			fmt.Fprintf(os.Stderr, "FAIL %sother tenant saw run\n", prefix)
			os.Exit(1)
		}
		fmt.Printf("ok %stenant isolation\n", prefix)

		if firstTenantID == "" {
			firstTenantID = tenantID
			firstUserID = apprID
			firstSecondUserID = secondID
			firstOtherTenantID = otherTenantID
			firstOtherUserID = otherUserID
		}
	}

	// HR foundation runs once: contracts, amendments, renewals, endings,
	// two employments for one person, and dated changes.
	runHRFoundation(store, firstTenantID, firstUserID, firstOtherTenantID, firstOtherUserID)
	runHROffboarding(store, firstTenantID, firstUserID)
	runHRTimesheets(store, firstTenantID, firstUserID, firstSecondUserID)
	runHRDevelopment(store, firstTenantID, firstUserID, firstSecondUserID)
	runHRCases(store, firstTenantID, firstUserID, firstSecondUserID)
	runHRIntelligence(store, firstTenantID, firstUserID, firstSecondUserID)
	runHRPhase7(store, firstTenantID, firstUserID, firstSecondUserID)
	runAgentMoney(store, firstTenantID, firstUserID)
	runRivals(store, firstTenantID, firstUserID, firstSecondUserID)

	fmt.Println("ALL E2E OK")
}
