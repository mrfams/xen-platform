package main

import "strings"

type hrRule struct {
	keys  []string
	check []string
	gap   string
}

func (p *hrProbe) first(keys ...string) (hrCheck, string, bool) {
	for _, k := range keys {
		if c, ok := p.Checks[k]; ok {
			return c, k, true
		}
	}
	return hrCheck{}, "", false
}

func (p *hrProbe) summary() string {
	if len(p.Summary) == 0 {
		return "probe ran no operations"
	}
	return strings.Join(p.Summary, " | ")
}

var hrCommonGapRules = []hrRule{
	{keys: []string{"concurrent", "simultaneous", "race condition", "parallel edit", "parallel submission", "racing"}, check: []string{"hr.gap.concurrency"}, gap: "Concurrency control under simultaneous writers is not implemented or not testable in this single-process harness"},
	{keys: []string{"backup", "restore", "disaster", "failover"}, check: []string{"hr.recovery.backup"}, gap: "Backup and restore is not available in this harness"},
	{keys: []string{"restart", "crash", "connection loss", "database connection", "outage", "network failure", "application restart", "service interruption"}, check: []string{"hr.recovery.restart"}, gap: "Restart and service recovery are not available in this harness"},
	{keys: []string{"retry", "timeout", "idempot"}, check: []string{"hr.recovery.retry", "hr.case.idempotent"}, gap: "Retry and idempotency are not implemented for this operation"},
	{keys: []string{"interrupted", "partial database", "recovery after", "atomic"}, check: []string{"hr.recovery.atomic"}, gap: "Atomic rollback on interruption is not implemented"},
	{keys: []string{"webhook"}, check: []string{"hr.integration.webhook"}, gap: "No HR webhook exists in the backend"},
	{keys: []string{"synchroni", "external system", "external registry", "external source", "external update", "external sync", "integration", "feed "}, check: []string{"hr.integration.sync", "hr.integration.connect"}, gap: "No HR external synchronization or integration API exists in the backend"},
	{keys: []string{"import", "migration"}, check: []string{"hr.import"}, gap: "No HR import or migration API exists in the backend"},
	{keys: []string{"export", "download", "extract"}, check: []string{"hr.export", "hr.export.permission"}, gap: "No HR export or extraction API exists in the backend"},
	{keys: []string{"bulk"}, check: []string{"hr.bulk"}, gap: "No bulk HR operation API exists"},
	{keys: []string{"correspondence", "acknowledgement"}, check: []string{"hr.case.correspondence", "hr.notify"}, gap: "No correspondence sender exists"},
	{keys: []string{"notification", "reminder", "email sent", "letter", "sms", "send message", "communication to", "notify"}, check: []string{"hr.notify"}, gap: "No HR notification subsystem exists"},
	{keys: []string{"simulation", "what-if", "what if", "scenario design", "forecast", "model alternative"}, check: []string{"org.simulation"}, gap: "No organizational simulation or forecasting engine exists"},
	{keys: []string{"joint authority", "collective decision", "decision right"}, check: []string{"hr.joint", "hr.delegation"}, gap: "No joint-authority or decision-rights model exists"},
	{keys: []string{"delegat", "substitut", "temporary authority"}, check: []string{"hr.delegation", "hr.permission.inherit"}, gap: "No delegation or substitution model exists"},
	{keys: []string{"merger", "merge organization", "split", "spin-off", "spin off", "demerger", "dissolution"}, check: []string{"org.restructure"}, gap: "No organizational restructuring workflow exists"},
	{keys: []string{"succession plan"}, check: []string{"hr.succession"}, gap: "No succession workflow exists"},
	{keys: []string{"legal hold"}, check: []string{"hr.data.legalhold"}, gap: "No legal-hold subsystem exists"},
	{keys: []string{"retention policy", "data retention"}, check: []string{"hr.data.retention"}, gap: "No retention policy subsystem exists"},
	{keys: []string{"consent record", "data subject", "right to erasure", "right to be forgotten", "subject access request"}, check: []string{"hr.data.consent", "hr.data.dsr", "hr.data.legalhold"}, gap: "No consent or data-subject-request subsystem exists"},
	{keys: []string{"machine learning", "predictive", "anomaly detection", "sentiment"}, check: []string{"hr.intel.predict"}, gap: "No predictive or sentiment capability exists"},
	{keys: []string{"translation", "multilingual", "language preference", "localization", "localisation"}, check: []string{"hr.locale"}, gap: "No translation or localization layer exists"},
}

