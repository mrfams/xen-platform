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

// Phase 4: hiring, performance and learning.
//
// Rules kept here:
//   - An offer is created by one person and approved by another. The
//     agent can never approve, accept or hire. Nobody hires on a
//     draft, rejected, declined or expired offer.
//   - Hire from an accepted offer makes the person, one employment
//     and one active contract in one transaction, or none of them.
//   - Scorecards belong to an interview. A person scores once.
//   - A performance review is data with a maker and a checker. Self,
//     manager and peer forms stay separate rows. Calibration and
//     closing need a second person, never the reviewer.
//   - A skill or certificate with an expiry date is shown with its
//     days left. Expiry is read, never invented.
//   - A training rule never invents a deadline. The employer sets the
//     days. Enrolment is created only when a manager applies a rule
//     or when a person is hired and asks for it.

// ---------- helpers ----------

// noAgent blocks the agent from money and approval actions.
func noAgent(ctx context.Context) error {
	if httpx.ActorType(ctx) == "agent" {
		return httpx.Forbidden("the agent cannot do this. A person must do it.")
	}
	return nil
}

func validDate(s string) bool {
	if s == "" {
		return true
	}
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}

// ---------- scorecards ----------

type ScorecardInput struct {
	InterviewID string `json:"interview_id"`
	Assessor    string `json:"assessor"`
	Overall     int    `json:"overall"`
	Recommend   bool   `json:"recommend"`
	Strengths   string `json:"strengths"`
	Concerns    string `json:"concerns"`
}

func (s *Service) AddScorecard(ctx context.Context, candidateID string, in ScorecardInput) error {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return err
	}
	if in.InterviewID == "" || strings.TrimSpace(in.Assessor) == "" {
		return httpx.BadRequest("interview_id and assessor required")
	}
	if in.Overall < 1 || in.Overall > 5 {
		return httpx.BadRequest("overall must be 1 to 5")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		var cand string
		if err := tx.QueryRow(ctx, `select candidate_id from candidate_interviews where tenant_id=$1 and id=$2`,
			httpx.TenantID(ctx), in.InterviewID).Scan(&cand); err != nil {
			return httpx.NotFound("interview not found")
		}
		if cand != candidateID {
			return httpx.BadRequest("interview does not belong to this candidate")
		}
		_, err := tx.Exec(ctx, `
			insert into interview_scorecards (tenant_id, interview_id, candidate_id, assessor, assessor_user,
				overall, recommend, strengths, concerns)
			values ($1,$2,$3,$4,nullif($5,'')::uuid,$6,$7,$8,$9)
			on conflict (tenant_id, interview_id, assessor) do update set
			  overall=excluded.overall, recommend=excluded.recommend,
			  strengths=excluded.strengths, concerns=excluded.concerns,
			  assessor_user=excluded.assessor_user`,
			httpx.TenantID(ctx), in.InterviewID, candidateID, strings.TrimSpace(in.Assessor),
			httpx.UserID(ctx), in.Overall, in.Recommend, in.Strengths, in.Concerns)
		if err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "hr.scorecard.save", "candidate", candidateID, nil,
			map[string]any{"interview_id": in.InterviewID, "assessor": in.Assessor, "overall": in.Overall})
	})
}

// CandidateSummary is the comparison view for one candidate: stage,
// interviews, scorecards, references and offers in one read.
func (s *Service) CandidateSummary(ctx context.Context, candidateID string) (map[string]any, error) {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return nil, err
	}
	cand, err := s.rows(ctx, `
		select c.id, c.first_name, c.last_name, c.email, c.stage, coalesce(c.job_id::text,'') as job_id,
		       coalesce(j.title,'') as job_title, coalesce(c.employee_id::text,'') as employee_id
		from candidates c left join jobs j on j.id=c.job_id and j.tenant_id=c.tenant_id
		where c.tenant_id=$1 and c.id=$2`, httpx.TenantID(ctx), candidateID)
	if err != nil {
		return nil, err
	}
	if len(cand) == 0 {
		return nil, httpx.NotFound("candidate not found")
	}
	interviews, err := s.ListInterviews(ctx, candidateID)
	if err != nil {
		return nil, err
	}
	cards, err := s.rows(ctx, `
		select sc.id, sc.interview_id, sc.assessor, sc.overall, sc.recommend,
		       sc.strengths, sc.concerns, sc.created_at::text,
		       i.scheduled_at::text as scheduled_at, i.interviewer, i.outcome as interview_outcome
		from interview_scorecards sc
		join candidate_interviews i on i.id=sc.interview_id and i.tenant_id=sc.tenant_id
		where sc.tenant_id=$1 and sc.candidate_id=$2
		order by i.scheduled_at, sc.created_at`, httpx.TenantID(ctx), candidateID)
	if err != nil {
		return nil, err
	}
	refs, err := s.rows(ctx, `
		select id, referee_name, referee_role, status, outcome, note,
		       coalesce(checked_at::text,'') as checked_at
		from candidate_references
		where tenant_id=$1 and candidate_id=$2 order by created_at`, httpx.TenantID(ctx), candidateID)
	if err != nil {
		return nil, err
	}
	offers, err := s.ListOffers(ctx, candidateID, "")
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"candidate": cand[0], "interviews": interviews,
		"scorecards": cards, "references": refs, "offers": offers,
	}, nil
}

// ---------- references ----------

type ReferenceInput struct {
	RefereeName string `json:"referee_name"`
	RefereeRole string `json:"referee_role"`
	Status      string `json:"status"`
	Outcome     string `json:"outcome"`
	Note        string `json:"note"`
}

func (s *Service) AddReference(ctx context.Context, candidateID string, in ReferenceInput) (string, error) {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return "", err
	}
	if strings.TrimSpace(in.RefereeName) == "" {
		return "", httpx.BadRequest("referee_name required")
	}
	status := in.Status
	if status == "" {
		status = "pending"
	}
	if status != "pending" && status != "completed" && status != "declined" {
		return "", httpx.BadRequest("status must be pending, completed or declined")
	}
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var exists bool
		if err := tx.QueryRow(ctx, `select exists(select 1 from candidates where tenant_id=$1 and id=$2)`,
			httpx.TenantID(ctx), candidateID).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return httpx.NotFound("candidate not found")
		}
		err := tx.QueryRow(ctx, `
			insert into candidate_references (tenant_id, candidate_id, referee_name, referee_role, status, outcome, note, checked_by, checked_at)
			values ($1,$2,$3,$4,$5,$6,$7,
				case when $5='completed' then nullif($8,'')::uuid else null end,
				case when $5='completed' then now() else null end)
			returning id`,
			httpx.TenantID(ctx), candidateID, in.RefereeName, in.RefereeRole, status, in.Outcome, in.Note,
			httpx.UserID(ctx)).Scan(&id)
		if err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "hr.reference.add", "candidate", candidateID, nil,
			map[string]any{"referee": in.RefereeName, "status": status})
	})
	return id, err
}

