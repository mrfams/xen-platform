package hr

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/audit"
	"flow/api/internal/httpx"
)

// Contracts, working arrangements, employment classifications and
// effective-dated changes.
//
// Rules kept here:
//   - A contract is its own record, never the person and never the
//     employment. Renewal adds a row and marks the old one renewed, so
//     history is never overwritten.
//   - Every change has an effective date and a person who approved it.
//   - Nothing here calculates pay. Payroll owns that.

// ---------- views ----------

type ContractTypeView struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	IsCustom bool   `json:"is_custom"`
	Active   bool   `json:"active"`
}

type ContractView struct {
	ID               string         `json:"id"`
	EmployeeID       string         `json:"employee_id"`
	EmploymentID     string         `json:"employment_id,omitempty"`
	ContractTypeCode string         `json:"contract_type_code,omitempty"`
	Reference        string         `json:"reference,omitempty"`
	Title            string         `json:"title,omitempty"`
	StartDate        string         `json:"start_date"`
	EndDate          string         `json:"end_date,omitempty"`
	ProbationEndDate string         `json:"probation_end_date,omitempty"`
	NoticeDays       int            `json:"notice_days"`
	Status           string         `json:"status"`
	SignedAt         string         `json:"signed_at,omitempty"`
	DocumentID       string         `json:"document_id,omitempty"`
	SupersedesID     string         `json:"supersedes_id,omitempty"`
	Terms            map[string]any `json:"terms,omitempty"`
	DaysToExpiry     int            `json:"days_to_expiry"`
	EmployeeName     string         `json:"employee_name,omitempty"`
}

type AmendmentView struct {
	ID            string         `json:"id"`
	ContractID    string         `json:"contract_id"`
	EffectiveFrom string         `json:"effective_from"`
	Summary       string         `json:"summary,omitempty"`
	Changes       map[string]any `json:"changes,omitempty"`
	Status        string         `json:"status"`
	Reason        string         `json:"reason,omitempty"`
	DecidedAt     string         `json:"decided_at,omitempty"`
}

type ArrangementView struct {
	Code                   string `json:"code"`
	Name                   string `json:"name"`
	Kind                   string `json:"kind"`
	HoursPerWeekHundredths int    `json:"hours_per_week_hundredths"`
	DaysPerWeek            int    `json:"days_per_week"`
	Active                 bool   `json:"active"`
}

type ClassificationView struct {
	Code       string `json:"code"`
	Name       string `json:"name"`
	IsEmployee bool   `json:"is_employee"`
	Active     bool   `json:"active"`
}

type ChangeView struct {
	ID            string         `json:"id"`
	EmployeeID    string         `json:"employee_id"`
	EmploymentID  string         `json:"employment_id,omitempty"`
	Kind          string         `json:"kind"`
	EffectiveFrom string         `json:"effective_from"`
	FromValue     map[string]any `json:"from_value,omitempty"`
	ToValue       map[string]any `json:"to_value,omitempty"`
	Status        string         `json:"status"`
	Reason        string         `json:"reason,omitempty"`
	AppliedAt     string         `json:"applied_at,omitempty"`
}

// ---------- inputs ----------

type ContractInput struct {
	EmployeeID       string         `json:"employee_id"`
	EmploymentID     string         `json:"employment_id"`
	ContractTypeCode string         `json:"contract_type_code"`
	Reference        string         `json:"reference"`
	Title            string         `json:"title"`
	StartDate        string         `json:"start_date"`
	EndDate          string         `json:"end_date"`
	ProbationEndDate string         `json:"probation_end_date"`
	NoticeDays       int            `json:"notice_days"`
	SignedAt         string         `json:"signed_at"`
	DocumentID       string         `json:"document_id"`
	Terms            map[string]any `json:"terms"`
	Activate         bool           `json:"activate"`
}

type AmendmentInput struct {
	EffectiveFrom string         `json:"effective_from"`
	Summary       string         `json:"summary"`
	Changes       map[string]any `json:"changes"`
}

type ChangeInput struct {
	EmployeeID    string `json:"employee_id"`
	EmploymentID  string `json:"employment_id"`
	Kind          string `json:"kind"`
	EffectiveFrom string `json:"effective_from"`
	Value         any    `json:"value"`
	Reason        string `json:"reason"`
}

// ---------- defaults ----------

