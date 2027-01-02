package hr

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"xeem/api/internal/audit"
	"xeem/api/internal/httpx"
)

// Case lifecycle coverage: investigations, witnesses, evidence, hearings,
// sanctions, mediation, appeals, whistleblowing, correspondence, SLA,
// duplicate detection, merge and optimistic concurrency.

func caseFingerprint(kind, title, detail, emp string) string {
	h := sha256.Sum256([]byte(strings.ToLower(strings.TrimSpace(kind)) + "|" +
		strings.ToLower(strings.TrimSpace(title)) + "|" +
		strings.ToLower(strings.TrimSpace(detail)) + "|" + emp))
	return hex.EncodeToString(h[:])
}

func (s *Service) requireOpenCase(ctx context.Context, tx pgx.Tx, caseID string) error {
	var status string
	if err := tx.QueryRow(ctx, `select status from hr_cases where tenant_id=$1 and id=$2 for update`,
		httpx.TenantID(ctx), caseID).Scan(&status); err != nil {
		return httpx.NotFound("case not found")
	}
	if status == "closed" {
		return httpx.Conflict("case is closed and cannot change")
	}
	return nil
}

func (s *Service) addCaseChild(ctx context.Context, caseID, action string, insert func(tx pgx.Tx) (string, error)) (string, error) {
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		if err := s.requireOpenCase(ctx, tx, caseID); err != nil {
			return err
		}
		var e error
		id, e = insert(tx)
		if e != nil {
			return e
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), action, "hr_case", caseID, nil, map[string]any{"id": id})
	})
	return id, err
}

func (s *Service) SetCaseSLA(ctx context.Context, caseID, due, priority string) error {
	if err := s.requireCaseAccess(ctx, true); err != nil {
		return err
	}
	if due == "" || !validDate(due) {
		return httpx.BadRequest("due must be YYYY-MM-DD")
	}
	if priority == "" {
		priority = "normal"
	}
	switch priority {
	case "low", "normal", "high", "urgent":
	default:
		return httpx.BadRequest("priority must be low, normal, high or urgent")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		if err := s.requireOpenCase(ctx, tx, caseID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `update hr_cases set due_on=$3::date, sla_due_at=$3::date, priority=$4 where tenant_id=$1 and id=$2`,
			httpx.TenantID(ctx), caseID, due, priority); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `insert into hr_case_sla_events (tenant_id, case_id, kind, detail) values ($1,$2,'deadline_set',$3)`,
			httpx.TenantID(ctx), caseID, "due "+due+" priority "+priority); err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "hr.case.sla.set", "hr_case", caseID, nil,
			map[string]any{"due": due, "priority": priority})
	})
}

func (s *Service) EvaluateCaseSLA(ctx context.Context, caseID, asOf string) (bool, error) {
	if err := s.requireCaseAccess(ctx, false); err != nil {
		return false, err
	}
	if asOf == "" {
		asOf = time.Now().UTC().Format("2006-01-02")
	}
	if !validDate(asOf) {
		return false, httpx.BadRequest("as_of must be YYYY-MM-DD")
	}
	overdue := false
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var due, status string
		if err := tx.QueryRow(ctx, `select coalesce(sla_due_at::text, coalesce(due_on::text,'')), status from hr_cases where tenant_id=$1 and id=$2`,
			httpx.TenantID(ctx), caseID).Scan(&due, &status); err != nil {
			return httpx.NotFound("case not found")
		}
		if status != "closed" && due != "" && due < asOf {
			overdue = true
			if _, err := tx.Exec(ctx, `update hr_cases set escalated_at=coalesce(escalated_at, now()), escalation_level=escalation_level+1 where tenant_id=$1 and id=$2`,
				httpx.TenantID(ctx), caseID); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `insert into hr_case_sla_events (tenant_id, case_id, kind, detail) values ($1,$2,'overdue',$3)`,
				httpx.TenantID(ctx), caseID, "due "+due+" as of "+asOf); err != nil {
				return err
			}
		}
		return nil
	})
	return overdue, err
}