// ---------- offers ----------

type OfferInput struct {
	CandidateID      string         `json:"candidate_id"`
	JobTitle         string         `json:"job_title"`
	DepartmentID     string         `json:"department_id"`
	ManagerID        string         `json:"manager_id"`
	LegalEntityID    string         `json:"legal_entity_id"`
	AnnualCents      int64          `json:"annual_cents"`
	Currency         string         `json:"currency"`
	StartDate        string         `json:"start_date"`
	ProbationEndDate string         `json:"probation_end_date"`
	NoticeDays       int            `json:"notice_days"`
	ContractTypeCode string         `json:"contract_type_code"`
	Terms            map[string]any `json:"terms"`
	ExpiresOn        string         `json:"expires_on"`
}

type OfferView struct {
	ID               string         `json:"id"`
	CandidateID      string         `json:"candidate_id"`
	CandidateName    string         `json:"candidate_name,omitempty"`
	JobID            string         `json:"job_id,omitempty"`
	JobTitle         string         `json:"job_title,omitempty"`
	AnnualCents      int64          `json:"annual_cents"`
	Currency         string         `json:"currency,omitempty"`
	StartDate        string         `json:"start_date,omitempty"`
	ProbationEndDate string         `json:"probation_end_date,omitempty"`
	NoticeDays       int            `json:"notice_days"`
	ContractTypeCode string         `json:"contract_type_code"`
	Status           string         `json:"status"`
	CreatedBy        string         `json:"created_by,omitempty"`
	ApprovedBy       string         `json:"approved_by,omitempty"`
	ApprovedAt       string         `json:"approved_at,omitempty"`
	RejectionReason  string         `json:"rejection_reason,omitempty"`
	SentAt           string         `json:"sent_at,omitempty"`
	ExpiresOn        string         `json:"expires_on,omitempty"`
	DecidedAt        string         `json:"decided_at,omitempty"`
	DecisionNote     string         `json:"decision_note,omitempty"`
	EmployeeID       string         `json:"employee_id,omitempty"`
	EmploymentID     string         `json:"employment_id,omitempty"`
	ContractID       string         `json:"contract_id,omitempty"`
	Terms            map[string]any `json:"terms,omitempty"`
	CreatedAt        string         `json:"created_at"`
}

func scanOffer(row interface{ Scan(...any) error }) (OfferView, error) {
	var o OfferView
	var terms []byte
	err := row.Scan(&o.ID, &o.CandidateID, &o.CandidateName, &o.JobID, &o.JobTitle,
		&o.AnnualCents, &o.Currency, &o.StartDate, &o.ProbationEndDate, &o.NoticeDays,
		&o.ContractTypeCode, &o.Status, &o.CreatedBy, &o.ApprovedBy, &o.ApprovedAt,
		&o.RejectionReason, &o.SentAt, &o.ExpiresOn, &o.DecidedAt, &o.DecisionNote,
		&o.EmployeeID, &o.EmploymentID, &o.ContractID, &terms, &o.CreatedAt)
	if err != nil {
		return o, err
	}
	if len(terms) > 0 {
		_ = json.Unmarshal(terms, &o.Terms)
	}
	return o, nil
}

const offerCols = `
	o.id, o.candidate_id, coalesce(c.first_name || ' ' || c.last_name,'') as candidate_name,
	coalesce(o.job_id::text,''), o.job_title, o.annual_cents, o.currency,
	coalesce(o.start_date::text,''), coalesce(o.probation_end_date::text,''), o.notice_days,
	o.contract_type_code, o.status, coalesce(o.created_by::text,''), coalesce(o.approved_by::text,''),
	coalesce(o.approved_at::text,''), o.rejection_reason, coalesce(o.sent_at::text,''),
	coalesce(o.expires_on::text,''), coalesce(o.decided_at::text,''), o.decision_note,
	coalesce(o.employee_id::text,''), coalesce(o.employment_id::text,''), coalesce(o.contract_id::text,''),
	o.terms, o.created_at::text`

func (s *Service) CreateOffer(ctx context.Context, in OfferInput) (OfferView, error) {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return OfferView{}, err
	}
	if err := noAgent(ctx); err != nil {
		return OfferView{}, err
	}
	if in.CandidateID == "" {
		return OfferView{}, httpx.BadRequest("candidate_id required")
	}
	if in.AnnualCents < 0 || in.NoticeDays < 0 {
		return OfferView{}, httpx.BadRequest("amounts cannot be negative")
	}
	if !validDate(in.StartDate) || !validDate(in.ProbationEndDate) || !validDate(in.ExpiresOn) {
		return OfferView{}, httpx.BadRequest("dates must be YYYY-MM-DD")
	}
	if in.StartDate != "" && in.ProbationEndDate != "" && in.ProbationEndDate < in.StartDate {
		return OfferView{}, httpx.BadRequest("probation end cannot be before start date")
	}
	if in.ContractTypeCode == "" {
		in.ContractTypeCode = "permanent"
	}
	terms, _ := json.Marshal(in.Terms)
	var out OfferView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var jobID, jobTitle, stage, existing string
		// Lock the candidate row first. FOR UPDATE of a left-join row is
		// not allowed, so lock, then read the job title separately.
		if err := tx.QueryRow(ctx, `
			select coalesce(c.job_id::text,''), c.stage, coalesce(c.employee_id::text,'')
			from candidates c
			where c.tenant_id=$1 and c.id=$2 for update`, httpx.TenantID(ctx), in.CandidateID).Scan(&jobID, &stage, &existing); err != nil {
			return httpx.NotFound("candidate not found")
		}
		if jobID != "" {
			_ = tx.QueryRow(ctx, `select title from jobs where tenant_id=$1 and id=$2`, httpx.TenantID(ctx), jobID).Scan(&jobTitle)
		}
		if existing != "" {
			return httpx.Conflict("candidate already hired")
		}
		if stage == "rejected" || stage == "withdrawn" || stage == "hired" {
			return httpx.BadRequest("candidate cannot receive an offer at stage " + stage)
		}
		if in.JobTitle == "" {
			in.JobTitle = jobTitle
		}
		cur := refdata.NormalizeCurrency(in.Currency)
		if cur == "" {
			_ = tx.QueryRow(ctx, `select coalesce(currency,'') from tenants where id=$1`, httpx.TenantID(ctx)).Scan(&cur)
		}
		if cur, cerr := refdata.CheckCurrency(cur, false); cerr != nil {
			return httpx.BadRequest(cerr.Error())
		} else {
			in.Currency = cur
		}
		// Insert, then read back with one query.
		var id string
		if err := tx.QueryRow(ctx, `insert into candidate_offers (tenant_id, candidate_id, job_id, job_title, department_id, manager_id, legal_entity_id, annual_cents, currency, start_date, probation_end_date, notice_days, contract_type_code, terms, status, created_by, expires_on) values ($1,$2,nullif($3,'')::uuid,$4,nullif($5,'')::uuid,nullif($6,'')::uuid,nullif($7,'')::uuid,$8,$9,nullif($10,'')::date,nullif($11,'')::date,$12,$13,coalesce($14::jsonb,'{}'::jsonb),'draft',nullif($15,'')::uuid,nullif($16,'')::date) returning id`, httpx.TenantID(ctx), in.CandidateID, jobID, in.JobTitle, in.DepartmentID, in.ManagerID, in.LegalEntityID, in.AnnualCents, in.Currency, in.StartDate, in.ProbationEndDate, in.NoticeDays, in.ContractTypeCode, string(terms), httpx.UserID(ctx), in.ExpiresOn).Scan(&id); err != nil {
			return err
		}
		row := tx.QueryRow(ctx, "select "+offerCols+" from candidate_offers o join candidates c on c.id=o.candidate_id and c.tenant_id=o.tenant_id where o.tenant_id=$1 and o.id=$2", httpx.TenantID(ctx), id)
		o, oerr := scanOffer(row)
		if oerr != nil {
			return oerr
		}
		out = o
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "hr.offer.create", "candidate_offer", id, nil,
			map[string]any{"candidate_id": in.CandidateID, "annual_cents": in.AnnualCents, "start": in.StartDate})
	})
	return out, err
}