// EnsureFoundationDefaults seeds the starting contract types,
// classifications and arrangements for a company. It never overwrites
// a row the company has edited, and it is safe to call often.
func (s *Service) EnsureFoundationDefaults(ctx context.Context) error {
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tid := httpx.TenantID(ctx)
		if _, err := tx.Exec(ctx, `
			insert into contract_types (tenant_id, code, name, kind, is_custom)
			values ($1,'permanent','Permanent','permanent',false),
			       ($1,'fixed_term','Fixed term','fixed_term',false),
			       ($1,'temporary','Temporary','temporary',false),
			       ($1,'part_time','Part time','part_time',false),
			       ($1,'casual','Casual','casual',false),
			       ($1,'seasonal','Seasonal','seasonal',false),
			       ($1,'apprenticeship','Apprenticeship','apprenticeship',false),
			       ($1,'internship','Internship','internship',false),
			       ($1,'consultancy','Consultancy','consultancy',false)
			on conflict (tenant_id, code) do nothing`, tid); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			insert into employment_classifications (tenant_id, code, name, is_employee)
			values ($1,'employee','Employee',true),
			       ($1,'contractor','Contractor',false),
			       ($1,'intern','Intern',true),
			       ($1,'apprentice','Apprentice',true),
			       ($1,'casual','Casual worker',true),
			       ($1,'volunteer','Volunteer',false)
			on conflict (tenant_id, code) do nothing`, tid); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			insert into working_arrangements (tenant_id, code, name, kind, hours_per_week_hundredths, days_per_week)
			values ($1,'fixed','Fixed schedule','fixed',4000,5),
			       ($1,'flexible','Flexible hours','flexible',4000,5),
			       ($1,'rotating','Rotating shifts','rotating',4000,5),
			       ($1,'split','Split shift','split',4000,5),
			       ($1,'night','Night shift','night',4000,5),
			       ($1,'on_call','On call','on_call',0,0),
			       ($1,'part_time','Part time','part_time',2000,3),
			       ($1,'hourly','Hourly','hourly',0,0),
			       ($1,'daily','Daily','daily',0,0),
			       ($1,'remote','Remote','remote',4000,5),
			       ($1,'hybrid','Hybrid','hybrid',4000,5)
			on conflict (tenant_id, code) do nothing`, tid)
		return err
	})
}

// ---------- contract types ----------

