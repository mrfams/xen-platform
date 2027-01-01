package hr

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/audit"
	"flow/api/internal/db"
	"flow/api/internal/httpx"
	"flow/api/internal/meta"
	"flow/api/internal/push"
	"flow/api/internal/quota"
	"flow/api/internal/refdata"
)

// Service operates on HR tables.
type Service struct {
	Store *db.Store
	Meta  *meta.Service
	Push  *push.Service
}

func (s *Service) tenant(ctx context.Context, fn func(pgx.Tx) error) error {
	return s.Store.WithTenant(ctx, httpx.TenantID(ctx), httpx.UserID(ctx), fn)
}

// EmployeeView is the API shape. Bank numbers are masked to last 4 only.
type EmployeeView struct {
	ID                string         `json:"id"`
	FirstName         string         `json:"first_name"`
	LastName          string         `json:"last_name"`
	Email             string         `json:"email,omitempty"`
	Phone             string         `json:"phone,omitempty"`
	JobTitle          string         `json:"job_title,omitempty"`
	EmployeeNumber    string         `json:"employee_number,omitempty"`
	DepartmentID      string         `json:"department_id,omitempty"`
	LegalEntityID     string         `json:"legal_entity_id,omitempty"`
	CostCenterID      string         `json:"cost_center_id,omitempty"`
	ProjectID         string         `json:"project_id,omitempty"`
	PositionID        string         `json:"position_id,omitempty"`
	ManagerID         string         `json:"manager_id,omitempty"`
	WorkerType        string         `json:"worker_type,omitempty"`
	DateOfBirth       string         `json:"date_of_birth,omitempty"`
	PayGroupID        string         `json:"pay_group_id,omitempty"`
	Status            string         `json:"status"`
	StartDate         string         `json:"start_date"`
	EndDate           string         `json:"end_date,omitempty"`
	CustomFields      map[string]any `json:"custom_fields,omitempty"`
	BankLast4         string         `json:"bank_last4,omitempty"`
	EmergencyContact  string         `json:"emergency_contact,omitempty"`
	Nationality       string         `json:"nationality,omitempty"`
	SecondNationality string         `json:"second_nationality,omitempty"`
	Location          string         `json:"location,omitempty"`
	PossibleDuplicate bool           `json:"possible_duplicate,omitempty"`
	IdentityVerified  bool           `json:"identity_verified,omitempty"`
	WorkPermitRef     string         `json:"work_permit_ref,omitempty"`
	WorkPermitExpiry  string         `json:"work_permit_expiry,omitempty"`
	CandidateID       string         `json:"candidate_id,omitempty"`
	Terms             []TermView     `json:"terms,omitempty"`
}

type TermView struct {
	ID             string `json:"id"`
	Kind           string `json:"kind"`
	AmountCents    int64  `json:"amount_cents"`
	HoursPerPeriod string `json:"hours_per_period,omitempty"`
	FTE            string `json:"fte,omitempty"`
	PayFrequency   string `json:"pay_frequency"`
	EffectiveFrom  string `json:"effective_from"`
	EffectiveTo    string `json:"effective_to,omitempty"`
}

type CreateEmployeeInput struct {
	FirstName         string         `json:"first_name"`
	LastName          string         `json:"last_name"`
	Email             string         `json:"email"`
	Phone             string         `json:"phone"`
	JobTitle          string         `json:"job_title"`
	EmployeeNumber    string         `json:"employee_number"`
	DepartmentID      string         `json:"department_id"`
	LegalEntityID     string         `json:"legal_entity_id"`
	CostCenterID      string         `json:"cost_center_id"`
	ProjectID         string         `json:"project_id"`
	PositionID        string         `json:"position_id"`
	ManagerID         string         `json:"manager_id"`
	WorkerType        string         `json:"worker_type"`
	Nationality       string         `json:"nationality,omitempty"`
	SecondNationality string         `json:"second_nationality,omitempty"`
	WorkPermitRef     string         `json:"work_permit_ref,omitempty"`
	WorkPermitExpiry  string         `json:"work_permit_expiry,omitempty"`
	DateOfBirth       string         `json:"date_of_birth,omitempty"`
	PayGroupID        string         `json:"pay_group_id,omitempty"`
	StartDate         string         `json:"start_date"` // YYYY-MM-DD
	Location          string         `json:"location,omitempty"`
	StrictUnique      bool           `json:"strict_unique,omitempty"`
	CustomFields      map[string]any `json:"custom_fields"`
	// Status is accepted for compatibility but ignored. New employees
	// always start active.
	Status string `json:"status,omitempty"`
}

type CreateTermInput struct {
	EmployeeID     string `json:"employee_id"`
	Kind           string `json:"kind"` // salary|hourly
	AmountCents    int64  `json:"amount_cents"`
	HoursPerPeriod string `json:"hours_per_period"`
	FTE            string `json:"fte"`
	PayFrequency   string `json:"pay_frequency"`
	EffectiveFrom  string `json:"effective_from"`
}

// CreateEmployee inserts an employee after validating custom fields.
func (s *Service) CreateEmployee(ctx context.Context, in CreateEmployeeInput) (EmployeeView, error) {
	if err := noAgent(ctx); err != nil {
		return EmployeeView{}, err
	}
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return EmployeeView{}, err
	}
	in.Email = strings.TrimSpace(in.Email)
	in.EmployeeNumber = strings.TrimSpace(in.EmployeeNumber)
	in.FirstName = strings.TrimSpace(in.FirstName)
	in.LastName = strings.TrimSpace(in.LastName)
	if in.FirstName == "" || in.LastName == "" {
		return EmployeeView{}, httpx.BadRequest("first and last name required")
	}
	if in.StartDate == "" {
		in.StartDate = time.Now().UTC().Format("2006-01-02")
	}
	if _, err := time.Parse("2006-01-02", in.StartDate); err != nil {
		return EmployeeView{}, httpx.BadRequest("start_date must be a valid date (YYYY-MM-DD)")
	}
	if in.DateOfBirth != "" {
		if _, err := time.Parse("2006-01-02", in.DateOfBirth); err != nil {
			return EmployeeView{}, httpx.BadRequest("date_of_birth must be a valid date (YYYY-MM-DD)")
		}
	}
	if in.WorkPermitExpiry != "" {
		if _, err := time.Parse("2006-01-02", in.WorkPermitExpiry); err != nil {
			return EmployeeView{}, httpx.BadRequest("work_permit_expiry must be a valid date (YYYY-MM-DD)")
		}
	}
	// Status is system-managed; new employees start active.
	status := "active"
	if in.CustomFields == nil {
		in.CustomFields = map[string]any{}
	}
	in.CustomFields = maps.Clone(in.CustomFields)
	in.CustomFields["first_name"] = in.FirstName
	in.CustomFields["last_name"] = in.LastName
	customJSON, _ := json.Marshal(in.CustomFields)
	var out EmployeeView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		if err := meta.EnsureCoreTx(ctx, tx, httpx.TenantID(ctx)); err != nil {
			return err
		}
		if err := meta.ValidateCustom(ctx, tx, httpx.TenantID(ctx), "employee", in.CustomFields); err != nil {
			return err
		}
		if err := quota.CheckEmployees(ctx, tx, httpx.TenantID(ctx), 1); err != nil {
			return err
		}
		if in.StrictUnique {
			var exists bool
			if err := tx.QueryRow(ctx, `select exists(select 1 from employees where tenant_id=$1 and ((nullif($2,'') is not null and lower(coalesce(email,''))=lower($2)) or (nullif($3,'') is not null and lower(coalesce(employee_number,''))=lower($3))))`, httpx.TenantID(ctx), in.Email, in.EmployeeNumber).Scan(&exists); err != nil {
				return err
			}
			if exists {
				return httpx.Conflict("duplicate employee identifier")
			}
		}
		dup := false
		_ = tx.QueryRow(ctx, `select exists(select 1 from employees where tenant_id=$1 and ((lower(first_name)=lower($2) and lower(last_name)=lower($3) and ((nullif($4,'') is not null and date_of_birth=nullif($4,'')::date) or (nullif($6,'') is not null and coalesce(phone,'')=$6))) or (nullif($5,'') is not null and lower(coalesce(email,''))=lower($5))))`,
			httpx.TenantID(ctx), in.FirstName, in.LastName, in.DateOfBirth, in.Email, in.Phone).Scan(&dup)
		qerr := tx.QueryRow(ctx, `
			insert into employees (tenant_id, first_name, last_name, email, phone, job_title, employee_number, department_id, manager_id, status, start_date, custom_fields, legal_entity_id, cost_center_id, project_id, position_id, worker_type, date_of_birth, pay_group_id, location, possible_duplicate, nationality, second_nationality, work_permit_ref, work_permit_expiry)
			values ($1,$2,$3,nullif($4,''),nullif($5,''),nullif($6,''),nullif($7,''),nullif($8,'')::uuid,nullif($9,'')::uuid,$10,$11,$12,nullif($13,'')::uuid,nullif($14,'')::uuid,nullif($15,'')::uuid,nullif($16,'')::uuid,$17,nullif($18,'')::date,nullif($19,'')::uuid,$20,$21,nullif($22,''),nullif($23,''),nullif($24,''),nullif($25,'')::date)
			returning id`, httpx.TenantID(ctx), in.FirstName, in.LastName, in.Email, in.Phone, in.JobTitle, in.EmployeeNumber, in.DepartmentID, in.ManagerID, status, in.StartDate, customJSON, in.LegalEntityID, in.CostCenterID, in.ProjectID, in.PositionID, in.WorkerType, in.DateOfBirth, in.PayGroupID, in.Location, dup, in.Nationality, in.SecondNationality, in.WorkPermitRef, in.WorkPermitExpiry).Scan(&out.ID)
		if qerr != nil {
			return qerr
		}
		out.FirstName, out.LastName, out.Email, out.Phone, out.JobTitle, out.EmployeeNumber = in.FirstName, in.LastName, in.Email, in.Phone, in.JobTitle, in.EmployeeNumber
		out.DepartmentID, out.ManagerID = in.DepartmentID, in.ManagerID
		out.LegalEntityID, out.CostCenterID, out.ProjectID, out.PositionID = in.LegalEntityID, in.CostCenterID, in.ProjectID, in.PositionID
		out.WorkerType, out.DateOfBirth, out.PayGroupID = in.WorkerType, in.DateOfBirth, in.PayGroupID
		out.Location, out.PossibleDuplicate = in.Location, dup
		out.Nationality, out.SecondNationality = in.Nationality, in.SecondNationality
		out.WorkPermitRef, out.WorkPermitExpiry = in.WorkPermitRef, in.WorkPermitExpiry
		out.Status, out.StartDate = status, in.StartDate
		out.CustomFields = in.CustomFields
		if dup {
			_, _ = tx.Exec(ctx, `insert into misclassification_warnings (tenant_id, employee_id, message) values ($1,$2,$3)`, httpx.TenantID(ctx), out.ID, "possible duplicate employee record")
		}
		if strings.TrimSpace(in.WorkPermitRef) != "" || strings.TrimSpace(in.WorkPermitExpiry) != "" {
			status := "unknown"
			if strings.TrimSpace(in.WorkPermitExpiry) != "" {
				if in.WorkPermitExpiry < time.Now().UTC().Format("2006-01-02") {
					status = "expired"
				} else if in.WorkPermitExpiry <= time.Now().UTC().AddDate(0, 0, 30).Format("2006-01-02") {
					status = "expiring"
				} else {
					status = "valid"
				}
			}
			_, _ = tx.Exec(ctx, `insert into employee_permit_documents (tenant_id, employee_id, doc_type, doc_number, status, expires_on) values ($1,$2,'work_permit',$3,$4,nullif($5,'')::date) on conflict (tenant_id,employee_id,doc_type,doc_number) do update set status=excluded.status, expires_on=excluded.expires_on`, httpx.TenantID(ctx), out.ID, in.WorkPermitRef, status, in.WorkPermitExpiry)
		}
		if in.WorkerType == "volunteer" {
			_, _ = tx.Exec(ctx, `insert into volunteers (tenant_id, employee_id, full_name, contact_email) values ($1,$2,$3,$4)`, httpx.TenantID(ctx), out.ID, in.FirstName+" "+in.LastName, in.Email)
		}
		if strings.TrimSpace(in.Email) != "" {
			_, _ = tx.Exec(ctx, `insert into employment_links (tenant_id, employee_id, person_key, email) values ($1,$2,$3,$4)`, httpx.TenantID(ctx), out.ID, strings.ToLower(in.Email), in.Email)
			// Auto-link any existing login with the same email so the person
			// can use self-service tabs without a manual linking step.
			_, _ = tx.Exec(ctx, `
				update memberships m set employee_id=$1::uuid
				from users u
				where m.tenant_id=$2 and m.user_id=u.id
				  and lower(u.email)=lower($3)
				  and m.employee_id is null`, out.ID, httpx.TenantID(ctx), in.Email)
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "employee.create", "employee", out.ID, nil,
			map[string]any{"name": in.FirstName + " " + in.LastName})
	})
	return out, err
}