func (s *Service) ListOffers(ctx context.Context, candidateID, status string) ([]OfferView, error) {
	out := []OfferView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, "select "+offerCols+" from candidate_offers o join candidates c on c.id=o.candidate_id and c.tenant_id=o.tenant_id where o.tenant_id=$1 and ($2='' or o.candidate_id=$2::uuid) and ($3='' or o.status=$3) order by o.created_at desc limit 500",
			httpx.TenantID(ctx), candidateID, status)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			o, err := scanOffer(rows)
			if err != nil {
				return err
			}
			out = append(out, o)
		}
		return rows.Err()
	})
	return out, err
}

func (s *Service) GetOffer(ctx context.Context, id string) (OfferView, error) {
	list, err := s.ListOffers(ctx, "", "")
	if err != nil {
		return OfferView{}, err
	}
	for _, o := range list {
		if o.ID == id {
			return o, nil
		}
	}
	return OfferView{}, httpx.NotFound("offer not found")
}

// DecideOffer: submit for approval, approve, reject.
func (s *Service) DecideOffer(ctx context.Context, offerID, action string) error {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return err
	}
	if err := noAgent(ctx); err != nil {
		return err
	}
	switch action {
	case "submit", "approve", "reject":
	default:
		return httpx.BadRequest("action must be submit, approve or reject")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		var status, createdBy string
		if err := tx.QueryRow(ctx, `select status, coalesce(created_by::text,'')
			from candidate_offers where tenant_id=$1 and id=$2 for update`,
			httpx.TenantID(ctx), offerID).Scan(&status, &createdBy); err != nil {
			return httpx.NotFound("offer not found")
		}
		me := httpx.UserID(ctx)
		switch action {
		case "submit":
			if status != "draft" {
				return httpx.Conflict("only a draft offer can be submitted, now " + status)
			}
			if _, err := tx.Exec(ctx, `update candidate_offers set status='pending_approval'
				where tenant_id=$1 and id=$2`, httpx.TenantID(ctx), offerID); err != nil {
				return err
			}
		case "approve":
			if status != "pending_approval" {
				return httpx.Conflict("only an offer waiting for approval can be approved, now " + status)
			}
			if createdBy != "" && createdBy == me {
				return httpx.Forbidden("the person who made the offer cannot approve it")
			}
			var requiredCount int
			var termsBytes []byte
			if err := tx.QueryRow(ctx, `select terms from candidate_offers where tenant_id=$1 and id=$2`, httpx.TenantID(ctx), offerID).Scan(&termsBytes); err != nil {
				return err
			}
			var terms map[string]any
			_ = json.Unmarshal(termsBytes, &terms)
			if arr, ok := terms["approvals"].([]any); ok {
				requiredCount = len(arr)
			}
			if requiredCount > 1 {
				if me != "" {
					_, _ = tx.Exec(ctx, `insert into offer_approvals (tenant_id, offer_id, approver_id) values ($1,$2,$3::uuid) on conflict do nothing`, httpx.TenantID(ctx), offerID, me)
				}
				var got int
				_ = tx.QueryRow(ctx, `select count(*) from offer_approvals where tenant_id=$1 and offer_id=$2`, httpx.TenantID(ctx), offerID).Scan(&got)
				if got < requiredCount {
					if _, err := tx.Exec(ctx, `update candidate_offers set status='pending_approval' where tenant_id=$1 and id=$2`, httpx.TenantID(ctx), offerID); err != nil {
						return err
					}
					return audit.Write(ctx, tx, httpx.TenantID(ctx), "hr.offer.approve", "candidate_offer", offerID, nil, map[string]any{"approvals": got, "required": requiredCount})
				}
			}
			if _, err := tx.Exec(ctx, `update candidate_offers
				set status='approved', approved_by=nullif($3,'')::uuid, approved_at=now()
				where tenant_id=$1 and id=$2`, httpx.TenantID(ctx), offerID, me); err != nil {
				return err
			}
		case "reject":
			if status != "pending_approval" && status != "approved" {
				return httpx.Conflict("only a waiting or approved offer can be rejected, now " + status)
			}
			if _, err := tx.Exec(ctx, `update candidate_offers
				set status='rejected', rejection_reason=coalesce(nullif(rejection_reason,''),'withdrawn'),
					approved_by=coalesce(approved_by, nullif($3,'')::uuid), approved_at=coalesce(approved_at, now())
				where tenant_id=$1 and id=$2`, httpx.TenantID(ctx), offerID, me); err != nil {
				return err
			}
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "hr.offer."+action, "candidate_offer", offerID, nil,
			map[string]any{"from": status})
	})
}