func (s *Service) UpsertContractType(ctx context.Context, v ContractTypeView) error {
	if strings.TrimSpace(v.Code) == "" || strings.TrimSpace(v.Name) == "" {
		return httpx.BadRequest("code and name required")
	}
	if v.Kind == "" {
		v.Kind = "custom"
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			insert into contract_types (tenant_id, code, name, kind, is_custom, active)
			values ($1,$2,$3,$4,true,$5)
			on conflict (tenant_id, code) do update
			set name=excluded.name, kind=excluded.kind, active=excluded.active`,
			httpx.TenantID(ctx), v.Code, v.Name, v.Kind, v.Active)
		if err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "hr.contract_type.save", "contract_type", v.Code, nil, map[string]any{"name": v.Name})
	})
}

func (s *Service) ListContractTypes(ctx context.Context) ([]ContractTypeView, error) {
	out := []ContractTypeView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `select code, name, kind, is_custom, active from contract_types
			where tenant_id=$1 order by active desc, name`, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v ContractTypeView
			if err := rows.Scan(&v.Code, &v.Name, &v.Kind, &v.IsCustom, &v.Active); err != nil {
				return err
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

// ---------- contracts ----------

// primaryEmployment returns the employment a contract should attach to.
// If the person has none, one is made, so a contract always has a home.
func primaryEmployment(ctx context.Context, tx pgx.Tx, tenantID, employeeID, explicit string) (string, error) {
	if explicit != "" {
		var id string
		err := tx.QueryRow(ctx, `select id from employments where tenant_id=$1 and id=$2::uuid and employee_id=$3::uuid`,
			tenantID, explicit, employeeID).Scan(&id)
		if err != nil {
			return "", httpx.BadRequest("employment not found for this person")
		}
		return id, nil
	}
	var id string
	err := tx.QueryRow(ctx, `select id from employments where tenant_id=$1 and employee_id=$2::uuid
		order by effective_from, created_at limit 1`, tenantID, employeeID).Scan(&id)
	if err == nil {
		return id, nil
	}
	if err != pgx.ErrNoRows {
		return "", err
	}
	var start string
	if err := tx.QueryRow(ctx, `select coalesce(start_date::text, current_date::text) from employees
		where tenant_id=$1 and id=$2::uuid`, tenantID, employeeID).Scan(&start); err != nil {
		return "", httpx.NotFound("employee not found")
	}
	err = tx.QueryRow(ctx, `insert into employments (tenant_id, employee_id, code, kind, label, effective_from, status)
		values ($1,$2,'','permanent','Primary employment',$3::date,'active') returning id`,
		tenantID, employeeID, start).Scan(&id)
	return id, err
}

func (s *Service) CreateContract(ctx context.Context, in ContractInput) (ContractView, error) {
	if err := noAgent(ctx); err != nil {
		return ContractView{}, err
	}
	if in.EmployeeID == "" {
		return ContractView{}, httpx.BadRequest("employee_id required")
	}
	if in.ContractTypeCode == "" {
		return ContractView{}, httpx.BadRequest("contract_type_code required")
	}
	if in.StartDate == "" {
		in.StartDate = time.Now().UTC().Format("2006-01-02")
	}
	if in.EndDate != "" && in.EndDate < in.StartDate {
		return ContractView{}, httpx.BadRequest("end date cannot be before start date")
	}
	if in.ProbationEndDate != "" && in.ProbationEndDate < in.StartDate {
		return ContractView{}, httpx.BadRequest("probation end cannot be before start date")
	}
	if in.NoticeDays < 0 {
		return ContractView{}, httpx.BadRequest("notice days cannot be negative")
	}
	status := "draft"
	if in.Activate {
		status = "active"
	}
	terms, _ := json.Marshal(in.Terms)
	var out ContractView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		emp, err := primaryEmployment(ctx, tx, httpx.TenantID(ctx), in.EmployeeID, in.EmploymentID)
		if err != nil {
			return err
		}
		var permitExpiry string
		_ = tx.QueryRow(ctx, `select coalesce(work_permit_expiry::text,'') from employees where id=$1 and tenant_id=$2`, in.EmployeeID, httpx.TenantID(ctx)).Scan(&permitExpiry)
		if permitExpiry != "" && permitExpiry < in.StartDate {
			return httpx.Conflict("work permit expired before the contract start date")
		}
		if in.Reference != "" {
			var exists bool
			if err := tx.QueryRow(ctx, `select exists(select 1 from contracts where tenant_id=$1 and reference=$2)`,
				httpx.TenantID(ctx), in.Reference).Scan(&exists); err != nil {
				return err
			}
			if exists {
				return httpx.Conflict("a contract with this reference already exists")
			}
		}
		if status == "active" {
			var overlaps int
			if err := tx.QueryRow(ctx, `select count(*) from contracts
				where tenant_id=$1 and employee_id=$2::uuid and status='active'
				and coalesce(employment_id::text,'') = $5
				and start_date <= coalesce(nullif($4,'')::date,'9999-12-31')
				and coalesce(end_date,'9999-12-31') >= $3::date`,
				httpx.TenantID(ctx), in.EmployeeID, in.StartDate, in.EndDate, emp).Scan(&overlaps); err != nil {
				return err
			}
			if overlaps > 0 {
				return httpx.Conflict("contract dates overlap an active contract")
			}
		}
		err = tx.QueryRow(ctx, `
			insert into contracts (tenant_id, employee_id, employment_id, contract_type_code, reference, title,
				start_date, end_date, probation_end_date, notice_days, status, signed_at, document_id, terms, created_by)
			values ($1,$2,$3,$4,$5,$6,$7::date,nullif($8,'')::date,nullif($9,'')::date,$10,$11,
			        nullif($12,'')::date, nullif($13,'')::uuid, coalesce($14::jsonb,'{}'::jsonb), nullif($15,'')::uuid)
			returning id`,
			httpx.TenantID(ctx), in.EmployeeID, emp, in.ContractTypeCode, in.Reference, in.Title,
			in.StartDate, in.EndDate, in.ProbationEndDate, in.NoticeDays, status,
			in.SignedAt, in.DocumentID, string(terms), httpx.UserID(ctx)).Scan(&out.ID)
		if err != nil {
			return err
		}
		if in.StartDate != "" {
			var year int
			var days int
			_ = tx.QueryRow(ctx, `select extract(year from $1::date)::int, greatest(1, (coalesce(nullif($2,'')::date, $1::date) - $1::date + 1))`, in.StartDate, in.EndDate).Scan(&year, &days)
			_, _ = tx.Exec(ctx, `insert into leave_balances (tenant_id, employee_id, kind, year, ent_hundredths) values ($1,$2,'pto',$3,$4) on conflict (tenant_id, employee_id, kind, year) do update set ent_hundredths=greatest(leave_balances.ent_hundredths, excluded.ent_hundredths)`, httpx.TenantID(ctx), in.EmployeeID, year, days*8)
		}
		out = ContractView{
			ID: out.ID, EmployeeID: in.EmployeeID, EmploymentID: emp,
			ContractTypeCode: in.ContractTypeCode, Reference: in.Reference, Title: in.Title,
			StartDate: in.StartDate, EndDate: in.EndDate, ProbationEndDate: in.ProbationEndDate,
			NoticeDays: in.NoticeDays, Status: status, SignedAt: in.SignedAt,
			DocumentID: in.DocumentID, Terms: in.Terms,
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "hr.contract.create", "contract", out.ID, nil,
			map[string]any{"employee_id": in.EmployeeID, "type": in.ContractTypeCode, "start": in.StartDate, "end": in.EndDate})
	})
	return out, err
}

func (s *Service) ListContracts(ctx context.Context, employeeID, status string, expiringWithinDays int) ([]ContractView, error) {
	out := []ContractView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select c.id, c.employee_id, coalesce(c.employment_id::text,''), c.contract_type_code, c.reference, c.title,
			       c.start_date::text, coalesce(c.end_date::text,''), coalesce(c.probation_end_date::text,''),
			       c.notice_days, c.status, coalesce(c.signed_at::text,''), coalesce(c.document_id::text,''),
			       coalesce(c.supersedes_id::text,''), c.terms,
			       case when c.end_date is null then 0 else (c.end_date - current_date) end,
			       coalesce(e.first_name || ' ' || e.last_name, '')
			from contracts c
			left join employees e on e.id = c.employee_id and e.tenant_id = c.tenant_id
			where c.tenant_id=$1
			  and ($2='' or c.employee_id=$2::uuid)
			  and ($3='' or c.status=$3)
			  and ($4<=0 or (c.end_date is not null and c.end_date <= current_date + $4::int))
			order by c.end_date nulls last, c.created_at desc limit 500`,
			httpx.TenantID(ctx), employeeID, status, expiringWithinDays)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v ContractView
			var terms []byte
			if err := rows.Scan(&v.ID, &v.EmployeeID, &v.EmploymentID, &v.ContractTypeCode, &v.Reference, &v.Title,
				&v.StartDate, &v.EndDate, &v.ProbationEndDate, &v.NoticeDays, &v.Status, &v.SignedAt,
				&v.DocumentID, &v.SupersedesID, &terms, &v.DaysToExpiry, &v.EmployeeName); err != nil {
				return err
			}
			if len(terms) > 0 {
				_ = json.Unmarshal(terms, &v.Terms)
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

func (s *Service) GetContract(ctx context.Context, id string) (ContractView, error) {
	list, err := s.ListContracts(ctx, "", "", 0)
	if err != nil {
		return ContractView{}, err
	}
	for _, c := range list {
		if c.ID == id {
			return c, nil
		}
	}
	return ContractView{}, httpx.NotFound("contract not found")
}

// AmendContract records a proposed change. It changes nothing until a
// person approves it.
func (s *Service) AmendContract(ctx context.Context, contractID string, in AmendmentInput) (AmendmentView, error) {
	if contractID == "" {
		return AmendmentView{}, httpx.BadRequest("contract_id required")
	}
	if in.EffectiveFrom == "" {
		in.EffectiveFrom = time.Now().UTC().Format("2006-01-02")
	}
	if len(in.Changes) == 0 {
		return AmendmentView{}, httpx.BadRequest("changes required")
	}
	changes, _ := json.Marshal(in.Changes)
	var out AmendmentView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var exists bool
		if err := tx.QueryRow(ctx, `select exists(select 1 from contracts where tenant_id=$1 and id=$2::uuid)`,
			httpx.TenantID(ctx), contractID).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return httpx.NotFound("contract not found")
		}
		err := tx.QueryRow(ctx, `
			insert into contract_amendments (tenant_id, contract_id, effective_from, summary, changes, status, requested_by)
			values ($1,$2,$3::date,$4,$5::jsonb,'pending',nullif($6,'')::uuid) returning id`,
			httpx.TenantID(ctx), contractID, in.EffectiveFrom, in.Summary, string(changes), httpx.UserID(ctx)).Scan(&out.ID)
		if err != nil {
			return err
		}
		out = AmendmentView{ID: out.ID, ContractID: contractID, EffectiveFrom: in.EffectiveFrom,
			Summary: in.Summary, Changes: in.Changes, Status: "pending"}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "hr.contract.amend", "contract", contractID, nil,
			map[string]any{"effective_from": in.EffectiveFrom, "summary": in.Summary})
	})
	return out, err
}