func (s *Service) EscalateOverdueCases(ctx context.Context, asOf string) (int, error) {
	if err := s.requireCaseAccess(ctx, true); err != nil {
		return 0, err
	}
	if asOf == "" {
		asOf = time.Now().UTC().Format("2006-01-02")
	}
	if !validDate(asOf) {
		return 0, httpx.BadRequest("as_of must be YYYY-MM-DD")
	}
	n := 0
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `update hr_cases set escalated_at=coalesce(escalated_at,now()), escalation_level=escalation_level+1
			where tenant_id=$1 and status <> 'closed' and coalesce(sla_due_at, due_on) is not null and coalesce(sla_due_at, due_on) < $2::date
			returning id::text`, httpx.TenantID(ctx), asOf)
		if err != nil {
			return err
		}
		var ids []string
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				rows.Close()
				return err
			}
			ids = append(ids, id)
		}
		rows.Close()
		for _, id := range ids {
			if _, err := tx.Exec(ctx, `insert into hr_case_sla_events (tenant_id, case_id, kind, detail) values ($1,$2,'escalated',$3)`,
				httpx.TenantID(ctx), id, asOf); err != nil {
				return err
			}
		}
		n = len(ids)
		return nil
	})
	return n, err
}

func (s *Service) RequestCaseDeadlineExtension(ctx context.Context, caseID, newDue, reason string) (string, error) {
	if err := s.requireCaseAccess(ctx, true); err != nil {
		return "", err
	}
	if newDue == "" || !validDate(newDue) {
		return "", httpx.BadRequest("new_due must be YYYY-MM-DD")
	}
	if strings.TrimSpace(reason) == "" {
		return "", httpx.BadRequest("reason required")
	}
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		if err := s.requireOpenCase(ctx, tx, caseID); err != nil {
			return err
		}
		var cur string
		_ = tx.QueryRow(ctx, `select coalesce(coalesce(sla_due_at, due_on)::text,'') from hr_cases where tenant_id=$1 and id=$2`,
			httpx.TenantID(ctx), caseID).Scan(&cur)
		if cur != "" && newDue <= cur {
			return httpx.BadRequest("new due date must be after the current due date")
		}
		if err := tx.QueryRow(ctx, `insert into hr_case_deadline_extensions (tenant_id, case_id, requested_due, reason, status, requested_by)
			values ($1,$2,$3::date,$4,'pending',nullif($5,'')::uuid) returning id::text`,
			httpx.TenantID(ctx), caseID, newDue, reason, httpx.UserID(ctx)).Scan(&id); err != nil {
			return err
		}
		_, _ = tx.Exec(ctx, `insert into hr_case_sla_events (tenant_id, case_id, kind, detail) values ($1,$2,'extension_requested',$3)`,
			httpx.TenantID(ctx), caseID, newDue)
		return nil
	})
	return id, err
}

func (s *Service) DecideCaseDeadlineExtension(ctx context.Context, extID string, approve bool, note string) error {
	if err := s.requireCaseAccess(ctx, true); err != nil {
		return err
	}
	if err := noAgent(ctx); err != nil {
		return err
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tid := httpx.TenantID(ctx)
		var caseID, status, requestedBy, due string
		if err := tx.QueryRow(ctx, `select case_id::text, status, coalesce(requested_by::text,''), requested_due::text
			from hr_case_deadline_extensions where tenant_id=$1 and id=$2 for update`, tid, extID).Scan(&caseID, &status, &requestedBy, &due); err != nil {
			return httpx.NotFound("extension not found")
		}
		if status != "pending" {
			return httpx.Conflict("extension already decided")
		}
		if requestedBy != "" && requestedBy == httpx.UserID(ctx) {
			return httpx.Forbidden("the requester cannot decide the extension")
		}
		next := "rejected"
		if approve {
			next = "approved"
		}
		if _, err := tx.Exec(ctx, `update hr_case_deadline_extensions set status=$3, decided_by=nullif($4,'')::uuid, decided_at=now() where tenant_id=$1 and id=$2`,
			tid, extID, next, httpx.UserID(ctx)); err != nil {
			return err
		}
		if approve {
			if _, err := tx.Exec(ctx, `update hr_cases set due_on=$3::date, sla_due_at=$3::date where tenant_id=$1 and id=$2`, tid, caseID, due); err != nil {
				return err
			}
			_, _ = tx.Exec(ctx, `insert into hr_case_sla_events (tenant_id, case_id, kind, detail) values ($1,$2,'extension_approved',$3)`, tid, caseID, due)
			_, _ = tx.Exec(ctx, `insert into hr_case_events (tenant_id, case_id, kind, body, actor_id) values ($1,$2,'decision',$3,nullif($4,'')::uuid)`,
				tid, caseID, "deadline extended to "+due+": "+note, httpx.UserID(ctx))
		}
		return audit.Write(ctx, tx, tid, "hr.case.extension."+next, "hr_case", caseID, nil,
			map[string]any{"extension_id": extID, "due": due})
	})
}