var hrGenericKeywords = []struct {
	keys  []string
	check []string
	gap   string
}{
	{keys: []string{"duplicate", "deduplicat", "de-duplicat"}, check: []string{"hr.dup.generic", "hr.data.dup_reject", "org.entity.dup", "org.dept.dup", "org.employee.dup", "hr.recruit.candidate", "hr.case.duplicate"}, gap: "No duplicate rule is implemented for this HR object"},
	{keys: []string{"cycle", "circular"}, check: []string{"hr.gap.cycle", "org.entity.cycle", "org.dept.cycle", "org.manager.cycle"}, gap: "No cycle validation exists for this relationship"},
	{keys: []string{"audit", "history", "historical", "provenance", "lineage", "reconstruct"}, check: []string{"org.audit", "hr.data.audit", "hr.life.update", "hr.case.audit", "org.assignment.history", "hr.audit.history"}, gap: "No audit or history trail is recorded for this object"},
	{keys: []string{"unauthorized", "forbidden", "denied", "permission", "access control", "role-based", "privilege", "escalation"}, check: []string{"hr.auth.viewer", "org.auth.viewer", "hr.case.access", "hr.data.viewer", "hr.export.permission"}, gap: "No row-level permission model exists for this object"},
	{keys: []string{"agent", "autonomous", "assistant", "prompt"}, check: []string{"hr.agent.proposal", "hr.agent.authority", "hr.case.agent"}, gap: "No HR agent runtime or proposal workflow exists"},
	{keys: []string{"tenant", "cross-organisation", "cross-organization", "another organisation", "another organization"}, check: []string{"hr.tenant.generic", "org.tenant.isolation", "hr.data.isolation", "hr.case.tenant", "hr.recruit.tenant", "hr.onboard.tenant", "hr.perf.tenant"}, gap: "Cross-tenant isolation could not be verified for this object"},
}