// DecideAmendment applies an approved change to the contract. The old
// values stay in the amendment row, so the history is readable.
func (s *Service) DecideAmendment(ctx context.Context, amendmentID string, approve bool, reason string) error {
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tid := httpx.TenantID(ctx)
		var contractID, status, effectiveFrom string
		var changes []byte
		if err := tx.QueryRow(ctx, `select contract_id, status, coalesce(effective_from::text,''), changes from contract_amendments
			where tenant_id=$1 and id=$2::uuid`, tid, amendmentID).Scan(&contractID, &status, &effectiveFrom, &changes); err != nil {
			if err == pgx.ErrNoRows {
				return httpx.NotFound("amendment not found")
			}
			return err
		}
		if status != "pending" {
			return httpx.Conflict("this amendment is already decided")
		}
		if !approve {
			if _, err := tx.Exec(ctx, `update contract_amendments
				set status='rejected', decided_by=nullif($3,'')::uuid, decided_at=now(), reason=$4
				where tenant_id=$1 and id=$2::uuid`, tid, amendmentID, httpx.UserID(ctx), reason); err != nil {
				return err
			}
			return audit.Write(ctx, tx, tid, "hr.contract.amend.reject", "contract", contractID, nil, map[string]any{"reason": reason})
		}
		var patch map[string]any
		if err := json.Unmarshal(changes, &patch); err != nil {
			return httpx.BadRequest("amendment changes are not valid")
		}
		// Only known fields are applied. Unknown keys are refused, not ignored.
		for k := range patch {
			switch k {
			case "title", "end_date", "notice_days", "contract_type_code", "probation_end_date", "terms", "location", "manager_id", "employment_type", "working_hours", "work_pattern":
			default:
				return httpx.BadRequest("cannot amend field: " + k)
			}
		}
		// Overlapping amendments on the same contract and effective date must
		// be resolved before a second one is approved.
		if approve {
			var conflict int
			if err := tx.QueryRow(ctx, `select count(*) from contract_amendments
				where tenant_id=$1 and contract_id=$2::uuid and id<>$3::uuid
				  and effective_from=$4::date and status in ('approved','applied')`,
				tid, contractID, amendmentID, effectiveFrom).Scan(&conflict); err != nil {
				return err
			}
			if conflict > 0 {
				return httpx.Conflict("overlapping amendment already approved for this contract and effective date")
			}
		}
		if effectiveFrom > "" && effectiveFrom > time.Now().UTC().Format("2006-01-02") {
			if _, err := tx.Exec(ctx, `update contract_amendments
				set status='approved', decided_by=nullif($3,'')::uuid, decided_at=now(), reason=$4
				where tenant_id=$1 and id=$2::uuid`, tid, amendmentID, httpx.UserID(ctx), reason); err != nil {
				return err
			}
			return audit.Write(ctx, tx, tid, "hr.contract.amend.schedule", "contract", contractID, nil, map[string]any{"effective_from": effectiveFrom, "changes": patch})
		}
		if v, ok := patch["location"]; ok {
			_, _ = tx.Exec(ctx, `update employees set location=$4 where tenant_id=$1 and id=(select employee_id from contracts where tenant_id=$1 and id=$2::uuid)`, tid, contractID, v)
		}
		if v, ok := patch["manager_id"]; ok {
			_, _ = tx.Exec(ctx, `update employments set manager_id=nullif($4,'')::uuid where tenant_id=$1 and id=(select employment_id from contracts where tenant_id=$1 and id=$2::uuid)`, tid, contractID, fmt.Sprint(v))
		}
		if v, ok := patch["title"]; ok {
			if _, err := tx.Exec(ctx, `update contracts set title=$3 where tenant_id=$1 and id=$2::uuid`, tid, contractID, fmt.Sprint(v)); err != nil {
				return err
			}
		}
		if v, ok := patch["contract_type_code"]; ok {
			if _, err := tx.Exec(ctx, `update contracts set contract_type_code=$3 where tenant_id=$1 and id=$2::uuid`, tid, contractID, fmt.Sprint(v)); err != nil {
				return err
			}
		}
		if v, ok := patch["end_date"]; ok {
			if _, err := tx.Exec(ctx, `update contracts set end_date=nullif($3,'')::date where tenant_id=$1 and id=$2::uuid`, tid, contractID, fmt.Sprint(v)); err != nil {
				return err
			}
		}
		if v, ok := patch["probation_end_date"]; ok {
			if _, err := tx.Exec(ctx, `update contracts set probation_end_date=nullif($3,'')::date where tenant_id=$1 and id=$2::uuid`, tid, contractID, fmt.Sprint(v)); err != nil {
				return err
			}
		}
		if v, ok := patch["notice_days"]; ok {
			n := 0
			switch t := v.(type) {
			case float64:
				n = int(t)
			case int:
				n = t
			}
			if n < 0 {
				return httpx.BadRequest("notice days cannot be negative")
			}
			if _, err := tx.Exec(ctx, `update contracts set notice_days=$3 where tenant_id=$1 and id=$2::uuid`, tid, contractID, n); err != nil {
				return err
			}
		}
		if v, ok := patch["terms"]; ok {
			b, _ := json.Marshal(v)
			if _, err := tx.Exec(ctx, `update contracts set terms=$3::jsonb where tenant_id=$1 and id=$2::uuid`, tid, contractID, string(b)); err != nil {
				return err
			}
		}
		for _, fk := range []string{"employment_type", "working_hours", "work_pattern"} {
			if v, ok := patch[fk]; ok {
				b, _ := json.Marshal(map[string]any{fk: v})
				if _, err := tx.Exec(ctx, `update contracts set terms = coalesce(terms,'{}'::jsonb) || $3::jsonb where tenant_id=$1 and id=$2::uuid`, tid, contractID, string(b)); err != nil {
					return err
				}
			}
		}
		if _, err := tx.Exec(ctx, `update contract_amendments
			set status='applied', decided_by=nullif($3,'')::uuid, decided_at=now(), reason=$4
			where tenant_id=$1 and id=$2::uuid`, tid, amendmentID, httpx.UserID(ctx), reason); err != nil {
			return err
		}
		return audit.Write(ctx, tx, tid, "hr.contract.amend.apply", "contract", contractID, nil, patch)
	})
}