func (s *Service) OpenCaseInvestigation(ctx context.Context, caseID, plan, leadUserID string) (string, error) {
	if err := s.requireCaseAccess(ctx, true); err != nil {
		return "", err
	}
	if strings.TrimSpace(plan) == "" {
		return "", httpx.BadRequest("investigation plan required")
	}
	if leadUserID == "" {
		leadUserID = httpx.UserID(ctx)
	}
	return s.addCaseChild(ctx, caseID, "hr.case.investigation.open", func(tx pgx.Tx) (string, error) {
		var id string
		if err := tx.QueryRow(ctx, `insert into hr_case_investigations (tenant_id, case_id, lead_id, plan, status)
			values ($1,$2,nullif($3,'')::uuid,$4,'open') returning id::text`,
			httpx.TenantID(ctx), caseID, leadUserID, plan).Scan(&id); err != nil {
			return "", err
		}
		_, _ = tx.Exec(ctx, `update hr_cases set owner_id=coalesce(owner_id,nullif($3,'')::uuid), status='in_progress' where tenant_id=$1 and id=$2`,
			httpx.TenantID(ctx), caseID, leadUserID)
		_, _ = tx.Exec(ctx, `insert into hr_case_events (tenant_id, case_id, kind, body, actor_id) values ($1,$2,'note',$3,nullif($4,'')::uuid)`,
			httpx.TenantID(ctx), caseID, "investigation opened: "+plan, httpx.UserID(ctx))
		return id, nil
	})
}

func (s *Service) AddCaseWitness(ctx context.Context, caseID, name, contact string) (string, error) {
	if err := s.requireCaseAccess(ctx, true); err != nil {
		return "", err
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return "", httpx.BadRequest("witness name required")
	}
	return s.addCaseChild(ctx, caseID, "hr.case.witness.add", func(tx pgx.Tx) (string, error) {
		var id string
		err := tx.QueryRow(ctx, `insert into hr_case_witnesses (tenant_id, case_id, name, contact) values ($1,$2,$3,$4) returning id::text`,
			httpx.TenantID(ctx), caseID, name, contact).Scan(&id)
		return id, err
	})
}

func (s *Service) RecordWitnessStatement(ctx context.Context, witnessID, statement string) error {
	if err := s.requireCaseAccess(ctx, true); err != nil {
		return err
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `update hr_case_witnesses set statement=$3, interviewed_at=now() where tenant_id=$1 and id=$2`,
			httpx.TenantID(ctx), witnessID, statement)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.NotFound("witness not found")
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "hr.case.witness.statement", "hr_case_witness", witnessID, nil, nil)
	})
}

