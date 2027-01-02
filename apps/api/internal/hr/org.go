package hr

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5"

	"xeem/api/internal/audit"
	"xeem/api/internal/httpx"
	"xeem/api/internal/refdata"
)

// Phase 1 organization structure. All codes are data owned by the tenant.
// A position is a slot. A vacant slot holds no pay: payroll pays employees,
// never positions. Assignments are dated facts used for cost splits.
// Employee current columns mirror the latest assignment for fast reads.

type EntityInput struct {
	Code                   string `json:"code"`
	Name                   string `json:"name"`
	LegalName              string `json:"legal_name"`
	RegistrationNumber     string `json:"registration_number"`
	TaxID                  string `json:"tax_id"`
	Address                string `json:"address"`
	Timezone               string `json:"timezone"`
	Country                string `json:"country"`
	Region                 string `json:"region,omitempty"`
	Currency               string `json:"currency"`
	FiscalYearStartMonth   int    `json:"fiscal_year_start_month"`
	ParentID               string `json:"parent_id"`
	EliminationAccountCode string `json:"elimination_account_code"`
	BankDetails            string `json:"bank_details"`
}

type EntityView struct {
	ID                     string `json:"id"`
	Code                   string `json:"code"`
	Name                   string `json:"name"`
	LegalName              string `json:"legal_name"`
	RegistrationNumber     string `json:"registration_number"`
	TaxID                  string `json:"tax_id"`
	Address                string `json:"address"`
	Timezone               string `json:"timezone"`
	Country                string `json:"country"`
	Region                 string `json:"region,omitempty"`
	Currency               string `json:"currency"`
	FiscalYearStartMonth   int    `json:"fiscal_year_start_month"`
	ParentID               string `json:"parent_id,omitempty"`
	EliminationAccountCode string `json:"elimination_account_code"`
	BankDetails            string `json:"bank_details"`
	Active                 bool   `json:"active"`
}

func entityHasFinancialActivity(ctx context.Context, tx pgx.Tx, tenantID string) (bool, error) {
	var used bool
	err := tx.QueryRow(ctx, `
		select exists(select 1 from invoices where tenant_id=$1)
		    or exists(select 1 from bills where tenant_id=$1)
		    or exists(select 1 from journals where tenant_id=$1)
		    or exists(select 1 from pay_runs where tenant_id=$1)
		    or exists(select 1 from payments where tenant_id=$1)`, tenantID).Scan(&used)
	return used, err
}

func (s *Service) CreateEntity(ctx context.Context, in EntityInput) (EntityView, error) {
	if err := httpx.RequirePermission(ctx, "org.update"); err != nil {
		return EntityView{}, err
	}
	in.Code = strings.ToUpper(strings.TrimSpace(in.Code))
	in.Name = strings.TrimSpace(in.Name)
	if in.Code == "" || in.Name == "" {
		return EntityView{}, httpx.BadRequest("code and name required")
	}
	if len(in.Code) > 24 || len(in.Name) > 160 || len(in.LegalName) > 200 || len(in.Address) > 400 ||
		len(in.RegistrationNumber) > 80 || len(in.TaxID) > 80 || len(in.Timezone) > 64 || len(in.BankDetails) > 1000 {
		return EntityView{}, httpx.BadRequest("one of the legal entity fields is too long")
	}
	if in.FiscalYearStartMonth == 0 {
		in.FiscalYearStartMonth = 1
	}
	if in.FiscalYearStartMonth < 1 || in.FiscalYearStartMonth > 12 {
		return EntityView{}, httpx.BadRequest("fiscal year start month must be between 1 and 12")
	}
	in.Country = refdata.NormalizeCountry(in.Country)
	in.Region = strings.TrimSpace(in.Region)
	in.Currency = refdata.NormalizeCurrency(in.Currency)
	in.Timezone = refdata.NormalizeTimezone(in.Timezone)
	if in.Country == "" || in.Currency == "" || in.Timezone == "" {
		var tCountry, tCurrency, tTZ string
		_ = s.tenant(ctx, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `select country, currency, timezone from tenants where id=$1`, httpx.TenantID(ctx)).Scan(&tCountry, &tCurrency, &tTZ)
		})
		if in.Country == "" {
			in.Country = tCountry
		}
		if in.Currency == "" {
			in.Currency = tCurrency
		}
		if in.Timezone == "" {
			in.Timezone = tTZ
		}
	}
	if in.Timezone == "" {
		in.Timezone = "UTC"
	}
	var cerr error
	if in.Country, cerr = refdata.CheckCountry(in.Country, false); cerr != nil {
		return EntityView{}, httpx.BadRequest(cerr.Error())
	}
	if in.Currency, cerr = refdata.CheckCurrency(in.Currency, false); cerr != nil {
		return EntityView{}, httpx.BadRequest(cerr.Error())
	}
	if in.Timezone, cerr = refdata.CheckTimezone(in.Timezone, false); cerr != nil {
		return EntityView{}, httpx.BadRequest(cerr.Error())
	}
	if in.LegalName == "" {
		in.LegalName = in.Name
	}
	var out EntityView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		if in.Code == "MAIN" {
			used, qerr := entityHasFinancialActivity(ctx, tx, httpx.TenantID(ctx))
			if qerr != nil {
				return qerr
			}
			if used {
				var cur string
				_ = tx.QueryRow(ctx, `select coalesce(currency,'') from tenants where id=$1`, httpx.TenantID(ctx)).Scan(&cur)
				if refdata.NormalizeCurrency(cur) != "" && refdata.NormalizeCurrency(cur) != in.Currency {
					return httpx.Conflict("base currency cannot be changed after money records exist. Create a new organization or contact support.")
				}
			}
		}
		qerr := tx.QueryRow(ctx, `
			insert into legal_entities (tenant_id, code, name, legal_name, registration_number, tax_id, address, timezone,
			  country, region, currency, fiscal_year_start_month, parent_id, elimination_account_code, bank_details)
			values ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,nullif($13,'')::uuid,$14,$15)
			on conflict (tenant_id, code) do update set name=excluded.name, legal_name=excluded.legal_name,
			  registration_number=excluded.registration_number, tax_id=excluded.tax_id, address=excluded.address,
			  timezone=excluded.timezone, country=excluded.country, region=excluded.region, currency=excluded.currency,
			  fiscal_year_start_month=excluded.fiscal_year_start_month, parent_id=excluded.parent_id,
			  elimination_account_code=excluded.elimination_account_code, bank_details=excluded.bank_details
			returning id`, httpx.TenantID(ctx), in.Code, in.Name, in.LegalName, in.RegistrationNumber,
			in.TaxID, in.Address, in.Timezone, in.Country, in.Region, in.Currency, in.FiscalYearStartMonth,
			in.ParentID, in.EliminationAccountCode, in.BankDetails).Scan(&out.ID)
		if qerr != nil {
			return qerr
		}
		if in.Code == "MAIN" {
			if _, err := tx.Exec(ctx, `update tenants set country=$2, currency=$3, timezone=$4 where id=$1`,
				httpx.TenantID(ctx), in.Country, in.Currency, in.Timezone); err != nil {
				return err
			}
		}
		out = EntityView{ID: out.ID, Code: in.Code, Name: in.Name, LegalName: in.LegalName,
			RegistrationNumber: in.RegistrationNumber, TaxID: in.TaxID, Address: in.Address,
			Timezone: in.Timezone, Country: in.Country, Region: in.Region, Currency: in.Currency,
			FiscalYearStartMonth: in.FiscalYearStartMonth, ParentID: in.ParentID,
			EliminationAccountCode: in.EliminationAccountCode, BankDetails: in.BankDetails, Active: true}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "entity.create", "legal_entity", out.ID, nil,
			map[string]any{"code": in.Code, "country": in.Country})
	})
	return out, err
}