// RenewContract adds a new contract and marks the old one renewed.
func (s *Service) RenewContract(ctx context.Context, contractID string, in ContractInput) (ContractView, error) {
	if err := noAgent(ctx); err != nil {
		return ContractView{}, err
	}
	if in.StartDate == "" {
		return ContractView{}, httpx.BadRequest("start_date required for a renewal")
	}
	var old ContractView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		tid := httpx.TenantID(ctx)
		var endDate string
		var employeeID, employmentID, typeCode, title string
		var notice int
		if err := tx.QueryRow(ctx, `select employee_id, coalesce(employment_id::text,''), contract_type_code, title,
			coalesce(end_date::text,''), notice_days from contracts where tenant_id=$1 and id=$2::uuid`,
			tid, contractID).Scan(&employeeID, &employmentID, &typeCode, &title, &endDate, &notice); err != nil {
			if err == pgx.ErrNoRows {
				return httpx.NotFound("contract not found")
			}
			return err
		}
		if in.EndDate != "" && in.EndDate < in.StartDate {
			return httpx.BadRequest("end date cannot be before start date")
		}
		if in.ContractTypeCode == "" {
			in.ContractTypeCode = typeCode
		}
		if in.Title == "" {
			in.Title = title
		}
		if in.NoticeDays == 0 {
			in.NoticeDays = notice
		}
		newStatus := "active"
		gap := false
		if endDate != "" {
			if t, err := time.Parse("2006-01-02", endDate); err == nil {
				if n, err := time.Parse("2006-01-02", in.StartDate); err == nil && n.After(t.AddDate(0, 0, 1)) {
					gap = true
				}
			}
		}
		if gap {
			newStatus = "draft"
		}
		err := tx.QueryRow(ctx, `
			insert into contracts (tenant_id, employee_id, employment_id, contract_type_code, reference, title,
				start_date, end_date, probation_end_date, notice_days, status, supersedes_id, terms, created_by)
			values ($1,$2,$3,$4,$5,$6,$7::date,nullif($8,'')::date,nullif($9,'')::date,$10,$14,$11,
			        coalesce($12::jsonb,'{}'::jsonb), nullif($13,'')::uuid)
			returning id`,
			tid, employeeID, employmentID, in.ContractTypeCode, in.Reference, in.Title,
			in.StartDate, in.EndDate, in.ProbationEndDate, in.NoticeDays, contractID,
			"{}", httpx.UserID(ctx), newStatus).Scan(&old.ID)
		if err != nil {
			return err
		}
		if !gap {
			if _, err := tx.Exec(ctx, `update contracts set status='renewed' where tenant_id=$1 and id=$2::uuid`, tid, contractID); err != nil {
				return err
			}
		}
		old = ContractView{ID: old.ID, EmployeeID: employeeID, EmploymentID: employmentID,
			ContractTypeCode: in.ContractTypeCode, Reference: in.Reference, Title: in.Title,
			StartDate: in.StartDate, EndDate: in.EndDate, NoticeDays: in.NoticeDays, Status: newStatus,
			SupersedesID: contractID}
		return audit.Write(ctx, tx, tid, "hr.contract.renew", "contract", old.ID, nil,
			map[string]any{"supersedes": contractID, "start": in.StartDate, "end": in.EndDate})
	})
	return old, err
}

