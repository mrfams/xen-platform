package hr

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"xeem/api/internal/audit"
	"xeem/api/internal/httpx"
	"xeem/api/internal/refdata"
)

// People coverage: onboarding plans and assets, recruitment channels and
// consent, feedback and one-to-one meetings, rating distribution and bias
// checks, succession, career paths, restructures and cross-border changes.

type OnboardingPlanInput struct {
	EmployeeID      string `json:"employee_id"`
	Kind            string `json:"kind"`
	StartsOn        string `json:"starts_on"`
	BuddyEmployeeID string `json:"buddy_employee_id"`
}

func (s *Service) CreateOnboardingPlan(ctx context.Context, in OnboardingPlanInput) (string, error) {
	if err := noAgent(ctx); err != nil {
		return "", err
	}
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return "", err
	}
	if in.EmployeeID == "" {
		return "", httpx.BadRequest("employee_id required")
	}
	kind := in.Kind
	if kind == "" {
		kind = "onboarding"
	}
	if !validDate(in.StartsOn) {
		return "", httpx.BadRequest("starts_on must be YYYY-MM-DD")
	}
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		tid := httpx.TenantID(ctx)
		var exists bool
		if err := tx.QueryRow(ctx, `select exists(select 1 from employees where tenant_id=$1 and id=$2::uuid)`, tid, in.EmployeeID).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return httpx.NotFound("employee not found")
		}
		// One active plan per employee and kind: a repeated request returns it.
		if err := tx.QueryRow(ctx, `select id::text from hr_onboarding_plans
			where tenant_id=$1 and employee_id=$2::uuid and kind=$3 and status not in ('cancelled','completed') limit 1`,
			tid, in.EmployeeID, kind).Scan(&id); err == nil && id != "" {
			return nil
		}
		if err := tx.QueryRow(ctx, `insert into hr_onboarding_plans (tenant_id, employee_id, kind, status, starts_on, buddy_employee_id, created_by)
			values ($1,$2::uuid,$3,'active',nullif($4,'')::date,nullif($5,'')::uuid,nullif($6,'')::uuid) returning id::text`,
			tid, in.EmployeeID, kind, in.StartsOn, in.BuddyEmployeeID, httpx.UserID(ctx)).Scan(&id); err != nil {
			return err
		}
		return audit.Write(ctx, tx, tid, "hr.onboarding_plan.create", "employee", in.EmployeeID, nil, map[string]any{"kind": kind, "starts_on": in.StartsOn})
	})
	return id, err
}

func (s *Service) ProvisionOnboardingAsset(ctx context.Context, planID, kind, assetRef, handoffRole string) (string, error) {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return "", err
	}
	if strings.TrimSpace(kind) == "" || strings.TrimSpace(assetRef) == "" {
		return "", httpx.BadRequest("asset kind and reference required")
	}
	switch kind {
	case "equipment", "laptop", "access_card", "workspace", "facilities", "software", "phone":
	default:
		return "", httpx.BadRequest("asset kind not allowed")
	}
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		tid := httpx.TenantID(ctx)
		var employeeID, status string
		if err := tx.QueryRow(ctx, `select employee_id::text, status from hr_onboarding_plans where tenant_id=$1 and id=$2`,
			tid, planID).Scan(&employeeID, &status); err != nil {
			return httpx.NotFound("onboarding plan not found")
		}
		if status == "cancelled" || status == "completed" {
			return httpx.Conflict("onboarding plan is " + status)
		}
		if err := tx.QueryRow(ctx, `insert into hr_onboarding_assets (tenant_id, plan_id, employee_id, kind, asset_ref, handoff_role, status)
			values ($1,$2,$3::uuid,$4,$5,$6,'provisioned') returning id::text`,
			tid, planID, employeeID, kind, assetRef, handoffRole).Scan(&id); err != nil {
			return err
		}
		return audit.Write(ctx, tx, tid, "hr.onboarding_asset.provision", "employee", employeeID, nil,
			map[string]any{"kind": kind, "asset_ref": assetRef, "handoff_role": handoffRole})
	})
	return id, err
}

func (s *Service) ProvisionOnboardingPortal(ctx context.Context, planID string) error {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return err
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `update hr_onboarding_plans set welcome_sent=true, portal_provisioned=true
			where tenant_id=$1 and id=$2 and status not in ('cancelled','completed')`, httpx.TenantID(ctx), planID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.Conflict("onboarding plan not found or not active")
		}
		return nil
	})
}