// SendOffer marks an approved offer as sent to the candidate.
func (s *Service) SendOffer(ctx context.Context, offerID string) error {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return err
	}
	if err := noAgent(ctx); err != nil {
		return err
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `update candidate_offers set status='sent', sent_at=now()
			where tenant_id=$1 and id=$2 and status='approved'`, httpx.TenantID(ctx), offerID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.Conflict("only an approved offer can be sent")
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "hr.offer.send", "candidate_offer", offerID, nil, nil)
	})
}

// DecideCandidateOffer records the candidate's answer once.
func (s *Service) DecideCandidateOffer(ctx context.Context, offerID string, accept bool, note string) error {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return err
	}
	if err := noAgent(ctx); err != nil {
		return err
	}
	var expiredNow bool
	_ = s.tenant(ctx, func(tx pgx.Tx) error {
		var st, expiry string
		if err := tx.QueryRow(ctx, `select status, coalesce(expires_on::text,'') from candidate_offers where tenant_id=$1 and id=$2`, httpx.TenantID(ctx), offerID).Scan(&st, &expiry); err != nil {
			return err
		}
		if expiry != "" && expiry < time.Now().UTC().Format("2006-01-02") && st != "expired" && st != "declined" && st != "rejected" && st != "hired" {
			if _, err := tx.Exec(ctx, `update candidate_offers set status='expired' where tenant_id=$1 and id=$2`, httpx.TenantID(ctx), offerID); err != nil {
				return err
			}
			expiredNow = true
		}
		return nil
	})
	if expiredNow {
		return httpx.Conflict("this offer has expired")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		var status string
		var expires string
		if err := tx.QueryRow(ctx, `select status, coalesce(expires_on::text,'')
			from candidate_offers where tenant_id=$1 and id=$2 for update`,
			httpx.TenantID(ctx), offerID).Scan(&status, &expires); err != nil {
			return httpx.NotFound("offer not found")
		}
		if expires != "" && expires < time.Now().UTC().Format("2006-01-02") {
			return httpx.Conflict("this offer has expired")
		}
		next := "declined"
		if accept {
			next = "accepted"
		}
		if status != "sent" && status != "approved" {
			return httpx.Conflict("offer cannot be answered now, status is " + status)
		}
		if _, err := tx.Exec(ctx, `update candidate_offers
			set status=$3, decided_at=now(), decision_note=$4
			where tenant_id=$1 and id=$2`, httpx.TenantID(ctx), offerID, next, note); err != nil {
			return err
		}
		if accept {
			// Move the candidate to offer stage so the hire rule holds.
			_, _ = tx.Exec(ctx, `update candidates set stage='offer'
				where tenant_id=$1 and id=(select candidate_id from candidate_offers where id=$2)
				and stage in ('applied','screening','interview')`, httpx.TenantID(ctx), offerID)
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "hr.offer."+next, "candidate_offer", offerID, nil,
			map[string]any{"note": note})
	})
}

const hireOfferSQL = `
	select o.candidate_id, c.first_name, c.last_name, coalesce(c.email,''),
	       coalesce(o.job_title,''), coalesce(o.department_id::text,''), coalesce(o.manager_id::text,''),
	       coalesce(o.legal_entity_id::text,''), coalesce(o.start_date::text,''),
	       coalesce(o.probation_end_date::text,''), coalesce(o.expires_on::text,''),
	       o.notice_days, o.contract_type_code, o.status, o.annual_cents, o.terms,
	       coalesce(c.employee_id::text,'')
	from candidate_offers o join candidates c on c.id=o.candidate_id and c.tenant_id=o.tenant_id
	where o.tenant_id=$1 and o.id=$2 for update of o`