// ListEmployees returns employees with latest term and masked bank.
func (s *Service) ListEmployees(ctx context.Context, search string, limit, offset int) ([]EmployeeView, int, error) {
	var out []EmployeeView
	var total int
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		like := "%" + strings.ToLower(search) + "%"
		if err := tx.QueryRow(ctx, `
			select count(*) from employees where tenant_id=$1 and ($2='%%' or lower(first_name||' '||last_name) like $2)`,
			httpx.TenantID(ctx), like).Scan(&total); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
			select e.id, e.first_name, e.last_name, coalesce(e.email,''), coalesce(e.phone,''), coalesce(e.job_title,''), coalesce(e.employee_number,''), coalesce(e.department_id::text,''), coalesce(e.manager_id::text,''), e.status,
			       e.start_date::text, coalesce(e.end_date::text,''), e.custom_fields,
			       coalesce(b.account_last4,''), coalesce(e.legal_entity_id::text,''), coalesce(e.cost_center_id::text,''), coalesce(e.project_id::text,''), coalesce(e.position_id::text,'')
			from employees e
			left join lateral (select account_last4 from employee_bank where employee_id=e.id and tenant_id=e.tenant_id and active order by is_default desc, created_at asc limit 1) b on true
			where e.tenant_id=$1 and ($2='%%' or lower(e.first_name||' '||e.last_name) like $2)
			order by e.last_name, e.first_name
			limit $3 offset $4`, httpx.TenantID(ctx), like, limit, offset)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v EmployeeView
			var custom []byte
			if err := rows.Scan(&v.ID, &v.FirstName, &v.LastName, &v.Email, &v.Phone, &v.JobTitle, &v.EmployeeNumber, &v.DepartmentID, &v.ManagerID, &v.Status, &v.StartDate, &v.EndDate, &custom, &v.BankLast4, &v.LegalEntityID, &v.CostCenterID, &v.ProjectID, &v.PositionID); err != nil {
				return err
			}
			_ = json.Unmarshal(custom, &v.CustomFields)
			out = append(out, v)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		// Attach latest term per employee (masked for members/viewers).
		// The agent is never privileged, so it always sees masked rows.
		// Each row that carries sensitive fields is logged; masked rows
		// are logged too, with exposed=false, so a reviewer can see who
		// read what. One log row per employee in this page.
		for i := range out {
			priv := s.canSeeSensitive(ctx, tx, out[i].ID)
			if !priv {
				maskView(&out[i])
				if err := s.logSensitiveRead(ctx, tx, out[i].ID, "list", false, nil); err != nil {
					return err
				}
				continue
			}
			var t TermView
			qerr := tx.QueryRow(ctx, `
				select id, kind, amount_cents, coalesce(hours_per_period::text,''), coalesce(fte::text,'1'), pay_frequency, effective_from::text, coalesce(effective_to::text,'')
				from employment_terms where tenant_id=$1 and employee_id=$2
				order by effective_from desc limit 1`, httpx.TenantID(ctx), out[i].ID).Scan(
				&t.ID, &t.Kind, &t.AmountCents, &t.HoursPerPeriod, &t.FTE, &t.PayFrequency, &t.EffectiveFrom, &t.EffectiveTo)
			if qerr == nil {
				out[i].Terms = []TermView{t}
			}
			if err := s.logSensitiveRead(ctx, tx, out[i].ID, "list", true, exposedFields(out[i])); err != nil {
				return err
			}
		}
		return nil
	})
	return out, total, err
}

// GetEmployee returns one employee with all terms.
// entityScope returns the entity id that limits a membership, or empty when
// the member may access the whole tenant.
func entityScope(ctx context.Context, tx pgx.Tx) string {
	if httpx.Role(ctx) == "owner" {
		return ""
	}
	var scope string
	_ = tx.QueryRow(ctx, `select coalesce(entity_id::text,'') from memberships where tenant_id=$1 and user_id=$2`,
		httpx.TenantID(ctx), httpx.UserID(ctx)).Scan(&scope)
	return scope
}

func checkEntityScope(ctx context.Context, tx pgx.Tx, entityID string) error {
	scope := entityScope(ctx, tx)
	if scope != "" && scope != entityID {
		return httpx.Forbidden("this record belongs to another legal entity")
	}
	return nil
}

func (s *Service) GetEmployee(ctx context.Context, id string) (EmployeeView, error) {
	if httpx.Role(ctx) == "employee" {
		mine, err := s.MyEmployeeID(ctx)
		if err != nil || mine != id {
			return EmployeeView{}, httpx.Forbidden("employee login is not active for this record")
		}
	}
	var out EmployeeView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var custom []byte
		qerr := tx.QueryRow(ctx, `
			select e.id, e.first_name, e.last_name, coalesce(e.email,''), coalesce(e.phone,''), coalesce(e.job_title,''), coalesce(e.employee_number,''), coalesce(e.department_id::text,''), coalesce(e.manager_id::text,''), e.status, e.start_date::text, coalesce(e.end_date::text,''), e.custom_fields, coalesce(b.account_last4,''), coalesce(e.legal_entity_id::text,''), coalesce(e.cost_center_id::text,''), coalesce(e.project_id::text,''), coalesce(e.position_id::text,''), coalesce(e.date_of_birth::text,''), coalesce(e.emergency_contact,''), coalesce(e.nationality,''), coalesce(e.work_permit_ref,''), coalesce(e.work_permit_expiry::text,''), coalesce(e.candidate_id::text,''), coalesce(e.location,''), coalesce(e.second_nationality,''), e.possible_duplicate, e.identity_verified
			from employees e left join lateral (select account_last4 from employee_bank where employee_id=e.id and tenant_id=e.tenant_id and active order by is_default desc, created_at asc limit 1) b on true
			where e.id=$1 and e.tenant_id=$2`, id, httpx.TenantID(ctx)).Scan(
			&out.ID, &out.FirstName, &out.LastName, &out.Email, &out.Phone, &out.JobTitle, &out.EmployeeNumber, &out.DepartmentID, &out.ManagerID, &out.Status, &out.StartDate, &out.EndDate, &custom, &out.BankLast4, &out.LegalEntityID, &out.CostCenterID, &out.ProjectID, &out.PositionID, &out.DateOfBirth, &out.EmergencyContact, &out.Nationality, &out.WorkPermitRef, &out.WorkPermitExpiry, &out.CandidateID, &out.Location, &out.SecondNationality, &out.PossibleDuplicate, &out.IdentityVerified)
		if qerr != nil {
			return httpx.NotFound("employee not found")
		}
		if err := checkEntityScope(ctx, tx, out.LegalEntityID); err != nil {
			return err
		}
		_ = json.Unmarshal(custom, &out.CustomFields)
		priv := s.canSeeSensitive(ctx, tx, id)
		if !priv {
			maskView(&out)
			return s.logSensitiveRead(ctx, tx, id, "read", false, nil)
		}
		rows, err := tx.Query(ctx, `
			select id, kind, amount_cents, coalesce(hours_per_period::text,''), coalesce(fte::text,'1'), pay_frequency, effective_from::text, coalesce(effective_to::text,'')
			from employment_terms where tenant_id=$1 and employee_id=$2 order by effective_from desc`,
			httpx.TenantID(ctx), id)
		if err != nil {
			return err
		}
		var terms []TermView
		for rows.Next() {
			var t TermView
			if err := rows.Scan(&t.ID, &t.Kind, &t.AmountCents, &t.HoursPerPeriod, &t.FTE, &t.PayFrequency, &t.EffectiveFrom, &t.EffectiveTo); err != nil {
				rows.Close()
				return err
			}
			terms = append(terms, t)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return err
		}
		rows.Close()
		out.Terms = terms
		return s.logSensitiveRead(ctx, tx, id, "read", true, exposedFields(out))
	})
	return out, err
}

// canSeeSensitive reports whether the caller may see sensitive
// fields (date of birth, emergency contact, nationality, work
// permit, bank last-4, pay terms) for employeeID: managers and
// above, or the employee themself (linked login). The agent is
// never privileged, even with an admin role in its context.
func (s *Service) canSeeSensitive(ctx context.Context, tx pgx.Tx, employeeID string) bool {
	return s.canSeePay(ctx, tx, employeeID)
}

// sensitiveAllowed is the pure access rule for sensitive employee fields.
// Agents never see them. A linked employee sees their own record. Others
// need the people.sensitive permission when effective permissions are
// loaded; direct service calls without permissions fall back to role rank.
func sensitiveAllowed(ctx context.Context, linkedEmployeeID, employeeID string) bool {
	if httpx.ActorType(ctx) == "agent" {
		return false
	}
	if employeeID != "" && linkedEmployeeID != "" && linkedEmployeeID == employeeID {
		return true
	}
	if httpx.IsGranular(ctx) {
		return httpx.HasPermission(ctx, "people.sensitive")
	}
	return httpx.HasRole(httpx.Role(ctx), "manager")
}

// canSeePay reports whether the caller may see pay amounts, bank hints and
// sensitive personal fields for employeeID. Managers and above, custom roles
// with people.sensitive, or the employee themself (linked login) may see
// them. Other members and viewers see masked views.
func (s *Service) canSeePay(ctx context.Context, tx pgx.Tx, employeeID string) bool {
	if httpx.ActorType(ctx) == "agent" {
		return false
	}
	var linked string
	qerr := tx.QueryRow(ctx, `
		select coalesce(employee_id::text,'') from memberships
		where tenant_id=$1 and user_id=$2 limit 1`, httpx.TenantID(ctx), httpx.UserID(ctx)).Scan(&linked)
	if qerr != nil {
		linked = ""
	}
	return sensitiveAllowed(ctx, linked, employeeID)
}

// sensitiveFields names the fields hidden from non-privileged
// callers. It is the one list both masking and logging use.
var sensitiveFields = []string{
	"date_of_birth", "emergency_contact", "nationality",
	"work_permit_ref", "work_permit_expiry", "bank_last4", "terms",
}

// sensitiveCustomKeys are custom field names that hold restricted data.
// They are removed for callers without people.sensitive permission.
var sensitiveCustomKeys = map[string]bool{
	"salary": true, "salary_cents": true, "annual_salary": true,
	"bank_account": true, "bank_account_number": true, "account_number": true,
	"routing_number": true, "sort_code": true, "iban": true,
	"ssn": true, "social_security_number": true, "national_id": true,
	"tax_id": true, "tin": true, "nin": true, "passport_number": true,
}

// maskView hides pay terms, bank hints and sensitive personal
// fields for callers without sensitive rights.
func maskView(v *EmployeeView) {
	v.Terms = nil
	v.BankLast4 = ""
	v.DateOfBirth = ""
	v.EmergencyContact = ""
	v.Nationality = ""
	v.WorkPermitRef = ""
	v.WorkPermitExpiry = ""
	if len(v.CustomFields) > 0 {
		for k := range v.CustomFields {
			if sensitiveCustomKeys[strings.ToLower(k)] {
				delete(v.CustomFields, k)
			}
		}
	}
}

// logSensitiveRead writes one row to hr_sensitive_read_log in the
// caller's transaction. fields is the list actually exposed to
// this caller (empty when masked). A failed read never reaches
// this, so blocked reads leave no row.
func (s *Service) logSensitiveRead(ctx context.Context, tx pgx.Tx, employeeID, action string, exposed bool, fields []string) error {
	if fields == nil {
		fields = []string{}
	}
	raw, _ := json.Marshal(fields)
	_, err := tx.Exec(ctx, `
		insert into hr_sensitive_read_log
			(tenant_id, employee_id, reader_id, reader_role, actor_type, action, exposed, fields)
		values ($1,nullif($2,'')::uuid,nullif($3,'')::uuid,$4,$5,$6,$7,$8)`,
		httpx.TenantID(ctx), employeeID, httpx.UserID(ctx), httpx.Role(ctx),
		httpx.ActorType(ctx), action, exposed, raw)
	return err
}

// exposedFields returns the sensitive fields a view actually carries.
func exposedFields(v EmployeeView) []string {
	out := []string{}
	if v.DateOfBirth != "" {
		out = append(out, "date_of_birth")
	}
	if v.EmergencyContact != "" {
		out = append(out, "emergency_contact")
	}
	if v.Nationality != "" {
		out = append(out, "nationality")
	}
	if v.WorkPermitRef != "" {
		out = append(out, "work_permit_ref")
	}
	if v.WorkPermitExpiry != "" {
		out = append(out, "work_permit_expiry")
	}
	if v.BankLast4 != "" {
		out = append(out, "bank_last4")
	}
	if len(v.Terms) > 0 {
		out = append(out, "terms")
	}
	return out
}

// SensitiveReadView is one row of the sensitive-read log.
type SensitiveReadView struct {
	ID         string   `json:"id"`
	EmployeeID string   `json:"employee_id,omitempty"`
	ReaderID   string   `json:"reader_id,omitempty"`
	ReaderRole string   `json:"reader_role"`
	ActorType  string   `json:"actor_type"`
	Action     string   `json:"action"`
	Exposed    bool     `json:"exposed"`
	Fields     []string `json:"fields"`
	CreatedAt  string   `json:"created_at"`
}

// ListSensitiveReads returns recent sensitive-read rows. Admin only;
// the agent never sees this. It is a read of the log itself, so it
// does not write a new log row.
func (s *Service) ListSensitiveReads(ctx context.Context, employeeID string, limit int) ([]SensitiveReadView, error) {
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return nil, err
	}
	if err := noAgent(ctx); err != nil {
		return nil, err
	}
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	out := []SensitiveReadView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id::text, coalesce(employee_id::text,''), coalesce(reader_id::text,''),
			       reader_role, actor_type, action, exposed, fields, created_at::text
			from hr_sensitive_read_log
			where tenant_id=$1 and ($2='' or employee_id=$2::uuid)
			order by created_at desc limit $3`, httpx.TenantID(ctx), employeeID, limit)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v SensitiveReadView
			var raw []byte
			if err := rows.Scan(&v.ID, &v.EmployeeID, &v.ReaderID, &v.ReaderRole, &v.ActorType, &v.Action, &v.Exposed, &raw, &v.CreatedAt); err != nil {
				return err
			}
			_ = json.Unmarshal(raw, &v.Fields)
			if v.Fields == nil {
				v.Fields = []string{}
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

// CreateTerm adds employment terms.
func (s *Service) CreateTerm(ctx context.Context, in CreateTermInput) error {
	if err := noAgent(ctx); err != nil {
		return err
	}
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return err
	}
	if in.EmployeeID == "" || in.AmountCents < 0 {
		return httpx.BadRequest("employee and amount required")
	}
	if in.Kind != "salary" && in.Kind != "hourly" {
		return httpx.BadRequest("kind must be salary or hourly")
	}
	if in.PayFrequency == "" {
		in.PayFrequency = "monthly"
	}
	if in.EffectiveFrom == "" {
		in.EffectiveFrom = time.Now().UTC().Format("2006-01-02")
	}
	if in.FTE == "" {
		in.FTE = "1"
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			insert into employment_terms (tenant_id, employee_id, kind, amount_cents, hours_per_period, fte, pay_frequency, effective_from)
			values ($1,$2,$3,$4,nullif($5,'')::numeric,nullif($6,'')::numeric,$7,$8)`,
			httpx.TenantID(ctx), in.EmployeeID, in.Kind, in.AmountCents, in.HoursPerPeriod, in.FTE, in.PayFrequency, in.EffectiveFrom)
		if err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "employee.term.create", "employee", in.EmployeeID, nil, map[string]any{"kind": in.Kind})
	})
}

// SetBank stores masked bank data as the new default account. The
// old default is deactivated, never deleted, so history stays.
// Multiple accounts per person are supported (0026).
func (s *Service) SetBank(ctx context.Context, employeeID, holder, routingLast4, accountLast4 string) error {
	return s.SetBankSealed(ctx, employeeID, holder, routingLast4, accountLast4, "", "")
}

// SetBankSealed stores masked data plus sealed full numbers (already
// encrypted server-side). Sealed values are only decrypted by the
// payment file builder; screens see last-4 only.
func (s *Service) SetBankSealed(ctx context.Context, employeeID, holder, routingLast4, accountLast4, sealedAccount, sealedRouting string) error {
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tenantID := httpx.TenantID(ctx)
		if _, err := tx.Exec(ctx, `
			update employee_bank set is_default=false, active=false
			where tenant_id=$1 and employee_id=$2 and active`, tenantID, employeeID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			insert into employee_bank (tenant_id, employee_id, account_holder, routing_last4, account_last4, is_default, active, sealed_account, sealed_routing)
			values ($1,$2,nullif($3,''),nullif($4,''),nullif($5,''),true,true,$6,$7)`,
			tenantID, employeeID, holder, routingLast4, accountLast4, sealedAccount, sealedRouting); err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "employee.bank.set", "employee", employeeID, nil, nil)
	})
}