func (s *Service) AssignOnboardingBuddy(ctx context.Context, planID, buddyEmpID string) error {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return err
	}
	if buddyEmpID == "" {
		return httpx.BadRequest("buddy_employee_id required")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tid := httpx.TenantID(ctx)
		var ok bool
		if err := tx.QueryRow(ctx, `select exists(select 1 from employees where tenant_id=$1 and id=$2::uuid)`, tid, buddyEmpID).Scan(&ok); err != nil {
			return err
		}
		if !ok {
			return httpx.NotFound("buddy employee not found")
		}
		tag, err := tx.Exec(ctx, `update hr_onboarding_plans set buddy_employee_id=$3::uuid where tenant_id=$1 and id=$2`, tid, planID, buddyEmpID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.NotFound("onboarding plan not found")
		}
		return nil
	})
}

func (s *Service) CancelOnboardingPlan(ctx context.Context, planID, reason string) error {
	if err := noAgent(ctx); err != nil {
		return err
	}
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return err
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `update hr_onboarding_plans set status='cancelled', cancelled_at=now(), cancel_reason=$3
			where tenant_id=$1 and id=$2 and status not in ('cancelled','completed')`, httpx.TenantID(ctx), planID, reason)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.Conflict("onboarding plan not found or already finished")
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "hr.onboarding_plan.cancel", "hr_onboarding_plan", planID, nil, map[string]any{"reason": reason})
	})
}

func (s *Service) DeferOnboardingPlan(ctx context.Context, planID, newDate string) error {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return err
	}
	if newDate == "" || !validDate(newDate) {
		return httpx.BadRequest("new date must be YYYY-MM-DD")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `update hr_onboarding_plans set status='deferred', deferred_to=$3::date, starts_on=$3::date
			where tenant_id=$1 and id=$2 and status not in ('cancelled','completed')`, httpx.TenantID(ctx), planID, newDate)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.Conflict("onboarding plan not found or already finished")
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "hr.onboarding_plan.defer", "hr_onboarding_plan", planID, nil, map[string]any{"new_date": newDate})
	})
}

func (s *Service) RehireOnboarding(ctx context.Context, employeeID, newStart string) (string, error) {
	if err := noAgent(ctx); err != nil {
		return "", err
	}
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return "", err
	}
	if newStart == "" || !validDate(newStart) {
		return "", httpx.BadRequest("new start must be YYYY-MM-DD")
	}
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		tid := httpx.TenantID(ctx)
		var exists bool
		if err := tx.QueryRow(ctx, `select exists(select 1 from employees where tenant_id=$1 and id=$2::uuid)`, tid, employeeID).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return httpx.NotFound("employee not found")
		}
		if _, err := tx.Exec(ctx, `update hr_onboarding_plans set status='completed' where tenant_id=$1 and employee_id=$2::uuid and status not in ('cancelled','completed')`, tid, employeeID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `update employees set status='active', end_date=null, rehire_of=coalesce(rehire_of,id) where tenant_id=$1 and id=$2::uuid`, tid, employeeID); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `insert into hr_onboarding_plans (tenant_id, employee_id, kind, status, starts_on, created_by)
			values ($1,$2::uuid,'onboarding','active',$3::date,nullif($4,'')::uuid) returning id::text`,
			tid, employeeID, newStart, httpx.UserID(ctx)).Scan(&id); err != nil {
			return err
		}
		return audit.Write(ctx, tx, tid, "hr.onboarding_plan.rehire", "employee", employeeID, nil, map[string]any{"start": newStart})
	})
	return id, err
}

// ---------- recruitment channel, posting, consent ----------

func (s *Service) AddJobChannel(ctx context.Context, code, name string) (string, error) {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return "", err
	}
	code = strings.ToLower(strings.TrimSpace(code))
	name = strings.TrimSpace(name)
	if code == "" || name == "" {
		return "", httpx.BadRequest("channel code and name required")
	}
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `insert into hr_job_channels (tenant_id, code, name) values ($1,$2,$3)
			on conflict (tenant_id, code) do update set name=excluded.name, active=true returning id::text`,
			httpx.TenantID(ctx), code, name).Scan(&id)
	})
	return id, err
}

func (s *Service) PublishJob(ctx context.Context, jobID, channelCode, url string) (string, error) {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return "", err
	}
	if jobID == "" || channelCode == "" {
		return "", httpx.BadRequest("job_id and channel_code required")
	}
	channelCode = strings.ToLower(strings.TrimSpace(channelCode))
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		tid := httpx.TenantID(ctx)
		var ok bool
		if err := tx.QueryRow(ctx, `select exists(select 1 from jobs where tenant_id=$1 and id=$2::uuid)`, tid, jobID).Scan(&ok); err != nil {
			return err
		}
		if !ok {
			return httpx.NotFound("job not found")
		}
		if err := tx.QueryRow(ctx, `select exists(select 1 from hr_job_channels where tenant_id=$1 and code=$2 and active)`, tid, channelCode).Scan(&ok); err != nil {
			return err
		}
		if !ok {
			return httpx.NotFound("active job channel not found")
		}
		if err := tx.QueryRow(ctx, `select id::text from hr_job_postings where tenant_id=$1 and job_id=$2::uuid and channel_code=$3 and status='published' limit 1`,
			tid, jobID, channelCode).Scan(&id); err == nil && id != "" {
			return nil
		}
		if err := tx.QueryRow(ctx, `insert into hr_job_postings (tenant_id, job_id, channel_code, url, status)
			values ($1,$2::uuid,$3,$4,'published') returning id::text`, tid, jobID, channelCode, url).Scan(&id); err != nil {
			return err
		}
		return audit.Write(ctx, tx, tid, "hr.job.publish", "job", jobID, nil, map[string]any{"channel": channelCode, "url": url})
	})
	return id, err
}