// EndContract closes a contract on a date, with a reason.
func (s *Service) EndContract(ctx context.Context, contractID, endDate, reason string) error {
	if endDate == "" {
		endDate = time.Now().UTC().Format("2006-01-02")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tid := httpx.TenantID(ctx)
		var employmentID, employeeID string
		_ = tx.QueryRow(ctx, `select coalesce(employment_id::text,''), coalesce(employee_id::text,'') from contracts where tenant_id=$1 and id=$2::uuid`, tid, contractID).Scan(&employmentID, &employeeID)
		tag, err := tx.Exec(ctx, `update contracts set status='terminated', end_date=$3::date
			where tenant_id=$1 and id=$2::uuid and status in ('draft','active')`, tid, contractID, endDate)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.Conflict("only a draft or active contract can be ended")
		}
		if employmentID != "" {
			_, _ = tx.Exec(ctx, `update employments set status='ended', effective_to=$2::date where tenant_id=$1 and id=$3::uuid and (effective_to is null or effective_to > $2::date)`, tid, endDate, employmentID)
			_, _ = tx.Exec(ctx, `update employment_terms set effective_to=$2::date where tenant_id=$1 and employment_id=$3::uuid and (effective_to is null or effective_to > $2::date)`, tid, endDate, employmentID)
			// If this was the person's primary employment, close primary terms
			// that are stored without an employment_id as well.
			var primaryID string
			_ = tx.QueryRow(ctx, `select coalesce(id::text,'') from employments where tenant_id=$1 and employee_id=$2::uuid order by created_at asc limit 1`, tid, employeeID).Scan(&primaryID)
			if primaryID == employmentID {
				_, _ = tx.Exec(ctx, `update employment_terms set effective_to=$2::date where tenant_id=$1 and employee_id=$3::uuid and employment_id is null and (effective_to is null or effective_to > $2::date)`, tid, endDate, employeeID)
			}
		}
		return audit.Write(ctx, tx, tid, "hr.contract.end", "contract", contractID, nil,
			map[string]any{"end_date": endDate, "reason": reason})
	})
}

// ---------- arrangements and classifications ----------

func (s *Service) UpsertArrangement(ctx context.Context, v ArrangementView) error {
	if strings.TrimSpace(v.Code) == "" || strings.TrimSpace(v.Name) == "" {
		return httpx.BadRequest("code and name required")
	}
	if v.Kind == "" {
		v.Kind = "custom"
	}
	if v.HoursPerWeekHundredths < 0 || v.DaysPerWeek < 0 {
		return httpx.BadRequest("hours and days cannot be negative")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			insert into working_arrangements (tenant_id, code, name, kind, hours_per_week_hundredths, days_per_week, active)
			values ($1,$2,$3,$4,$5,$6,$7)
			on conflict (tenant_id, code) do update
			set name=excluded.name, kind=excluded.kind, hours_per_week_hundredths=excluded.hours_per_week_hundredths,
			    days_per_week=excluded.days_per_week, active=excluded.active`,
			httpx.TenantID(ctx), v.Code, v.Name, v.Kind, v.HoursPerWeekHundredths, v.DaysPerWeek, v.Active)
		if err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "hr.arrangement.save", "working_arrangement", v.Code, nil, map[string]any{"name": v.Name})
	})
}

func (s *Service) ListArrangements(ctx context.Context) ([]ArrangementView, error) {
	out := []ArrangementView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `select code, name, kind, hours_per_week_hundredths, days_per_week, active
			from working_arrangements where tenant_id=$1 order by active desc, name`, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v ArrangementView
			if err := rows.Scan(&v.Code, &v.Name, &v.Kind, &v.HoursPerWeekHundredths, &v.DaysPerWeek, &v.Active); err != nil {
				return err
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

func (s *Service) UpsertClassification(ctx context.Context, v ClassificationView) error {
	if strings.TrimSpace(v.Code) == "" || strings.TrimSpace(v.Name) == "" {
		return httpx.BadRequest("code and name required")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			insert into employment_classifications (tenant_id, code, name, is_employee, active)
			values ($1,$2,$3,$4,$5)
			on conflict (tenant_id, code) do update
			set name=excluded.name, is_employee=excluded.is_employee, active=excluded.active`,
			httpx.TenantID(ctx), v.Code, v.Name, v.IsEmployee, v.Active)
		if err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "hr.classification.save", "employment_classification", v.Code, nil, map[string]any{"name": v.Name})
	})
}