// AddTimeEntry records hours. Uniqueness is (employee, date, kind).
func (s *Service) AddTimeEntry(ctx context.Context, employeeID, workDate, kind string, hours string, note string, statuses ...string) error {
	// statuses is optional and manager-set: pending for review, or approved.
	// The HTTP route passes the request status; callers that omit it default
	// to approved.
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return err
	}
	if err := noAgent(ctx); err != nil {
		return err
	}
	if hours == "" {
		return httpx.BadRequest("hours required")
	}
	if _, err := time.Parse("2006-01-02", workDate); err != nil {
		return httpx.BadRequest("work_date must look like 2026-01-01")
	}
	if kind == "" {
		kind = "regular"
	}
	explicitStatus := len(statuses) > 0 && statuses[0] != ""
	status := "approved"
	if explicitStatus {
		status = statuses[0]
	}
	if status != "pending" && status != "approved" && status != "rejected" {
		return httpx.BadRequest("status must be pending, approved or rejected")
	}
	tid := httpx.TenantID(ctx)
	uid := httpx.UserID(ctx)
	return s.tenant(ctx, func(tx pgx.Tx) error {
		var locked int
		if err := tx.QueryRow(ctx, `select count(*) from timesheets
			where tenant_id=$1 and employee_id=$2 and status='locked'
			  and period_start <= $3::date and period_end >= $3::date`, tid, employeeID, workDate).Scan(&locked); err != nil {
			return err
		}
		if locked > 0 {
			return httpx.Conflict("this attendance date is locked by an approved timesheet. Reopen it first.")
		}
		var id, oldHours, oldNote, oldStatus, oldApproved string
		qerr := tx.QueryRow(ctx, `select id::text, hours::text, coalesce(note,''), status, coalesce(approved_by::text,'')
			from time_entries where tenant_id=$1 and employee_id=$2 and work_date=$3::date and kind=$4 for update`,
			tid, employeeID, workDate, kind).Scan(&id, &oldHours, &oldNote, &oldStatus, &oldApproved)
		if qerr != nil && qerr != pgx.ErrNoRows {
			return qerr
		}
		exists := qerr == nil
		if exists {
			if oldStatus == "approved" && explicitStatus && status == "approved" && hours != oldHours {
				return httpx.Conflict("a time entry already exists for this employee, date and kind. Use a correction with pending status.")
			}
			if !explicitStatus && oldStatus == "approved" {
				status = "pending"
			}
			if _, err := tx.Exec(ctx, `insert into time_entry_history
				(tenant_id, time_entry_id, employee_id, work_date, kind, old_hours, old_note, old_status, old_approved_by, new_hours, new_note, new_status, changed_by)
				values ($1,$2,$3,$4::date,$5,$6::numeric,$7,$8,nullif($9,'')::uuid,$10::numeric,$11,$12,nullif($13,'')::uuid)`,
				tid, id, employeeID, workDate, kind, oldHours, oldNote, oldStatus, oldApproved, hours, note, status, uid); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `update time_entries set hours=$2::numeric, note=nullif($3,''), status=$4,
				approved_by=case when $4='approved' then nullif($5,'')::uuid else null end,
				approved_at=case when $4='approved' then now() else null end
				where id=$1 and tenant_id=$6`, id, hours, note, status, uid, tid)
			return err
		}
		_, err := tx.Exec(ctx, `
			insert into time_entries (tenant_id, employee_id, work_date, hours, kind, note, status, approved_by, approved_at)
			values ($1,$2,$3,$4::numeric,$5,nullif($6,''),$7,
				case when $7='approved' then nullif($8,'')::uuid else null end,
				case when $7='approved' then now() else null end)`,
			tid, employeeID, workDate, hours, kind, note, status, uid)
		if err != nil {
			if strings.Contains(err.Error(), "duplicate key") {
				return httpx.Conflict("a time entry already exists for this employee, date and kind")
			}
			return err
		}
		return nil
	})
}