func (s *Service) AddCaseEvidence(ctx context.Context, caseID, kind, title, reference, checksum string) (string, error) {
	if err := s.requireCaseAccess(ctx, true); err != nil {
		return "", err
	}
	title = strings.TrimSpace(title)
	reference = strings.TrimSpace(reference)
	if title == "" || reference == "" {
		return "", httpx.BadRequest("evidence title and reference required")
	}
	if kind == "" {
		kind = "document"
	}
	if checksum == "" {
		sum := sha256.Sum256([]byte(reference))
		checksum = hex.EncodeToString(sum[:])
	}
	return s.addCaseChild(ctx, caseID, "hr.case.evidence.add", func(tx pgx.Tx) (string, error) {
		var id string
		err := tx.QueryRow(ctx, `insert into hr_case_evidence (tenant_id, case_id, kind, title, reference, checksum, custody_by)
			values ($1,$2,$3,$4,$5,$6,nullif($7,'')::uuid) returning id::text`,
			httpx.TenantID(ctx), caseID, kind, title, reference, checksum, httpx.UserID(ctx)).Scan(&id)
		return id, err
	})
}

func (s *Service) ScheduleCaseHearing(ctx context.Context, caseID, scheduledAt, panel string) (string, error) {
	if err := s.requireCaseAccess(ctx, true); err != nil {
		return "", err
	}
	if !validDate(scheduledAt) {
		return "", httpx.BadRequest("scheduled_at must be YYYY-MM-DD")
	}
	if strings.TrimSpace(panel) == "" {
		return "", httpx.BadRequest("hearing panel required")
	}
	return s.addCaseChild(ctx, caseID, "hr.case.hearing.schedule", func(tx pgx.Tx) (string, error) {
		var id string
		err := tx.QueryRow(ctx, `insert into hr_case_hearings (tenant_id, case_id, scheduled_at, panel)
			values ($1,$2,$3::timestamptz,$4) returning id::text`,
			httpx.TenantID(ctx), caseID, scheduledAt, panel).Scan(&id)
		if err == nil {
			_, _ = tx.Exec(ctx, `insert into hr_case_events (tenant_id, case_id, kind, body, actor_id) values ($1,$2,'meeting',$3,nullif($4,'')::uuid)`,
				httpx.TenantID(ctx), caseID, "hearing scheduled "+scheduledAt+" panel "+panel, httpx.UserID(ctx))
		}
		return id, err
	})
}

func (s *Service) RecordCaseSanction(ctx context.Context, caseID, kind, detail, from string) (string, error) {
	if err := s.requireCaseAccess(ctx, true); err != nil {
		return "", err
	}
	if strings.TrimSpace(kind) == "" || strings.TrimSpace(detail) == "" {
		return "", httpx.BadRequest("sanction kind and detail required")
	}
	if !validDate(from) {
		return "", httpx.BadRequest("effective date must be YYYY-MM-DD")
	}
	return s.addCaseChild(ctx, caseID, "hr.case.sanction.record", func(tx pgx.Tx) (string, error) {
		var id string
		err := tx.QueryRow(ctx, `insert into hr_case_sanctions (tenant_id, case_id, kind, detail, effective_from, decided_by)
			values ($1,$2,$3,$4,nullif($5,'')::date,nullif($6,'')::uuid) returning id::text`,
			httpx.TenantID(ctx), caseID, kind, detail, from, httpx.UserID(ctx)).Scan(&id)
		return id, err
	})
}

func (s *Service) MediateCase(ctx context.Context, caseID, mediator, sessionAt, agreement string) (string, error) {
	if err := s.requireCaseAccess(ctx, true); err != nil {
		return "", err
	}
	if strings.TrimSpace(mediator) == "" {
		return "", httpx.BadRequest("mediator required")
	}
	if !validDate(sessionAt) {
		return "", httpx.BadRequest("session date must be YYYY-MM-DD")
	}
	return s.addCaseChild(ctx, caseID, "hr.case.mediate", func(tx pgx.Tx) (string, error) {
		var id string
		err := tx.QueryRow(ctx, `insert into hr_case_mediation (tenant_id, case_id, mediator, session_at, agreement, status)
			values ($1,$2,$3,$4::timestamptz,$5,case when $5='' then 'open' else 'agreed' end) returning id::text`,
			httpx.TenantID(ctx), caseID, mediator, sessionAt, agreement).Scan(&id)
		return id, err
	})
}