// HireFromOffer creates person + employment + contract in one
// transaction from an accepted offer. The old HireCandidate path stays
// for existing callers; this is the controlled path.
func (s *Service) HireFromOffer(ctx context.Context, offerID, legalEntityID string) (map[string]any, error) {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return nil, err
	}
	if err := noAgent(ctx); err != nil {
		return nil, err
	}
	var out map[string]any
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		tid := httpx.TenantID(ctx)
		var candID, first, last, email, jobTitle, deptID, mgrID, entityID, ctype, status string
		var annual int64
		var start, probation, expires string
		var notice int
		var terms []byte
		var alreadyHired string
		if err := tx.QueryRow(ctx, hireOfferSQL, tid, offerID).Scan(&candID, &first, &last, &email, &jobTitle, &deptID, &mgrID, &entityID, &start, &probation, &expires, &notice, &ctype, &status, &annual, &terms, &alreadyHired); err != nil {
			return httpx.NotFound("offer not found")
		}
		_ = expires
		if status != "accepted" {
			return httpx.Conflict("only an accepted offer can be hired from, now " + status)
		}
		if alreadyHired != "" {
			return httpx.Conflict("candidate already hired as employee " + alreadyHired)
		}
		var reqCount int
		if err := tx.QueryRow(ctx, `select count(*) from hiring_document_requirements where tenant_id=$1 and mandatory`, tid).Scan(&reqCount); err != nil {
			return err
		}
		if reqCount > 0 {
			var missing int
			if err := tx.QueryRow(ctx, `select count(*) from hiring_document_requirements r
				where r.tenant_id=$1 and r.mandatory and not exists (
					select 1 from candidate_documents d where d.tenant_id=$1 and d.candidate_id=$2 and d.doc_type=r.doc_type)`,
				tid, candID).Scan(&missing); err != nil {
				return err
			}
			if missing > 0 {
				return httpx.Conflict("candidate is missing required hiring documents")
			}
		}
		if start == "" {
			start = time.Now().UTC().Format("2006-01-02")
		}
		if legalEntityID == "" {
			legalEntityID = entityID
		}
		var empID string
		if err := tx.QueryRow(ctx, `
			insert into employees (tenant_id, first_name, last_name, email, job_title, department_id,
				manager_id, status, start_date, custom_fields, legal_entity_id, candidate_id)
			values ($1,$2,$3,nullif($4,''),nullif($5,''),nullif($6,'')::uuid,nullif($7,'')::uuid,
				'probation',$8::date,'{}'::jsonb,nullif($9,'')::uuid,$10)
			returning id`, tid, first, last, email, jobTitle, deptID, mgrID, start, legalEntityID, candID).Scan(&empID); err != nil {
			return err
		}
		var employmentID string
		empKind := "permanent"
		switch ctype {
		case "fixed_term":
			empKind = "fixed_term"
		case "temporary":
			empKind = "temporary"
		case "part_time":
			empKind = "part_time"
		case "casual":
			empKind = "casual"
		case "seasonal":
			empKind = "seasonal"
		}
		if err := tx.QueryRow(ctx, `
			insert into employments (tenant_id, employee_id, code, kind, label, effective_from, status,
				department_id, manager_id, legal_entity_id, job_title, notice_days, probation_end_date,
				classification_code)
			values ($1,$2,'',$3,'Primary employment',$4::date,'active',
				nullif($5,'')::uuid,nullif($6,'')::uuid,nullif($7,'')::uuid,$8,$9,
				nullif($10,'')::date,'employee')
			returning id`, tid, empID, empKind, start, deptID, mgrID, legalEntityID, jobTitle,
			notice, probation).Scan(&employmentID); err != nil {
			return err
		}
		termsStr := "{}"
		if len(terms) > 0 {
			termsStr = string(terms)
		}
		var contractID string
		if err := tx.QueryRow(ctx, `
			insert into contracts (tenant_id, employee_id, employment_id, contract_type_code, reference,
				title, start_date, probation_end_date, notice_days, status, terms, created_by)
			values ($1,$2,$3,$4,'',$5,$6::date,nullif($7,'')::date,$8,'active',
				coalesce($9::jsonb,'{}'::jsonb),nullif($10,'')::uuid)
			returning id`, tid, empID, employmentID, ctype, jobTitle, start, probation, notice,
			termsStr, httpx.UserID(ctx)).Scan(&contractID); err != nil {
			return err
		}
		if annual > 0 {
			if _, err := tx.Exec(ctx, `
				insert into employment_terms (tenant_id, employee_id, kind, amount_cents, fte, pay_frequency, effective_from)
				values ($1,$2,'salary',$3,1,'monthly',$4::date)`, tid, empID, annual, start); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `update candidates set stage='hired', employee_id=$2 where tenant_id=$1 and id=$3`,
			tid, empID, candID); err != nil {
			return err
		}
		var jobID string
		_ = tx.QueryRow(ctx, `select coalesce(job_id::text,'') from candidates where id=$1 and tenant_id=$2`, candID, tid).Scan(&jobID)
		if jobID != "" {
			_, _ = tx.Exec(ctx, `update jobs set status='filled' where id=$1 and tenant_id=$2 and status='open'`, jobID, tid)
		}
		if _, err := tx.Exec(ctx, `update candidate_offers
			set status='hired', employee_id=$3, employment_id=$4, contract_id=$5
			where tenant_id=$1 and id=$2`, tid, offerID, empID, employmentID, contractID); err != nil {
			return err
		}
		out = map[string]any{
			"employee_id": empID, "employment_id": employmentID,
			"contract_id": contractID, "candidate_id": candID, "offer_id": offerID,
		}
		return audit.Write(ctx, tx, tid, "hr.offer.hire", "employee", empID, nil,
			map[string]any{"offer_id": offerID, "candidate_id": candID,
				"employment_id": employmentID, "contract_id": contractID})
	})
	return out, err
}

// ---------- performance criteria ----------

type CriterionInput struct {
	Code      string `json:"code"`
	Name      string `json:"name"`
	Guidance  string `json:"guidance"`
	Weight    int    `json:"weight"`
	SortOrder int    `json:"sort_order"`
	CycleID   string `json:"cycle_id"`
}