// CreateLeave requests leave. Approval is a separate step.
func (s *Service) CreateLeave(ctx context.Context, employeeID, kind, start, end string) (string, error) {
	if err := noAgent(ctx); err != nil {
		return "", err
	}
	if kind == "" {
		kind = "pto"
	}
	if employeeID == "" || start == "" || end == "" {
		return "", httpx.BadRequest("employee_id, start_date and end_date required")
	}
	st, err := time.Parse("2006-01-02", start)
	if err != nil {
		return "", httpx.BadRequest("start_date must be YYYY-MM-DD")
	}
	en, err := time.Parse("2006-01-02", end)
	if err != nil {
		return "", httpx.BadRequest("end_date must be YYYY-MM-DD")
	}
	if en.Before(st) {
		return "", httpx.BadRequest("end_date cannot be before start_date")
	}
	var id string
	err = s.tenant(ctx, func(tx pgx.Tx) error {
		tid := httpx.TenantID(ctx)
		var overlaps int
		if err := tx.QueryRow(ctx, `select count(*) from leave_requests
			where tenant_id=$1 and employee_id=$2::uuid and status in ('pending','approved')
			and start_date <= $4::date and end_date >= $3::date`, tid, employeeID, start, end).Scan(&overlaps); err != nil {
			return err
		}
		if overlaps > 0 {
			return httpx.Conflict("leave request overlaps an existing pending or approved absence")
		}
		requested := int64(0)
		for y := st.Year(); y <= en.Year(); y++ {
			d, derr := leaveDaysInYear(ctx, tx, tid, employeeID, start, end, y)
			if derr != nil {
				return derr
			}
			requested += d
		}
		if requested > 0 {
			available := int64(0)
			hasBalance := false
			for y := st.Year(); y <= en.Year(); y++ {
				var ent, carry, adj, used int64
				qerr := tx.QueryRow(ctx, `select ent_hundredths, carryover_hundredths from leave_balances where tenant_id=$1 and employee_id=$2::uuid and kind=$3 and year=$4`, tid, employeeID, kind, y).Scan(&ent, &carry)
				if qerr != nil {
					continue
				}
				hasBalance = true
				_ = tx.QueryRow(ctx, `select coalesce(sum(delta_hundredths),0) from leave_adjustments where tenant_id=$1 and employee_id=$2::uuid and kind=$3 and year=$4`, tid, employeeID, kind, y).Scan(&adj)
				used, _ = leaveUsedInYear(ctx, tx, tid, employeeID, kind, y)
				available += ent + carry + adj - used
			}
			if hasBalance && requested > available {
				return httpx.Conflict("leave request exceeds available entitlement")
			}
		}
		qerr := tx.QueryRow(ctx, `
			insert into leave_requests (tenant_id, employee_id, kind, start_date, end_date)
			values ($1,$2,$3,$4::date,$5::date) returning id`, tid, employeeID, kind, start, end).Scan(&id)
		if qerr != nil {
			return qerr
		}
		return audit.Write(ctx, tx, tid, "leave.create", "employee", employeeID, nil, map[string]any{"kind": kind})
	})
	return id, err
}

// LeaveView is the API shape for a leave request.
type LeaveView struct {
	ID         string `json:"id"`
	EmployeeID string `json:"employee_id"`
	Kind       string `json:"kind"`
	StartDate  string `json:"start_date"`
	EndDate    string `json:"end_date"`
	Status     string `json:"status"`
}