// UpdateEntity changes one legal entity by id.
func (s *Service) UpdateEntity(ctx context.Context, id string, in EntityInput) (EntityView, error) {
	if err := httpx.RequirePermission(ctx, "org.update"); err != nil {
		return EntityView{}, err
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return EntityView{}, httpx.BadRequest("name required")
	}
	if in.FiscalYearStartMonth == 0 {
		in.FiscalYearStartMonth = 1
	}
	if in.FiscalYearStartMonth < 1 || in.FiscalYearStartMonth > 12 {
		return EntityView{}, httpx.BadRequest("fiscal year start month must be between 1 and 12")
	}
	if len(name) > 160 || len(in.LegalName) > 200 || len(in.Address) > 400 ||
		len(in.RegistrationNumber) > 80 || len(in.TaxID) > 80 || len(in.Timezone) > 64 || len(in.BankDetails) > 1000 {
		return EntityView{}, httpx.BadRequest("one of the legal entity fields is too long")
	}
	legalName := strings.TrimSpace(in.LegalName)
	if legalName == "" {
		legalName = name
	}
	country, cerr := refdata.CheckCountry(in.Country, false)
	if cerr != nil {
		return EntityView{}, httpx.BadRequest(cerr.Error())
	}
	currency, cerr := refdata.CheckCurrency(in.Currency, false)
	if cerr != nil {
		return EntityView{}, httpx.BadRequest(cerr.Error())
	}
	timezone, cerr := refdata.CheckTimezone(in.Timezone, false)
	if cerr != nil {
		return EntityView{}, httpx.BadRequest(cerr.Error())
	}
	if in.ParentID == id {
		return EntityView{}, httpx.BadRequest("a legal entity cannot be its own parent")
	}
	var out EntityView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var code string
		if qerr := tx.QueryRow(ctx, `select code from legal_entities where id=$1 and tenant_id=$2`, id, httpx.TenantID(ctx)).Scan(&code); qerr != nil {
			if qerr.Error() == "no rows in result set" {
				return httpx.NotFound("legal entity not found")
			}
			return qerr
		}
		if code == "MAIN" {
			var cur string
			_ = tx.QueryRow(ctx, `select coalesce(currency,'') from tenants where id=$1`, httpx.TenantID(ctx)).Scan(&cur)
			if refdata.NormalizeCurrency(cur) != "" && refdata.NormalizeCurrency(cur) != currency {
				used, qerr := entityHasFinancialActivity(ctx, tx, httpx.TenantID(ctx))
				if qerr != nil {
					return qerr
				}
				if used {
					return httpx.Conflict("base currency cannot be changed after money records exist. Create a new organization or contact support.")
				}
			}
		}
		if in.ParentID != "" {
			cur := in.ParentID
			for cur != "" {
				if cur == id {
					return httpx.BadRequest("legal entity hierarchy cannot contain a cycle")
				}
				var next string
				if qerr := tx.QueryRow(ctx, `select coalesce(parent_id::text,'') from legal_entities where id=$1 and tenant_id=$2`, cur, httpx.TenantID(ctx)).Scan(&next); qerr != nil {
					return httpx.BadRequest("parent legal entity not found")
				}
				cur = next
			}
		}
		qerr := tx.QueryRow(ctx, `
			update legal_entities set name=$3, legal_name=$4, registration_number=$5, tax_id=$6,
			  address=$7, timezone=$8, country=$9, currency=$10, fiscal_year_start_month=$11,
			  parent_id=nullif($12,'')::uuid, elimination_account_code=$13, bank_details=$14
			where id=$1 and tenant_id=$2
			returning id, code, name, legal_name, registration_number, tax_id, address, timezone,
			  country, currency, fiscal_year_start_month, coalesce(parent_id::text,''),
			  elimination_account_code, bank_details, active`,
			id, httpx.TenantID(ctx), name, legalName, strings.TrimSpace(in.RegistrationNumber), strings.TrimSpace(in.TaxID),
			strings.TrimSpace(in.Address), timezone, country, currency, in.FiscalYearStartMonth,
			in.ParentID, in.EliminationAccountCode, in.BankDetails).
			Scan(&out.ID, &out.Code, &out.Name, &out.LegalName, &out.RegistrationNumber, &out.TaxID,
				&out.Address, &out.Timezone, &out.Country, &out.Currency, &out.FiscalYearStartMonth,
				&out.ParentID, &out.EliminationAccountCode, &out.BankDetails, &out.Active)
		if qerr != nil {
			if qerr.Error() == "no rows in result set" {
				return httpx.NotFound("legal entity not found")
			}
			return qerr
		}
		if code == "MAIN" {
			if _, err := tx.Exec(ctx, `update tenants set country=$2, currency=$3, timezone=$4 where id=$1`,
				httpx.TenantID(ctx), country, currency, timezone); err != nil {
				return err
			}
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "entity.update", "legal_entity", id, nil,
			map[string]any{"name": name, "country": country, "currency": currency})
	})
	return out, err
}