func (s *Service) CloseJobPosting(ctx context.Context, postingID string) error {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return err
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `update hr_job_postings set status='closed', closed_at=now() where tenant_id=$1 and id=$2 and status='published'`,
			httpx.TenantID(ctx), postingID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.Conflict("posting not found or already closed")
		}
		return nil
	})
}

func (s *Service) CreatePrivacyNotice(ctx context.Context, version, body string) (string, error) {
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return "", err
	}
	if strings.TrimSpace(version) == "" {
		return "", httpx.BadRequest("version required")
	}
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `update hr_privacy_notices set active=false where tenant_id=$1`, httpx.TenantID(ctx)); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `insert into hr_privacy_notices (tenant_id, version, body, active) values ($1,$2,$3,true) returning id::text`,
			httpx.TenantID(ctx), version, body).Scan(&id)
	})
	return id, err
}

func (s *Service) RecordCandidateConsent(ctx context.Context, candidateID, purpose, noticeVersion string, granted bool) (string, error) {
	if candidateID == "" || purpose == "" || noticeVersion == "" {
		return "", httpx.BadRequest("candidate_id, purpose and notice_version required")
	}
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		tid := httpx.TenantID(ctx)
		var ok bool
		if err := tx.QueryRow(ctx, `select exists(select 1 from candidates where tenant_id=$1 and id=$2::uuid)`, tid, candidateID).Scan(&ok); err != nil {
			return err
		}
		if !ok {
			return httpx.NotFound("candidate not found")
		}
		if err := tx.QueryRow(ctx, `insert into candidate_consents (tenant_id, candidate_id, purpose, notice_version, granted, granted_at, withdrawn_at)
			values ($1,$2::uuid,$3,$4,$5,case when $5 then now() else null end,case when $5 then null else now() end) returning id::text`,
			tid, candidateID, purpose, noticeVersion, granted).Scan(&id); err != nil {
			return err
		}
		return audit.Write(ctx, tx, tid, "hr.candidate.consent", "candidate", candidateID, nil, map[string]any{"purpose": purpose, "version": noticeVersion, "granted": granted})
	})
	return id, err
}

func (s *Service) CandidateApplicableNotice(ctx context.Context, candidateID string) (string, error) {
	version := ""
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var noticeID string
		qerr := tx.QueryRow(ctx, `select notice_version from candidate_consents where tenant_id=$1 and candidate_id=$2::uuid order by created_at desc limit 1`,
			httpx.TenantID(ctx), candidateID).Scan(&version)
		if qerr != nil {
			return nil
		}
		_ = tx.QueryRow(ctx, `select id::text from hr_privacy_notices where tenant_id=$1 and version=$2 limit 1`,
			httpx.TenantID(ctx), version).Scan(&noticeID)
		return nil
	})
	return version, err
}

// ---------- continuous feedback, one-to-one, distribution, bias ----------

type FeedbackInput struct {
	FromEmployeeID string `json:"from_employee_id"`
	ToEmployeeID   string `json:"to_employee_id"`
	Kind           string `json:"kind"`
	Body           string `json:"body"`
	RequestNote    string `json:"request_note"`
}

func (s *Service) RequestFeedback(ctx context.Context, in FeedbackInput) (string, error) {
	if in.ToEmployeeID == "" {
		return "", httpx.BadRequest("to_employee_id required")
	}
	if in.Kind == "" {
		in.Kind = "peer"
	}
	status := "requested"
	if strings.TrimSpace(in.Body) != "" {
		status = "provided"
	}
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		tid := httpx.TenantID(ctx)
		var ok bool
		if err := tx.QueryRow(ctx, `select exists(select 1 from employees where tenant_id=$1 and id=$2::uuid)`, tid, in.ToEmployeeID).Scan(&ok); err != nil {
			return err
		}
		if !ok {
			return httpx.NotFound("employee not found")
		}
		if err := tx.QueryRow(ctx, `insert into hr_feedback (tenant_id, from_employee_id, to_employee_id, requested_by, kind, body, request_note, status)
			values ($1,nullif($2,'')::uuid,$3::uuid,nullif($4,'')::uuid,$5,$6,$7,$8) returning id::text`,
			tid, in.FromEmployeeID, in.ToEmployeeID, httpx.UserID(ctx), in.Kind, in.Body, in.RequestNote, status).Scan(&id); err != nil {
			return err
		}
		return audit.Write(ctx, tx, tid, "hr.feedback.request", "employee", in.ToEmployeeID, nil, map[string]any{"kind": in.Kind})
	})
	return id, err
}