func (s *Service) UpsertCriterion(ctx context.Context, in CriterionInput) error {
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return err
	}
	if strings.TrimSpace(in.Code) == "" || strings.TrimSpace(in.Name) == "" {
		return httpx.BadRequest("code and name required")
	}
	if in.Weight <= 0 {
		in.Weight = 1
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			insert into performance_criteria (tenant_id, cycle_id, code, name, guidance, weight, sort_order)
			values ($1,nullif($2,'')::uuid,$3,$4,$5,$6,$7)
			on conflict (tenant_id, code) do update set
			  cycle_id=excluded.cycle_id, name=excluded.name, guidance=excluded.guidance,
			  weight=excluded.weight, sort_order=excluded.sort_order`,
			httpx.TenantID(ctx), in.CycleID, in.Code, in.Name, in.Guidance, in.Weight, in.SortOrder)
		if err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "hr.criterion.save", "performance_criterion", in.Code, nil,
			map[string]any{"name": in.Name})
	})
}

func (s *Service) ListCriteria(ctx context.Context, cycleID string) ([]map[string]any, error) {
	return s.rows(ctx, `
		select id, coalesce(cycle_id::text,'') as cycle_id, code, name, guidance, weight, sort_order
		from performance_criteria
		where tenant_id=$1 and ($2='' or cycle_id=$2::uuid or cycle_id is null)
		order by sort_order, name limit 200`, httpx.TenantID(ctx), cycleID)
}

// ---------- performance workflow ----------

type ReviewInput struct {
	CycleID      string `json:"cycle_id"`
	EmployeeID   string `json:"employee_id"`
	ReviewerID   string `json:"reviewer_id"`
	ReviewerKind string `json:"reviewer_kind"`
	Rating       int    `json:"rating"`
	Summary      string `json:"summary"`
	SelfSummary  string `json:"self_summary"`
	Strengths    string `json:"strengths"`
	Improvements string `json:"improvements"`
	PIP          bool   `json:"pip"`
	PIPSummary   string `json:"pip_summary"`
	Scores       []struct {
		CriterionID string `json:"criterion_id"`
		Label       string `json:"label"`
		Rating      int    `json:"rating"`
		Note        string `json:"note"`
	} `json:"scores"`
}

// SetReviewForm saves one form. Self forms are written by the employee
// themself or a manager. Manager forms need the team rule. A closed
// form never changes.
func (s *Service) SetReviewForm(ctx context.Context, in ReviewInput) (string, error) {
	kind := in.ReviewerKind
	if kind == "" {
		kind = "manager"
	}
	if kind != "self" && kind != "manager" && kind != "peer" && kind != "final" {
		return "", httpx.BadRequest("reviewer_kind must be self, manager, peer or final")
	}
	if in.CycleID == "" || in.EmployeeID == "" {
		return "", httpx.BadRequest("cycle_id and employee_id required")
	}
	isSelf := false
	if mine, err := s.MyEmployeeID(ctx); err == nil && mine == in.EmployeeID {
		isSelf = true
	}
	if !isSelf {
		if err := httpx.RequireRole(ctx, "manager"); err != nil {
			return "", err
		}
	}
	if in.Rating != 0 && (in.Rating < 1 || in.Rating > 5) {
		return "", httpx.BadRequest("rating must be 1 to 5")
	}
	var reviewID string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var cycleStatus string
		if err := tx.QueryRow(ctx, `select status from performance_cycles where tenant_id=$1 and id=$2`,
			httpx.TenantID(ctx), in.CycleID).Scan(&cycleStatus); err != nil {
			return httpx.NotFound("cycle not found")
		}
		if cycleStatus != "open" {
			return httpx.BadRequest("performance cycle is closed")
		}
		if !isSelf {
			if err := s.requireManageable(ctx, tx, in.EmployeeID); err != nil {
				return err
			}
		}
		reviewer := in.ReviewerID
		if kind == "self" {
			reviewer = in.EmployeeID
		}
		status := "draft"
		if kind == "manager" || kind == "final" {
			if in.Rating == 0 && in.Summary == "" && in.Strengths == "" && in.Improvements == "" {
				return httpx.BadRequest("manager review needs a rating or a summary")
			}
			status = "submitted"
		}
		if kind == "self" && in.SelfSummary != "" {
			status = "submitted"
		}
		// Summary routing: keep the plain summary for old readers.
		mgrSummary := in.Summary
		if mgrSummary == "" {
			mgrSummary = in.SelfSummary
		}
		_ = tx.QueryRow(ctx, `
			select id from performance_reviews
			where tenant_id=$1 and cycle_id=$2 and employee_id=$3 and reviewer_kind=$4
			  and coalesce(reviewer_id, '00000000-0000-0000-0000-000000000000'::uuid)
			      = coalesce(nullif($5,'')::uuid, '00000000-0000-0000-0000-000000000000'::uuid)`,
			httpx.TenantID(ctx), in.CycleID, in.EmployeeID, kind, reviewer).Scan(&reviewID)
		if reviewID == "" {
			rating := "nullif($6,0)"
			_ = rating
			if err := tx.QueryRow(ctx, `
				insert into performance_reviews (tenant_id, cycle_id, employee_id, reviewer_id, reviewer_kind,
					rating, summary, self_summary, manager_summary, strengths, improvements,
					pip, pip_summary, status)
				values ($1,$2,$3,nullif($4,'')::uuid,$5,$6,nullif($7,''),$8,$9,$10,$11,$12,$13,$14)
				returning id`,
				httpx.TenantID(ctx), in.CycleID, in.EmployeeID, reviewer, kind,
				nullRating(in.Rating), in.Summary, in.SelfSummary, mgrSummary,
				in.Strengths, in.Improvements, in.PIP, in.PIPSummary, status).Scan(&reviewID); err != nil {
				return err
			}
		} else {
			var cur string
			if err := tx.QueryRow(ctx, `select status from performance_reviews where tenant_id=$1 and id=$2`,
				httpx.TenantID(ctx), reviewID).Scan(&cur); err != nil {
				return err
			}
			if cur == "closed" || cur == "acknowledged" {
				return httpx.Conflict("this review is already " + cur + " and cannot change")
			}
			if _, err := tx.Exec(ctx, `
				update performance_reviews set
				  rating=$3, summary=nullif($4,''), self_summary=$5, manager_summary=$6,
				  strengths=$7, improvements=$8, pip=$9, pip_summary=$10, status=$11
				where tenant_id=$1 and id=$2`,
				httpx.TenantID(ctx), reviewID, nullRating(in.Rating), in.Summary,
				in.SelfSummary, mgrSummary, in.Strengths, in.Improvements,
				in.PIP, in.PIPSummary, status); err != nil {
				return err
			}
		}
		for _, sc := range in.Scores {
			if sc.Rating < 1 || sc.Rating > 5 {
				return httpx.BadRequest("score rating must be 1 to 5")
			}
			if _, err := tx.Exec(ctx, `
				insert into performance_scores (tenant_id, review_id, criterion_id, label, rating, note)
				values ($1,$2,nullif($3,'')::uuid,$4,$5,$6)
				on conflict (tenant_id, review_id, coalesce(criterion_id,'00000000-0000-0000-0000-000000000000'::uuid), label)
				do update set rating=excluded.rating, note=excluded.note`,
				httpx.TenantID(ctx), reviewID, sc.CriterionID, sc.Label, sc.Rating, sc.Note); err != nil {
				return err
			}
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "hr.review.save", "employee", in.EmployeeID, nil,
			map[string]any{"cycle_id": in.CycleID, "kind": kind, "status": status, "pip": in.PIP})
	})
	return reviewID, err
}

func nullRating(r int) any {
	if r == 0 {
		return nil
	}
	return r
}

// DecideReviewForm moves a form through calibrate, acknowledge, close.
// The reviewer cannot calibrate or close their own form. The agent
// cannot do any of these.
func (s *Service) DecideReviewForm(ctx context.Context, reviewID, action, note string) error {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return err
	}
	if err := noAgent(ctx); err != nil {
		return err
	}
	switch action {
	case "calibrate", "acknowledge", "close":
	default:
		return httpx.BadRequest("action must be calibrate, acknowledge or close")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		var status, kind, employeeID, reviewerID string
		if err := tx.QueryRow(ctx, `
			select status, reviewer_kind, employee_id, coalesce(reviewer_id::text,'')
			from performance_reviews where tenant_id=$1 and id=$2 for update`,
			httpx.TenantID(ctx), reviewID).Scan(&status, &kind, &employeeID, &reviewerID); err != nil {
			return httpx.NotFound("review not found")
		}
		me, _ := s.MyEmployeeID(ctx)
		switch action {
		case "calibrate":
			if status != "submitted" && status != "manager_draft" {
				return httpx.Conflict("only a submitted review can be calibrated, now " + status)
			}
			if me != "" && reviewerID != "" && me == reviewerID {
				return httpx.Forbidden("the reviewer cannot calibrate their own review")
			}
			if _, err := tx.Exec(ctx, `update performance_reviews
				set status='calibrated', calibrated_by=nullif($3,'')::uuid
				where tenant_id=$1 and id=$2`, httpx.TenantID(ctx), reviewID, httpx.UserID(ctx)); err != nil {
				return err
			}
		case "acknowledge":
			// The employee acknowledges, or a manager records it for them.
			if status != "calibrated" && status != "submitted" {
				return httpx.Conflict("review must be calibrated or submitted to acknowledge, now " + status)
			}
			if _, err := tx.Exec(ctx, `update performance_reviews
				set status='acknowledged', acknowledge_note=$3, acknowledged_at=now()
				where tenant_id=$1 and id=$2`, httpx.TenantID(ctx), reviewID, note); err != nil {
				return err
			}
		case "close":
			if status != "acknowledged" && status != "calibrated" {
				return httpx.Conflict("only an acknowledged or calibrated review can be closed, now " + status)
			}
			if me != "" && reviewerID != "" && me == reviewerID {
				return httpx.Forbidden("the reviewer cannot close their own review")
			}
			if _, err := tx.Exec(ctx, `update performance_reviews
				set status='closed', closed_at=now()
				where tenant_id=$1 and id=$2`, httpx.TenantID(ctx), reviewID); err != nil {
				return err
			}
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "hr.review."+action, "employee", employeeID, nil,
			map[string]any{"review_id": reviewID, "from": status})
	})
}

// ClosePerformanceCycle closes a cycle to new forms. It does not
// rewrite reviews that are still open.
func (s *Service) ClosePerformanceCycle(ctx context.Context, cycleID string) error {
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return err
	}
	if err := noAgent(ctx); err != nil {
		return err
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		var incomplete int
		if err := tx.QueryRow(ctx, `select count(*) from performance_reviews
			where tenant_id=$1 and cycle_id=$2 and status in ('draft','submitted')`, httpx.TenantID(ctx), cycleID).Scan(&incomplete); err != nil {
			return err
		}
		if incomplete > 0 {
			return httpx.Conflict("cycle has reviews that are not final")
		}
		tag, err := tx.Exec(ctx, `update performance_cycles set status='closed'
			where tenant_id=$1 and id=$2 and status='open'`, httpx.TenantID(ctx), cycleID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.Conflict("cycle not found or already closed")
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "hr.cycle.close", "performance_cycle", cycleID, nil, nil)
	})
}

// ---------- skills, qualifications, certifications ----------

type SkillInput struct {
	EmployeeID string `json:"employee_id"`
	Kind       string `json:"kind"`
	Name       string `json:"name"`
	Level      string `json:"level"`
	Issuer     string `json:"issuer"`
	Reference  string `json:"reference"`
	IssuedOn   string `json:"issued_on"`
	ExpiresOn  string `json:"expires_on"`
	Verified   bool   `json:"verified"`
	DocumentID string `json:"document_id"`
	Note       string `json:"note"`
}

func (s *Service) UpsertSkill(ctx context.Context, in SkillInput) error {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return err
	}
	if in.EmployeeID == "" || strings.TrimSpace(in.Name) == "" {
		return httpx.BadRequest("employee_id and name required")
	}
	kind := in.Kind
	if kind == "" {
		kind = "skill"
	}
	if kind != "skill" && kind != "qualification" && kind != "certification" && kind != "licence" {
		return httpx.BadRequest("kind must be skill, qualification, certification or licence")
	}
	if in.Level != "" && in.Level != "beginner" && in.Level != "working" && in.Level != "advanced" && in.Level != "expert" && in.Level != "licensed" {
		return httpx.BadRequest("level not allowed")
	}
	if !validDate(in.IssuedOn) || !validDate(in.ExpiresOn) {
		return httpx.BadRequest("dates must be YYYY-MM-DD")
	}
	if in.IssuedOn != "" && in.ExpiresOn != "" && in.ExpiresOn < in.IssuedOn {
		return httpx.BadRequest("expiry cannot be before issue date")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		if err := s.requireManageable(ctx, tx, in.EmployeeID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			insert into employee_skills (tenant_id, employee_id, kind, name, level, issuer, reference,
				issued_on, expires_on, verified, verified_by, verified_at, document_id, note)
			values ($1,$2,$3,$4,$5,$6,$7,nullif($8,'')::date,nullif($9,'')::date,$10,
				case when $10 then nullif($11,'')::uuid else null end,
				case when $10 then now() else null end,
				nullif($12,'')::uuid,$13)
			on conflict (tenant_id, employee_id, kind, name) do update set
			  level=excluded.level, issuer=excluded.issuer, reference=excluded.reference,
			  issued_on=excluded.issued_on, expires_on=excluded.expires_on,
			  verified=excluded.verified, verified_by=excluded.verified_by,
			  verified_at=excluded.verified_at, document_id=excluded.document_id, note=excluded.note`,
			httpx.TenantID(ctx), in.EmployeeID, kind, strings.TrimSpace(in.Name), in.Level,
			in.Issuer, in.Reference, in.IssuedOn, in.ExpiresOn, in.Verified,
			httpx.UserID(ctx), in.DocumentID, in.Note)
		if err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "hr.skill.save", "employee", in.EmployeeID, nil,
			map[string]any{"kind": kind, "name": in.Name, "expires_on": in.ExpiresOn})
	})
}