func (s *Service) ListEntities(ctx context.Context) ([]EntityView, error) {
	out := []EntityView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, code, name, legal_name, registration_number, tax_id, address, timezone,
			  country, currency, fiscal_year_start_month, coalesce(parent_id::text,''),
			  elimination_account_code, bank_details, active
			from legal_entities where tenant_id=$1 order by code`, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v EntityView
			if err := rows.Scan(&v.ID, &v.Code, &v.Name, &v.LegalName, &v.RegistrationNumber, &v.TaxID,
				&v.Address, &v.Timezone, &v.Country, &v.Currency, &v.FiscalYearStartMonth, &v.ParentID,
				&v.EliminationAccountCode, &v.BankDetails, &v.Active); err != nil {
				return err
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

type CostCenterInput struct {
	Code         string `json:"code"`
	Name         string `json:"name"`
	OwnerID      string `json:"owner_employee_id"`
	DepartmentID string `json:"department_id"`
	Active       *bool  `json:"active"`
}

type CostCenterView struct {
	ID           string `json:"id"`
	Code         string `json:"code"`
	Name         string `json:"name"`
	OwnerID      string `json:"owner_employee_id,omitempty"`
	DepartmentID string `json:"department_id,omitempty"`
	Active       bool   `json:"active"`
}

func (s *Service) UpsertCostCenter(ctx context.Context, in CostCenterInput) (CostCenterView, error) {
	if strings.TrimSpace(in.Code) == "" || strings.TrimSpace(in.Name) == "" {
		return CostCenterView{}, httpx.BadRequest("code and name required")
	}
	active := true
	if in.Active != nil {
		active = *in.Active
	}
	var out CostCenterView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into cost_centers (tenant_id, code, name, owner_employee_id, department_id, active)
			values ($1,$2,$3,nullif($4,'')::uuid,nullif($5,'')::uuid,$6)
			on conflict (tenant_id, code) do update set name=excluded.name,
			  owner_employee_id=excluded.owner_employee_id, department_id=excluded.department_id, active=excluded.active
			returning id`, httpx.TenantID(ctx), in.Code, in.Name, in.OwnerID, in.DepartmentID, active).Scan(&out.ID)
		if qerr != nil {
			return qerr
		}
		out = CostCenterView{ID: out.ID, Code: in.Code, Name: in.Name, OwnerID: in.OwnerID,
			DepartmentID: in.DepartmentID, Active: active}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "cost_center.upsert", "cost_center", out.ID, nil,
			map[string]any{"code": in.Code})
	})
	return out, err
}

func (s *Service) ListCostCenters(ctx context.Context) ([]CostCenterView, error) {
	out := []CostCenterView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, code, name, coalesce(owner_employee_id::text,''),
			  coalesce(department_id::text,''), active
			from cost_centers where tenant_id=$1 order by code`, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v CostCenterView
			if err := rows.Scan(&v.ID, &v.Code, &v.Name, &v.OwnerID, &v.DepartmentID, &v.Active); err != nil {
				return err
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

type ProjectInput struct {
	Code    string `json:"code"`
	Name    string `json:"name"`
	OwnerID string `json:"owner_employee_id"`
	Active  *bool  `json:"active"`
}

type ProjectView struct {
	ID      string `json:"id"`
	Code    string `json:"code"`
	Name    string `json:"name"`
	OwnerID string `json:"owner_employee_id,omitempty"`
	Active  bool   `json:"active"`
}

func (s *Service) UpsertProject(ctx context.Context, in ProjectInput) (ProjectView, error) {
	if strings.TrimSpace(in.Code) == "" || strings.TrimSpace(in.Name) == "" {
		return ProjectView{}, httpx.BadRequest("code and name required")
	}
	active := true
	if in.Active != nil {
		active = *in.Active
	}
	var out ProjectView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into projects (tenant_id, code, name, owner_employee_id, active)
			values ($1,$2,$3,nullif($4,'')::uuid,$5)
			on conflict (tenant_id, code) do update set name=excluded.name,
			  owner_employee_id=excluded.owner_employee_id, active=excluded.active
			returning id`, httpx.TenantID(ctx), in.Code, in.Name, in.OwnerID, active).Scan(&out.ID)
		if qerr != nil {
			return qerr
		}
		out = ProjectView{ID: out.ID, Code: in.Code, Name: in.Name, OwnerID: in.OwnerID, Active: active}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "project.upsert", "project", out.ID, nil,
			map[string]any{"code": in.Code})
	})
	return out, err
}