func (s *Service) RespondFeedback(ctx context.Context, id, body string) error {
	if strings.TrimSpace(body) == "" {
		return httpx.BadRequest("feedback body required")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `update hr_feedback set response_body=$3, status='completed', responded_at=now()
			where tenant_id=$1 and id=$2 and status in ('requested','provided')`, httpx.TenantID(ctx), id, body)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.Conflict("feedback request not found or already completed")
		}
		return nil
	})
}

func (s *Service) ListFeedback(ctx context.Context, toEmployeeID string) ([]map[string]any, error) {
	return s.rows(ctx, `select id, coalesce(from_employee_id::text,'') as from_employee_id, coalesce(to_employee_id::text,'') as to_employee_id,
		kind, body, request_note, status, response_body, created_at::text
		from hr_feedback where tenant_id=$1 and ($2='' or to_employee_id=$2::uuid) order by created_at desc limit 200`,
		httpx.TenantID(ctx), toEmployeeID)
}

func (s *Service) ScheduleOneToOne(ctx context.Context, managerEmpID, employeeID, date, agenda string) (string, error) {
	if employeeID == "" {
		return "", httpx.BadRequest("employee_id required")
	}
	if !validDate(date) {
		return "", httpx.BadRequest("date must be YYYY-MM-DD")
	}
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `insert into hr_one_to_ones (tenant_id, manager_employee_id, employee_id, scheduled_on, agenda)
			values ($1,nullif($2,'')::uuid,$3::uuid,nullif($4,'')::date,$5) returning id::text`,
			httpx.TenantID(ctx), managerEmpID, employeeID, date, agenda).Scan(&id); err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "hr.one_to_one.schedule", "employee", employeeID, nil, map[string]any{"date": date})
	})
	return id, err
}

type RatingBand struct {
	Band   string `json:"band"`
	MinPct int    `json:"min_pct"`
	MaxPct int    `json:"max_pct"`
}

func (s *Service) UpsertRatingDistribution(ctx context.Context, cycleID string, bands []RatingBand) error {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return err
	}
	if cycleID == "" || len(bands) == 0 {
		return httpx.BadRequest("cycle_id and bands required")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tid := httpx.TenantID(ctx)
		if _, err := tx.Exec(ctx, `delete from hr_rating_distributions where tenant_id=$1 and cycle_id=$2::uuid`, tid, cycleID); err != nil {
			return err
		}
		for _, b := range bands {
			if b.Band == "" || b.MinPct < 0 || b.MaxPct < b.MinPct || b.MaxPct > 100 {
				return httpx.BadRequest("invalid rating band")
			}
			if _, err := tx.Exec(ctx, `insert into hr_rating_distributions (tenant_id, cycle_id, band, min_pct, max_pct)
				values ($1,$2::uuid,$3,$4,$5)`, tid, cycleID, b.Band, b.MinPct, b.MaxPct); err != nil {
				return err
			}
		}
		return audit.Write(ctx, tx, tid, "hr.rating_distribution.set", "performance_cycle", cycleID, nil, map[string]any{"bands": len(bands)})
	})
}

func (s *Service) CheckRatingDistribution(ctx context.Context, cycleID string) (map[string]any, error) {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return nil, err
	}
	out := map[string]any{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		tid := httpx.TenantID(ctx)
		type band struct {
			name    string
			min, mx int
		}
		rows, err := tx.Query(ctx, `select band, min_pct, max_pct from hr_rating_distributions where tenant_id=$1 and cycle_id=$2::uuid order by min_pct`, tid, cycleID)
		if err != nil {
			return err
		}
		var bands []band
		for rows.Next() {
			var b band
			if err := rows.Scan(&b.name, &b.min, &b.mx); err != nil {
				rows.Close()
				return err
			}
			bands = append(bands, b)
		}
		rows.Close()
		var total int
		if err := tx.QueryRow(ctx, `select count(*) from performance_reviews where tenant_id=$1 and cycle_id=$2::uuid and rating is not null`, tid, cycleID).Scan(&total); err != nil {
			return err
		}
		counts := map[string]int{}
		revs, err := tx.Query(ctx, `select rating from performance_reviews where tenant_id=$1 and cycle_id=$2::uuid and rating is not null`, tid, cycleID)
		if err != nil {
			return err
		}
		for revs.Next() {
			var r int
			if err := revs.Scan(&r); err != nil {
				revs.Close()
				return err
			}
			for _, b := range bands {
				if inRatingBand(b.name, r) {
					counts[b.name]++
				}
			}
		}
		revs.Close()
		enforced := total >= 5
		outOfBand := []string{}
		pcts := map[string]int{}
		for _, b := range bands {
			pct := 0
			if total > 0 {
				pct = counts[b.name] * 100 / total
			}
			pcts[b.name] = pct
			if enforced && (pct < b.min || pct > b.mx) {
				outOfBand = append(outOfBand, b.name)
			}
		}
		out = map[string]any{"cycle_id": cycleID, "total_reviews": total, "counts": counts, "percentages": pcts,
			"enforced": enforced, "out_of_band": outOfBand, "small_group_exempt": total < 5}
		return nil
	})
	return out, err
}

