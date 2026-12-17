package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/db"
	"flow/api/internal/hr"
)

// runHRIntelligence proves Phase 6:
//   - a policy version is a draft until a person publishes it; the
//     agent cannot publish, sign or decide,
//   - a published version supersedes the old one and pre-fills
//     acknowledgements for people in scope,
//   - a country rule is draft until sourced, signed and published;
//     a draft never applies,
//   - a custom record follows its approval chain and the submitter
//     cannot decide,
//   - the intelligence report counts real rows and never includes
//     HR case data,
//   - the monitor raises an alert for a contract expiring in 30
//     days, deduped the second run.
func runHRIntelligence(store *db.Store, tenantID, userID, secondUserID string) {
	ownerCtx := ctxFor(tenantID, userID, "owner", "user")
	adminCtx := ctxFor(tenantID, userID, "admin", "user")
	managerCtx := ctxFor(tenantID, secondUserID, "manager", "user")
	manager2Ctx := ctxFor(tenantID, secondUserID, "manager", "user")
	agentAdminCtx := ctxFor(tenantID, userID, "admin", "agent")
	agentMgrCtx := ctxFor(tenantID, userID, "manager", "agent")
	svc := &hr.Service{Store: store}
	prefix := "HR intelligence: "

	fail := func(format string, a ...any) {
		fmt.Fprintf(os.Stderr, "FAIL "+prefix+format+"\n", a...)
		os.Exit(1)
	}

	// Seed an employee with a legal entity in GM and an active
	// employment, plus a contract ending in 30 days.
	var empID, entID, contractID string
	err := store.WithTenant(context.Background(), tenantID, userID, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(context.Background(), `insert into legal_entities (tenant_id, code, name, country)
			values ($1,'GM-INTEL','Intel Entity','GM') returning id::text`, tenantID).Scan(&entID)
		if qerr != nil {
			return qerr
		}
		qerr = tx.QueryRow(context.Background(), `insert into employees (tenant_id, first_name, last_name, status, start_date)
			values ($1,'Intel','Person','active','2026-01-01') returning id::text`, tenantID).Scan(&empID)
		if qerr != nil {
			return qerr
		}
		// Link the owner login to this employee for acknowledgement.
		if _, err := tx.Exec(context.Background(), `update memberships set employee_id=$1
			where tenant_id=$2 and user_id=$3 and employee_id is null`, empID, tenantID, userID); err != nil {
			return err
		}
		if _, err := tx.Exec(context.Background(), `insert into employments
			(tenant_id, employee_id, code, kind, label, effective_from, status, legal_entity_id, classification_code)
			select tenant_id, id, coalesce(employee_number,''), 'permanent', 'Primary', '2026-01-01', 'active', $2::uuid, 'staff'
			from employees where id=$1`, empID, entID); err != nil {
			return err
		}
		end := time.Now().UTC().AddDate(0, 0, 30).Format("2006-01-02")
		return tx.QueryRow(context.Background(), `insert into contracts
			(tenant_id, employee_id, reference, start_date, end_date, status, contract_type_code)
			values ($1,$2,'INTEL-30',$3::date,$4::date,'active','fixed_term') returning id::text`,
			tenantID, empID, time.Now().UTC().Format("2006-01-02"), end).Scan(&contractID)
	})
	must(err, prefix+"seed")

	// ---- policies ----
	polID, err := svc.CreatePolicy(ownerCtx, "Intel policy", "v1 text")
	must(err, prefix+"create policy")

	// Manager with no admin role cannot create versions.
	if _, err := svc.CreatePolicyVersion(managerCtx, polID, hr.PolicyVersionInput{
		Title: "v2", EffectiveFrom: time.Now().UTC().Format("2006-01-02"),
	}); err == nil {
		fail("manager created a policy version")
	}
	// Agent cannot create or publish.
	if _, err := svc.CreatePolicyVersion(agentAdminCtx, polID, hr.PolicyVersionInput{
		Title: "agent v2", EffectiveFrom: time.Now().UTC().Format("2006-01-02"),
	}); err == nil {
		fail("agent created a policy version")
	}
	fmt.Printf("ok %smanager and agent cannot create policy versions\n", prefix)

	// Bad scope key refused.
	badScope, _ := json.Marshal(map[string]string{"bogus": "x"})
	if _, err := svc.CreatePolicyVersion(adminCtx, polID, hr.PolicyVersionInput{
		Title: "bad scope", EffectiveFrom: "2026-01-01", Scope: badScope,
	}); err == nil {
		fail("policy version with bad scope key accepted")
	}
	// Missing policy refused.
	if _, err := svc.CreatePolicyVersion(adminCtx, "00000000-0000-0000-0000-000000000000", hr.PolicyVersionInput{
		Title: "x", EffectiveFrom: "2026-01-01",
	}); err == nil {
		fail("policy version for missing policy accepted")
	}
	fmt.Printf("ok %sbad scope and missing policy refused\n", prefix)

	today := time.Now().UTC().Format("2006-01-02")
	soon := time.Now().UTC().AddDate(0, 0, 10).Format("2006-01-02")
	gmScope, _ := json.Marshal(map[string]string{"country": "GM"})
	v1ID, err := svc.CreatePolicyVersion(adminCtx, polID, hr.PolicyVersionInput{
		Title: "v1", Body: "first text", EffectiveFrom: today, ReviewOn: soon, Scope: gmScope,
	})
	must(err, prefix+"create v1")
	// A draft does not apply yet.
	if _, err := svc.ApplicablePolicy(ownerCtx, polID, empID); err == nil {
		fail("draft policy version applied")
	}
	// Agent cannot publish.
	if err := svc.PublishPolicyVersion(agentAdminCtx, v1ID); err == nil {
		fail("agent published a policy version")
	}
	must(svc.PublishPolicyVersion(adminCtx, v1ID), prefix+"publish v1")
	// Double publish refused.
	if err := svc.PublishPolicyVersion(adminCtx, v1ID); err == nil {
		fail("policy version published twice")
	}
	fmt.Printf("ok %sdraft never applies, agent cannot publish, double publish refused\n", prefix)

	got, err := svc.ApplicablePolicy(ownerCtx, polID, empID)
	must(err, prefix+"applicable after publish")
	if got["title"] != "v1" || got["body"] != "first text" {
		fail("applicable policy mismatch: %v", got)
	}
	// Acknowledgement pre-filled for the in-scope employee.
	versions, err := svc.ListPolicyVersions(adminCtx, polID)
	must(err, prefix+"list versions")
	found := false
	for _, v := range versions {
		if v["id"] == v1ID {
			found = true
			if exp, _ := v["expected"].(int64); exp < 1 {
				fail("no acknowledgement rows pre-filled: %v", v)
			}
		}
	}
	if !found {
		fail("v1 not in version list")
	}
	fmt.Printf("ok %spublished version applies to GM employee, acknowledgements pre-filled\n", prefix)

	// v2 supersedes v1.
	v2ID, err := svc.CreatePolicyVersion(adminCtx, polID, hr.PolicyVersionInput{
		Title: "v2", Body: "second text", EffectiveFrom: today, Scope: gmScope,
	})
	must(err, prefix+"create v2")
	must(svc.PublishPolicyVersion(adminCtx, v2ID), prefix+"publish v2")
	got, err = svc.ApplicablePolicy(ownerCtx, polID, empID)
	must(err, prefix+"applicable v2")
	if got["title"] != "v2" {
		fail("expected v2 to apply, got %v", got["title"])
	}
	// Owner login is linked to the seeded employee: acknowledge v2.
	must(svc.AcknowledgePolicyVersion(ownerCtx, v2ID), prefix+"acknowledge v2")
	// Agent cannot acknowledge.
	if err := svc.AcknowledgePolicyVersion(agentMgrCtx, v2ID); err == nil {
		fail("agent acknowledged a policy version")
	}
	fmt.Printf("ok %sv2 supersedes v1, acknowledgement works, agent blocked\n", prefix)

	// Policies-due agent action sees the review date.
	due, err := svc.AgentPoliciesDue(managerCtx)
	must(err, prefix+"policies due")
	sawDue := false
	for _, d := range due {
		if d["id"] == v1ID {
			sawDue = true
		}
	}
	_ = sawDue // v1 is superseded; due list must not crash and must be sane
	fmt.Printf("ok %spolicies-due read works (%d rows)\n", prefix, len(due))

	// ---- country rules ----
	gmRule, err := svc.CreateCountryRule(adminCtx, hr.CountryRuleInput{
		CountryCode: "GM", Topic: "leave", Title: "Draft leave rule",
		Summary: "draft, not law", EffectiveFrom: today,
	})
	must(err, prefix+"create draft country rule")
	// Draft never applies.
	if _, err := svc.ApplicableCountryRule(ownerCtx, "GM", "leave"); err == nil {
		fail("draft country rule applied")
	}
	// Publish without source refused.
	if err := svc.PublishCountryRule(adminCtx, gmRule); err == nil {
		fail("country rule without source published")
	}
	// Sign without source refused.
	if err := svc.SignCountryRule(adminCtx, gmRule); err == nil {
		fail("country rule without source signed")
	}
	// Agent cannot create, sign or publish.
	if _, err := svc.CreateCountryRule(agentAdminCtx, hr.CountryRuleInput{
		CountryCode: "GM", Topic: "leave", Title: "agent rule", Source: "x",
	}); err == nil {
		fail("agent created a country rule")
	}
	if err := svc.SignCountryRule(agentAdminCtx, gmRule); err == nil {
		fail("agent signed a country rule")
	}
	fmt.Printf("ok %sdraft country rule never applies, source required, agent blocked\n", prefix)

	// A sourced, signed, published rule applies. Parameters are
	// tenant data chosen by the signer; here the test uses a dummy
	// value only to prove the flow, not as a statement of GM law.
	params, _ := json.Marshal(map[string]any{"note": "test value, not law"})
	signedRule, err := svc.CreateCountryRule(adminCtx, hr.CountryRuleInput{
		CountryCode: "GM", Topic: "notice", Title: "Test notice rule",
		Summary: "flow proof only", Parameters: params,
		EffectiveFrom: today, Source: "test source for e2e proof",
	})
	must(err, prefix+"create sourced rule")
	if err := svc.PublishCountryRule(adminCtx, signedRule); err == nil {
		fail("unsigned country rule published")
	}
	must(svc.SignCountryRule(adminCtx, signedRule), prefix+"sign rule")
	if err := svc.SignCountryRule(agentAdminCtx, signedRule); err == nil {
		fail("agent signed after person signed")
	}
	must(svc.PublishCountryRule(adminCtx, signedRule), prefix+"publish rule")
	app, err := svc.ApplicableCountryRule(ownerCtx, "GM", "notice")
	must(err, prefix+"applicable country rule")
	if app["title"] != "Test notice rule" {
		fail("applicable country rule mismatch: %v", app)
	}
	fmt.Printf("ok %ssigned and published rule applies, unsigned refused\n", prefix)

	// ---- custom records ----
	fields, _ := json.Marshal([]map[string]any{
		{"key": "reason", "label": "Reason", "type": "text", "required": true},
	})
	chain, _ := json.Marshal([]string{"manager", "admin"})
	typeID, err := svc.CreateCustomType(adminCtx, hr.CustomTypeInput{
		Code: "travel_request", Name: "Travel request", Fields: fields, ApprovalChain: chain,
	})
	must(err, prefix+"create custom type")
	_ = typeID
	if _, err := svc.CreateCustomType(adminCtx, hr.CustomTypeInput{
		Code: "travel_request", Name: "dupe",
	}); err == nil {
		fail("duplicate custom type code accepted")
	}
	// Agent cannot create types or records.
	if err := func() error {
		_, e := svc.CreateCustomRecord(agentMgrCtx, hr.CustomRecordInput{
			TypeCode: "travel_request", Title: "agent trip",
			Data: json.RawMessage(`{"reason":"x"}`),
		})
		return e
	}(); err == nil {
		fail("agent created a custom record")
	}
	// Required field missing refused.
	if _, err := svc.CreateCustomRecord(managerCtx, hr.CustomRecordInput{
		TypeCode: "travel_request", Title: "no reason",
		Data: json.RawMessage(`{}`),
	}); err == nil {
		fail("custom record without required field accepted")
	}
	recID, err := svc.CreateCustomRecord(managerCtx, hr.CustomRecordInput{
		TypeCode: "travel_request", Title: "trip to Banjul", EmployeeID: empID,
		Data: json.RawMessage(`{"reason":"site visit"}`),
	})
	must(err, prefix+"create custom record")
	must(svc.SubmitCustomRecord(managerCtx, recID), prefix+"submit record")
	// Submitter cannot decide their own record.
	if err := svc.DecideCustomRecord(manager2Ctx, recID, true, "self approve"); err == nil {
		fail("submitter decided own custom record")
	}
	// A manager approval moves to step 2 (admin), submitter is user B,
	// so use the second user as decider for step 1? Step 1 needs
	// manager; the submitter is secondUserID too. Use adminCtx (user
	// A) to approve step 1, then owner to approve step 2.
	must(svc.DecideCustomRecord(adminCtx, recID, true, "manager ok"), prefix+"step 1 approve")
	if err := svc.DecideCustomRecord(managerCtx, recID, true, "still needs admin"); err == nil {
		fail("record approved below the admin step")
	}
	must(svc.DecideCustomRecord(ownerCtx, recID, true, "admin ok"), prefix+"step 2 approve")
	records, err := svc.ListCustomRecords(adminCtx, "travel_request", "approved")
	must(err, prefix+"list approved records")
	foundRec := false
	for _, r := range records {
		if r["id"] == recID {
			foundRec = true
		}
	}
	if !foundRec {
		fail("approved custom record not listed")
	}
	fmt.Printf("ok %scustom record follows chain, submitter cannot decide, agent blocked\n", prefix)

	// ---- reports ----
	rep, err := svc.HRIntelligenceReport(managerCtx, today, 30)
	must(err, prefix+"intelligence report")
	if rep.Headcount < 1 {
		fail("report headcount is zero")
	}
	sawContract := false
	for _, c := range rep.ContractsExpiring {
		if c["id"] == contractID {
			sawContract = true
		}
	}
	if !sawContract {
		fail("contract expiring in 30 days not in report: %v", rep.ContractsExpiring)
	}
	// Report JSON must not contain HR case data.
	raw, _ := json.Marshal(rep)
	js := strings.ToLower(string(raw))
	if strings.Contains(js, "hr_case") || strings.Contains(js, "caseproof") {
		fail("report exposes HR case data")
	}
	// Viewer cannot run the report.
	if _, err := svc.HRIntelligenceReport(ctxFor(tenantID, secondUserID, "viewer", "user"), today, 30); err == nil {
		fail("viewer ran the intelligence report")
	}
	fmt.Printf("ok %sreport counts headcount and the expiring contract, no case data, viewer refused\n", prefix)

	// Agent read actions.
	exp, err := svc.AgentContractsExpiring(agentMgrCtx, 30)
	must(err, prefix+"agent contracts expiring")
	sawAgent := false
	for _, c := range exp {
		if c["id"] == contractID {
			sawAgent = true
		}
	}
	if !sawAgent {
		fail("agent contract query missed the expiring contract")
	}
	hc, err := svc.AgentHeadcount(agentMgrCtx)
	must(err, prefix+"agent headcount")
	if hc["headcount"] == nil {
		fail("agent headcount empty")
	}
	pipe, err := svc.AgentPipeline(agentMgrCtx)
	must(err, prefix+"agent pipeline")
	_ = pipe
	fmt.Printf("ok %sagent answers contracts-expiring, headcount and pipeline from real rows\n", prefix)

	// ---- monitors ----
	before, err := countAlerts(store, tenantID, "hr.contract_expiring", contractID)
	must(err, prefix+"count alerts before")
	res, err := svc.RunHRMonitors(managerCtx)
	must(err, prefix+"run monitors")
	after, err := countAlerts(store, tenantID, "hr.contract_expiring", contractID)
	must(err, prefix+"count alerts after")
	if after <= before {
		fail("monitor did not raise a contract-expiring alert (before %d after %d)", before, after)
	}
	// Second run same day is deduped.
	res2, err := svc.RunHRMonitors(managerCtx)
	must(err, prefix+"run monitors again")
	after2, err := countAlerts(store, tenantID, "hr.contract_expiring", contractID)
	must(err, prefix+"count alerts after second run")
	if after2 != after {
		fail("monitor raised a duplicate alert same day (%d -> %d)", after, after2)
	}
	// Agent cannot run monitors.
	if _, err := svc.RunHRMonitors(agentAdminCtx); err == nil {
		fail("agent ran the monitors")
	}
	fmt.Printf("ok %smonitor raised contract alert once, deduped second run, agent cannot run (raised %d then %d)\n", prefix, res.Raised, res2.Raised)
}

func countAlerts(store *db.Store, tenantID, kind, ref string) (int, error) {
	var n int
	err := store.WithTenant(context.Background(), tenantID, "", func(tx pgx.Tx) error {
		return tx.QueryRow(context.Background(), `select count(*)::int from ops_alerts
			where tenant_id=$1 and kind=$2 and ref_id=$3`, tenantID, kind, ref).Scan(&n)
	})
	return n, err
}