func (s *Service) ListProjects(ctx context.Context) ([]ProjectView, error) {
	out := []ProjectView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, code, name, coalesce(owner_employee_id::text,''), active
			from projects where tenant_id=$1 order by code`, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v ProjectView
			if err := rows.Scan(&v.ID, &v.Code, &v.Name, &v.OwnerID, &v.Active); err != nil {
				return err
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

type PositionInput struct {
	Code         string `json:"code"`
	Title        string `json:"title"`
	DepartmentID string `json:"department_id"`
	EntityID     string `json:"entity_id"`
	JobLevel     string `json:"job_level"`
	FTE          string `json:"fte"`
	Capacity     int    `json:"capacity"`
	EmployeeID   string `json:"employee_id"`
	Active       *bool  `json:"active"`
}

type PositionView struct {
	ID           string `json:"id"`
	Code         string `json:"code"`
	Title        string `json:"title"`
	DepartmentID string `json:"department_id,omitempty"`
	EntityID     string `json:"entity_id,omitempty"`
	JobLevel     string `json:"job_level"`
	FTE          string `json:"fte"`
	Capacity     int    `json:"capacity"`
	EmployeeID   string `json:"employee_id,omitempty"`
	Active       bool   `json:"active"`
	Filled       bool   `json:"filled"`
}

func (s *Service) UpsertPosition(ctx context.Context, in PositionInput) (PositionView, error) {
	if strings.TrimSpace(in.Code) == "" || strings.TrimSpace(in.Title) == "" {
		return PositionView{}, httpx.BadRequest("code and title required")
	}
	fte := in.FTE
	if fte == "" {
		fte = "1"
	}
	capacity := in.Capacity
	if capacity <= 0 {
		capacity = 1
	}
	active := true
	if in.Active != nil {
		active = *in.Active
	}
	var out PositionView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		// Enforce capacity when assigning an employee.
		if in.EmployeeID != "" {
			var current int
			var existingCapacity int
			_ = tx.QueryRow(ctx, `select count(*) from positions where tenant_id=$1 and employee_id=$2 and active`, httpx.TenantID(ctx), in.EmployeeID).Scan(&current)
			if current > 0 {
				return httpx.Conflict("employee already holds another position")
			}
			_ = tx.QueryRow(ctx, `select coalesce(capacity,1) from positions where tenant_id=$1 and code=$2`, httpx.TenantID(ctx), in.Code).Scan(&existingCapacity)
		}
		// Prevent reducing capacity below current occupancy.
		var positionID string
		_ = tx.QueryRow(ctx, `select coalesce(id::text,'') from positions where tenant_id=$1 and code=$2`, httpx.TenantID(ctx), in.Code).Scan(&positionID)
		var occupancy int
		if positionID != "" {
			_ = tx.QueryRow(ctx, `select count(*) from employees where tenant_id=$1 and position_id=$2::uuid`, httpx.TenantID(ctx), positionID).Scan(&occupancy)
		}
		if capacity < occupancy {
			return httpx.Conflict("position capacity cannot be reduced below current occupancy")
		}
		// Enforce one/many incumbent rule when filling a position.
		if in.EmployeeID != "" {
			var filled int
			_ = tx.QueryRow(ctx, `select count(*) from positions where tenant_id=$1 and code=$2 and employee_id is not null and active`, httpx.TenantID(ctx), in.Code).Scan(&filled)
			if filled >= capacity {
				return httpx.Conflict("position capacity reached")
			}
		}
		qerr := tx.QueryRow(ctx, `
			insert into positions (tenant_id, code, title, department_id, entity_id, job_level, fte, capacity, employee_id, active)
			values ($1,$2,$3,nullif($4,'')::uuid,nullif($5,'')::uuid,$6,$7::numeric,$8,nullif($9,'')::uuid,$10)
			on conflict (tenant_id, code) do update set title=excluded.title,
			  department_id=excluded.department_id, entity_id=excluded.entity_id,
			  job_level=excluded.job_level, fte=excluded.fte, capacity=excluded.capacity,
			  employee_id=excluded.employee_id, active=excluded.active
			returning id`, httpx.TenantID(ctx), in.Code, in.Title, in.DepartmentID, in.EntityID,
			in.JobLevel, fte, capacity, in.EmployeeID, active).Scan(&out.ID)
		if qerr != nil {
			return qerr
		}
		out = PositionView{ID: out.ID, Code: in.Code, Title: in.Title, DepartmentID: in.DepartmentID,
			EntityID: in.EntityID, JobLevel: in.JobLevel, FTE: fte, Capacity: capacity, EmployeeID: in.EmployeeID,
			Active: active, Filled: in.EmployeeID != ""}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "position.upsert", "position", out.ID, nil,
			map[string]any{"code": in.Code, "filled": out.Filled, "capacity": capacity})
	})
	return out, err
}

func (s *Service) ListPositions(ctx context.Context) ([]PositionView, error) {
	out := []PositionView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, code, title, coalesce(department_id::text,''), coalesce(entity_id::text,''),
			  job_level, fte::text, coalesce(capacity,1), coalesce(employee_id::text,''), active, employee_id is not null
			from positions where tenant_id=$1 order by code`, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v PositionView
			if err := rows.Scan(&v.ID, &v.Code, &v.Title, &v.DepartmentID, &v.EntityID,
				&v.JobLevel, &v.FTE, &v.Capacity, &v.EmployeeID, &v.Active, &v.Filled); err != nil {
				return err
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

// SetDepartmentMeta sets manager, cost center, entity and effective dates.
func (s *Service) SetDepartmentMeta(ctx context.Context, deptID, managerID, costCenterID, entityID, effFrom, effTo string) error {
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `
			update departments set manager_employee_id=nullif($2,'')::uuid,
			  cost_center_id=nullif($3,'')::uuid, entity_id=nullif($4,'')::uuid,
			  effective_from=nullif($5,'')::date, effective_to=nullif($6,'')::date
			where id=$1 and tenant_id=$7`, deptID, managerID, costCenterID, entityID, effFrom, effTo, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.NotFound("department not found")
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "department.meta", "department", deptID, nil,
			map[string]any{"manager_employee_id": managerID, "cost_center_id": costCenterID, "entity_id": entityID})
	})
}