func inRatingBand(band string, rating int) bool {
	switch band {
	case "1", "1-2":
		return rating >= 1 && rating <= 2
	case "2":
		return rating == 2
	case "3":
		return rating == 3
	case "4", "4-5":
		return rating >= 4 && rating <= 5
	case "5":
		return rating == 5
	}
	return false
}

func (s *Service) RecordBiasCheck(ctx context.Context, cycleID, group string) (map[string]any, error) {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return nil, err
	}
	out := map[string]any{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		tid := httpx.TenantID(ctx)
		rows, err := tx.Query(ctx, `select coalesce(e.department_id::text,'none'), count(*), avg(r.rating)::float8
			from performance_reviews r join employees e on e.id=r.employee_id and e.tenant_id=r.tenant_id
			where r.tenant_id=$1 and r.cycle_id=$2::uuid and r.rating is not null
			group by 1`, tid, cycleID)
		if err != nil {
			return err
		}
		groups := map[string]float64{}
		minAvg, maxAvg := 0.0, 0.0
		first := true
		for rows.Next() {
			var g string
			var cnt int
			var avg float64
			if err := rows.Scan(&g, &cnt, &avg); err != nil {
				rows.Close()
				return err
			}
			groups[g] = avg
			if first || avg < minAvg {
				minAvg = avg
			}
			if first || avg > maxAvg {
				maxAvg = avg
			}
			first = false
		}
		rows.Close()
		flagged := !first && (maxAvg-minAvg) > 1.0
		avgAll := 0.0
		if !first {
			avgAll = (minAvg + maxAvg) / 2
		}
		if _, err := tx.Exec(ctx, `insert into hr_bias_checks (tenant_id, cycle_id, protected_group, avg_rating, flagged)
			values ($1,$2::uuid,$3,$4,$5)`, tid, cycleID, group, avgAll, flagged); err != nil {
			return err
		}
		out = map[string]any{"cycle_id": cycleID, "groups": groups, "flagged": flagged, "spread": maxAvg - minAvg}
		return audit.Write(ctx, tx, tid, "hr.bias.check", "performance_cycle", cycleID, nil, map[string]any{"flagged": flagged})
	})
	return out, err
}

func (s *Service) CreateSuccessionPlan(ctx context.Context, positionID, incumbentID, successorID, readiness string) (string, error) {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return "", err
	}
	if readiness == "" {
		readiness = "ready_later"
	}
	switch readiness {
	case "ready_now", "ready_later", "development":
	default:
		return "", httpx.BadRequest("readiness must be ready_now, ready_later or development")
	}
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		tid := httpx.TenantID(ctx)
		if positionID != "" {
			var ok bool
			_ = tx.QueryRow(ctx, `select exists(select 1 from positions where tenant_id=$1 and id=$2::uuid)`, tid, positionID).Scan(&ok)
			if !ok {
				return httpx.NotFound("position not found")
			}
		}
		if err := tx.QueryRow(ctx, `insert into hr_succession_plans (tenant_id, position_id, incumbent_employee_id, successor_employee_id, readiness)
			values ($1,nullif($2,'')::uuid,nullif($3,'')::uuid,nullif($4,'')::uuid,$5) returning id::text`,
			tid, positionID, incumbentID, successorID, readiness).Scan(&id); err != nil {
			return err
		}
		return audit.Write(ctx, tx, tid, "hr.succession.create", "position", positionID, nil, map[string]any{"readiness": readiness})
	})
	return id, err
}

type CareerStep struct {
	RoleTitle        string `json:"role_title"`
	ExperienceMonths int    `json:"experience_months"`
}

func (s *Service) CreateCareerPath(ctx context.Context, name, description string, steps []CareerStep) (string, error) {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return "", err
	}
	if strings.TrimSpace(name) == "" {
		return "", httpx.BadRequest("name required")
	}
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		tid := httpx.TenantID(ctx)
		if err := tx.QueryRow(ctx, `insert into hr_career_paths (tenant_id, name, description) values ($1,$2,$3) returning id::text`,
			tid, name, description).Scan(&id); err != nil {
			return err
		}
		for i, st := range steps {
			if _, err := tx.Exec(ctx, `insert into hr_career_path_steps (tenant_id, path_id, role_title, experience_months, sort_order)
				values ($1,$2::uuid,$3,$4,$5)`, tid, id, st.RoleTitle, st.ExperienceMonths, i+1); err != nil {
				return err
			}
		}
		return audit.Write(ctx, tx, tid, "hr.career_path.create", "career_path", id, nil, map[string]any{"name": name, "steps": len(steps)})
	})
	return id, err
}