// ListLeave returns leave requests, optionally filtered by employee or status.
func (s *Service) ListLeave(ctx context.Context, employeeID, status string) ([]LeaveView, error) {
	out := []LeaveView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, employee_id, kind, start_date::text, end_date::text, status
			from leave_requests where tenant_id=$1
			  and ($2='' or employee_id=$2::uuid) and ($3='' or status=$3)
			order by start_date desc limit 200`, httpx.TenantID(ctx), employeeID, status)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v LeaveView
			if err := rows.Scan(&v.ID, &v.EmployeeID, &v.Kind, &v.StartDate, &v.EndDate, &v.Status); err != nil {
				return err
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

// DecideLeave approves or rejects a pending leave request.
// Approved unpaid leave reduces pay in the payroll calculation.
func (s *Service) DecideLeave(ctx context.Context, leaveID string, approve bool) error {
	if httpx.ActorType(ctx) == "agent" {
		return httpx.Forbidden("the agent cannot approve, post or pay money. A person must do it.")
	}
	status := "rejected"
	if approve {
		status = "approved"
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		var empID, curStatus string
		qerr := tx.QueryRow(ctx, `select employee_id::text, status from leave_requests where id=$1 and tenant_id=$2`, leaveID, httpx.TenantID(ctx)).Scan(&empID, &curStatus)
		if qerr != nil {
			return httpx.NotFound("leave request not found")
		}
		if err := s.requireManageable(ctx, tx, empID); err != nil {
			return err
		}
		if curStatus == "approved" && !approve {
			tag, err := tx.Exec(ctx, `update leave_requests set status='cancelled', cancelled_at=now(),
				cancelled_by=nullif($2,'')::uuid where id=$1 and tenant_id=$3 and status='approved'`,
				leaveID, httpx.UserID(ctx), httpx.TenantID(ctx))
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				return httpx.Conflict("leave request cannot be cancelled")
			}
			return audit.Write(ctx, tx, httpx.TenantID(ctx), "leave.cancel", "employee", empID, nil,
				map[string]any{"leave_id": leaveID, "status": "cancelled"})
		}
		tag, err := tx.Exec(ctx, `
			update leave_requests set status=$2 where id=$1 and tenant_id=$3 and status='pending'`,
			leaveID, status, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.Conflict("leave request not pending")
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "leave.decide", "employee", empID, nil,
			map[string]any{"leave_id": leaveID, "status": status})
	})
}

// LeaveBalanceView is the computed balance for one employee, kind and year.
// Days are in hundredths (2500 = 25 days). Used days come from approved
// leave in that year; pending days are shown apart and not deducted.
type LeaveBalanceView struct {
	EmployeeID            string `json:"employee_id"`
	Kind                  string `json:"kind"`
	Year                  int    `json:"year"`
	EntitledHundredths    int64  `json:"entitled_hundredths"`
	CarryoverHundredths   int64  `json:"carryover_hundredths"`
	AdjustmentsHundredths int64  `json:"adjustments_hundredths"`
	UsedHundredths        int64  `json:"used_hundredths"`
	PendingHundredths     int64  `json:"pending_hundredths"`
	AvailableHundredths   int64  `json:"available_hundredths"`
}

// SetLeaveBalance sets the entitlement and carryover for one employee,
// kind and year. It creates the row when missing.
func (s *Service) SetLeaveBalance(ctx context.Context, employeeID, kind string, year int, entitled, carryover int64) error {
	if err := noAgent(ctx); err != nil {
		return err
	}
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return err
	}
	if employeeID == "" || year < 2000 || year > 2100 || entitled < 0 || carryover < 0 {
		return httpx.BadRequest("employee, year, entitled and carryover required")
	}
	if kind == "" {
		kind = "pto"
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			insert into leave_balances (tenant_id, employee_id, kind, year, ent_hundredths, carryover_hundredths)
			values ($1,$2,$3,$4,$5,$6)
			on conflict (tenant_id, employee_id, kind, year) do update set
			  ent_hundredths=excluded.ent_hundredths, carryover_hundredths=excluded.carryover_hundredths`,
			httpx.TenantID(ctx), employeeID, kind, year, entitled, carryover)
		if err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "leave.balance.set", "employee", employeeID, nil,
			map[string]any{"kind": kind, "year": year, "entitled_hundredths": entitled, "carryover_hundredths": carryover})
	})
}

// AdjustLeave adds or removes hundredths of a day (positive grants more,
// negative reduces). The balance row is created when missing.
func (s *Service) AdjustLeave(ctx context.Context, employeeID, kind string, year int, delta int64, reason string) error {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return err
	}
	if employeeID == "" || delta == 0 || year < 2000 || year > 2100 {
		return httpx.BadRequest("employee, year and non-zero delta required")
	}
	if kind == "" {
		kind = "pto"
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			insert into leave_balances (tenant_id, employee_id, kind, year) values ($1,$2,$3,$4)
			on conflict (tenant_id, employee_id, kind, year) do nothing`,
			httpx.TenantID(ctx), employeeID, kind, year); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			insert into leave_adjustments (tenant_id, employee_id, kind, year, delta_hundredths, reason)
			values ($1,$2,$3,$4,$5,nullif($6,''))`,
			httpx.TenantID(ctx), employeeID, kind, year, delta, reason); err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "leave.adjust", "employee", employeeID, nil,
			map[string]any{"kind": kind, "year": year, "delta_hundredths": delta, "reason": reason})
	})
}

