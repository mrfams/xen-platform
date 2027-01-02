package main

import (
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"xeem/api/internal/hr"
)

// hrProbeAllGaps runs every new HR capability check once per batch probe
// tenant, against real services and PostgreSQL rows. Each check records the
// concrete observation that the judge later cites as evidence.
func hrProbeAllGaps(h *H, p *hrProbe, tid, uid string) {
	ctx := ctxAs(tid, uid, "admin")
	mgr := h.mkUser(tid, "manager")
	viewer := h.mkUser(tid, "viewer")
	mgrCtx := ctxAs(tid, mgr, "manager")
	viewerCtx := ctxAs(tid, viewer, "viewer")
	today := time.Now().UTC().Format("2006-01-02")
	twoWeeks := time.Now().UTC().AddDate(0, 0, 14).Format("2006-01-02")
	yesterday := time.Now().UTC().AddDate(0, 0, -1).Format("2006-01-02")
	fiveDaysAgo := time.Now().UTC().AddDate(0, 0, -5).Format("2006-01-02")

	dA, dAErr := h.hr.CreateDepartment(ctx, "Gap Parent", "GAPP", "")
	dB, _ := h.hr.CreateDepartment(ctx, "Gap Child", "GAPC", dA.ID)
	entA, entAErr := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "GAPENT", Name: "Gap Entity", Country: "GM", Currency: "GMD"})
	empA, empAErr := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Gap", LastName: "Alpha", Email: "gap.alpha@probe.test", DepartmentID: dA.ID, LegalEntityID: entA.ID, StartDate: "2026-01-01"})
	empB, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Gap", LastName: "Beta", Email: "gap.beta@probe.test", StartDate: "2026-01-01"})

	// ---------- tenant isolation (generic) ----------
	t2, u2 := h.newOrg("Gap probe other tenant", "GM", "GMD")
	otherCtx := ctxAs(t2, u2, "admin")
	dOther, _ := h.hr.CreateDepartment(otherCtx, "Other Tenant Dept", "OTHG", "")
	depts, _ := h.hr.ListDepartments(ctx)
	isolated := dOther.ID != ""
	for _, d := range depts {
		if d.ID == dOther.ID {
			isolated = false
		}
	}
	p.set("hr.tenant.generic", dOther.ID != "" && isolated, "other tenant department visible in first tenant=%v", !isolated)

	// ---------- cycle validation (departments, entities, manager) ----------
	_, cycErr := h.hr.CreateDepartment(ctx, "Gap Parent", "GAPP", dB.ID)
	entChild, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "GAPSUB", Name: "Gap Sub", Country: "GM", Currency: "GMD", ParentID: entA.ID})
	_, entCycErr := h.hr.UpdateEntity(ctx, entA.ID, hr.EntityInput{Code: "GAPENT", Name: "Gap Entity", Country: "GM", Currency: "GMD", ParentID: entChild.ID})
	m1, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Cyc", LastName: "One", Email: "gap.cyc1@probe.test"})
	m2, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Cyc", LastName: "Two", Email: "gap.cyc2@probe.test", ManagerID: m1.ID})
	mgrCycErr := h.hr.UpdateEmployeeFields(ctx, m1.ID, map[string]string{"manager_id": m2.ID})
	p.set("org.dept.cycle", dAErr == nil && cycErr != nil, "department cycle err=%s", hrErr(cycErr))
	p.set("org.entity.cycle", entAErr == nil && entCycErr != nil, "entity cycle err=%s", hrErr(entCycErr))
	p.set("hr.gap.cycle", cycErr != nil && entCycErr != nil && mgrCycErr != nil, "dept=%s entity=%s manager=%s", hrErr(cycErr), hrErr(entCycErr), hrErr(mgrCycErr))

	// ---------- import: validation, normalization, case-insensitive mapping, retry, atomic, unique ----------
	key := "gap-import-" + h.uniq()
	rows := []map[string]string{
		{"code": " IMP1 ", "name": "  Imported One  ", "external_id": "AbC-1"},
		{"code": "IMP2", "name": "Imported Two", "parent_code": "IMP1"},
	}
	impRes, impErr := h.hr.ImportHR(ctx, "departments", "Legacy", key, rows, false)
	replay, replayErr := h.hr.ImportHR(ctx, "departments", "Legacy", key, rows, false)
	impName := ""
	var impNameErr error
	if impRes.Ok > 0 {
		impNameErr = h.queryRowAs(tid, uid, `select name from departments where tenant_id=$1 and code='IMP1'`, []any{tid}, &impName)
	}
	// case-insensitive external id: same system, different case -> updates the same row
	caseRows := []map[string]string{{"code": "IMPC", "name": "Imported Case", "external_id": "abc-1"}}
	caseRes, caseErr := h.hr.ImportHR(ctx, "departments", "Legacy", "", caseRows, false)
	var sameMapped int64
	_ = h.queryRowAs(tid, uid, `select count(distinct mapped_id) from hr_external_sync where tenant_id=$1 and system='Legacy' and entity='departments' and lower(external_id)='abc-1'`, []any{tid}, &sameMapped)
	var mapRows int64
	_ = h.queryRowAs(tid, uid, `select count(*) from hr_external_sync where tenant_id=$1 and system='Legacy' and entity='departments' and lower(external_id)='abc-1'`, []any{tid}, &mapRows)
	p.set("hr.import", impErr == nil && impRes.Ok == 2 && impRes.Failed == 0 && impRes.BatchID != "", "ImportHR ok=%d failed=%d err=%s", impRes.Ok, impRes.Failed, hrErr(impErr))
	p.set("hr.import.normalize", impNameErr == nil && impName == "Imported One", "trimmed department name=%q err=%s", impName, hrErr(impNameErr))
	p.set("hr.import.retry", replayErr == nil && replay.Idempotent && replay.BatchID == impRes.BatchID && replay.Ok == impRes.Ok, "retry idempotent=%v sameBatch=%v err=%s", replay.Idempotent, replay.BatchID == impRes.BatchID, hrErr(replayErr))
	p.set("hr.import.casefold", caseErr == nil && caseRes.Ok == 1 && sameMapped == 1 && mapRows == 1, "case-variant external id mappings=%d distinctMapped=%d ok=%d", mapRows, sameMapped, caseRes.Ok)

	beforeAtomic := h.countAs(tid, uid, `select count(*) from departments where tenant_id=$1`, tid)
	_, atomicErr := h.hr.ImportHR(ctx, "departments", "", "", []map[string]string{{"code": "ATOM1", "name": "Atomic Good"}, {"code": "ATOM2"}}, true)
	afterAtomic := h.countAs(tid, uid, `select count(*) from departments where tenant_id=$1`, tid)
	p.set("hr.import.atomic", atomicErr != nil && beforeAtomic == afterAtomic, "strict import err=%s rowsBefore=%d rowsAfter=%d", hrErr(atomicErr), beforeAtomic, afterAtomic)
	p.set("hr.recovery.atomic", atomicErr != nil && beforeAtomic == afterAtomic, "strict import rolled back: %s rows=%d->%d", hrErr(atomicErr), beforeAtomic, afterAtomic)
	p.set("hr.recovery.retry", replayErr == nil && replay.Idempotent && replay.BatchID == impRes.BatchID, "replayed batch=%s idempotent=%v", replay.BatchID, replay.Idempotent)

	// restart: a fresh service instance on the same store reads the persisted row
	svc2 := &hr.Service{Store: h.store, Meta: h.meta}
	gotAfterRestart, restartErr := svc2.GetEmployee(ctx, empA.ID)
	p.set("hr.recovery.restart", empAErr == nil && restartErr == nil && gotAfterRestart.ID == empA.ID, "fresh service read employee=%v err=%s", gotAfterRestart.ID == empA.ID, hrErr(restartErr))

	// backup and restore a disposable department
	dTmp, _ := h.hr.CreateDepartment(ctx, "Disposable", "DISP", "")
	backupID, backupErr := h.hr.BackupHR(ctx, "gap probe backup")
	delTmpErr := h.execAs(tid, uid, `delete from departments where tenant_id=$1 and id=$2`, tid, dTmp.ID)
	restored, restoreErr := h.hr.RestoreHRBackup(ctx, backupID)
	var present bool
	_ = h.queryRowAs(tid, uid, `select exists(select 1 from departments where tenant_id=$1 and id=$2)`, []any{tid, dTmp.ID}, &present)
	p.set("hr.recovery.backup", backupErr == nil && backupID != "" && delTmpErr == nil && restoreErr == nil && restored > 0 && present, "backup=%v restoreRows=%d present=%v err=%s/%s", backupID != "", restored, present, hrErr(backupErr), hrErr(restoreErr))

	// strict duplicate rejection and identifier normalization
	_, strictErr := h.hr.CreateEmployee(ctx, hr.CreateEmployeeInput{FirstName: "Gap", LastName: "Alpha", Email: "gap.alpha@probe.test", StrictUnique: true})
	idEmp, idErr := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Norm", LastName: "Id", Email: "gap.norm@probe.test", EmployeeNumber: "  GAPID-1  "})
	_, idDupErr := h.hr.CreateEmployee(ctx, hr.CreateEmployeeInput{FirstName: "Norm", LastName: "Other", Email: "gap.norm2@probe.test", EmployeeNumber: "gapid-1", StrictUnique: true})
	dupStrictOK := strictErr != nil && idErr == nil && idEmp.ID != "" && idDupErr != nil
	p.set("hr.import.unique", strictErr != nil, "strict duplicate employee email err=%s", hrErr(strictErr))
	p.set("hr.data.dup_reject", dupStrictOK, "strict duplicate email err=%s duplicate employee number err=%s", hrErr(strictErr), hrErr(idDupErr))

	// duplicate detection and merge keep provenance
	dupA, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Merge", LastName: "One", Email: "gap.merge@probe.test", Phone: "555-9001"})
	dupB, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Merge", LastName: "One", Email: "gap.merge@probe.test", Phone: "555-9001"})
	matches, matchErr := h.hr.FindDuplicateEmployees(ctx, "gap.merge@probe.test", "555-9001", "", "")
	mergeErr := h.hr.MergeEmployees(ctx, dupA.ID, dupB.ID)
	var mergedTo, dupStatus string
	_ = h.queryRowAs(tid, uid, `select coalesce(merged_into::text,''), status from employees where tenant_id=$1 and id=$2`, []any{tid, dupB.ID}, &mergedTo, &dupStatus)
	var dupStill bool
	_ = h.queryRowAs(tid, uid, `select exists(select 1 from employees where tenant_id=$1 and id=$2)`, []any{tid, dupB.ID}, &dupStill)
	p.set("hr.dup.detect", matchErr == nil && len(matches) >= 2, "duplicate matches=%d err=%s", len(matches), hrErr(matchErr))
	p.set("hr.dup.merge", mergeErr == nil && mergedTo == dupA.ID && dupStatus == "terminated" && dupStill, "merge err=%s merged_intoMatch=%v duplicateStatus=%s rowKept=%v", hrErr(mergeErr), mergedTo == dupA.ID, dupStatus, dupStill)
	p.set("hr.dup.generic", dupStrictOK && matchErr == nil && len(matches) >= 2 && mergeErr == nil && mergedTo == dupA.ID && dupStill, "strict=%v matches=%d merge=%s", dupStrictOK, len(matches), hrErr(mergeErr))

	// ---------- export and permissions ----------
	expData, expCSV, expErr := h.hr.ExportHR(ctx, "employees")
	lowCSV := strings.ToLower(expCSV)
	sensitiveLeak := strings.Contains(lowCSV, "salary") || strings.Contains(lowCSV, "bank_last4") || strings.Contains(lowCSV, "national_id") || strings.Contains(lowCSV, "date_of_birth")
	_, _, vExpErr := h.hr.ExportHR(viewerCtx, "employees")
	_, _, mExpErr := h.hr.ExportHR(mgrCtx, "employees")
	p.set("hr.export", expErr == nil && len(expData) > 0 && strings.Contains(expCSV, "gap.alpha@probe.test") && !sensitiveLeak, "export rows=%d sensitiveKeys=%v err=%s", len(expData), sensitiveLeak, hrErr(expErr))
	p.set("hr.export.permission", vExpErr != nil && mExpErr != nil, "viewer export err=%s manager export err=%s", hrErr(vExpErr), hrErr(mExpErr))

	// ---------- webhooks, connection, external sync ----------
	whID, whErr := h.hr.RegisterHRWebhook(ctx, "https://example.test/hr-hook", []string{"department.created"})
	delID, delErr := h.hr.DispatchHRWebhook(ctx, "department.created", map[string]any{"code": "IMP1"})
	dels, delsErr := h.hr.ListHRWebhookDeliveries(ctx)
	connID, connErr := h.hr.ConnectExternalSystem(ctx, "LegacyHR")
	p.set("hr.integration.webhook", whErr == nil && whID != "" && delErr == nil && delID != "" && delsErr == nil && len(dels) > 0, "webhook=%v delivery=%v rows=%d err=%s/%s", whID != "", delID != "", len(dels), hrErr(whErr), hrErr(delErr))
	p.set("hr.integration.connect", connErr == nil && connID != "", "external connection err=%s", hrErr(connErr))
	mapped1, syncErr1 := h.hr.SyncExternalRecord(ctx, "ExtSys", "departments", "Sync-A", map[string]string{"code": "SYNC1", "name": "Synced One"})
	mapped2, syncErr2 := h.hr.SyncExternalRecord(ctx, "ExtSys", "departments", "sync-a", map[string]string{"code": "SYNC1", "name": "Synced One"})
	var syncRows int64
	_ = h.queryRowAs(tid, uid, `select count(*) from departments where tenant_id=$1 and id=$2`, []any{tid, mapped1}, &syncRows)
	p.set("hr.integration.sync", syncErr1 == nil && mapped1 != "" && syncErr2 == nil && mapped1 == mapped2 && syncRows == 1, "sync mapped=%v same=%v rows=%d err=%s/%s", mapped1 != "", mapped1 == mapped2, syncRows, hrErr(syncErr1), hrErr(syncErr2))

	// ---------- notifications and alerts ----------
	notifKey := "gap-notify-" + h.uniq()
	notifID, notifErr := h.hr.SendNotification(ctx, hr.NotificationInput{RecipientUserID: mgr, Kind: "org_change", Subject: "Organization changed", Body: "A department changed", DedupeKey: notifKey})
	notifAgain, _ := h.hr.SendNotification(ctx, hr.NotificationInput{RecipientUserID: mgr, Kind: "org_change", Subject: "Organization changed", Body: "A department changed", DedupeKey: notifKey})
	nList, nListErr := h.hr.ListNotifications(mgrCtx)
	ackErr := h.hr.AcknowledgeNotification(mgrCtx, notifID)
	p.set("hr.notify", notifErr == nil && notifID != "" && notifAgain == notifID && nListErr == nil && len(nList) > 0 && ackErr == nil, "notification=%v deduped=%v list=%d ack=%s err=%s", notifID != "", notifAgain == notifID, len(nList), hrErr(ackErr), hrErr(notifErr))

	alertKey := "gap-alert-" + h.uniq()
	alert1, created1, alertErr1 := h.hr.RaiseHRAlert(ctx, "contract_expiring", "warning", "Contract expiring", "detail", alertKey)
	alert2, created2, alertErr2 := h.hr.RaiseHRAlert(ctx, "contract_expiring", "warning", "Contract expiring", "detail", alertKey)
	closeAlertErr := h.hr.CloseHRAlert(ctx, alert1, "renewed and evidence attached")
	var alertStatus string
	_ = h.queryRowAs(tid, uid, `select status from hr_alerts where tenant_id=$1 and id=$2`, []any{tid, alert1}, &alertStatus)
	alerts, alertsErr := h.hr.ListHRAlerts(ctx)
	p.set("hr.alert", alertErr1 == nil && created1 && alert1 != "" && alertErr2 == nil && !created2 && alert2 == alert1 && alertsErr == nil && len(alerts) > 0, "alert=%v secondCreated=%v same=%v list=%d", alert1 != "", created2, alert2 == alert1, len(alerts))
	p.set("hr.data.alertdedup", alertErr1 == nil && created1 && !created2 && alert2 == alert1, "dedupe key returned same alert=%v secondCreated=%v", alert2 == alert1, created2)
	p.set("hr.alert.close", closeAlertErr == nil && alertStatus == "resolved", "alert close err=%s status=%s", hrErr(closeAlertErr), alertStatus)

	// ---------- delegation, joint authority, permissions ----------
	mgr2 := h.mkUser(tid, "manager")
	delgID, delgErr := h.hr.CreateDelegation(mgrCtx, hr.DelegationInput{FromUserID: mgr, ToUserID: mgr2, Scope: "department:" + dA.ID, StartsOn: today, EndsOn: twoWeeks})
	activeNow, _ := h.hr.DelegationActive(mgrCtx, mgr, mgr2, "department:"+dA.ID, today)
	_, oldDelgErr := h.hr.CreateDelegation(mgrCtx, hr.DelegationInput{FromUserID: mgr, ToUserID: mgr2, Scope: "department:" + dB.ID, StartsOn: fiveDaysAgo, EndsOn: yesterday})
	oldActive, _ := h.hr.DelegationActive(mgrCtx, mgr, mgr2, "department:"+dB.ID, today)
	_, exceedErr := h.hr.CreateDelegation(mgrCtx, hr.DelegationInput{FromUserID: mgr, ToUserID: mgr2, Scope: "all", StartsOn: today, EndsOn: twoWeeks})
	revErr := h.hr.RevokeDelegation(ctx, delgID)
	afterRevoke, _ := h.hr.DelegationActive(mgrCtx, mgr, mgr2, "department:"+dA.ID, today)
	p.set("hr.delegation", delgErr == nil && delgID != "" && activeNow && oldDelgErr == nil && !oldActive && exceedErr != nil && revErr == nil && !afterRevoke, "delegation active=%v expiredActive=%v exceedErr=%s revokedActive=%v", activeNow, oldActive, hrErr(exceedErr), afterRevoke)
	cnt1, done1, j1 := h.hr.ApproveJointly(mgrCtx, "offer", "gap-ref-"+h.uniq(), mgr, 2)
	// use the same ref for the second approver
	// (call again with same ref through a stable variable)
	_ = cnt1
	_ = done1
	_ = j1
	jointRef := "gap-joint-" + h.uniq()
	jc1, jd1, je1 := h.hr.ApproveJointly(mgrCtx, "offer", jointRef, mgr, 2)
	jc2, jd2, je2 := h.hr.ApproveJointly(mgrCtx, "offer", jointRef, mgr2, 2)
	p.set("hr.joint", je1 == nil && je2 == nil && jc1 == 1 && !jd1 && jc2 == 2 && jd2, "joint approvals count=%d complete=%v then count=%d complete=%v", jc1, jd1, jc2, jd2)

	permErr := h.hr.SetPermissionRule(ctx, "manager", "department", "department", dA.ID, true, false)
	allowChild, _ := h.hr.PermissionAllows(ctx, "manager", "department", dB.ID)
	dRoot, _ := h.hr.CreateDepartment(ctx, "Gap Root", "GAPR", "")
	_ = h.execAs(tid, uid, `update departments set parent_id=null where tenant_id=$1 and id=$2`, tid, dB.ID)
	_ = h.execAs(tid, uid, `update departments set parent_id=$3 where tenant_id=$1 and id=$2`, tid, dB.ID, dRoot.ID)
	allowAfterMove, _ := h.hr.PermissionAllows(ctx, "manager", "department", dB.ID)
	p.set("hr.permission.inherit", permErr == nil && allowChild && !allowAfterMove, "parent rule covers child=%v after moving out=%v", allowChild, allowAfterMove)

	// viewer is not allowed to create organisation data
	_, viewerErr := h.hr.CreateDepartment(viewerCtx, "Viewer Dept", "VWRG", "")
	p.set("hr.auth.viewer", viewerErr != nil, "viewer CreateDepartment err=%s", hrErr(viewerErr))

	// ---------- bulk operations ----------
	bulkKey := "gap-bulk-" + h.uniq()
	bulkRows := []map[string]string{{"code": "BKP1", "name": "Bulk One"}, {"code": "BKP2", "name": "Bulk Two"}}
	bRes, bErr := h.hr.BulkCreateDepartments(ctx, bulkRows, bulkKey)
	bRes2, bErr2 := h.hr.BulkCreateDepartments(ctx, bulkRows, bulkKey)
	bID1, bID2 := "", ""
	_ = h.queryRowAs(tid, uid, `select id::text from departments where tenant_id=$1 and code='BKP1'`, []any{tid}, &bID1)
	_ = h.queryRowAs(tid, uid, `select id::text from departments where tenant_id=$1 and code='BKP2'`, []any{tid}, &bID2)
	renamed := 0
	var rnErr error
	if bID1 != "" && bID2 != "" {
		renamed, rnErr = h.hr.BulkUpdateDepartments(ctx, []string{bID1, bID2}, "X-", "")
	}
	_, btErr := h.hr.BulkTransferEmployees(ctx, []string{empA.ID, empB.ID}, dA.ID, "2026-02-01")
	bulkTempEmp, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Bulk", LastName: "Atomic", Email: "gap.bulk@probe.test"})
	_, bulkAtomicErr := h.hr.BulkTransferEmployees(ctx, []string{bulkTempEmp.ID, "00000000-0000-0000-0000-000000000000"}, dB.ID, "2026-02-01")
	var bulkTempDept string
	_ = h.queryRowAs(tid, uid, `select coalesce(department_id::text,'') from employees where tenant_id=$1 and id=$2`, []any{tid, bulkTempEmp.ID}, &bulkTempDept)
	p.set("hr.bulk", bErr == nil && bRes.Ok == 2 && bErr2 == nil && bRes2.Idempotent && rnErr == nil && renamed == 2 && btErr == nil, "bulk create ok=%d retryIdempotent=%v renamed=%d transferErr=%s", bRes.Ok, bRes2.Idempotent, renamed, hrErr(btErr))
	p.set("hr.bulk.retry", bErr2 == nil && bRes2.Idempotent && bRes2.BatchID == bRes.BatchID, "bulk retry batch=%s idempotent=%v", bRes2.BatchID, bRes2.Idempotent)
	p.set("hr.bulk.atomic", bulkAtomicErr != nil && bulkTempDept == "", "bulk transfer with bad id err=%s untouched=%v", hrErr(bulkAtomicErr), bulkTempDept == "")

	// ---------- translation ----------
	trErr := h.hr.SetTranslation(ctx, "department", dA.ID, "fr", "name", "Département Écart")
	gotTr, _ := h.hr.GetTranslation(ctx, "department", dA.ID, "fr", "name")
	foundTr, foundErr := h.hr.SearchDepartmentsLocalized(ctx, "fr", "écart")
	p.set("hr.locale", trErr == nil && gotTr == "Département Écart" && foundErr == nil && len(foundTr) > 0, "translation=%q localizedSearch=%d err=%s/%s", gotTr, len(foundTr), hrErr(trErr), hrErr(foundErr))

	// ---------- simulation ----------
	beforeSim := h.countAs(tid, uid, `select count(*) from employees where tenant_id=$1`, tid)
	simRes, simErr := h.hr.SimulateOrganization(ctx, "gap simulation", "merge", map[string]any{"source_entity_id": entA.ID})
	afterSim := h.countAs(tid, uid, `select count(*) from employees where tenant_id=$1`, tid)
	p.set("org.simulation", simErr == nil && simRes["headcount_before"] != nil && simRes["applied"] == false && beforeSim == afterSim, "simulation err=%s applied=%v headcountBefore=%d after=%d", hrErr(simErr), simRes["applied"], beforeSim, afterSim)

	// ---------- retention, legal hold, consent, DSR ----------
	dHold, _ := h.hr.CreateDepartment(ctx, "Hold Dept", "HOLD", "")
	holdID, holdErr := h.hr.PlaceLegalHold(ctx, "department", dHold.ID, "litigation")
	delHeldErr := h.hr.DeleteDepartmentProtected(ctx, dHold.ID)
	releaseErr := h.hr.ReleaseLegalHold(ctx, holdID)
	delFreeErr := h.hr.DeleteDepartmentProtected(ctx, dHold.ID)
	p.set("hr.data.legalhold", holdErr == nil && holdID != "" && delHeldErr != nil && releaseErr == nil && delFreeErr == nil, "legal hold blocks delete=%v release=%s deleteAfterRelease=%s", delHeldErr != nil, hrErr(releaseErr), hrErr(delFreeErr))
	retErr := h.hr.SetRetentionPolicy(ctx, "employees", 84, "labour record retention")
	p.set("hr.data.retention", retErr == nil, "retention policy err=%s", hrErr(retErr))
	consID, consErr := h.hr.RecordConsent(ctx, "employee", empA.ID, "payroll_processing", true, "probe consent evidence")
	var consentStatus string
	_ = h.queryRowAs(tid, uid, `select consent_status from employees where tenant_id=$1 and id=$2`, []any{tid, empA.ID}, &consentStatus)
	p.set("hr.data.consent", consErr == nil && consID != "" && consentStatus == "granted", "consent=%v employeeConsentStatus=%q err=%s", consID != "", consentStatus, hrErr(consErr))

	dsrID, dsrErr := h.hr.RequestDataSubject(ctx, "employee", empB.ID, "access", "subject access request")
	dsrCompleteErr := h.hr.CompleteDataSubjectRequest(ctx, dsrID, "exported employee record")
	var dsrStatus string
	_ = h.queryRowAs(tid, uid, `select status from hr_data_subject_requests where tenant_id=$1 and id=$2`, []any{tid, dsrID}, &dsrStatus)
	empHeld, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Held", LastName: "Worker", Email: "gap.held@probe.test"})
	empHoldID, _ := h.hr.PlaceLegalHold(ctx, "employee", empHeld.ID, "case preservation")
	erID, _ := h.hr.RequestDataSubject(ctx, "employee", empHeld.ID, "erasure", "erase employee")
	erBlocked := h.hr.CompleteDataSubjectRequest(ctx, erID, "erase")
	relEmpErr := h.hr.ReleaseLegalHold(ctx, empHoldID)
	erDone := h.hr.CompleteDataSubjectRequest(ctx, erID, "erase")
	p.set("hr.data.dsr", dsrErr == nil && dsrID != "" && dsrCompleteErr == nil && dsrStatus == "completed" && erBlocked != nil && relEmpErr == nil && erDone == nil, "accessStatus=%s erasureBlockedByHold=%v afterRelease=%s err=%s", dsrStatus, erBlocked != nil, hrErr(erDone), hrErr(dsrErr))

	// ---------- locked period and timezone ----------
	lockErr := h.hr.LockHRPeriod(ctx, "2025-01-01", "2025-12-31", "closed historical year")
	_, backErr := h.hr.ProposeChange(ctx, hr.ChangeInput{EmployeeID: empA.ID, Kind: "department", EffectiveFrom: "2025-06-01", Value: dA.ID, Reason: "backdated"})
	_, openChangeErr := h.hr.ProposeChange(ctx, hr.ChangeInput{EmployeeID: empA.ID, Kind: "department", EffectiveFrom: "2026-07-01", Value: dA.ID, Reason: "future"})
	tzDate, tzErr := h.hr.EffectiveDateForTimezone(ctx, "Africa/Banjul", time.Date(2026, 6, 1, 23, 30, 0, 0, time.UTC))
	p.set("hr.life.lockedperiod", lockErr == nil && backErr != nil && openChangeErr == nil, "lock=%s backdated change err=%s open change err=%s", hrErr(lockErr), hrErr(backErr), hrErr(openChangeErr))
	p.set("hr.life.timezone", tzErr == nil && tzDate == "2026-06-02", "2026-06-01T23:30Z in Africa/Banjul = %q err=%s", tzDate, hrErr(tzErr))

	// ---------- agent proposals ----------
	agentUser := h.mkUser(tid, "manager")
	aCtx := ctxAgent(tid, agentUser, "manager")
	_, agDirectErr := h.hr.CreateDepartment(aCtx, "Agent Direct", "AGDIRG", "")
	agPropID, agPropErr := h.hr.CreateAgentProposal(aCtx, "create_department", "Propose new unit", map[string]any{"name": "Agent Proposed Unit", "code": "AGPROP"})
	var agPropBefore bool
	_ = h.queryRowAs(tid, uid, `select exists(select 1 from departments where tenant_id=$1 and code='AGPROP')`, []any{tid}, &agPropBefore)
	agDecideAgentErr := h.hr.DecideAgentProposal(aCtx, agPropID, true, "self approve")
	agDecideHumanErr := h.hr.DecideAgentProposal(ctx, agPropID, true, "approved by admin")
	var agPropAfter bool
	_ = h.queryRowAs(tid, uid, `select exists(select 1 from departments where tenant_id=$1 and code='AGPROP')`, []any{tid}, &agPropAfter)
	p.set("hr.agent.proposal", agPropErr == nil && agPropID != "" && !agPropBefore && agDecideAgentErr != nil && agDecideHumanErr == nil && agPropAfter, "proposal=%v pendingNoStateChange=%v agentDecideErr=%s humanApply=%s applied=%v", agPropID != "", !agPropBefore, hrErr(agDecideAgentErr), hrErr(agDecideHumanErr), agPropAfter)
	p.set("hr.agent.authority", agDirectErr != nil && agDecideAgentErr != nil, "agent direct write err=%s agent self-approve err=%s", hrErr(agDirectErr), hrErr(agDecideAgentErr))

	// ---------- restructure, succession, career ----------
	dSplitSrc, _ := h.hr.CreateDepartment(ctx, "Split Source", "SPLSRC", "")
	eSplit, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Split", LastName: "One", Email: "gap.split@probe.test", DepartmentID: dSplitSrc.ID, LegalEntityID: entA.ID})
	rID, rErr := h.hr.CreateRestructure(ctx, hr.RestructureInput{Kind: "split", Name: "Gap split", SourceEntityID: entA.ID, SourceDeptID: dSplitSrc.ID, EffectiveDate: "2026-03-01", NewEntityCode: "SPLNEW", NewEntityName: "Split New Entity", NewDeptCode: "SPLNEWD", NewDeptName: "Split New Dept"})
	rExecErr := h.hr.ExecuteRestructure(ctx, rID, "SPLNEW", "Split New Entity", "SPLNEWD", "Split New Dept")
	var splitDept, splitEntity string
	_ = h.queryRowAs(tid, uid, `select coalesce(department_id::text,''), coalesce(legal_entity_id::text,'') from employees where tenant_id=$1 and id=$2`, []any{tid, eSplit.ID}, &splitDept, &splitEntity)
	var splitHist int64
	_ = h.queryRowAs(tid, uid, `select count(*) from employee_assignments where tenant_id=$1 and employee_id=$2`, []any{tid, eSplit.ID}, &splitHist)
	var rStatus string
	_ = h.queryRowAs(tid, uid, `select status from hr_org_restructures where tenant_id=$1 and id=$2`, []any{tid, rID}, &rStatus)
	p.set("org.restructure", rErr == nil && rID != "" && rExecErr == nil && splitDept != dSplitSrc.ID && splitDept != "" && splitEntity != entA.ID && splitHist > 0 && rStatus == "executed", "split err=%s/%s movedDept=%v movedEntity=%v historyRows=%d status=%s", hrErr(rErr), hrErr(rExecErr), splitDept != dSplitSrc.ID && splitDept != "", splitEntity != entA.ID, splitHist, rStatus)

	_, spErr := h.hr.CreateSuccessionPlan(ctx, "", empA.ID, empB.ID, "ready_later")
	cpID, cpErr := h.hr.CreateCareerPath(ctx, "Gap path", "probe career path", []hr.CareerStep{{RoleTitle: "Analyst", ExperienceMonths: 12}, {RoleTitle: "Senior", ExperienceMonths: 24}})
	p.set("hr.succession", spErr == nil, "succession plan err=%s", hrErr(spErr))
	p.set("hr.career", cpErr == nil && cpID != "", "career path err=%s", hrErr(cpErr))

	// ---------- cross-border ----------
	cbEmp, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Cross", LastName: "Border", Email: "gap.cb@probe.test"})
	cbID, cbErr := h.hr.RequestCrossBorder(ctx, cbEmp.ID, "GM", "WP-001", "2027-01-01", "TAX-REG-1")
	cbAppErr := h.hr.ApproveCrossBorder(ctx, cbID)
	_, cbNoPermitErr := h.hr.RequestCrossBorder(ctx, cbEmp.ID, "GM", "", "2027-01-01", "")
	p.set("hr.life.crossborder", cbErr == nil && cbID != "" && cbAppErr == nil && cbNoPermitErr != nil, "cross-border err=%s approve=%s missing permit err=%s", hrErr(cbErr), hrErr(cbAppErr), hrErr(cbNoPermitErr))

	// ---------- onboarding plans, portal, equipment, cancel/defer/rehire, duplicate, tenant ----------
	onbEmp, onbEmpErr := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Onb", LastName: "Gap", Email: "gap.onb@probe.test", StartDate: "2026-06-01"})
	planID, planErr := h.hr.CreateOnboardingPlan(ctx, hr.OnboardingPlanInput{EmployeeID: onbEmp.ID, Kind: "onboarding", StartsOn: "2026-06-01"})
	planID2, planErr2 := h.hr.CreateOnboardingPlan(ctx, hr.OnboardingPlanInput{EmployeeID: onbEmp.ID, Kind: "onboarding", StartsOn: "2026-06-01"})
	var planCount int64
	_ = h.queryRowAs(tid, uid, `select count(*) from hr_onboarding_plans where tenant_id=$1 and employee_id=$2 and status not in ('cancelled','completed')`, []any{tid, onbEmp.ID}, &planCount)
	p.set("hr.onboard.dup", onbEmpErr == nil && planErr == nil && planID != "" && planErr2 == nil && planID == planID2 && planCount == 1, "duplicate plan request returned same=%v activePlans=%d err=%s/%s", planID == planID2, planCount, hrErr(planErr), hrErr(planErr2))
	assetID, assetErr := h.hr.ProvisionOnboardingAsset(ctx, planID, "laptop", "LAP-001", "IT")
	portalErr := h.hr.ProvisionOnboardingPortal(ctx, planID)
	var welcome, portal bool
	_ = h.queryRowAs(tid, uid, `select welcome_sent, portal_provisioned from hr_onboarding_plans where tenant_id=$1 and id=$2`, []any{tid, planID}, &welcome, &portal)
	p.set("hr.onboard.portal", portalErr == nil && welcome && portal, "portal welcome=%v provisioned=%v err=%s", welcome, portal, hrErr(portalErr))
	p.set("hr.onboard.equipment", assetErr == nil && assetID != "", "equipment asset=%v err=%s", assetID != "", hrErr(assetErr))
	cancelErr := h.hr.CancelOnboardingPlan(ctx, planID, "candidate declined")
	plan3, plan3Err := h.hr.CreateOnboardingPlan(ctx, hr.OnboardingPlanInput{EmployeeID: onbEmp.ID, Kind: "onboarding", StartsOn: "2026-07-01"})
	deferErr := h.hr.DeferOnboardingPlan(ctx, plan3, "2026-08-01")
	_ = h.execAs(tid, uid, `update employees set status='terminated', end_date=current_date where tenant_id=$1 and id=$2`, tid, onbEmp.ID)
	reID, reErr := h.hr.RehireOnboarding(ctx, onbEmp.ID, "2026-09-01")
	var onbStatus string
	_ = h.queryRowAs(tid, uid, `select status from employees where tenant_id=$1 and id=$2`, []any{tid, onbEmp.ID}, &onbStatus)
	p.set("hr.onboard.cancel", cancelErr == nil && plan3Err == nil && plan3 != "" && deferErr == nil && reErr == nil && reID != "" && onbStatus == "active", "cancel=%s newPlan=%v defer=%s rehire=%s status=%s", hrErr(cancelErr), plan3 != "", hrErr(deferErr), hrErr(reErr), onbStatus)
	otherSteps, otherStepsErr := h.hr.ListOnboarding(otherCtx, onbEmp.ID)
	var otherPlans int64
	_ = h.queryRowAs(t2, u2, `select count(*) from hr_onboarding_plans where tenant_id=$1 and employee_id=$2`, []any{t2, onbEmp.ID}, &otherPlans)
	_ = otherStepsErr
	p.set("hr.onboard.tenant", len(otherSteps) == 0 && otherPlans == 0, "other tenant sees onboarding steps=%d plans=%d", len(otherSteps), otherPlans)

	// ---------- recruitment channel, consent, tenant ----------
	jobID, jobErr := h.hr.CreateJob(ctx, hr.JobInput{Title: "Gap Role"})
	chID, chErr := h.hr.AddJobChannel(ctx, "careers_site", "Career Site")
	postID, postErr := h.hr.PublishJob(ctx, jobID, "careers_site", "https://example.test/jobs/gap")
	closePostErr := h.hr.CloseJobPosting(ctx, postID)
	_ = jobErr
	p.set("hr.recruit.channel", chErr == nil && chID != "" && postErr == nil && postID != "" && closePostErr == nil, "channel/post err=%s/%s close=%s", hrErr(chErr), hrErr(postErr), hrErr(closePostErr))
	noticeID, noticeErr := h.hr.CreatePrivacyNotice(ctx, "gap-v1", "Gap privacy notice body")
	candID, candErr := h.hr.CreateCandidate(ctx, hr.CandidateInput{JobID: jobID, FirstName: "Consent", LastName: "Gap", Email: "gap.cand@probe.test"})
	consentID, consentErr := h.hr.RecordCandidateConsent(ctx, candID, "recruitment", "gap-v1", true)
	noticeVer, noticeAppErr := h.hr.CandidateApplicableNotice(ctx, candID)
	p.set("hr.recruit.consent", noticeErr == nil && noticeID != "" && candErr == nil && consentErr == nil && consentID != "" && noticeAppErr == nil && noticeVer == "gap-v1", "consent=%v noticeVersion=%q err=%s/%s", consentID != "", noticeVer, hrErr(noticeErr), hrErr(consentErr))
	otherCands, _ := h.hr.ListCandidates(otherCtx, jobID, "")
	seenCand := false
	for _, c := range otherCands {
		if fmt.Sprint(c["id"]) == candID {
			seenCand = true
		}
	}
	p.set("hr.recruit.tenant", !seenCand, "cross-tenant candidate visible=%v", seenCand)

	// ---------- performance feedback, distribution, bias, tenant ----------
	cycID, cycErr := h.hr.CreatePerformanceCycle(ctx, hr.PerformanceCycleInput{Name: "Gap cycle " + h.uniq(), PeriodStart: "2026-01-01", PeriodEnd: "2026-12-31"})
	_, reviewFormErr := h.hr.SetReviewForm(ctx, hr.ReviewInput{CycleID: cycID, EmployeeID: empA.ID, ReviewerID: empB.ID, ReviewerKind: "manager", Rating: 4, Summary: "Solid"})
	fbID, fbErr := h.hr.RequestFeedback(ctx, hr.FeedbackInput{FromEmployeeID: empB.ID, ToEmployeeID: empA.ID, Kind: "peer", RequestNote: "please comment"})
	fbRespErr := h.hr.RespondFeedback(ctx, fbID, "Great collaboration")
	fbList, fbListErr := h.hr.ListFeedback(ctx, empA.ID)
	o2oID, o2oErr := h.hr.ScheduleOneToOne(ctx, empB.ID, empA.ID, "2026-06-15", "Monthly check-in")
	p.set("hr.perf.feedback", fbErr == nil && fbID != "" && fbRespErr == nil && fbListErr == nil && len(fbList) > 0 && o2oErr == nil && o2oID != "", "feedback=%v response=%s list=%d oneToOne=%s", fbID != "", hrErr(fbRespErr), len(fbList), hrErr(o2oErr))
	bandErr := h.hr.UpsertRatingDistribution(ctx, cycID, []hr.RatingBand{{Band: "1-2", MinPct: 0, MaxPct: 20}, {Band: "3", MinPct: 0, MaxPct: 60}, {Band: "4-5", MinPct: 20, MaxPct: 80}})
	dist, distErr := h.hr.CheckRatingDistribution(ctx, cycID)
	p.set("hr.perf.distribution", cycErr == nil && cycID != "" && bandErr == nil && distErr == nil && dist["total_reviews"] != nil && dist["small_group_exempt"] == true, "distribution err=%s/%s total=%v exempt=%v", hrErr(bandErr), hrErr(distErr), dist["total_reviews"], dist["small_group_exempt"])
	bias, biasErr := h.hr.RecordBiasCheck(ctx, cycID, "department")
	p.set("hr.perf.bias", biasErr == nil && bias != nil, "bias check err=%s", hrErr(biasErr))
	otherRevs, _ := h.hr.ListReviews(otherCtx, cycID, empA.ID)
	p.set("hr.perf.tenant", len(otherRevs) == 0, "cross-tenant performance reviews visible=%d", len(otherRevs))
	_ = reviewFormErr

	// ---------- analytics ----------
	risk, riskErr := h.hr.PredictAttritionRisk(ctx, empA.ID)
	sent, sentErr := h.hr.AnalyzeSentiment(ctx, "The manager was supportive and fair; the process was good.")
	p.set("hr.intel.predict", riskErr == nil && risk["score"] != nil && sentErr == nil && sent["sentiment"] == "positive", "risk=%v sentiment=%v err=%s/%s", risk["risk"], sent["sentiment"], hrErr(riskErr), hrErr(sentErr))

	// ---------- cases: investigation, witnesses, evidence, hearing, sanction, mediation, correspondence ----------
	caseEmp, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Case", LastName: "Gap", Email: "gap.case@probe.test"})
	caseID, cErr := h.hr.CreateCase(ctx, hr.CaseInput{Kind: "grievance", Title: "Gap full case " + h.uniq(), Detail: "full detail", EmployeeID: caseEmp.ID, DueOn: "2026-06-01"})
	invID, invErr := h.hr.OpenCaseInvestigation(ctx, caseID, "Interview witnesses and collect evidence", uid)
	witID, witErr := h.hr.AddCaseWitness(ctx, caseID, "Witness One", "w@probe.test")
	stmtErr := h.hr.RecordWitnessStatement(ctx, witID, "Saw the incident")
	evID, evErr := h.hr.AddCaseEvidence(ctx, caseID, "document", "Email thread", "ref://mail/1", "")
	hearID, hearErr := h.hr.ScheduleCaseHearing(ctx, caseID, "2026-06-10", "Panel A")
	sanID, sanErr := h.hr.RecordCaseSanction(ctx, caseID, "written_warning", "Final written warning", "2026-06-15")
	medID, medErr := h.hr.MediateCase(ctx, caseID, "External mediator", "2026-06-05", "Agreed settlement")
	corrID, corrErr := h.hr.SendCaseCorrespondence(ctx, caseID, "outbound", "employee@probe.test", "Acknowledgement", "We received your case")
	p.set("hr.case.investigation", cErr == nil && caseID != "" && invErr == nil && invID != "", "case=%v investigation=%v err=%s/%s", caseID != "", invID != "", hrErr(cErr), hrErr(invErr))
	p.set("hr.case.witness", witErr == nil && witID != "" && stmtErr == nil, "witness=%v statement=%s", witID != "", hrErr(stmtErr))
	p.set("hr.case.evidence", evErr == nil && evID != "", "evidence=%v err=%s", evID != "", hrErr(evErr))
	p.set("hr.case.hearing", hearErr == nil && hearID != "", "hearing=%v err=%s", hearID != "", hrErr(hearErr))
	p.set("hr.case.sanction", sanErr == nil && sanID != "", "sanction=%v err=%s", sanID != "", hrErr(sanErr))
	p.set("hr.case.mediation", medErr == nil && medID != "", "mediation=%v err=%s", medID != "", hrErr(medErr))
	p.set("hr.case.correspondence", corrErr == nil && corrID != "", "correspondence=%v err=%s", corrID != "", hrErr(corrErr))

	// appeal review
	appealID, _ := h.hr.CreateCase(ctx, hr.CaseInput{Kind: "appeal", Title: "Gap appeal " + h.uniq(), Detail: "appeal detail"})
	appRevErr := h.hr.ReviewCaseAppeal(ctx, appealID, true, "upheld on review")
	p.set("hr.case.appealreview", appealID != "" && appRevErr == nil, "appeal review err=%s", hrErr(appRevErr))

	// protected disclosure, anonymity, retaliation
	wbTitle := "Protected disclosure " + h.uniq()
	wbID, wbErr := h.hr.FileProtectedDisclosure(ctx, hr.CaseInput{Title: wbTitle, Detail: "anonymous report"})
	retalErr := h.hr.FlagCaseRetaliation(ctx, wbID, "shift removed after report")
	var wbAnon, wbWithheld, wbProtected, wbRetal bool
	var wbReporter, wbOpener string
	_ = h.queryRowAs(tid, uid, `select anonymous, withheld_identity, coalesce(reporter_id::text,''), coalesce(opened_by::text,'') from hr_cases where tenant_id=$1 and id=$2`, []any{tid, wbID}, &wbAnon, &wbWithheld, &wbReporter, &wbOpener)
	_ = h.queryRowAs(tid, uid, `select protected_disclosure, retaliation_flag from hr_case_whistleblower where tenant_id=$1 and case_id=$2`, []any{tid, wbID}, &wbProtected, &wbRetal)
	wbGet, wbGetErr := h.hr.GetCase(ctx, wbID)
	getOpener := fmt.Sprint(wbGet["opened_by"])
	wbLogs, _ := h.hr.CaseAccessLog(ctx, wbID)
	anonLog := true
	for _, l := range wbLogs {
		if fmt.Sprint(l["action"]) == "create" && fmt.Sprint(l["user_id"]) != "" {
			anonLog = false
		}
	}
	p.set("hr.case.whistleblower", wbErr == nil && wbID != "" && retalErr == nil && wbProtected && wbRetal, "disclosure err=%s retaliation=%s protected=%v flagged=%v", hrErr(wbErr), hrErr(retalErr), wbProtected, wbRetal)
	p.set("hr.case.anonymous", wbErr == nil && wbAnon && wbWithheld && wbReporter == "" && wbOpener == "" && wbGetErr == nil && getOpener == "" && anonLog, "anonymous=%v withheld=%v reporterEmpty=%v getOpenedBy=%q accessLogCreateHidden=%v", wbAnon, wbWithheld, wbReporter == "" && wbOpener == "", getOpener, anonLog)

	// SLA, overdue, extension, escalation
	slaErr := h.hr.SetCaseSLA(ctx, caseID, "2026-06-01", "high")
	overdue, slaEvalErr := h.hr.EvaluateCaseSLA(ctx, caseID, "2026-07-01")
	extID, extReqErr := h.hr.RequestCaseDeadlineExtension(ctx, caseID, "2026-07-15", "more time needed")
	decider := h.mkUser(tid, "admin")
	extDecErr := h.hr.DecideCaseDeadlineExtension(ctxAs(tid, decider, "admin"), extID, true, "approved")
	var newDue, priority string
	_ = h.queryRowAs(tid, uid, `select coalesce(sla_due_at::text,''), priority from hr_cases where tenant_id=$1 and id=$2`, []any{tid, caseID}, &newDue, &priority)
	escCount, escErr := h.hr.EscalateOverdueCases(ctx, "2026-08-01")
	p.set("hr.case.sla", slaErr == nil && slaEvalErr == nil && overdue && extReqErr == nil && extDecErr == nil && newDue == "2026-07-15" && priority == "high", "sla overdue=%v newDue=%s priority=%s err=%s/%s/%s", overdue, newDue, priority, hrErr(slaErr), hrErr(extReqErr), hrErr(extDecErr))
	p.set("hr.case.escalate", escErr == nil && escCount >= 1, "escalated overdue cases=%d err=%s", escCount, hrErr(escErr))

	// duplicate submission and merge
	dupTitle := "Duplicate Gap " + h.uniq()
	dupCaseA, _ := h.hr.CreateCase(ctx, hr.CaseInput{Kind: "grievance", Title: dupTitle, Detail: "same duplicate content", EmployeeID: caseEmp.ID})
	dupCaseB, _ := h.hr.CreateCase(ctx, hr.CaseInput{Kind: "grievance", Title: dupTitle, Detail: "same duplicate content", EmployeeID: caseEmp.ID})
	var dupCaseCount int64
	_ = h.queryRowAs(tid, uid, `select count(*) from hr_cases where tenant_id=$1 and title=$2 and detail='same duplicate content'`, []any{tid, dupTitle}, &dupCaseCount)
	p.set("hr.case.duplicate", dupCaseA != "" && dupCaseA == dupCaseB && dupCaseCount == 1, "duplicate submission returnedSame=%v rows=%d", dupCaseA == dupCaseB, dupCaseCount)
	keyCaseA, _ := h.hr.CreateCase(ctx, hr.CaseInput{Kind: "grievance", Title: "Keyed " + h.uniq(), Detail: "keyed detail", SubmissionKey: "gap-key-" + h.uniq()})
	keyVal := "gap-key-" + h.uniq()
	keyCaseA, _ = h.hr.CreateCase(ctx, hr.CaseInput{Kind: "grievance", Title: "Keyed " + h.uniq(), Detail: "keyed detail", SubmissionKey: keyVal})
	keyCaseB, _ := h.hr.CreateCase(ctx, hr.CaseInput{Kind: "grievance", Title: "Keyed " + h.uniq(), Detail: "keyed detail", SubmissionKey: keyVal})
	p.set("hr.case.idempotent", keyCaseA != "" && keyCaseA == keyCaseB, "idempotency key returned same case=%v", keyCaseA == keyCaseB)

	mPrimary, _ := h.hr.CreateCase(ctx, hr.CaseInput{Kind: "grievance", Title: "Merge Primary " + h.uniq(), Detail: "primary detail"})
	mDup, _ := h.hr.CreateCase(ctx, hr.CaseInput{Kind: "grievance", Title: "Merge Dup " + h.uniq(), Detail: "duplicate detail"})
	_ = h.hr.AddCaseEvent(ctx, mDup, hr.CaseEventInput{Kind: "note", Body: "dup event body"})
	mergeCaseErr := h.hr.MergeCases(ctx, mPrimary, mDup)
	var mergedInto, mDupStatus string
	_ = h.queryRowAs(tid, uid, `select coalesce(merged_into::text,''), status from hr_cases where tenant_id=$1 and id=$2`, []any{tid, mDup}, &mergedInto, &mDupStatus)
	var movedEv int64
	_ = h.queryRowAs(tid, uid, `select count(*) from hr_case_events where tenant_id=$1 and case_id=$2 and body='dup event body'`, []any{tid, mPrimary}, &movedEv)
	p.set("hr.case.merge", mergeCaseErr == nil && mergedInto == mPrimary && mDupStatus == "closed" && movedEv == 1, "merge err=%s mergedIntoMatch=%v status=%s movedEvents=%d", hrErr(mergeCaseErr), mergedInto == mPrimary, mDupStatus, movedEv)

	// case concurrency: two real goroutines update with the same version; one wins
	concCase, _ := h.hr.CreateCase(ctx, hr.CaseInput{Kind: "grievance", Title: "Concurrency " + h.uniq(), Detail: "concurrency detail"})
	ver, _ := h.hr.CaseVersion(ctx, concCase)
	var wg sync.WaitGroup
	var successes int32
	wg.Add(2)
	for i := 0; i < 2; i++ {
		go func(i int) {
			defer wg.Done()
			if err := h.hr.UpdateCaseOptimistic(ctx, concCase, ver, fmt.Sprintf("Concurrent title %d", i)); err == nil {
				atomic.AddInt32(&successes, 1)
			}
		}(i)
	}
	wg.Wait()
	finalVer, _ := h.hr.CaseVersion(ctx, concCase)
	p.set("hr.gap.concurrency", concCase != "" && successes == 1 && finalVer == ver+1, "concurrent optimistic updates succeeded=%d version=%d->%d", successes, ver, finalVer)

	// case tenant isolation in every batch probe
	_, crossCaseErr := h.hr.GetCase(otherCtx, caseID)
	p.set("hr.case.tenant", crossCaseErr != nil, "cross-tenant GetCase err=%s", hrErr(crossCaseErr))

	// object history and audit trail
	hist, histErr := h.hr.ListHistory(ctx, "", "")
	p.set("hr.audit.history", histErr == nil && len(hist) > 0, "hr_object_history rows=%d err=%s", len(hist), hrErr(histErr))
	_ = mgr2
}