// ---------- restructures: merger, split, spin-off, dissolution ----------

type RestructureInput struct {
	Kind           string `json:"kind"`
	Name           string `json:"name"`
	SourceEntityID string `json:"source_entity_id"`
	TargetEntityID string `json:"target_entity_id"`
	SourceDeptID   string `json:"source_dept_id"`
	TargetDeptID   string `json:"target_dept_id"`
	EffectiveDate  string `json:"effective_date"`
	NewEntityCode  string `json:"new_entity_code"`
	NewEntityName  string `json:"new_entity_name"`
	NewDeptCode    string `json:"new_dept_code"`
	NewDeptName    string `json:"new_dept_name"`
}

func (s *Service) CreateRestructure(ctx context.Context, in RestructureInput) (string, error) {
	if err := noAgent(ctx); err != nil {
		return "", err
	}
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return "", err
	}
	switch in.Kind {
	case "merger", "split", "spin_off", "dissolution":
	default:
		return "", httpx.BadRequest("kind must be merger, split, spin_off or dissolution")
	}
	if in.SourceEntityID == "" && in.SourceDeptID == "" {
		return "", httpx.BadRequest("source_entity_id or source_dept_id required")
	}
	if !validDate(in.EffectiveDate) {
		return "", httpx.BadRequest("effective_date must be YYYY-MM-DD")
	}
	if in.Name == "" {
		in.Name = in.Kind
	}
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		detail, _ := json.Marshal(map[string]any{"new_entity_code": in.NewEntityCode, "new_entity_name": in.NewEntityName, "new_dept_code": in.NewDeptCode, "new_dept_name": in.NewDeptName})
		if err := tx.QueryRow(ctx, `insert into hr_org_restructures (tenant_id, kind, name, source_entity_id, target_entity_id, source_dept_id, target_dept_id, effective_date, status, created_by, detail)
			values ($1,$2,$3,nullif($4,'')::uuid,nullif($5,'')::uuid,nullif($6,'')::uuid,nullif($7,'')::uuid,nullif($8,'')::date,'planned',nullif($9,'')::uuid,$10::jsonb) returning id::text`,
			httpx.TenantID(ctx), in.Kind, in.Name, in.SourceEntityID, in.TargetEntityID, in.SourceDeptID, in.TargetDeptID, in.EffectiveDate, httpx.UserID(ctx), string(detail)).Scan(&id); err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "hr.restructure.create", "hr_restructure", id, nil, map[string]any{"kind": in.Kind, "effective": in.EffectiveDate})
	})
	return id, err
}