// ListLeaveBalances returns computed balances for one employee in a year.
// Kinds come from balance rows and from leave requests in that year.
func (s *Service) ListLeaveBalances(ctx context.Context, employeeID string, year int) ([]LeaveBalanceView, error) {
	if year == 0 {
		year = time.Now().UTC().Year()
	}
	out := []LeaveBalanceView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select kind from (
			  select kind from leave_balances where tenant_id=$1 and employee_id=$2 and year=$3
			  union
			  select kind from leave_requests where tenant_id=$1 and employee_id=$2
			    and start_date < make_date($3+1,1,1) and end_date >= make_date($3,1,1)
			) k order by kind`, httpx.TenantID(ctx), employeeID, year)
		if err != nil {
			return err
		}
		var kinds []string
		for rows.Next() {
			var k string
			if err := rows.Scan(&k); err != nil {
				rows.Close()
				return err
			}
			kinds = append(kinds, k)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		for _, kind := range kinds {
			v := LeaveBalanceView{EmployeeID: employeeID, Kind: kind, Year: year}
			_ = tx.QueryRow(ctx, `
				select ent_hundredths, carryover_hundredths from leave_balances
				where tenant_id=$1 and employee_id=$2 and kind=$3 and year=$4`,
				httpx.TenantID(ctx), employeeID, kind, year).Scan(&v.EntitledHundredths, &v.CarryoverHundredths)
			_ = tx.QueryRow(ctx, `
				select coalesce(sum(delta_hundredths),0) from leave_adjustments
				where tenant_id=$1 and employee_id=$2 and kind=$3 and year=$4`,
				httpx.TenantID(ctx), employeeID, kind, year).Scan(&v.AdjustmentsHundredths)
			v.UsedHundredths, _ = leaveUsedInYear(ctx, tx, httpx.TenantID(ctx), employeeID, kind, year)
			v.PendingHundredths, _ = leavePendingInYear(ctx, tx, httpx.TenantID(ctx), employeeID, kind, year)
			v.AvailableHundredths = v.EntitledHundredths + v.CarryoverHundredths + v.AdjustmentsHundredths - v.UsedHundredths
			out = append(out, v)
		}
		return nil
	})
	return out, err
}

// AddShift plans hours for one day. Kind is free text data
// (regular, overtime, night, weekend, on_call). Upsert on
// (employee, date, kind), same shape as time entries.
func (s *Service) AddShift(ctx context.Context, employeeID, workDate, kind string, hours string, note string) error {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return err
	}
	if err := noAgent(ctx); err != nil {
		return err
	}
	started := time.Now()
	if hours == "" {
		return httpx.BadRequest("hours required")
	}
	if kind == "" {
		kind = "regular"
	}
	if _, err := time.Parse("2006-01-02", workDate); err != nil {
		return httpx.BadRequest("work_date must look like 2026-01-01")
	}
	tid := httpx.TenantID(ctx)
	return s.tenant(ctx, func(tx pgx.Tx) error {
		var id, oldHours, oldNote string
		var updatedAt time.Time
		qerr := tx.QueryRow(ctx, `select id::text, hours::text, coalesce(note,''), updated_at
			from shifts where tenant_id=$1 and employee_id=$2 and work_date=$3::date and kind=$4 for update`,
			tid, employeeID, workDate, kind).Scan(&id, &oldHours, &oldNote, &updatedAt)
		if qerr != nil && qerr != pgx.ErrNoRows {
			return qerr
		}
		exists := qerr == nil
		if exists && updatedAt.After(started) {
			return httpx.Conflict("this shift was changed by another user. Reload and try again.")
		}
		var other, onLeave int
		if err := tx.QueryRow(ctx, `select
			(select count(*) from shifts where tenant_id=$1 and employee_id=$2 and work_date=$3::date and kind<>$4),
			(select count(*) from leave_requests where tenant_id=$1 and employee_id=$2 and status='approved' and start_date <= $3::date and end_date >= $3::date)`,
			tid, employeeID, workDate, kind).Scan(&other, &onLeave); err != nil {
			return err
		}
		if other > 0 {
			return httpx.Conflict("the employee already has another shift on this date")
		}
		if onLeave > 0 {
			return httpx.Conflict("the employee has approved leave on this date")
		}
		if exists {
			if _, err := tx.Exec(ctx, `insert into shift_history
				(tenant_id, shift_id, employee_id, work_date, kind, old_hours, new_hours, old_note, new_note, changed_by)
				values ($1,$2,$3,$4::date,$5,$6::numeric,$7::numeric,$8,$9,nullif($10,'')::uuid)`,
				tid, id, employeeID, workDate, kind, oldHours, hours, oldNote, note, httpx.UserID(ctx)); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `update shifts set hours=$2::numeric, note=nullif($3,''), version=version+1,
				updated_by=nullif($4,'')::uuid, updated_at=clock_timestamp() where id=$1 and tenant_id=$5`,
				id, hours, note, httpx.UserID(ctx), tid)
			if err != nil {
				return err
			}
			return audit.Write(ctx, tx, tid, "shift.update", "employee", employeeID,
				map[string]any{"work_date": workDate, "kind": kind, "hours": oldHours},
				map[string]any{"work_date": workDate, "kind": kind, "hours": hours})
		}
		_, err := tx.Exec(ctx, `
			insert into shifts (tenant_id, employee_id, work_date, hours, kind, note, version, updated_by)
			values ($1,$2,$3,$4::numeric,$5,nullif($6,''),1,nullif($7,'')::uuid)`,
			tid, employeeID, workDate, hours, kind, note, httpx.UserID(ctx))
		if err != nil {
			return err
		}
		return audit.Write(ctx, tx, tid, "shift.create", "employee", employeeID, nil,
			map[string]any{"work_date": workDate, "kind": kind, "hours": hours})
	})
}

// ShiftView is the API shape for a planned shift.
type ShiftView struct {
	ID         string `json:"id"`
	EmployeeID string `json:"employee_id"`
	WorkDate   string `json:"work_date"`
	Hours      string `json:"hours"`
	Kind       string `json:"kind"`
	Note       string `json:"note,omitempty"`
}

// ListShifts returns planned shifts in a date range, optionally for one employee.
func (s *Service) ListShifts(ctx context.Context, employeeID, from, to string) ([]ShiftView, error) {
	out := []ShiftView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, employee_id, work_date::text, hours::text, kind, coalesce(note,'')
			from shifts where tenant_id=$1
			  and ($2='' or employee_id=$2::uuid)
			  and ($3='' or work_date >= $3::date) and ($4='' or work_date <= $4::date)
			order by work_date, employee_id limit 500`, httpx.TenantID(ctx), employeeID, from, to)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v ShiftView
			if err := rows.Scan(&v.ID, &v.EmployeeID, &v.WorkDate, &v.Hours, &v.Kind, &v.Note); err != nil {
				return err
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

// TimeEntryView is the API shape for a time entry.
type TimeEntryView struct {
	ID         string `json:"id"`
	EmployeeID string `json:"employee_id"`
	WorkDate   string `json:"work_date"`
	Hours      string `json:"hours"`
	Kind       string `json:"kind"`
	Note       string `json:"note,omitempty"`
}

// ListTimeEntries returns time entries in a date range, optionally for one employee.
func (s *Service) ListTimeEntries(ctx context.Context, employeeID, from, to string) ([]TimeEntryView, error) {
	out := []TimeEntryView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, employee_id, work_date::text, hours::text, kind, coalesce(note,'')
			from time_entries where tenant_id=$1
			  and ($2='' or employee_id=$2::uuid)
			  and ($3='' or work_date >= $3::date) and ($4='' or work_date <= $4::date)
			order by work_date, employee_id limit 500`, httpx.TenantID(ctx), employeeID, from, to)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v TimeEntryView
			if err := rows.Scan(&v.ID, &v.EmployeeID, &v.WorkDate, &v.Hours, &v.Kind, &v.Note); err != nil {
				return err
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

// ---------- Departments, documents, onboarding, profiles, holidays ----------

type DepartmentView struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Code     string `json:"code,omitempty"`
	ParentID string `json:"parent_id,omitempty"`
}

func (s *Service) CreateDepartment(ctx context.Context, name, code, parentID string) (DepartmentView, error) {
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return DepartmentView{}, err
	}
	if err := noAgent(ctx); err != nil {
		return DepartmentView{}, err
	}
	if strings.TrimSpace(name) == "" {
		return DepartmentView{}, httpx.BadRequest("name required")
	}
	var out DepartmentView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		// Prevent circular department hierarchies.
		if parentID != "" {
			var existingID string
			_ = tx.QueryRow(ctx, `select coalesce(id::text,'') from departments where tenant_id=$1 and code=$2`, httpx.TenantID(ctx), code).Scan(&existingID)
			if existingID != "" && existingID == parentID {
				return httpx.BadRequest("department cannot be its own parent")
			}
			// Walk ancestors of parentID to ensure existingID is not among them.
			cur := parentID
			seen := map[string]bool{}
			for cur != "" {
				if seen[cur] {
					return httpx.BadRequest("circular department hierarchy")
				}
				seen[cur] = true
				if existingID != "" && cur == existingID {
					return httpx.BadRequest("circular department hierarchy")
				}
				var next string
				_ = tx.QueryRow(ctx, `select coalesce(parent_id::text,'') from departments where id=$1::uuid and tenant_id=$2`, cur, httpx.TenantID(ctx)).Scan(&next)
				cur = next
			}
		}
		var oldParent string
		_ = tx.QueryRow(ctx, `select coalesce(parent_id::text,'') from departments where tenant_id=$1 and code=$2`, httpx.TenantID(ctx), code).Scan(&oldParent)
		qerr := tx.QueryRow(ctx, `
			insert into departments (tenant_id, name, code, parent_id)
			values ($1,$2,nullif($3,''),nullif($4,'')::uuid)
			on conflict (tenant_id, code) do update set name=excluded.name, parent_id=excluded.parent_id
			returning id`, httpx.TenantID(ctx), name, code, parentID).Scan(&out.ID)
		if qerr != nil {
			return qerr
		}
		out.Name, out.Code, out.ParentID = name, code, parentID
		if oldParent != "" && oldParent != parentID {
			_, _ = tx.Exec(ctx, `insert into department_parent_history (tenant_id, department_id, old_parent_id, new_parent_id, effective_from, changed_by) values ($1,$2,nullif($3,'')::uuid,nullif($4,'')::uuid,current_date,nullif($5,'')::uuid)`, httpx.TenantID(ctx), out.ID, oldParent, parentID, httpx.UserID(ctx))
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "department.create", "department", out.ID, nil, map[string]any{"name": name})
	})
	return out, err
}

func (s *Service) ListDepartments(ctx context.Context) ([]DepartmentView, error) {
	out := []DepartmentView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, name, coalesce(code,''), coalesce(parent_id::text,'')
			from departments where tenant_id=$1 order by name`, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v DepartmentView
			if err := rows.Scan(&v.ID, &v.Name, &v.Code, &v.ParentID); err != nil {
				return err
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

// UpdateEmployeeFields changes job_title, department, manager or phone and
// records each change in role history. Only these fields may change here.
func (s *Service) UpdateEmployeeFields(ctx context.Context, employeeID string, fields map[string]string) error {
	if err := noAgent(ctx); err != nil {
		return err
	}
	allowed := map[string]string{
		"job_title": "job_title", "phone": "phone", "employee_number": "employee_number",
		"department_id": "department_id", "manager_id": "manager_id", "email": "email",
		"location": "location", "legal_entity_id": "legal_entity_id", "cost_center_id": "cost_center_id", "position_id": "position_id",
		"worker_type": "worker_type",
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		var rowEntity string
		if qerr := tx.QueryRow(ctx, `select coalesce(legal_entity_id::text,'') from employees where id=$1 and tenant_id=$2`, employeeID, httpx.TenantID(ctx)).Scan(&rowEntity); qerr != nil {
			return httpx.NotFound("employee not found")
		}
		if err := checkEntityScope(ctx, tx, rowEntity); err != nil {
			return err
		}
		for key, val := range fields {
			col, ok := allowed[key]
			if !ok {
				return httpx.BadRequest("field not allowed: " + key)
			}
			if key == "position_id" && val != "" {
				var capacity int
				_ = tx.QueryRow(ctx, `select coalesce(capacity,1) from positions where id=$1::uuid and tenant_id=$2`, val, httpx.TenantID(ctx)).Scan(&capacity)
				if capacity <= 0 {
					capacity = 1
				}
				var filled int
				_ = tx.QueryRow(ctx, `select count(*) from employees where tenant_id=$1 and position_id=$2::uuid and id<>$3`, httpx.TenantID(ctx), val, employeeID).Scan(&filled)
				if filled >= capacity {
					return httpx.Conflict("position capacity reached")
				}
			}
			if key == "manager_id" && val != "" {
				if val == employeeID {
					return httpx.BadRequest("employee cannot be their own manager")
				}
				cur := val
				seen := map[string]bool{}
				for cur != "" {
					if seen[cur] {
						return httpx.BadRequest("circular manager relationship")
					}
					seen[cur] = true
					if cur == employeeID {
						return httpx.BadRequest("circular manager relationship")
					}
					var next string
					_ = tx.QueryRow(ctx, `select coalesce(manager_id::text,'') from employees where id=$1::uuid and tenant_id=$2`, cur, httpx.TenantID(ctx)).Scan(&next)
					cur = next
				}
			}
			var oldVal string
			q := `select coalesce(` + col + `::text,'') from employees where id=$1 and tenant_id=$2`
			if err := tx.QueryRow(ctx, q, employeeID, httpx.TenantID(ctx)).Scan(&oldVal); err != nil {
				return httpx.NotFound("employee not found")
			}
			var updErr error
			if col == "department_id" || col == "manager_id" || col == "legal_entity_id" || col == "cost_center_id" || col == "position_id" {
				updErr = tx.QueryRow(ctx, `update employees set `+col+`=nullif($2,'')::uuid where id=$1 and tenant_id=$3 returning id`, employeeID, val, httpx.TenantID(ctx)).Scan(new(string))
			} else {
				updErr = tx.QueryRow(ctx, `update employees set `+col+`=$2 where id=$1 and tenant_id=$3 returning id`, employeeID, val, httpx.TenantID(ctx)).Scan(new(string))
			}
			if updErr != nil {
				return updErr
			}
			if _, err := tx.Exec(ctx, `
				insert into employee_role_history (tenant_id, employee_id, field, old_value, new_value, changed_by)
				values ($1,$2,$3,nullif($4,''),nullif($5,''),nullif($6,'')::uuid)`,
				httpx.TenantID(ctx), employeeID, key, oldVal, val, httpx.UserID(ctx)); err != nil {
				return err
			}
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "employee.update", "employee", employeeID, nil, fields)
	})
}

type RoleHistoryView struct {
	ID            string `json:"id"`
	EmployeeID    string `json:"employee_id"`
	Field         string `json:"field"`
	OldValue      string `json:"old_value,omitempty"`
	NewValue      string `json:"new_value,omitempty"`
	EffectiveFrom string `json:"effective_from"`
	CreatedAt     string `json:"created_at"`
}

func (s *Service) ListRoleHistory(ctx context.Context, employeeID string) ([]RoleHistoryView, error) {
	out := []RoleHistoryView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, employee_id, field, coalesce(old_value,''), coalesce(new_value,''), effective_from::text, created_at::text
			from employee_role_history where tenant_id=$1 and employee_id=$2 order by created_at desc limit 200`,
			httpx.TenantID(ctx), employeeID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v RoleHistoryView
			if err := rows.Scan(&v.ID, &v.EmployeeID, &v.Field, &v.OldValue, &v.NewValue, &v.EffectiveFrom, &v.CreatedAt); err != nil {
				return err
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

type DocumentView struct {
	ID           string `json:"id"`
	EmployeeID   string `json:"employee_id"`
	DocType      string `json:"doc_type"`
	Title        string `json:"title"`
	Issuer       string `json:"issuer,omitempty"`
	IssueDate    string `json:"issue_date,omitempty"`
	ExpiryDate   string `json:"expiry_date,omitempty"`
	Reference    string `json:"reference,omitempty"`
	Note         string `json:"note,omitempty"`
	DaysToExpiry int    `json:"days_to_expiry,omitempty"`
	EsignStatus  string `json:"esign_status,omitempty"`
	Version      int    `json:"version,omitempty"`
}

type DocumentInput struct {
	EmployeeID string `json:"employee_id"`
	DocType    string `json:"doc_type"`
	Title      string `json:"title"`
	Issuer     string `json:"issuer"`
	IssueDate  string `json:"issue_date"`
	ExpiryDate string `json:"expiry_date"`
	Reference  string `json:"reference"`
	Note       string `json:"note"`
}

func (s *Service) CreateDocument(ctx context.Context, in DocumentInput) (DocumentView, error) {
	if in.EmployeeID == "" || strings.TrimSpace(in.Title) == "" {
		return DocumentView{}, httpx.BadRequest("employee_id and title required")
	}
	if in.DocType == "" {
		in.DocType = "other"
	}
	var out DocumentView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into employee_documents (tenant_id, employee_id, doc_type, title, issuer, issue_date, expiry_date, reference, note)
			values ($1,$2,$3,$4,nullif($5,''),nullif($6,'')::date,nullif($7,'')::date,nullif($8,''),nullif($9,''))
			returning id`, httpx.TenantID(ctx), in.EmployeeID, in.DocType, in.Title, in.Issuer, in.IssueDate, in.ExpiryDate, in.Reference, in.Note).Scan(&out.ID)
		if qerr != nil {
			return qerr
		}
		out = DocumentView{ID: out.ID, EmployeeID: in.EmployeeID, DocType: in.DocType, Title: in.Title, Issuer: in.Issuer, IssueDate: in.IssueDate, ExpiryDate: in.ExpiryDate, Reference: in.Reference, Note: in.Note}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "employee.document.create", "employee", in.EmployeeID, nil, map[string]any{"doc_type": in.DocType, "title": in.Title})
	})
	return out, err
}