func (s *Service) ListSkills(ctx context.Context, employeeID, kind string) ([]map[string]any, error) {
	return s.rows(ctx, `
		select id, employee_id, kind, name, level, issuer, reference,
		       coalesce(issued_on::text,'') as issued_on, coalesce(expires_on::text,'') as expires_on,
		       case when expires_on is null then null else (expires_on - current_date) end as days_to_expiry,
		       verified, coalesce(verified_at::text,'') as verified_at,
		       coalesce(document_id::text,'') as document_id, note, created_at::text
		from employee_skills
		where tenant_id=$1 and ($2='' or employee_id=$2::uuid) and ($3='' or kind=$3)
		order by kind, name limit 500`, httpx.TenantID(ctx), employeeID, kind)
}

// ExpiringSkills lists certificates and licences expiring soon.
func (s *Service) ExpiringSkills(ctx context.Context, days int) ([]map[string]any, error) {
	if days <= 0 {
		days = 90
	}
	return s.rows(ctx, `
		select es.id, es.employee_id, coalesce(e.first_name || ' ' || e.last_name,'') as employee_name,
		       es.kind, es.name, es.expires_on::text, (es.expires_on - current_date) as days_to_expiry
		from employee_skills es
		join employees e on e.id=es.employee_id and e.tenant_id=es.tenant_id
		where es.tenant_id=$1 and es.expires_on is not null
		  and es.expires_on <= current_date + $2::int
		order by es.expires_on limit 200`, httpx.TenantID(ctx), days)
}

// ---------- training rules ----------