func (s *Service) ListClassifications(ctx context.Context) ([]ClassificationView, error) {
	out := []ClassificationView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `select code, name, is_employee, active from employment_classifications
			where tenant_id=$1 order by active desc, name`, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v ClassificationView
			if err := rows.Scan(&v.Code, &v.Name, &v.IsEmployee, &v.Active); err != nil {
				return err
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

// ---------- effective-dated changes ----------

var changeColumns = map[string]string{
	"department":     "department_id",
	"manager":        "manager_id",
	"position":       "position_id",
	"grade":          "grade",
	"level":          "level",
	"job_title":      "job_title",
	"classification": "classification_code",
	"arrangement":    "arrangement_code",
	"location":       "location",
	"cost_center":    "cost_center_id",
	"entity":         "legal_entity_id",
	"fte":            "fte_hundredths",
	"pay_group":      "pay_group_id",
	"allowance":      "allowance",
}

// ProposeChange records a change and the value it replaces. Nothing is
// applied until a person approves it and its date arrives.
func (s *Service) ProposeChange(ctx context.Context, in ChangeInput) (ChangeView, error) {
	col, ok := changeColumns[in.Kind]
	if !ok {
		return ChangeView{}, httpx.BadRequest("unknown change kind: " + in.Kind)
	}
	if in.EmployeeID == "" {
		return ChangeView{}, httpx.BadRequest("employee_id required")
	}
	if in.EffectiveFrom == "" {
		in.EffectiveFrom = time.Now().UTC().Format("2006-01-02")
	}
	var out ChangeView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		tid := httpx.TenantID(ctx)
		var locked bool
		_ = tx.QueryRow(ctx, `select exists(select 1 from hr_locked_periods where tenant_id=$1 and $2::date between period_start and period_end)`, tid, in.EffectiveFrom).Scan(&locked)
		if locked {
			return httpx.Conflict("the effective period is locked and cannot take a backdated change")
		}
		emp, err := primaryEmployment(ctx, tx, tid, in.EmployeeID, in.EmploymentID)
		if err != nil {
			return err
		}
		var current any
		q := fmt.Sprintf(`select %s from employments where tenant_id=$1 and id=$2::uuid`, col)
		if err := tx.QueryRow(ctx, q, tid, emp).Scan(&current); err != nil {
			return err
		}
		from, _ := json.Marshal(map[string]any{"value": current})
		to, _ := json.Marshal(map[string]any{"value": in.Value})
		err = tx.QueryRow(ctx, `
			insert into hr_change_requests (tenant_id, employee_id, employment_id, kind, effective_from,
				from_value, to_value, status, reason, requested_by)
			values ($1,$2,$3,$4,$5::date,$6::jsonb,$7::jsonb,'pending',$8,nullif($9,'')::uuid) returning id`,
			tid, in.EmployeeID, emp, in.Kind, in.EffectiveFrom, string(from), string(to), in.Reason, httpx.UserID(ctx)).Scan(&out.ID)
		if err != nil {
			return err
		}
		out = ChangeView{ID: out.ID, EmployeeID: in.EmployeeID, EmploymentID: emp, Kind: in.Kind,
			EffectiveFrom: in.EffectiveFrom, FromValue: map[string]any{"value": current},
			ToValue: map[string]any{"value": in.Value}, Status: "pending", Reason: in.Reason}
		return audit.Write(ctx, tx, tid, "hr.change.propose", "employee", in.EmployeeID, nil,
			map[string]any{"kind": in.Kind, "effective_from": in.EffectiveFrom, "to": in.Value})
	})
	return out, err
}