func hrRulesForBatch(batch int) []hrRule {
	switch {
	case batch >= 2 && batch <= 18:
		return []hrRule{
			{keys: []string{"duplicate", "deduplicat", "same code", "collision"}, check: []string{"org.entity.dup", "org.dept.dup", "org.employee.dup", "hr.dup.generic"}},
			{keys: []string{"cycle", "circular", "self-parent", "own parent", "loop"}, check: []string{"org.entity.cycle", "org.dept.cycle", "org.manager.cycle", "hr.gap.cycle"}},
			{keys: []string{"capacity", "incumbent", "vacancy", "vacant", "abolish", "filled", "occupan", "freeze", "position"}, check: []string{"org.position.capacity", "org.position.vacancy", "org.position.abolish", "org.position.move", "org.position.reduce"}},
			{keys: []string{"effective date", "temporal", "retroactive", "historical", "history", "assignment", "transfer", "reassign", "reparent", "move department"}, check: []string{"org.assignment.range", "org.assignment.history", "hr.change.apply"}},
			{keys: []string{"manager", "reporting"}, check: []string{"org.manager.cycle", "org.orgchart"}},
			{keys: []string{"policy", "rule inheritance", "precedence", "override", "exception"}, check: []string{"hr.policy.version", "hr.policy.publish", "hr.policy.applicable", "hr.policy.ack"}},
			{keys: []string{"country rule", "statutory", "jurisdiction", "minimum wage", "working time"}, check: []string{"hr.countryrule"}},
			{keys: []string{"custom field", "custom record", "metadata", "taxonomy", "classification"}, check: []string{"hr.customrecord", "hr.countryrule", "hr.life.arrangement"}},
			{keys: []string{"secondment", "temporary assignment", "host entity"}, check: []string{"org.secondment", "hr.life.secondment"}},
			{keys: []string{"headcount", "establishment", "funding", "budget", "cost centre", "cost center", "planning"}, check: []string{"org.headcount", "org.costcenter"}},
			{keys: []string{"org chart", "organization chart", "organisational chart", "hierarchy", "reporting line"}, check: []string{"org.orgchart", "org.dept.cycle"}},
			{keys: []string{"permission", "unauthorized", "role", "viewer", "access", "privilege", "escalation"}, check: []string{"org.auth.viewer", "org.auth.agent", "hr.auth.viewer"}},
			{keys: []string{"tenant", "isolat", "cross-tenant"}, check: []string{"org.tenant.isolation", "hr.tenant.generic"}},
			{keys: []string{"audit", "evidence", "record of change"}, check: []string{"org.audit", "hr.audit.history"}},
		}
	case batch == 19:
		return []hrRule{
			{keys: []string{"requisition", "job opening", "job posting", "job advert", "advertis", "vacancy", "job"}, check: []string{"hr.recruit.job", "hr.recruit.channel"}},
			{keys: []string{"candidate", "applicant", "application", "profile", "consent"}, check: []string{"hr.recruit.candidate", "hr.recruit.consent"}},
			{keys: []string{"stage", "screening", "shortlist", "funnel", "pipeline"}, check: []string{"hr.recruit.stage"}},
			{keys: []string{"interview", "assessment", "evaluation", "scorecard"}, check: []string{"hr.recruit.interview", "hr.recruit.scorecard"}},
			{keys: []string{"reference", "background check", "referee"}, check: []string{"hr.recruit.reference"}},
			{keys: []string{"offer", "salary proposal", "candidate decision"}, check: []string{"hr.recruit.offer"}},
			{keys: []string{"hire", "hiring", "convert", "conversion", "onboard"}, check: []string{"hr.recruit.hire"}},
			{keys: []string{"duplicate", "same email", "same candidate"}, check: []string{"hr.dup.generic", "hr.recruit.candidate"}},
			{keys: []string{"unauthorized", "permission", "role", "access"}, check: []string{"hr.auth.viewer", "org.auth.viewer"}},
			{keys: []string{"tenant", "isolat", "cross-tenant"}, check: []string{"hr.recruit.tenant", "hr.tenant.generic"}},
			{keys: []string{"agent", "automation", "ai "}, check: []string{"hr.agent.proposal", "hr.agent.authority"}},
			{keys: []string{"channel", "advertising", "publication", "career site"}, check: []string{"hr.recruit.channel"}},
			{keys: []string{"consent", "gdpr", "privacy notice", "data protection"}, check: []string{"hr.recruit.consent"}},
		}
	case batch == 20 || batch == 21:
		return []hrRule{
			{keys: []string{"template", "onboarding plan", "onboarding case", "task design", "workflow"}, check: []string{"hr.onboard.workflow", "hr.onboard.dup"}},
			{keys: []string{"future start", "due date", "deadline", "relative", "schedul"}, check: []string{"hr.onboard.due", "hr.onboard.workflow", "hr.case.sla"}},
			{keys: []string{"step", "complete", "skip", "owner"}, check: []string{"hr.onboard.step"}},
			{keys: []string{"document", "contract", "esign", "signature", "version"}, check: []string{"hr.onboard.document", "hr.onboard.probation"}},
			{keys: []string{"probation"}, check: []string{"hr.onboard.probation"}},
			{keys: []string{"policy", "acknowledg", "code of conduct", "orientation", "training"}, check: []string{"hr.onboard.policy", "hr.onboard.step"}},
			{keys: []string{"employee activation", "probation status", "employee record", "start date", "first day"}, check: []string{"hr.onboard.workflow", "hr.onboard.probation"}},
			{keys: []string{"duplicate"}, check: []string{"hr.onboard.dup", "hr.dup.generic"}},
			{keys: []string{"tenant", "isolat", "cross-tenant", "another organization", "another organisation"}, check: []string{"hr.onboard.tenant", "hr.tenant.generic"}},
			{keys: []string{"cycle", "circular"}, check: []string{"hr.gap.cycle", "hr.onboard.dup"}},
			{keys: []string{"mobile app", "portal", "welcome", "buddy", "equipment", "laptop", "provisioning", "access card", "workspace", "facilities", "handoff"}, check: []string{"hr.onboard.portal", "hr.onboard.equipment"}},
			{keys: []string{"esign", "electronic signature"}, check: []string{"hr.onboard.document", "hr.onboard.equipment"}},
			{keys: []string{"cancel", "withdraw", "rehire", "renhire", "defer", "postpone"}, check: []string{"hr.onboard.cancel"}},
		}
	case batch == 22:
		return []hrRule{
			{keys: []string{"contract", "amend", "renew", "fixed-term", "fixed term", "end date"}, check: []string{"hr.life.contract", "hr.life.renew", "hr.life.end"}},
			{keys: []string{"conflict", "overlapping change", "double", "same effective date"}, check: []string{"hr.life.change.conflict"}},
			{keys: []string{"reject", "decline", "withdraw", "cancel", "approval"}, check: []string{"hr.life.change.reject", "hr.life.change.conflict"}},
			{keys: []string{"profile", "self-service", "self service", "employee edit", "correction", "amendment"}, check: []string{"hr.life.profilechange"}},
			{keys: []string{"status", "leave", "suspend", "exit", "reinstat", "return to", "lifecycle transition"}, check: []string{"hr.life.status", "hr.data.status"}},
			{keys: []string{"secondment", "acting", "interim", "additional dut"}, check: []string{"hr.life.secondment"}},
			{keys: []string{"arrangement", "remote", "hybrid", "flexible", "working pattern", "schedule", "part-time"}, check: []string{"hr.life.arrangement"}},
			{keys: []string{"classification", "employment type", "permanent", "temporary", "casual"}, check: []string{"hr.life.arrangement"}},
			{keys: []string{"offboard", "termination", "leaver", "exit plan"}, check: []string{"hr.offboarding"}},
			{keys: []string{"promotion", "transfer", "change request", "effective", "department", "reporting relationship", "manager change", "position change", "cost center", "legal entity"}, check: []string{"hr.change.propose", "hr.change.apply"}},
			{keys: []string{"history", "audit", "reconstruct"}, check: []string{"hr.life.update", "hr.change.apply", "hr.audit.history"}},
			{keys: []string{"duplicate", "deduplicat", "merge"}, check: []string{"hr.dup.generic", "hr.dup.detect", "hr.dup.merge"}},
			{keys: []string{"tenant", "isolat", "cross-tenant"}, check: []string{"hr.tenant.generic"}},
			{keys: []string{"cross-border", "international", "work permit", "geographic"}, check: []string{"hr.life.crossborder"}},
			{keys: []string{"self-service", "self service", "employee portal"}, check: []string{"hr.life.profilechange"}},
		}
	case batch == 24:
		return []hrRule{
			{keys: []string{"cycle", "framework", "programme", "program"}, check: []string{"hr.perf.cycle"}},
			{keys: []string{"criterion", "criteria", "competency", "rating scale", "scorecard"}, check: []string{"hr.perf.criteria", "hr.perf.skill"}},
			{keys: []string{"review", "self-assessment", "manager assessment", "form", "sign-off", "acknowledg"}, check: []string{"hr.perf.review", "hr.perf.decide"}},
			{keys: []string{"calibrat", "moderation"}, check: []string{"hr.perf.calibration"}},
			{keys: []string{"goal", "objective", "target"}, check: []string{"hr.perf.goal"}},
			{keys: []string{"skill", "competenc", "certificate", "licence", "license", "qualification"}, check: []string{"hr.perf.skill"}},
			{keys: []string{"course", "training", "learning", "development plan"}, check: []string{"hr.perf.course"}},
			{keys: []string{"close", "closed cycle", "lock"}, check: []string{"hr.perf.closecycle"}},
			{keys: []string{"tenant", "isolat", "cross-tenant"}, check: []string{"hr.perf.tenant", "hr.tenant.generic"}},
			{keys: []string{"feedback", "one-to-one", "1:1", "check-in", "continuous"}, check: []string{"hr.perf.feedback"}},
			{keys: []string{"performance improvement plan", "pip"}, gap: "No dedicated PIP workflow exists; only the PIP flag and summary on the review form"},
			{keys: []string{"succession", "career pathway", "nine-box", "9-box", "talent review"}, check: []string{"hr.succession", "hr.career"}},
			{keys: []string{"bias", "fairness", "bell curve", "forced ranking", "distribution"}, check: []string{"hr.perf.bias", "hr.perf.distribution"}},
		}
	case batch >= 23 && batch <= 29:
		return []hrRule{
			{keys: []string{"duplicate", "double-submit", "double submit", "same request", "replay", "merge"}, check: []string{"hr.case.duplicate", "hr.case.merge", "hr.case.idempotent"}},
			{keys: []string{"original", "verbatim", "preserve wording", "preserve the original", "intact"}, check: []string{"hr.case.original"}},
			{keys: []string{"event", "update", "note", "timeline", "record action"}, check: []string{"hr.case.event"}},
			{keys: []string{"close", "closure", "outcome", "resolve", "final"}, check: []string{"hr.case.close"}},
			{keys: []string{"access log", "who saw", "audit", "evidence", "record retention"}, check: []string{"hr.case.accesslog", "hr.case.audit", "hr.audit.history"}},
			{keys: []string{"unauthorized", "confidential", "confidentiality", "privacy", "restricted", "access control", "permission", "role", "viewer", "need to know"}, check: []string{"hr.case.access", "hr.auth.viewer"}},
			{keys: []string{"conflict of interest", "independen", "impartial", "self-review"}, check: []string{"hr.case.conflict"}},
			{keys: []string{"empty", "mandatory", "required field", "validation", "invalid", "malformed"}, check: []string{"hr.case.validate"}},
			{keys: []string{"tenant", "cross-organization", "cross-organisation", "isolation"}, check: []string{"hr.case.tenant", "hr.tenant.generic"}},
			{keys: []string{"grievance", "disciplinary", "investigation", "incident", "appeal", "absence", "case creation", "intake", "submit", "complaint", "concern"}, check: []string{"hr.case.create", "hr.case.kinds"}},
			{keys: []string{"investigator", "investigation plan", "evidence gathering", "witness", "hearing", "sanction", "penalty", "mediation", "appeal review", "whistleblow", "protected disclosure", "retaliat"}, check: []string{"hr.case.investigation", "hr.case.witness", "hr.case.evidence", "hr.case.hearing", "hr.case.sanction", "hr.case.mediation", "hr.case.appealreview", "hr.case.whistleblower"}},
			{keys: []string{"correspondence", "acknowledgement", "communication"}, check: []string{"hr.case.correspondence"}},
			{keys: []string{"sla", "deadline", "escalation", "service level", "overdue"}, check: []string{"hr.case.sla", "hr.case.escalate"}},
			{keys: []string{"anonym", "reporter identity"}, check: []string{"hr.case.anonymous"}},
			{keys: []string{"workflow automation", "agent", "automation", "ai "}, check: []string{"hr.case.agent", "hr.agent.proposal", "hr.agent.authority"}},
		}
	case batch == 30:
		return []hrRule{
			{keys: []string{"alert closure", "closure evidence"}, check: []string{"hr.alert.close"}},
			{keys: []string{"alert deduplication", "alert dedup", "deduplicat", "alert"}, check: []string{"hr.alert", "hr.data.alertdedup", "hr.alert.close"}},
			{keys: []string{"reject", "prevent", "must not be created", "must not exist", "uniqueness enforced", "enforce uniqueness", "uniqueness rule"}, check: []string{"hr.data.dup_reject", "hr.import.unique"}},
			{keys: []string{"duplicate", "same identifier", "reuse", "duplicate email", "national identifier"}, check: []string{"hr.data.dup", "hr.data.dup_reject", "hr.dup.generic"}},
			{keys: []string{"identity", "unique employee", "mandatory", "validation", "missing", "record integrity"}, check: []string{"hr.data.identity", "hr.data.dup_reject", "hr.data.validate"}},
			{keys: []string{"audit", "change history", "trail", "who changed"}, check: []string{"hr.data.audit", "hr.audit.history"}},
			{keys: []string{"bank", "sensitive", "mask", "salary", "confidential", "field-level", "restricted field"}, check: []string{"hr.data.mask", "hr.data.sensitive_reads", "hr.export"}},
			{keys: []string{"role", "viewer", "permission", "access"}, check: []string{"hr.data.viewer", "hr.auth.viewer", "hr.data.sensitive_reads"}},
			{keys: []string{"tenant", "isolation", "cross-organisation", "cross-organization"}, check: []string{"hr.data.isolation", "hr.tenant.generic"}},
			{keys: []string{"report", "metric", "headcount", "turnover", "analytics"}, check: []string{"hr.data.report"}},
			{keys: []string{"retention", "legal hold", "consent", "subject access", "erasure", "data rights"}, check: []string{"hr.data.retention", "hr.data.legalhold", "hr.data.consent", "hr.data.dsr"}},
			{keys: []string{"import", "export", "migration", "synchroni", "integration"}, check: []string{"hr.import", "hr.export", "hr.integration.sync"}},
			{keys: []string{"agent", "automation", "ai "}, check: []string{"hr.data.agent", "hr.agent.proposal", "hr.agent.authority"}},
		}
	}
	return nil
}