type CourseRequirementInput struct {
	CourseID     string `json:"course_id"`
	AppliesTo    string `json:"applies_to"`
	MatchValue   string `json:"match_value"`
	DueAfterDays int    `json:"due_after_days"`
	RepeatYearly bool   `json:"repeat_yearly"`
	Active       bool   `json:"active"`
	Note         string `json:"note"`
}

func (s *Service) UpsertCourseRequirement(ctx context.Context, in CourseRequirementInput) error {
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return err
	}
	if in.CourseID == "" {
		return httpx.BadRequest("course_id required")
	}
	applies := in.AppliesTo
	if applies == "" {
		applies = "all"
	}
	if applies != "all" && applies != "department" && applies != "job_title" && applies != "classification" && applies != "worker_type" {
		return httpx.BadRequest("applies_to not allowed")
	}
	if in.DueAfterDays < 0 {
		return httpx.BadRequest("due_after_days cannot be negative")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			insert into course_requirements (tenant_id, course_id, applies_to, match_value,
				due_after_days, repeat_yearly, active, note)
			values ($1,$2,$3,$4,$5,$6,$7,$8)
			on conflict (tenant_id, course_id, applies_to, match_value) do update set
			  due_after_days=excluded.due_after_days, repeat_yearly=excluded.repeat_yearly,
			  active=excluded.active, note=excluded.note`,
			httpx.TenantID(ctx), in.CourseID, applies, in.MatchValue, in.DueAfterDays,
			in.RepeatYearly, in.Active, in.Note)
		if err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "hr.training_rule.save", "course", in.CourseID, nil,
			map[string]any{"applies_to": applies, "due_after_days": in.DueAfterDays})
	})
}

func (s *Service) ListCourseRequirements(ctx context.Context) ([]map[string]any, error) {
	return s.rows(ctx, `
		select r.id, r.course_id, coalesce(c.title,'') as course_title, r.applies_to, r.match_value,
		       r.due_after_days, r.repeat_yearly, r.active, r.note, r.created_at::text
		from course_requirements r
		left join courses c on c.id=r.course_id and c.tenant_id=r.tenant_id
		where r.tenant_id=$1 order by r.created_at desc limit 200`, httpx.TenantID(ctx))
}

// ApplyCourseRequirements enrols one person in every active course
// that applies to them. Dates come from the rule and the anchor date
// the manager gives (usually the start date). Returns enrolments made.
func (s *Service) ApplyCourseRequirements(ctx context.Context, employeeID, anchorDate string) (int, error) {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return 0, err
	}
	if anchorDate == "" {
		anchorDate = time.Now().UTC().Format("2006-01-02")
	}
	if !validDate(anchorDate) {
		return 0, httpx.BadRequest("anchor date must be YYYY-MM-DD")
	}
	n := 0
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		if err := s.requireManageable(ctx, tx, employeeID); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
			select r.id, r.course_id, r.due_after_days,
			       (g.dept is not null or r.applies_to='all')
			from course_requirements r
			left join lateral (
			  select e.id as dept from employees e where e.id=$2 and e.tenant_id=$1
			) g on true
			where r.tenant_id=$1 and r.active
			  and (
			    r.applies_to='all'
			    or (r.applies_to='department' and exists (
			      select 1 from employments m where m.tenant_id=$1 and m.employee_id=$2
			        and m.status='active'
			        and coalesce((select d.name from departments d where d.id=m.department_id and d.tenant_id=$1),'') = r.match_value))
			    or (r.applies_to='job_title' and exists (
			      select 1 from employees e where e.id=$2 and e.tenant_id=$1
			        and coalesce(e.job_title,'') = r.match_value))
			    or (r.applies_to='classification' and exists (
			      select 1 from employments m where m.tenant_id=$1 and m.employee_id=$2
			        and m.status='active' and m.classification_code = r.match_value))
			    or (r.applies_to='worker_type' and exists (
			      select 1 from employees e where e.id=$2 and e.tenant_id=$1
			        and coalesce(e.worker_type,'') = r.match_value))
			  )
			order by r.created_at`, httpx.TenantID(ctx), employeeID)
		if err != nil {
			return err
		}
		type rule struct {
			id, course string
			dueDays    int
		}
		var rules []rule
		for rows.Next() {
			var r rule
			var dummy bool
			if err := rows.Scan(&r.id, &r.course, &r.dueDays, &dummy); err != nil {
				rows.Close()
				return err
			}
			rules = append(rules, r)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		for _, r := range rules {
			tag, err := tx.Exec(ctx, `
				insert into course_enrolments (tenant_id, course_id, employee_id, status, required, requirement_id, due_on)
				values ($1,$2,$3,'enrolled',true,$4, ($5::date + $6::int))
				on conflict (tenant_id, course_id, employee_id) do update set
				  required=true, requirement_id=excluded.requirement_id,
				  due_on=coalesce(course_enrolments.due_on, excluded.due_on)
				where course_enrolments.status not in ('completed')`,
				httpx.TenantID(ctx), r.course, employeeID, r.id, anchorDate, r.dueDays)
			if err != nil {
				return err
			}
			n += int(tag.RowsAffected())
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "hr.training.apply", "employee", employeeID, nil,
			map[string]any{"anchor": anchorDate, "enrolments": n})
	})
	return n, err
}

// EnrolRequiredCourse enrols one person in one course as required,
// due on a date the manager sets. Nothing is invented.
func (s *Service) EnrolRequiredCourse(ctx context.Context, courseID, employeeID, dueOn string) error {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return err
	}
	if dueOn != "" && !validDate(dueOn) {
		return httpx.BadRequest("due date must be YYYY-MM-DD")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		if err := s.requireManageable(ctx, tx, employeeID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			insert into course_enrolments (tenant_id, course_id, employee_id, status, required, due_on)
			values ($1,$2,$3,'enrolled',true,nullif($4,'')::date)
			on conflict (tenant_id, course_id, employee_id) do update set
			  required=true, due_on=coalesce(excluded.due_on, course_enrolments.due_on)`,
			httpx.TenantID(ctx), courseID, employeeID, dueOn)
		if err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "hr.training.enrol_required", "employee", employeeID, nil,
			map[string]any{"course_id": courseID, "due_on": dueOn})
	})
}

// StartCourse marks an enrolment in progress.
func (s *Service) StartCourse(ctx context.Context, enrolmentID string) error {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return err
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `update course_enrolments set status='in_progress', started_at=now()
			where tenant_id=$1 and id=$2 and status='enrolled'`, httpx.TenantID(ctx), enrolmentID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.Conflict("enrolment not found or not enrolled")
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "hr.training.start", "course_enrolment", enrolmentID, nil, nil)
	})
}