func (s *Service) ListDocuments(ctx context.Context, employeeID string, expiringWithinDays int) ([]DocumentView, error) {
	out := []DocumentView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, employee_id, doc_type, title, coalesce(issuer,''), coalesce(issue_date::text,''),
			       coalesce(expiry_date::text,''), coalesce(reference,''), coalesce(note,''),
			       case when expiry_date is null then 0 else (expiry_date - current_date) end,
			       esign_status, version
			from employee_documents where tenant_id=$1 and ($2='' or employee_id=$2::uuid)
			  and ($3<=0 or (expiry_date is not null and expiry_date <= current_date + $3::int))
			order by expiry_date nulls last, created_at desc limit 500`, httpx.TenantID(ctx), employeeID, expiringWithinDays)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v DocumentView
			if err := rows.Scan(&v.ID, &v.EmployeeID, &v.DocType, &v.Title, &v.Issuer, &v.IssueDate, &v.ExpiryDate, &v.Reference, &v.Note, &v.DaysToExpiry, &v.EsignStatus, &v.Version); err != nil {
				return err
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

type OnboardView struct {
	ID          string `json:"id"`
	EmployeeID  string `json:"employee_id"`
	StepKey     string `json:"step_key"`
	Label       string `json:"label"`
	DueDate     string `json:"due_date,omitempty"`
	Status      string `json:"status"`
	CompletedAt string `json:"completed_at,omitempty"`
	OwnerRole   string `json:"owner_role,omitempty"`
	Kind        string `json:"kind,omitempty"`
}

func (s *Service) SetOnboardingStep(ctx context.Context, employeeID, stepKey, label, dueDate, status, note string) error {
	if employeeID == "" || label == "" {
		return httpx.BadRequest("employee_id and label required")
	}
	if stepKey == "" {
		stepKey = "step"
	}
	if status == "" {
		status = "pending"
	}
	switch status {
	case "pending", "done", "skipped":
	default:
		return httpx.BadRequest("status must be pending, done or skipped")
	}
	ownerRole, kind := onboardingStepOwner(stepKey)
	return s.tenant(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			insert into onboarding_steps (tenant_id, employee_id, step_key, label, due_date, status, completed_at, completed_by, note, owner_role, kind)
			values ($1,$2,$3,$4,nullif($5,'')::date,$6,
			        case when $6='done' then now() else null end,
			        case when $6='done' then nullif($7,'')::uuid else null end, nullif($8,''),$9,$10)
			on conflict (tenant_id, employee_id, step_key) do update set
			  label=excluded.label, due_date=excluded.due_date, status=excluded.status,
			  completed_at=excluded.completed_at, completed_by=excluded.completed_by, note=excluded.note,
			  owner_role=coalesce(nullif(onboarding_steps.owner_role,''),excluded.owner_role),
			  kind=coalesce(nullif(onboarding_steps.kind,''),excluded.kind)`,
			httpx.TenantID(ctx), employeeID, stepKey, label, dueDate, status, httpx.UserID(ctx), note, ownerRole, kind)
		if err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "onboarding.step", "employee", employeeID, nil, map[string]any{"step": stepKey, "status": status})
	})
}

func onboardingStepOwner(stepKey string) (string, string) {
	k := strings.ToLower(stepKey)
	switch {
	case strings.HasPrefix(k, "hr_") || strings.HasPrefix(k, "hr:"):
		return "hr", "department"
	case strings.HasPrefix(k, "it_") || strings.HasPrefix(k, "it:"):
		return "it", "department"
	case strings.HasPrefix(k, "fin_") || strings.HasPrefix(k, "fin:") || strings.HasPrefix(k, "finance"):
		return "finance", "department"
	case strings.HasPrefix(k, "mgr_") || strings.HasPrefix(k, "mgr:") || strings.HasPrefix(k, "manager"):
		return "manager", "department"
	}
	return "", ""
}

func (s *Service) ListOnboarding(ctx context.Context, employeeID string) ([]OnboardView, error) {
	if httpx.Role(ctx) == "employee" && employeeID != "" {
		mine, err := s.MyEmployeeID(ctx)
		if err != nil || mine != employeeID {
			return nil, httpx.Forbidden("cannot read another employee's onboarding tasks")
		}
	}
	out := []OnboardView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, employee_id, step_key, label, coalesce(due_date::text,''), status, coalesce(completed_at::text,''), owner_role, kind
			from onboarding_steps where tenant_id=$1 and ($2='' or employee_id=$2::uuid)
			order by employee_id, step_key limit 500`, httpx.TenantID(ctx), employeeID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v OnboardView
			if err := rows.Scan(&v.ID, &v.EmployeeID, &v.StepKey, &v.Label, &v.DueDate, &v.Status, &v.CompletedAt, &v.OwnerRole, &v.Kind); err != nil {
				return err
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

type ProfileChangeView struct {
	ID         string `json:"id"`
	EmployeeID string `json:"employee_id"`
	Field      string `json:"field"`
	NewValue   string `json:"new_value"`
	Status     string `json:"status"`
}

func (s *Service) CreateProfileChange(ctx context.Context, employeeID, field, newValue string) (ProfileChangeView, error) {
	allowed := map[string]bool{"job_title": true, "phone": true, "email": true, "employee_number": true, "department_id": true, "manager_id": true, "date_of_birth": true, "first_name": true, "last_name": true, "address": true}
	if employeeID == "" || !allowed[field] {
		return ProfileChangeView{}, httpx.BadRequest("employee_id and valid field required")
	}
	autoApprove := httpx.Role(ctx) == "admin" || httpx.Role(ctx) == "owner" || httpx.Role(ctx) == "manager"
	var out ProfileChangeView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		status := "pending"
		if autoApprove {
			status = "approved"
		}
		qerr := tx.QueryRow(ctx, `
			insert into profile_change_requests (tenant_id, employee_id, field, new_value, requested_by, status, decided_by, decided_at)
			values ($1,$2,$3,$4,nullif($5,'')::uuid,$6,case when $6='approved' then nullif($5,'')::uuid else null end,case when $6='approved' then now() else null end) returning id`,
			httpx.TenantID(ctx), employeeID, field, newValue, httpx.UserID(ctx), status).Scan(&out.ID)
		if qerr != nil {
			return qerr
		}
		if autoApprove {
			if err := s.applyProfileField(ctx, tx, employeeID, field, newValue); err != nil {
				return err
			}
		}
		out = ProfileChangeView{ID: out.ID, EmployeeID: employeeID, Field: field, NewValue: newValue, Status: status}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "profile.change.create", "employee", employeeID, nil, map[string]any{"field": field, "status": status})
	})
	return out, err
}

func (s *Service) ListProfileChanges(ctx context.Context, employeeID, status string) ([]ProfileChangeView, error) {
	out := []ProfileChangeView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, employee_id, field, new_value, status from profile_change_requests
			where tenant_id=$1 and ($2='' or employee_id=$2::uuid) and ($3='' or status=$3)
			order by created_at desc limit 200`, httpx.TenantID(ctx), employeeID, status)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v ProfileChangeView
			if err := rows.Scan(&v.ID, &v.EmployeeID, &v.Field, &v.NewValue, &v.Status); err != nil {
				return err
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

func (s *Service) DecideProfileChange(ctx context.Context, changeID string, approve bool) error {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return err
	}
	status := "rejected"
	if approve {
		status = "approved"
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		var empID, field, newVal string
		qerr := tx.QueryRow(ctx, `select employee_id, field, new_value from profile_change_requests where id=$1 and tenant_id=$2 and status='pending'`, changeID, httpx.TenantID(ctx)).Scan(&empID, &field, &newVal)
		if qerr != nil {
			return httpx.Conflict("profile change not pending")
		}
		if err := s.requireManageable(ctx, tx, empID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `update profile_change_requests set status=$2, decided_by=nullif($3,'')::uuid, decided_at=now() where id=$1 and tenant_id=$4`, changeID, status, httpx.UserID(ctx), httpx.TenantID(ctx)); err != nil {
			return err
		}
		if approve {
			if err := s.applyProfileField(ctx, tx, empID, field, newVal); err != nil {
				return err
			}
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "profile.change.decide", "employee", empID, nil, map[string]any{"change_id": changeID, "status": status, "field": field})
	})
}