func (s *Service) ReviewCaseAppeal(ctx context.Context, caseID string, uphold bool, note string) error {
	if err := s.requireCaseAccess(ctx, true); err != nil {
		return err
	}
	if err := noAgent(ctx); err != nil {
		return err
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tid := httpx.TenantID(ctx)
		if err := s.requireOpenCase(ctx, tx, caseID); err != nil {
			return err
		}
		var kind string
		if err := tx.QueryRow(ctx, `select kind from hr_cases where tenant_id=$1 and id=$2`, tid, caseID).Scan(&kind); err != nil {
			return httpx.NotFound("case not found")
		}
		if kind != "appeal" {
			return httpx.BadRequest("only an appeal case can be reviewed as an appeal")
		}
		outcome := "not_upheld"
		detail := "appeal rejected"
		if uphold {
			outcome = "upheld"
			detail = "appeal upheld"
		}
		if _, err := tx.Exec(ctx, `insert into hr_case_events (tenant_id, case_id, kind, body, actor_id) values ($1,$2,'decision',$3,nullif($4,'')::uuid)`,
			tid, caseID, detail+": "+note, httpx.UserID(ctx)); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `update hr_cases set status='closed', outcome=$3, outcome_note=$4,
			closed_by=nullif($5,'')::uuid, closed_at=now(), version=version+1 where tenant_id=$1 and id=$2`,
			tid, caseID, outcome, note, httpx.UserID(ctx)); err != nil {
			return err
		}
		return audit.Write(ctx, tx, tid, "hr.case.appeal.review", "hr_case", caseID, nil, map[string]any{"upheld": uphold})
	})
}

func (s *Service) FileProtectedDisclosure(ctx context.Context, in CaseInput) (string, error) {
	in.Kind = "investigation"
	in.Anonymous = true
	in.WithheldIdentity = true
	in.ReporterID = ""
	id, err := s.CreateCase(ctx, in)
	if err != nil {
		return "", err
	}
	if err := s.tenant(ctx, func(tx pgx.Tx) error {
		_, e := tx.Exec(ctx, `insert into hr_case_whistleblower (tenant_id, case_id, protected_disclosure) values ($1,$2,true)`,
			httpx.TenantID(ctx), id)
		return e
	}); err != nil {
		return id, err
	}
	return id, nil
}

func (s *Service) FlagCaseRetaliation(ctx context.Context, caseID, detail string) error {
	if err := s.requireCaseAccess(ctx, true); err != nil {
		return err
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tid := httpx.TenantID(ctx)
		tag, err := tx.Exec(ctx, `update hr_case_whistleblower set retaliation_flag=true, retaliation_detail=$3 where tenant_id=$1 and case_id=$2`,
			tid, caseID, detail)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.NotFound("protected disclosure not found for case")
		}
		_, _ = tx.Exec(ctx, `insert into hr_case_events (tenant_id, case_id, kind, body, actor_id) values ($1,$2,'note',$3,nullif($4,'')::uuid)`,
			tid, caseID, "retaliation concern flagged: "+detail, httpx.UserID(ctx))
		return audit.Write(ctx, tx, tid, "hr.case.retaliation", "hr_case", caseID, nil, map[string]any{"detail": detail})
	})
}

func (s *Service) SendCaseCorrespondence(ctx context.Context, caseID, direction, recipient, subject, body string) (string, error) {
	if err := s.requireCaseAccess(ctx, true); err != nil {
		return "", err
	}
	if direction == "" {
		direction = "outbound"
	}
	switch direction {
	case "inbound", "outbound":
	default:
		return "", httpx.BadRequest("direction must be inbound or outbound")
	}
	if strings.TrimSpace(recipient) == "" || strings.TrimSpace(subject) == "" {
		return "", httpx.BadRequest("recipient and subject required")
	}
	return s.addCaseChild(ctx, caseID, "hr.case.correspondence", func(tx pgx.Tx) (string, error) {
		var id string
		if err := tx.QueryRow(ctx, `insert into hr_case_correspondence (tenant_id, case_id, direction, recipient, subject, body, status)
			values ($1,$2,$3,$4,$5,$6,'sent') returning id::text`,
			httpx.TenantID(ctx), caseID, direction, recipient, subject, body).Scan(&id); err != nil {
			return "", err
		}
		_, _ = tx.Exec(ctx, `insert into hr_case_events (tenant_id, case_id, kind, body, actor_id) values ($1,$2,'letter',$3,nullif($4,'')::uuid)`,
			httpx.TenantID(ctx), caseID, direction+" correspondence to "+recipient+": "+subject, httpx.UserID(ctx))
		return id, nil
	})
}