type AssignmentInput struct {
	EmployeeID        string  `json:"employee_id"`
	DepartmentID      string  `json:"department_id"`
	EntityID          string  `json:"entity_id"`
	CostCenterID      string  `json:"cost_center_id"`
	ProjectID         string  `json:"project_id"`
	PositionID        string  `json:"position_id"`
	Location          string  `json:"location"`
	AllocationPercent float64 `json:"allocation_percent"`
	EffectiveFrom     string  `json:"effective_from"`
	EffectiveTo       string  `json:"effective_to,omitempty"`
}

// AssignEmployee records a dated assignment and mirrors it onto employees.
// Role history keeps the department move fact with its date.
func (s *Service) AssignEmployee(ctx context.Context, in AssignmentInput) (string, error) {
	if in.EmployeeID == "" || in.EffectiveFrom == "" {
		return "", httpx.BadRequest("employee_id and effective_from required")
	}
	tid := httpx.TenantID(ctx)
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var oldDept, oldEnt, oldCC, oldProj, oldPos, oldLoc, empStart string
		qerr := tx.QueryRow(ctx, `select coalesce(department_id::text,''), coalesce(legal_entity_id::text,''), coalesce(cost_center_id::text,''), coalesce(project_id::text,''), coalesce(position_id::text,''), coalesce(location,''), start_date::text from employees where id=$1 and tenant_id=$2`,
			in.EmployeeID, tid).Scan(&oldDept, &oldEnt, &oldCC, &oldProj, &oldPos, &oldLoc, &empStart)
		if qerr != nil {
			return httpx.NotFound("employee not found")
		}
		if err := checkEntityScope(ctx, tx, oldEnt); err != nil {
			return err
		}
		// Keep a baseline assignment for the previous values so reports for
		// periods before this assignment still show the old allocation.
		var prior int
		_ = tx.QueryRow(ctx, `select count(*) from employee_assignments where tenant_id=$1 and employee_id=$2 and effective_from < $3::date`, tid, in.EmployeeID, in.EffectiveFrom).Scan(&prior)
		if prior == 0 && in.EffectiveFrom > empStart {
			_, _ = tx.Exec(ctx, `insert into employee_assignments (tenant_id, employee_id, department_id, entity_id, cost_center_id, project_id, position_id, location, effective_from, effective_to)
				values ($1,$2,nullif($3,'')::uuid,nullif($4,'')::uuid,nullif($5,'')::uuid,nullif($6,'')::uuid,nullif($7,'')::uuid,nullif($8,''),$9::date,($10::date - 1))`,
				tid, in.EmployeeID, oldDept, oldEnt, oldCC, oldProj, oldPos, oldLoc, empStart, in.EffectiveFrom)
		}
		pct := in.AllocationPercent
		if pct <= 0 {
			pct = 100
		}
		qerr = tx.QueryRow(ctx, `
			insert into employee_assignments (tenant_id, employee_id, department_id, entity_id, cost_center_id, project_id, position_id, location, allocation_percent, effective_from, effective_to)
			values ($1,$2,nullif($3,'')::uuid,nullif($4,'')::uuid,nullif($5,'')::uuid,nullif($6,'')::uuid,nullif($7,'')::uuid,nullif($8,''),$9,$10::date,nullif($11,'')::date)
			returning id`, tid, in.EmployeeID, in.DepartmentID, in.EntityID, in.CostCenterID, in.ProjectID, in.PositionID, in.Location, pct, in.EffectiveFrom, in.EffectiveTo).Scan(&id)
		if qerr != nil {
			return qerr
		}
		// Enforce position capacity when an assignment fills a position.
		if in.PositionID != "" {
			var cap, filled int
			_ = tx.QueryRow(ctx, `select coalesce(capacity,1) from positions where id=$1 and tenant_id=$2`, in.PositionID, tid).Scan(&cap)
			_ = tx.QueryRow(ctx, `select count(*) from positions where tenant_id=$1 and id=$2 and employee_id is not null`, tid, in.PositionID).Scan(&filled)
			if filled >= cap && cap > 0 {
				return httpx.Conflict("position capacity reached")
			}
		}
		// Only a due assignment updates the employee mirror. Future-dated
		// assignments stay in history until their effective date.
		var isDue bool
		_ = tx.QueryRow(ctx, `select $1::date <= current_date`, in.EffectiveFrom).Scan(&isDue)
		if isDue {
			if _, err := tx.Exec(ctx, `
				update employees set department_id=coalesce(nullif($2,'')::uuid,department_id), legal_entity_id=coalesce(nullif($3,'')::uuid,legal_entity_id),
				  cost_center_id=coalesce(nullif($4,'')::uuid,cost_center_id), project_id=coalesce(nullif($5,'')::uuid,project_id), position_id=coalesce(nullif($6,'')::uuid,position_id),
				  location=coalesce(nullif($7,''),location)
				where id=$1 and tenant_id=$8`, in.EmployeeID, in.DepartmentID, in.EntityID, in.CostCenterID, in.ProjectID, in.PositionID, in.Location, tid); err != nil {
				return err
			}
		}
		if isDue && in.EntityID != "" && in.EntityID != oldEnt {
			_, _ = tx.Exec(ctx, `
				insert into employments (tenant_id, employee_id, code, kind, label, effective_from, status, legal_entity_id)
				select $1,$2,'TRANSFER','custom','Transfer to new legal entity',$3::date,'active',$4::uuid
				where not exists (select 1 from employments where tenant_id=$1 and employee_id=$2 and legal_entity_id=$4::uuid and effective_from=$3::date)`,
				tid, in.EmployeeID, in.EffectiveFrom, in.EntityID)
		}
		if in.DepartmentID != "" && in.DepartmentID != oldDept && isDue {
			if _, err := tx.Exec(ctx, `
				insert into employee_role_history (tenant_id, employee_id, field, old_value, new_value, effective_from, changed_by)
				values ($1,$2,'department_id',nullif($3,''),nullif($4,''),$5::date,nullif($6,'')::uuid)`,
				tid, in.EmployeeID, oldDept, in.DepartmentID, in.EffectiveFrom, httpx.UserID(ctx)); err != nil {
				return err
			}
		}
		return audit.Write(ctx, tx, tid, "employee.assign", "employee", in.EmployeeID, nil,
			map[string]any{"department_id": in.DepartmentID, "entity_id": in.EntityID,
				"cost_center_id": in.CostCenterID, "location": in.Location, "effective_from": in.EffectiveFrom})
	})
	return id, err
}