func (s *Service) applyProfileField(ctx context.Context, tx pgx.Tx, employeeID, field, newVal string) error {
	var oldVal string
	q := `select coalesce(` + field + `::text,'') from employees where id=$1 and tenant_id=$2`
	if err := tx.QueryRow(ctx, q, employeeID, httpx.TenantID(ctx)).Scan(&oldVal); err != nil {
		return err
	}
	isUUID := field == "department_id" || field == "manager_id"
	var err error
	if field == "date_of_birth" {
		_, err = tx.Exec(ctx, `update employees set date_of_birth=nullif($2,'')::date where id=$1 and tenant_id=$3`, employeeID, newVal, httpx.TenantID(ctx))
	} else if isUUID {
		_, err = tx.Exec(ctx, `update employees set `+field+`=nullif($2,'')::uuid where id=$1 and tenant_id=$3`, employeeID, newVal, httpx.TenantID(ctx))
	} else {
		_, err = tx.Exec(ctx, `update employees set `+field+`=$2 where id=$1 and tenant_id=$3`, employeeID, newVal, httpx.TenantID(ctx))
	}
	if err != nil {
		return err
	}
	if field == "address" {
		_, _ = tx.Exec(ctx, `insert into employee_address_history (tenant_id, employee_id, old_address, new_address, changed_by)
			values ($1,$2,$3,$4,nullif($5,'')::uuid)`, httpx.TenantID(ctx), employeeID, oldVal, newVal, httpx.UserID(ctx))
	}
	_, err = tx.Exec(ctx, `
		insert into employee_role_history (tenant_id, employee_id, field, old_value, new_value, changed_by)
		values ($1,$2,$3,nullif($4,''),nullif($5,''),nullif($6,'')::uuid)`,
		httpx.TenantID(ctx), employeeID, field, oldVal, newVal, httpx.UserID(ctx))
	return err
}

type HolidayView struct {
	ID          string `json:"id"`
	Country     string `json:"country"`
	Region      string `json:"region"`
	Name        string `json:"name"`
	HolidayDate string `json:"holiday_date"`
	Recurring   bool   `json:"recurring"`
}

func (s *Service) CreateHoliday(ctx context.Context, country, region, name, holidayDate string, recurring bool) (HolidayView, error) {
	if name == "" || holidayDate == "" {
		return HolidayView{}, httpx.BadRequest("name and holiday_date required")
	}
	var cerr error
	if country, cerr = refdata.CheckCountry(country, true); cerr != nil {
		return HolidayView{}, httpx.BadRequest(cerr.Error())
	}
	var out HolidayView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into public_holidays (tenant_id, country, region, name, holiday_date, recurring)
			values ($1,$2,$3,$4,$5::date,$6)
			on conflict (tenant_id, country, region, name, holiday_date) do update set recurring=excluded.recurring
			returning id`, httpx.TenantID(ctx), country, region, name, holidayDate, recurring).Scan(&out.ID)
		if qerr != nil {
			return qerr
		}
		out = HolidayView{ID: out.ID, Country: country, Region: region, Name: name, HolidayDate: holidayDate, Recurring: recurring}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "holiday.create", "holiday", out.ID, nil, map[string]any{"name": name, "date": holidayDate})
	})
	return out, err
}

func (s *Service) ListHolidays(ctx context.Context, year int) ([]HolidayView, error) {
	out := []HolidayView{}
	if year == 0 {
		year = time.Now().UTC().Year()
	}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, country, region, name, holiday_date::text, recurring from public_holidays
			where tenant_id=$1 and (extract(year from holiday_date)=$2 or recurring)
			order by holiday_date, name limit 500`, httpx.TenantID(ctx), year)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v HolidayView
			if err := rows.Scan(&v.ID, &v.Country, &v.Region, &v.Name, &v.HolidayDate, &v.Recurring); err != nil {
				return err
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

// ---------- Leave accrual (rule params as data) ----------

// AccrualResult is the earned leave for one employee up to a date.
// Policy lives in rule `leave_accrual` params: {kind, monthly_hundredths,
// max_hundredths, carryover_hundredths}. Missing = no accrual.
type AccrualParams struct {
	Kind                string `json:"kind"`
	MonthlyHundredths   int64  `json:"monthly_hundredths"`
	MaxHundredths       int64  `json:"max_hundredths"`
	CarryoverHundredths int64  `json:"carryover_hundredths"`
}

func EarnedThrough(startDate, asOf string, monthlyHundredths, maxHundredths int64) int64 {
	start, err1 := time.Parse("2006-01-02", startDate)
	asof, err2 := time.Parse("2006-01-02", asOf)
	if err1 != nil || err2 != nil || asof.Before(start) || monthlyHundredths <= 0 {
		return 0
	}
	months := (asof.Year()-start.Year())*12 + int(asof.Month()-start.Month())
	if asof.Day() < start.Day() {
		months--
	}
	if months < 0 {
		months = 0
	}
	earned := int64(months) * monthlyHundredths
	if maxHundredths > 0 && earned > maxHundredths {
		earned = maxHundredths
	}
	return earned
}

// AccrueLeave applies earned-minus-current accrual for this year as a
// leave adjustment when the earnable amount exceeds what is already credited.
// It never reduces a balance. Idempotent per accrual run key in the reason.
func (s *Service) AccrueLeave(ctx context.Context, employeeID string, asOf string, p AccrualParams) (int64, error) {
	if employeeID == "" || p.MonthlyHundredths <= 0 {
		return 0, httpx.BadRequest("employee and monthly_hundredths required")
	}
	if p.Kind == "" {
		p.Kind = "pto"
	}
	if asOf == "" {
		asOf = time.Now().UTC().Format("2006-01-02")
	}
	yearVal := 0
	fmt.Sscanf(asOf[:4], "%d", &yearVal)
	var earned int64
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var startDate string
		qerr := tx.QueryRow(ctx, `select start_date::text from employees where id=$1 and tenant_id=$2`, employeeID, httpx.TenantID(ctx)).Scan(&startDate)
		if qerr != nil {
			return httpx.NotFound("employee not found")
		}
		earned = EarnedThrough(startDate, asOf, p.MonthlyHundredths, p.MaxHundredths)
		var ent, carry, adj int64
		_ = tx.QueryRow(ctx, `select ent_hundredths, carryover_hundredths from leave_balances where tenant_id=$1 and employee_id=$2 and kind=$3 and year=$4`, httpx.TenantID(ctx), employeeID, p.Kind, yearVal).Scan(&ent, &carry)
		_ = tx.QueryRow(ctx, `select coalesce(sum(delta_hundredths),0) from leave_adjustments where tenant_id=$1 and employee_id=$2 and kind=$3 and year=$4`, httpx.TenantID(ctx), employeeID, p.Kind, yearVal).Scan(&adj)
		credited := ent + carry + adj
		delta := earned - credited
		if delta <= 0 {
			return nil
		}
		if _, err := tx.Exec(ctx, `
			insert into leave_balances (tenant_id, employee_id, kind, year) values ($1,$2,$3,$4)
			on conflict (tenant_id, employee_id, kind, year) do nothing`,
			httpx.TenantID(ctx), employeeID, p.Kind, yearVal); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			insert into leave_adjustments (tenant_id, employee_id, kind, year, delta_hundredths, reason)
			values ($1,$2,$3,$4,$5,$6)`,
			httpx.TenantID(ctx), employeeID, p.Kind, yearVal, delta, "accrual:"+asOf); err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "leave.accrue", "employee", employeeID, nil, map[string]any{"kind": p.Kind, "earned_hundredths": earned, "delta_hundredths": delta})
	})
	return earned, err
}

// ---------- Timesheet approval ----------

func (s *Service) DecideTimeEntry(ctx context.Context, entryID string, approve bool) error {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return err
	}
	status := "rejected"
	if approve {
		status = "approved"
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `
			update time_entries set status=$2, approved_by=nullif($3,'')::uuid, approved_at=now()
			where id=$1 and tenant_id=$4 and status='pending'`,
			entryID, status, httpx.UserID(ctx), httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.Conflict("time entry not pending")
		}
		var empID string
		_ = tx.QueryRow(ctx, `select employee_id from time_entries where id=$1`, entryID).Scan(&empID)
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "time.decide", "employee", empID, nil, map[string]any{"entry_id": entryID, "status": status})
	})
}

// employee still appears in pay runs for periods they worked.
func (s *Service) TerminateEmployee(ctx context.Context, employeeID, endDate string) error {
	if endDate == "" {
		endDate = time.Now().UTC().Format("2006-01-02")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `
			update employees set end_date=$2::date, status='terminated'
			where id=$1 and tenant_id=$3 and status <> 'terminated'`,
			employeeID, endDate, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.NotFound("employee not found or already terminated")
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "employee.terminate", "employee", employeeID, nil,
			map[string]any{"end_date": endDate})
	})
}