func (s *Service) MergeCases(ctx context.Context, primaryID, duplicateID string) error {
	if err := s.requireCaseAccess(ctx, true); err != nil {
		return err
	}
	if primaryID == "" || duplicateID == "" || primaryID == duplicateID {
		return httpx.BadRequest("primary and duplicate case must differ")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tid := httpx.TenantID(ctx)
		var pStatus, dStatus string
		if err := tx.QueryRow(ctx, `select status from hr_cases where tenant_id=$1 and id=$2 for update`, tid, primaryID).Scan(&pStatus); err != nil {
			return httpx.NotFound("primary case not found")
		}
		if err := tx.QueryRow(ctx, `select status from hr_cases where tenant_id=$1 and id=$2 for update`, tid, duplicateID).Scan(&dStatus); err != nil {
			return httpx.NotFound("duplicate case not found")
		}
		if pStatus == "closed" {
			return httpx.Conflict("primary case is closed")
		}
		if dStatus == "closed" {
			return httpx.Conflict("duplicate case is already closed")
		}
		for _, tbl := range []string{"hr_case_events", "hr_case_witnesses", "hr_case_evidence", "hr_case_hearings",
			"hr_case_sanctions", "hr_case_mediation", "hr_case_correspondence", "hr_case_investigations",
			"hr_case_sla_events", "hr_case_deadline_extensions", "hr_case_whistleblower"} {
			if _, err := tx.Exec(ctx, `update `+tbl+` set case_id=$3 where tenant_id=$1 and case_id=$2`, tid, duplicateID, primaryID); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `update hr_cases set status='closed', outcome='withdrawn', outcome_note=$3,
			merged_into=$4, closed_by=nullif($5,'')::uuid, closed_at=now(), version=version+1
			where tenant_id=$1 and id=$2`, tid, duplicateID, "merged into "+primaryID, primaryID, httpx.UserID(ctx)); err != nil {
			return err
		}
		_, _ = tx.Exec(ctx, `insert into hr_case_events (tenant_id, case_id, kind, body, actor_id) values ($1,$2,'note',$3,nullif($4,'')::uuid)`,
			tid, primaryID, "merged duplicate case "+duplicateID, httpx.UserID(ctx))
		return audit.Write(ctx, tx, tid, "hr.case.merge", "hr_case", primaryID, nil, map[string]any{"duplicate_case_id": duplicateID})
	})
}

func (s *Service) UpdateCaseOptimistic(ctx context.Context, caseID string, version int, title string) error {
	if err := s.requireCaseAccess(ctx, true); err != nil {
		return err
	}
	if version <= 0 || strings.TrimSpace(title) == "" {
		return httpx.BadRequest("version and title required")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `update hr_cases set title=$4, version=version+1
			where tenant_id=$1 and id=$2 and version=$3 and status <> 'closed'`,
			httpx.TenantID(ctx), caseID, version, title)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.Conflict("case was changed by another writer or not found")
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "hr.case.update", "hr_case", caseID, nil, map[string]any{"title": title})
	})
}

func (s *Service) CaseVersion(ctx context.Context, caseID string) (int, error) {
	if err := s.requireCaseAccess(ctx, false); err != nil {
		return 0, err
	}
	var v int
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select version from hr_cases where tenant_id=$1 and id=$2`, httpx.TenantID(ctx), caseID).Scan(&v)
	})
	return v, err
}