type HeadcountPlanInput struct {
	DepartmentID     string `json:"department_id"`
	EntityID         string `json:"entity_id"`
	PeriodMonth      string `json:"period_month"`
	Planned          int    `json:"planned"`
	PlannedCostCents int64  `json:"planned_cost_cents"`
}

func (s *Service) UpsertHeadcountPlan(ctx context.Context, in HeadcountPlanInput) error {
	if len(in.PeriodMonth) != 7 {
		return httpx.BadRequest("period_month required as YYYY-MM")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			insert into headcount_plans (tenant_id, department_id, entity_id, period_month, planned, planned_cost_cents)
			values ($1,nullif($2,'')::uuid,nullif($3,'')::uuid,$4,$5,$6)
			on conflict (tenant_id, department_id, entity_id, period_month)
			do update set planned=excluded.planned, planned_cost_cents=excluded.planned_cost_cents`,
			httpx.TenantID(ctx), in.DepartmentID, in.EntityID, in.PeriodMonth, in.Planned, in.PlannedCostCents)
		if err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "headcount_plan.upsert", "headcount_plan", in.PeriodMonth, nil,
			map[string]any{"planned": in.Planned, "planned_cost_cents": in.PlannedCostCents})
	})
}

type HeadcountRow struct {
	DepartmentID      string `json:"department_id"`
	Department        string `json:"department"`
	EntityID          string `json:"entity_id"`
	Entity            string `json:"entity"`
	Planned           int    `json:"planned"`
	PlannedCostCents  int64  `json:"planned_cost_cents"`
	Actual            int    `json:"actual"`
	Variance          int    `json:"variance"`
	ActualCostCents   int64  `json:"actual_cost_cents"`
	CostVarianceCents int64  `json:"cost_variance_cents"`
}

// HeadcountReport compares plans with actual active employees and the
// gross pay already calculated for the plan month. Null department or
// entity in a plan matches its actual slice with coalesce semantics:
// rows with no plan still show (planned 0), plans with no staff show actual 0.
func (s *Service) HeadcountReport(ctx context.Context, periodMonth string) ([]HeadcountRow, error) {
	out := []HeadcountRow{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			with plans as (
			  select coalesce(hp.department_id::text,'') dept, coalesce(hp.entity_id::text,'') ent,
			    coalesce(d.name,'') dept_name, coalesce(le.code,'') ent_name,
			    hp.planned, hp.planned_cost_cents
			  from headcount_plans hp
			  left join departments d on d.id=hp.department_id
			  left join legal_entities le on le.id=hp.entity_id
			  where hp.tenant_id=$1 and hp.period_month=$2
			), actuals as (
			  select dept, ent, count(*)::int actual from (
			    select coalesce(a.department_id::text, coalesce(e.department_id::text,'')) dept,
			      coalesce(a.entity_id::text, coalesce(e.legal_entity_id::text,'')) ent
			    from employees e
			    left join lateral (
			      select * from employee_assignments aa
			      where aa.tenant_id=e.tenant_id and aa.employee_id=e.id
			        and aa.effective_from <= ($2||'-01')::date + interval '1 month' - interval '1 day'
			        and (aa.effective_to is null or aa.effective_to >= ($2||'-01')::date)
			      order by aa.effective_from desc limit 1
			    ) a on true
			    where e.tenant_id=$1 and e.status in ('active','on_leave')
			      and e.start_date <= ($2||'-01')::date + interval '1 month' - interval '1 day'
			      and (e.end_date is null or e.end_date >= ($2||'-01')::date)
			  ) m group by dept, ent
			), costs as (
			  select coalesce(prl.department_id::text, coalesce(e.department_id::text,'')) dept,
			    coalesce(prl.entity_id::text, coalesce(e.legal_entity_id::text,'')) ent,
			    sum(prl.gross_cents) gross
			  from pay_run_lines prl
			  join employees e on e.id=prl.employee_id
			  join pay_runs pr on pr.id=prl.pay_run_id
			  where prl.tenant_id=$1 and pr.status in ('posted','approved','calculated')
			    and to_char(pr.period_start,'YYYY-MM')=$2
			  group by dept, ent
			), keys as (
			  select dept, ent from plans union select dept, ent from actuals union select dept, ent from costs
			)
			select k.dept, coalesce(d.name,''), k.ent, coalesce(le.code,''),
			  coalesce(p.planned,0), coalesce(p.planned_cost_cents,0),
			  coalesce(a.actual,0), coalesce(c.gross,0)
			from keys k
			left join plans p on p.dept=k.dept and p.ent=k.ent
			left join actuals a on a.dept=k.dept and a.ent=k.ent
			left join costs c on c.dept=k.dept and c.ent=k.ent
			left join departments d on d.id=nullif(k.dept,'')::uuid
			left join legal_entities le on le.id=nullif(k.ent,'')::uuid
			order by k.dept, k.ent`, httpx.TenantID(ctx), periodMonth)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var r HeadcountRow
			if err := rows.Scan(&r.DepartmentID, &r.Department, &r.EntityID, &r.Entity,
				&r.Planned, &r.PlannedCostCents, &r.Actual, &r.ActualCostCents); err != nil {
				return err
			}
			r.Variance = r.Planned - r.Actual
			r.CostVarianceCents = r.PlannedCostCents - r.ActualCostCents
			out = append(out, r)
		}
		return rows.Err()
	})
	return out, err
}