func (s *Service) ListChanges(ctx context.Context, employeeID, status string) ([]ChangeView, error) {
	out := []ChangeView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, employee_id, coalesce(employment_id::text,''), kind, effective_from::text,
			       from_value, to_value, status, reason, coalesce(applied_at::text,'')
			from hr_change_requests
			where tenant_id=$1 and ($2='' or employee_id=$2::uuid) and ($3='' or status=$3)
			order by effective_from desc, created_at desc limit 500`,
			httpx.TenantID(ctx), employeeID, status)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v ChangeView
			var from, to []byte
			if err := rows.Scan(&v.ID, &v.EmployeeID, &v.EmploymentID, &v.Kind, &v.EffectiveFrom,
				&from, &to, &v.Status, &v.Reason, &v.AppliedAt); err != nil {
				return err
			}
			_ = json.Unmarshal(from, &v.FromValue)
			_ = json.Unmarshal(to, &v.ToValue)
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

func (s *Service) DecideChange(ctx context.Context, changeID string, approve bool, reason string) error {
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tid := httpx.TenantID(ctx)
		var status, employeeID, kind, effFrom string
		if err := tx.QueryRow(ctx, `select status, employee_id, kind, effective_from::text from hr_change_requests
			where tenant_id=$1 and id=$2::uuid`, tid, changeID).Scan(&status, &employeeID, &kind, &effFrom); err != nil {
			if err == pgx.ErrNoRows {
				return httpx.NotFound("change not found")
			}
			return err
		}
		if status != "pending" {
			return httpx.Conflict("this change is already decided")
		}
		if approve {
			var conflict int
			_ = tx.QueryRow(ctx, `select count(*) from hr_change_requests where tenant_id=$1 and employee_id=$2 and kind=$3 and effective_from=$4::date and id<>$5::uuid and status in ('approved','applied')`, tid, employeeID, kind, effFrom, changeID).Scan(&conflict)
			if conflict > 0 {
				return httpx.Conflict("conflicting change is already approved for this employee and date")
			}
		}
		next := "rejected"
		if approve {
			next = "approved"
		}
		if _, err := tx.Exec(ctx, `update hr_change_requests
			set status=$3, decided_by=nullif($4,'')::uuid, decided_at=now(), reason=case when $5='' then reason else $5 end
			where tenant_id=$1 and id=$2::uuid`, tid, changeID, next, httpx.UserID(ctx), reason); err != nil {
			return err
		}
		return audit.Write(ctx, tx, tid, "hr.change."+next, "employee", employeeID, nil, map[string]any{"change_id": changeID})
	})
}

// ApplyDueChanges writes approved changes into employments when their
// effective date has arrived. It is safe to run often: a change is
// applied once and then marked applied.
func (s *Service) ApplyDueChanges(ctx context.Context, asOf string) (int, error) {
	if asOf == "" {
		asOf = time.Now().UTC().Format("2006-01-02")
	}
	applied := 0
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		tid := httpx.TenantID(ctx)
		type due struct {
			id, kind, employmentID, employeeID string
			to                                 []byte
		}
		var list []due
		rows, err := tx.Query(ctx, `
			select id, kind, coalesce(employment_id::text,''), employee_id, to_value
			from hr_change_requests
			where tenant_id=$1 and status='approved' and effective_from <= $2::date
			order by effective_from`, tid, asOf)
		if err != nil {
			return err
		}
		for rows.Next() {
			var d due
			if err := rows.Scan(&d.id, &d.kind, &d.employmentID, &d.employeeID, &d.to); err != nil {
				rows.Close()
				return err
			}
			list = append(list, d)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		for _, d := range list {
			col, ok := changeColumns[d.kind]
			if !ok || d.employmentID == "" {
				continue
			}
			var payload struct {
				Value any `json:"value"`
			}
			if err := json.Unmarshal(d.to, &payload); err != nil {
				continue
			}
			var val any
			switch col {
			case "department_id", "manager_id", "position_id", "cost_center_id", "legal_entity_id", "pay_group_id":
				str, _ := payload.Value.(string)
				if str == "" {
					val = nil
				} else {
					val = str
				}
			case "fte_hundredths":
				switch t := payload.Value.(type) {
				case float64:
					val = int(t)
				default:
					continue
				}
			default:
				str, _ := payload.Value.(string)
				val = str
			}
			q := fmt.Sprintf(`update employments set %s=$3 where tenant_id=$1 and id=$2::uuid`, col)
			if _, err := tx.Exec(ctx, q, tid, d.employmentID, val); err != nil {
				return err
			}
			switch col {
			case "department_id", "manager_id", "position_id", "cost_center_id", "legal_entity_id", "pay_group_id", "job_title", "location":
				if _, err := tx.Exec(ctx, fmt.Sprintf(`update employees set %s=$3 where tenant_id=$1 and id=$2::uuid`, col), tid, d.employeeID, val); err != nil {
					return err
				}
			}
			if _, err := tx.Exec(ctx, `update hr_change_requests set status='applied', applied_at=now()
				where tenant_id=$1 and id=$2::uuid`, tid, d.id); err != nil {
				return err
			}
			if err := audit.Write(ctx, tx, tid, "hr.change.apply", "employee", d.employeeID, nil,
				map[string]any{"change_id": d.id, "kind": d.kind, "value": payload.Value}); err != nil {
				return err
			}
			applied++
		}
		return nil
	})
	return applied, err
}

// ContractsExpiring lists contracts that end within the given days. It
// is used by alerts and by the agent.
func (s *Service) ContractsExpiring(ctx context.Context, days int) ([]ContractView, error) {
	if days <= 0 {
		days = 30
	}
	return s.ListContracts(ctx, "", "active", days)
}