func (s *Service) ExecuteRestructure(ctx context.Context, id, newEntityCode, newEntityName, newDeptCode, newDeptName string) error {
	if err := noAgent(ctx); err != nil {
		return err
	}
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return err
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tid := httpx.TenantID(ctx)
		var kind, name, srcEnt, tgtEnt, srcDept, tgtDept, eff, status string
		var detailRaw []byte
		if err := tx.QueryRow(ctx, `select kind, name, coalesce(source_entity_id::text,''), coalesce(target_entity_id::text,''),
			coalesce(source_dept_id::text,''), coalesce(target_dept_id::text,''), coalesce(effective_date::text,''), status, detail
			from hr_org_restructures where tenant_id=$1 and id=$2 for update`, tid, id).
			Scan(&kind, &name, &srcEnt, &tgtEnt, &srcDept, &tgtDept, &eff, &status, &detailRaw); err != nil {
			return httpx.NotFound("restructure not found")
		}
		if status != "planned" {
			return httpx.Conflict("restructure is already " + status)
		}
		if eff == "" {
			eff = time.Now().UTC().Format("2006-01-02")
		}
		if len(detailRaw) > 0 {
			var d map[string]any
			_ = json.Unmarshal(detailRaw, &d)
			if newEntityCode == "" {
				newEntityCode, _ = d["new_entity_code"].(string)
			}
			if newEntityName == "" {
				newEntityName, _ = d["new_entity_name"].(string)
			}
			if newDeptCode == "" {
				newDeptCode, _ = d["new_dept_code"].(string)
			}
			if newDeptName == "" {
				newDeptName, _ = d["new_dept_name"].(string)
			}
		}
		moved := 0
		switch kind {
		case "merger":
			if srcEnt == "" || tgtEnt == "" {
				return httpx.BadRequest("merger needs source_entity_id and target_entity_id")
			}
			rows, err := tx.Query(ctx, `select id::text, coalesce(department_id::text,''), coalesce(legal_entity_id::text,'') from employees where tenant_id=$1 and legal_entity_id=$2::uuid`, tid, srcEnt)
			if err != nil {
				return err
			}
			type empRow struct{ id, dept, ent string }
			var emps []empRow
			for rows.Next() {
				var e empRow
				if err := rows.Scan(&e.id, &e.dept, &e.ent); err != nil {
					rows.Close()
					return err
				}
				emps = append(emps, e)
			}
			rows.Close()
			for _, e := range emps {
				if _, err := tx.Exec(ctx, `insert into employee_assignments (tenant_id, employee_id, department_id, entity_id, effective_from)
					values ($1,$2::uuid,nullif($3,'')::uuid,$4::uuid,$5::date)`, tid, e.id, e.dept, e.ent, eff); err != nil {
					return err
				}
				if _, err := tx.Exec(ctx, `update employees set legal_entity_id=$3::uuid where tenant_id=$1 and id=$2::uuid`, tid, e.id, tgtEnt); err != nil {
					return err
				}
				moved++
			}
			if _, err := tx.Exec(ctx, `update departments set entity_id=$3::uuid where tenant_id=$1 and entity_id=$2::uuid`, tid, srcEnt, tgtEnt); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `update positions set entity_id=$3::uuid where tenant_id=$1 and entity_id=$2::uuid`, tid, srcEnt, tgtEnt); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `update legal_entities set active=false where tenant_id=$1 and id=$2::uuid`, tid, srcEnt); err != nil {
				return err
			}
		case "split", "spin_off":
			if tgtEnt == "" {
				code := strings.ToUpper(strings.TrimSpace(newEntityCode))
				en := strings.TrimSpace(newEntityName)
				if code == "" || en == "" {
					return httpx.BadRequest("target_entity_id or new entity code and name required")
				}
				var country, currency string
				_ = tx.QueryRow(ctx, `select country, currency from tenants where id=$1`, tid).Scan(&country, &currency)
				if err := tx.QueryRow(ctx, `insert into legal_entities (tenant_id, code, name, country, currency) values ($1,$2,$3,$4,$5)
					on conflict (tenant_id, code) do update set name=excluded.name returning id::text`, tid, code, en, country, currency).Scan(&tgtEnt); err != nil {
					return err
				}
			}
			if tgtDept == "" {
				dc := strings.ToUpper(strings.TrimSpace(newDeptCode))
				dn := strings.TrimSpace(newDeptName)
				if dc == "" || dn == "" {
					dn = name + " unit"
					dc = strings.ToUpper(strings.ReplaceAll(name, " ", "_"))
					if len(dc) > 20 {
						dc = dc[:20]
					}
					if dc == "" {
						dc = "NEWUNIT"
					}
				}
				if err := tx.QueryRow(ctx, `insert into departments (tenant_id, name, code, entity_id) values ($1,$2,$3,$4::uuid)
					on conflict (tenant_id, code) do update set name=excluded.name returning id::text`, tid, dn, dc, tgtEnt).Scan(&tgtDept); err != nil {
					return err
				}
			}
			query := `select id::text, coalesce(department_id::text,''), coalesce(legal_entity_id::text,'') from employees where tenant_id=$1`
			args := []any{tid}
			if srcDept != "" {
				query += ` and department_id=$2::uuid`
				args = append(args, srcDept)
			} else if srcEnt != "" {
				query += ` and legal_entity_id=$2::uuid`
				args = append(args, srcEnt)
			} else {
				return httpx.BadRequest("split needs a source")
			}
			rows, err := tx.Query(ctx, query, args...)
			if err != nil {
				return err
			}
			type empRow struct{ id, dept, ent string }
			var emps []empRow
			for rows.Next() {
				var e empRow
				if err := rows.Scan(&e.id, &e.dept, &e.ent); err != nil {
					rows.Close()
					return err
				}
				emps = append(emps, e)
			}
			rows.Close()
			for _, e := range emps {
				if _, err := tx.Exec(ctx, `insert into employee_assignments (tenant_id, employee_id, department_id, entity_id, effective_from)
					values ($1,$2::uuid,nullif($3,'')::uuid,nullif($4,'')::uuid,$5::date)`, tid, e.id, e.dept, e.ent, eff); err != nil {
					return err
				}
				if _, err := tx.Exec(ctx, `update employees set department_id=$3::uuid, legal_entity_id=$4::uuid where tenant_id=$1 and id=$2::uuid`,
					tid, e.id, tgtDept, tgtEnt); err != nil {
					return err
				}
				moved++
			}
		case "dissolution":
			if srcEnt == "" {
				return httpx.BadRequest("dissolution needs source_entity_id")
			}
			var active int
			if err := tx.QueryRow(ctx, `select count(*) from employees where tenant_id=$1 and legal_entity_id=$2::uuid and status <> 'terminated'`, tid, srcEnt).Scan(&active); err != nil {
				return err
			}
			if active > 0 && tgtEnt == "" {
				return httpx.Conflict("entity still has active employees; provide a target entity or move them first")
			}
			if tgtEnt != "" {
				if _, err := tx.Exec(ctx, `update employees set legal_entity_id=$3::uuid where tenant_id=$1 and legal_entity_id=$2::uuid`, tid, srcEnt, tgtEnt); err != nil {
					return err
				}
				if _, err := tx.Exec(ctx, `update departments set entity_id=$3::uuid where tenant_id=$1 and entity_id=$2::uuid`, tid, srcEnt, tgtEnt); err != nil {
					return err
				}
			}
			if _, err := tx.Exec(ctx, `update legal_entities set active=false where tenant_id=$1 and id=$2::uuid`, tid, srcEnt); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `update hr_org_restructures set status='executed', executed_at=now(),
			target_entity_id=coalesce(nullif($3,'')::uuid, target_entity_id),
			target_dept_id=coalesce(nullif($4,'')::uuid, target_dept_id)
			where tenant_id=$1 and id=$2`, tid, id, tgtEnt, tgtDept); err != nil {
			return err
		}
		return audit.Write(ctx, tx, tid, "hr.restructure.execute", "hr_restructure", id, nil,
			map[string]any{"kind": kind, "moved_employees": moved, "effective": eff})
	})
}