type OrgNode struct {
	DepartmentID string         `json:"department_id"`
	Name         string         `json:"name"`
	Code         string         `json:"code"`
	ParentID     string         `json:"parent_id,omitempty"`
	ManagerID    string         `json:"manager_employee_id,omitempty"`
	ManagerName  string         `json:"manager_name,omitempty"`
	CostCenterID string         `json:"cost_center_id,omitempty"`
	EntityID     string         `json:"entity_id,omitempty"`
	Headcount    int            `json:"headcount"`
	Positions    []PositionView `json:"positions"`
	Children     []OrgNode      `json:"children"`
}

// OrgChart builds the department tree with managers, headcounts and slots.
// asOf empty counts current departments. A date counts the assignment
// effective on that date, so a future-dated move does not change the past.
func (s *Service) OrgChart(ctx context.Context, asOf string) ([]OrgNode, error) {
	type dept struct {
		id, name, code, parent, manager, managerName, cc, ent string
		count                                                 int
	}
	var depts []dept
	var positions []PositionView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select d.id, d.name, coalesce(d.code,''), coalesce((select h.old_parent_id::text from department_parent_history h where h.tenant_id=d.tenant_id and h.department_id=d.id and h.effective_from > nullif($2,'')::date order by h.effective_from asc limit 1), d.parent_id::text,''),
			  coalesce(d.manager_employee_id::text,''),
			  coalesce(nullif(m.first_name,'')||' '||nullif(m.last_name,''),''),
			  coalesce(d.cost_center_id::text,''), coalesce(d.entity_id::text,''),
			  (select count(*)::int from employees e where e.tenant_id=$1 and e.status in ('active','on_leave')
			    and case when nullif($2,'')::date is null then e.department_id
			      else coalesce((select a.department_id from employee_assignments a
			        where a.tenant_id=e.tenant_id and a.employee_id=e.id and a.effective_from <= nullif($2,'')::date
			          and (a.effective_to is null or a.effective_to >= nullif($2,'')::date)
			        order by a.effective_from desc limit 1), e.department_id) end = d.id)
			from departments d
			left join employees m on m.id=d.manager_employee_id
			where d.tenant_id=$1 order by d.name`, httpx.TenantID(ctx), asOf)
		if err != nil {
			return err
		}
		for rows.Next() {
			var d dept
			if err := rows.Scan(&d.id, &d.name, &d.code, &d.parent, &d.manager, &d.managerName, &d.cc, &d.ent, &d.count); err != nil {
				rows.Close()
				return err
			}
			depts = append(depts, d)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return err
		}
		rows.Close()
		prows, err := tx.Query(ctx, `
			select id, code, title, coalesce(department_id::text,''), coalesce(entity_id::text,''),
			  job_level, fte::text, coalesce(employee_id::text,''), active, employee_id is not null
			from positions where tenant_id=$1 order by code`, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		defer prows.Close()
		for prows.Next() {
			var v PositionView
			if err := prows.Scan(&v.ID, &v.Code, &v.Title, &v.DepartmentID, &v.EntityID,
				&v.JobLevel, &v.FTE, &v.EmployeeID, &v.Active, &v.Filled); err != nil {
				return err
			}
			positions = append(positions, v)
		}
		return prows.Err()
	})
	if err != nil {
		return nil, err
	}
	byParent := map[string][]OrgNode{}
	byID := map[string]*OrgNode{}
	nodes := map[string]OrgNode{}
	for _, d := range depts {
		n := OrgNode{DepartmentID: d.id, Name: d.name, Code: d.code, ParentID: d.parent,
			ManagerID: d.manager, ManagerName: strings.TrimSpace(d.managerName),
			CostCenterID: d.cc, EntityID: d.ent, Headcount: d.count, Positions: []PositionView{}}
		nodes[d.id] = n
	}
	for _, p := range positions {
		if p.DepartmentID == "" {
			continue
		}
		n := nodes[p.DepartmentID]
		n.Positions = append(n.Positions, p)
		nodes[p.DepartmentID] = n
	}
	for id, n := range nodes {
		byID[id] = &n
		_ = byID
		byParent[n.ParentID] = append(byParent[n.ParentID], n)
	}
	var build func(parent string, seen map[string]bool) []OrgNode
	build = func(parent string, seen map[string]bool) []OrgNode {
		kids := byParent[parent]
		out := []OrgNode{}
		for _, k := range kids {
			if seen[k.DepartmentID] {
				continue
			}
			seen[k.DepartmentID] = true
			k.Children = build(k.DepartmentID, seen)
			for _, ch := range k.Children {
				k.Headcount += ch.Headcount
			}
			out = append(out, k)
		}
		return out
	}
	roots := build("", map[string]bool{})
	// Orphans whose parent is missing still appear at top level.
	seen := map[string]bool{}
	var mark func(ns []OrgNode)
	mark = func(ns []OrgNode) {
		for _, n := range ns {
			seen[n.DepartmentID] = true
			mark(n.Children)
		}
	}
	mark(roots)
	for _, d := range depts {
		if !seen[d.id] {
			if n, ok := nodes[d.id]; ok {
				n.Children = []OrgNode{}
				roots = append(roots, n)
			}
		}
	}
	return roots, nil
}

type DeptCostRow struct {
	DepartmentID  string `json:"department_id"`
	Department    string `json:"department"`
	EntityID      string `json:"entity_id"`
	CostCenterID  string `json:"cost_center_id"`
	CostCenter    string `json:"cost_center"`
	GrossCents    int64  `json:"gross_cents"`
	EmployerCents int64  `json:"employer_cost_cents"`
	NetCents      int64  `json:"net_cents"`
	Lines         int    `json:"lines"`
}

// DeptCost sums posted payroll lines by the assignment snapshot taken at
// calculation time, so a mid-year department move splits YTD correctly.
func (s *Service) DeptCost(ctx context.Context, from, to string) ([]DeptCostRow, error) {
	out := []DeptCostRow{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select coalesce(prl.department_id::text, coalesce(e.department_id::text,'')),
			  coalesce(d.name,''), coalesce(prl.entity_id::text, coalesce(e.legal_entity_id::text,'')),
			  coalesce(prl.cost_center_id::text, coalesce(e.cost_center_id::text,'')),
			  coalesce(cc.code,''),
			  sum(prl.gross_cents), sum(prl.employer_cost_cents), sum(prl.net_cents), count(*)::int
			from pay_run_lines prl
			join employees e on e.id=prl.employee_id
			join pay_runs pr on pr.id=prl.pay_run_id and pr.tenant_id=prl.tenant_id
			left join departments d on d.id=coalesce(prl.department_id, e.department_id)
			left join cost_centers cc on cc.id=coalesce(prl.cost_center_id, e.cost_center_id)
			where prl.tenant_id=$1 and pr.status='posted'
			  and pr.period_start >= nullif($2,'')::date and pr.period_start <= nullif($3,'')::date
			group by 1,2,3,4,5 order by 2,5`, httpx.TenantID(ctx), from, to)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var r DeptCostRow
			if err := rows.Scan(&r.DepartmentID, &r.Department, &r.EntityID, &r.CostCenterID, &r.CostCenter,
				&r.GrossCents, &r.EmployerCents, &r.NetCents, &r.Lines); err != nil {
				return err
			}
			out = append(out, r)
		}
		return rows.Err()
	})
	return out, err
}