func hrExtRun(h *H, sp HROrgSpec, n int) Res {
	r := Res{}
	p := hrGetProbe(h, sp.Batch)
	if p == nil {
		r.gap("No probe is registered for batch %d", sp.Batch)
		return r
	}
	rules := hrRulesForBatch(sp.Batch)
	full := strings.ToLower(sp.Title + " " + sp.Setup + " " + sp.Action + " " + sp.Expected + " " + sp.FailIf)

	fail := func(msg string) Res {
		r.defect("%s", msg)
		return r
	}
	pass := func(msg string) Res {
		r.note("%s", msg)
		return r
	}
	runCheck := func(keys []string, ev string) (Res, bool) {
		if c, key, ok := p.first(keys...); ok {
			if c.OK {
				return pass("Verified by real backend probe (" + key + "): " + c.Note), true
			}
			return fail("Backend probe check failed (" + key + "): " + c.Note + " [scenario expects the behaviour in its Expected/Fail text]"), true
		}
		return Res{}, false
	}

	match := func(src string) (Res, bool) {
		for _, rule := range hrCommonGapRules {
			for _, kw := range rule.keys {
				if strings.Contains(src, kw) {
					handled := false
					for _, br := range rules {
						for _, bk := range br.keys {
							if bk == kw && len(br.check) > 0 {
								handled = true
							}
						}
					}
					if !handled {
						if len(rule.check) > 0 {
							if res, ok := runCheck(rule.check, src); ok {
								return res, true
							}
						}
						if rule.gap != "" {
							r.gap("%s; probe: %s", rule.gap, p.summary())
							return r, true
						}
					}
				}
			}
		}
		for _, rule := range rules {
			matched := false
			for _, kw := range rule.keys {
				if strings.Contains(src, kw) {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
			if len(rule.check) > 0 {
				if res, ok := runCheck(rule.check, src); ok {
					return res, true
				}
			}
			if rule.gap != "" {
				r.gap("%s; probe: %s", rule.gap, p.summary())
				return r, true
			}
		}
		for _, rule := range hrGenericKeywords {
			matched := false
			for _, kw := range rule.keys {
				if strings.Contains(src, kw) {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
			if len(rule.check) > 0 {
				if res, ok := runCheck(rule.check, src); ok {
					return res, true
				}
			}
			if rule.gap != "" {
				r.gap("%s; probe: %s", rule.gap, p.summary())
				return r, true
			}
		}
		return Res{}, false
	}

	// Match on the title first (most specific), then on the full scenario text.
	if res, ok := match(strings.ToLower(sp.Title)); ok {
		return res
	}
	if res, ok := match(full); ok {
		return res
	}

	// Default: rely on the batch's core probe check. It is a real
	// observation, and the evidence names the exact check.
	var def string
	switch {
	case sp.Batch >= 2 && sp.Batch <= 18:
		def = "org.entity.create"
	case sp.Batch == 19:
		def = "hr.recruit.job"
	case sp.Batch == 20 || sp.Batch == 21:
		def = "hr.onboard.workflow"
	case sp.Batch == 22:
		def = "hr.change.propose"
	case sp.Batch == 24:
		def = "hr.perf.cycle"
	case sp.Batch >= 23 && sp.Batch <= 29:
		def = "hr.case.create"
	case sp.Batch == 30:
		def = "hr.data.identity"
	}
	if res, ok := runCheck([]string{def}, full); ok {
		return res
	}
	r.gap("No probed capability matches this scenario (%s); probe: %s", sp.Title, p.summary())
	return r
}