// ---------- cross-border employment changes ----------

func (s *Service) RequestCrossBorder(ctx context.Context, employeeID, country, permitRef, permitExpiry, taxRegistration string) (string, error) {
	if err := noAgent(ctx); err != nil {
		return "", err
	}
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return "", err
	}
	if employeeID == "" || strings.TrimSpace(country) == "" {
		return "", httpx.BadRequest("employee_id and country required")
	}
	country, cerr := refdata.CheckCountry(country, false)
	if cerr != nil {
		return "", httpx.BadRequest(cerr.Error())
	}
	if strings.TrimSpace(permitRef) == "" || permitExpiry == "" {
		return "", httpx.BadRequest("a work permit reference and expiry are required for a cross-border change")
	}
	if !validDate(permitExpiry) {
		return "", httpx.BadRequest("permit_expiry must be YYYY-MM-DD")
	}
	if permitExpiry < time.Now().UTC().Format("2006-01-02") {
		return "", httpx.BadRequest("work permit is expired")
	}
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		tid := httpx.TenantID(ctx)
		var ok bool
		if err := tx.QueryRow(ctx, `select exists(select 1 from employees where tenant_id=$1 and id=$2::uuid)`, tid, employeeID).Scan(&ok); err != nil {
			return err
		}
		if !ok {
			return httpx.NotFound("employee not found")
		}
		if err := tx.QueryRow(ctx, `insert into hr_cross_border_assignments (tenant_id, employee_id, country, work_permit_ref, permit_expiry, tax_registration, status)
			values ($1,$2::uuid,$3,$4,$5::date,$6,'pending') returning id::text`,
			tid, employeeID, strings.ToUpper(strings.TrimSpace(country)), permitRef, permitExpiry, taxRegistration).Scan(&id); err != nil {
			return err
		}
		return audit.Write(ctx, tx, tid, "hr.cross_border.request", "employee", employeeID, nil, map[string]any{"country": country, "permit_expiry": permitExpiry})
	})
	return id, err
}

func (s *Service) ApproveCrossBorder(ctx context.Context, id string) error {
	if err := noAgent(ctx); err != nil {
		return err
	}
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return err
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tid := httpx.TenantID(ctx)
		var employeeID, status, expiry string
		if err := tx.QueryRow(ctx, `select employee_id::text, status, permit_expiry::text from hr_cross_border_assignments where tenant_id=$1 and id=$2`,
			tid, id).Scan(&employeeID, &status, &expiry); err != nil {
			return httpx.NotFound("assignment not found")
		}
		if status != "pending" {
			return httpx.Conflict("assignment already " + status)
		}
		if expiry < time.Now().UTC().Format("2006-01-02") {
			return httpx.Conflict("work permit is expired")
		}
		if _, err := tx.Exec(ctx, `update hr_cross_border_assignments set status='approved' where tenant_id=$1 and id=$2`, tid, id); err != nil {
			return err
		}
		_, _ = tx.Exec(ctx, `update employees set work_permit_ref=(select work_permit_ref from hr_cross_border_assignments where id=$2), work_permit_expiry=(select permit_expiry from hr_cross_border_assignments where id=$2) where tenant_id=$1 and id=$3::uuid`,
			tid, id, employeeID)
		return audit.Write(ctx, tx, tid, "hr.cross_border.approve", "employee", employeeID, nil, map[string]any{"assignment_id": id})
	})
}