type SecondmentInput struct {
	EmployeeID            string  `json:"employee_id"`
	HostEntityID          string  `json:"host_entity_id"`
	HomeEntityID          string  `json:"home_entity_id"`
	StartDate             string  `json:"start_date"`
	ReturnDate            string  `json:"return_date"`
	CostAllocationPercent float64 `json:"cost_allocation_percent"`
}

func (s *Service) CreateSecondment(ctx context.Context, in SecondmentInput) (string, error) {
	if in.EmployeeID == "" || in.HostEntityID == "" || in.StartDate == "" {
		return "", httpx.BadRequest("employee_id, host_entity_id and start_date required")
	}
	tid := httpx.TenantID(ctx)
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var home string
		_ = tx.QueryRow(ctx, `select coalesce(legal_entity_id::text,'') from employees where id=$1 and tenant_id=$2`, in.EmployeeID, tid).Scan(&home)
		if in.HomeEntityID != "" {
			home = in.HomeEntityID
		}
		pct := in.CostAllocationPercent
		if pct <= 0 {
			pct = 100
		}
		qerr := tx.QueryRow(ctx, `insert into secondments (tenant_id, employee_id, host_entity_id, home_entity_id, start_date, return_date, cost_allocation_percent)
			values ($1,$2,$3::uuid,nullif($4,'')::uuid,$5::date,nullif($6,'')::date,$7) returning id`,
			tid, in.EmployeeID, in.HostEntityID, home, in.StartDate, in.ReturnDate, pct).Scan(&id)
		if qerr != nil {
			return qerr
		}
		return audit.Write(ctx, tx, tid, "employee.secondment", "employee", in.EmployeeID, nil,
			map[string]any{"host_entity_id": in.HostEntityID, "start_date": in.StartDate})
	})
	return id, err
}
