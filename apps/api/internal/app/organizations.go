package app

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"flow/api/internal/audit"
	"flow/api/internal/auth"
	"flow/api/internal/httpx"
	"flow/api/internal/refdata"
)

// CustomField is an organization-defined label/value pair.
type CustomField struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// OrgView is the public shape of an organization.
type OrgView struct {
	ID                 string        `json:"id"`
	Name               string        `json:"name"`
	Slug               string        `json:"slug"`
	OrgType            string        `json:"org_type"`
	Country            string        `json:"country"`
	Currency           string        `json:"currency"`
	Timezone           string        `json:"timezone"`
	Location           string        `json:"location"`
	LegalName          string        `json:"legal_name"`
	RegistrationNumber string        `json:"registration_number"`
	TaxID              string        `json:"tax_id"`
	Address            string        `json:"address"`
	CustomFields       []CustomField `json:"custom_fields"`
	CreatedAt          string        `json:"created_at,omitempty"`
}

// OrgCreateInput creates a new organization for an existing account.
type OrgCreateInput struct {
	Name               string        `json:"name"`
	OrgType            string        `json:"org_type"`
	Country            string        `json:"country"`
	Currency           string        `json:"currency"`
	Timezone           string        `json:"timezone"`
	Location           string        `json:"location"`
	LegalName          string        `json:"legal_name"`
	RegistrationNumber string        `json:"registration_number"`
	TaxID              string        `json:"tax_id"`
	Address            string        `json:"address"`
	CustomFields       []CustomField `json:"custom_fields"`
}

// OrgUpdateInput changes an organization profile. Nil fields stay as they are.
type OrgUpdateInput struct {
	Name               *string        `json:"name"`
	OrgType            *string        `json:"org_type"`
	Country            *string        `json:"country"`
	Currency           *string        `json:"currency"`
	Timezone           *string        `json:"timezone"`
	Location           *string        `json:"location"`
	LegalName          *string        `json:"legal_name"`
	RegistrationNumber *string        `json:"registration_number"`
	TaxID              *string        `json:"tax_id"`
	Address            *string        `json:"address"`
	CustomFields       *[]CustomField `json:"custom_fields"`
}

func cleanCustomFields(in []CustomField) ([]CustomField, error) {
	if len(in) > 50 {
		return nil, httpx.BadRequest("too many custom fields (max 50)")
	}
	out := make([]CustomField, 0, len(in))
	for _, f := range in {
		label := strings.TrimSpace(f.Label)
		value := strings.TrimSpace(f.Value)
		if label == "" && value == "" {
			continue
		}
		if label == "" {
			return nil, httpx.BadRequest("each custom field needs a label")
		}
		if len(label) > 80 || len(value) > 500 {
			return nil, httpx.BadRequest("a custom field is too long")
		}
		out = append(out, CustomField{Label: label, Value: value})
	}
	return out, nil
}

func cleanOrgType(v string) (string, error) {
	v = strings.TrimSpace(v)
	if len(v) > 80 {
		return "", httpx.BadRequest("organization type is too long")
	}
	return v, nil
}

func cleanTimezone(v string) (string, error) {
	v = refdata.NormalizeTimezone(v)
	if v == "" {
		return "UTC", nil
	}
	if len(v) > 64 {
		return "", httpx.BadRequest("time zone is too long")
	}
	if !refdata.ValidTimezone(v) {
		return "", httpx.BadRequest("time zone must be a real IANA time zone, for example UTC or Africa/Banjul")
	}
	return v, nil
}

// tenantHasFinancialActivity reports whether money records already exist.
// The base currency is locked after that point, like QuickBooks and Xero.
func tenantHasFinancialActivity(ctx context.Context, tx pgx.Tx, tenantID string) (bool, error) {
	var used bool
	err := tx.QueryRow(ctx, `
		select exists(select 1 from invoices where tenant_id=$1)
		    or exists(select 1 from bills where tenant_id=$1)
		    or exists(select 1 from journals where tenant_id=$1)
		    or exists(select 1 from pay_runs where tenant_id=$1)
		    or exists(select 1 from payments where tenant_id=$1)`, tenantID).Scan(&used)
	return used, err
}

func scanOrg(row interface{ Scan(...any) error }) (OrgView, error) {
	var o OrgView
	var raw []byte
	var created string
	err := row.Scan(&o.ID, &o.Name, &o.Slug, &o.OrgType, &o.Country, &o.Currency, &o.Timezone,
		&o.Location, &o.LegalName, &o.RegistrationNumber, &o.TaxID, &o.Address, &raw, &created)
	if err != nil {
		return OrgView{}, err
	}
	o.CreatedAt = created
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &o.CustomFields)
	}
	if o.CustomFields == nil {
		o.CustomFields = []CustomField{}
	}
	return o, nil
}

const orgCols = `id::text, name, slug, org_type, country, currency, timezone, location, legal_name,
	registration_number, tax_id, address, custom_fields, created_at::text`

// GetOrganization returns the active organization profile.
func (s *Service) GetOrganization(ctx context.Context) (OrgView, error) {
	if err := httpx.RequirePermission(ctx, "org.read"); err != nil {
		return OrgView{}, err
	}
	var out OrgView
	err := s.Store.WithTenant(ctx, httpx.TenantID(ctx), httpx.UserID(ctx), func(tx pgx.Tx) error {
		row := tx.QueryRow(ctx, `select `+orgCols+` from tenants where id=$1`, httpx.TenantID(ctx))
		o, err := scanOrg(row)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return httpx.NotFound("organization not found")
			}
			return err
		}
		out = o
		return nil
	})
	return out, err
}

// UpdateOrganization changes profile fields and custom information.
func (s *Service) UpdateOrganization(ctx context.Context, in OrgUpdateInput) (OrgView, error) {
	if err := httpx.RequirePermission(ctx, "org.update"); err != nil {
		return OrgView{}, err
	}
	tid := httpx.TenantID(ctx)
	uid := httpx.UserID(ctx)
	err := s.Store.WithTenant(ctx, tid, uid, func(tx pgx.Tx) error {
		before, err := scanOrg(tx.QueryRow(ctx, `select `+orgCols+` from tenants where id=$1 for update`, tid))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return httpx.NotFound("organization not found")
			}
			return err
		}
		next := before
		if in.Name != nil {
			name := strings.TrimSpace(*in.Name)
			if name == "" {
				return httpx.BadRequest("organization name required")
			}
			if len(name) > 160 {
				return httpx.BadRequest("organization name is too long")
			}
			next.Name = name
		}
		if in.OrgType != nil {
			v, err := cleanOrgType(*in.OrgType)
			if err != nil {
				return err
			}
			next.OrgType = v
		}
		currencyChanged := false
		if in.Country != nil {
			v, err := refdata.CheckCountry(*in.Country, false)
			if err != nil {
				return httpx.BadRequest(err.Error())
			}
			next.Country = v
		}
		if in.Currency != nil {
			v, err := refdata.CheckCurrency(*in.Currency, false)
			if err != nil {
				return httpx.BadRequest(err.Error())
			}
			currencyChanged = v != refdata.NormalizeCurrency(before.Currency)
			next.Currency = v
		}
		if in.Timezone != nil {
			v, err := refdata.CheckTimezone(*in.Timezone, false)
			if err != nil {
				return httpx.BadRequest(err.Error())
			}
			next.Timezone = v
		}
		str := func(dst *string, src *string, max int, label string) error {
			if src == nil {
				return nil
			}
			v := strings.TrimSpace(*src)
			if len(v) > max {
				return httpx.BadRequest(label + " is too long")
			}
			*dst = v
			return nil
		}
		if err := str(&next.Location, in.Location, 200, "location"); err != nil {
			return err
		}
		if err := str(&next.LegalName, in.LegalName, 200, "legal name"); err != nil {
			return err
		}
		if err := str(&next.RegistrationNumber, in.RegistrationNumber, 80, "registration number"); err != nil {
			return err
		}
		if err := str(&next.TaxID, in.TaxID, 80, "tax ID"); err != nil {
			return err
		}
		if err := str(&next.Address, in.Address, 400, "address"); err != nil {
			return err
		}
		if in.CustomFields != nil {
			fields, err := cleanCustomFields(*in.CustomFields)
			if err != nil {
				return err
			}
			next.CustomFields = fields
		}
		if next.Country == "" {
			next.Country = "US"
		}
		if next.Currency == "" {
			next.Currency = "USD"
		}
		if next.Timezone == "" {
			next.Timezone = "UTC"
		}
		if currencyChanged {
			used, err := tenantHasFinancialActivity(ctx, tx, tid)
			if err != nil {
				return err
			}
			if used {
				return httpx.Conflict("base currency cannot be changed after money records exist. Create a new organization or contact support.")
			}
		}
		raw, _ := json.Marshal(next.CustomFields)
		if _, err := tx.Exec(ctx, `
			update tenants set name=$2, org_type=$3, country=$4, currency=$5, timezone=$6,
			  location=$7, legal_name=$8, registration_number=$9, tax_id=$10, address=$11,
			  custom_fields=$12::jsonb
			where id=$1`,
			tid, next.Name, next.OrgType, next.Country, next.Currency, next.Timezone,
			next.Location, next.LegalName, next.RegistrationNumber, next.TaxID, next.Address, string(raw)); err != nil {
			return err
		}
		// Keep the main legal entity in step with the organization profile.
		// A value changed by hand on the entity itself stays untouched.
		if _, err := tx.Exec(ctx, `
			update legal_entities set
			  country = case when country='' or upper(country)=upper($5) then $2 else country end,
			  currency = case when currency='' or upper(currency)=upper($6) then $3 else currency end,
			  timezone = case when timezone='' or timezone=$7 then $4 else timezone end
			where tenant_id=$1 and code='MAIN'`,
			tid, next.Country, next.Currency, next.Timezone,
			before.Country, before.Currency, before.Timezone); err != nil {
			return err
		}
		return audit.Write(ctx, tx, tid, "organization.update", "organization", tid,
			map[string]any{"name": before.Name, "org_type": before.OrgType},
			map[string]any{"name": next.Name, "org_type": next.OrgType})
	})
	if err != nil {
		return OrgView{}, err
	}
	return s.GetOrganization(ctx)
}

// splitOwnerName splits a full name into first and last.
func splitOwnerName(full string) (string, string) {
	parts := strings.Fields(strings.TrimSpace(full))
	if len(parts) == 0 {
		return "", ""
	}
	if len(parts) == 1 {
		return parts[0], ""
	}
	return parts[0], strings.Join(parts[1:], " ")
}

// CreateOrganization adds a new independent organization owned by the
// signed-in account. It never creates a second user account.
func (s *Service) CreateOrganization(ctx context.Context, in OrgCreateInput) (OrgView, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return OrgView{}, httpx.BadRequest("organization name required")
	}
	if len(name) > 160 {
		return OrgView{}, httpx.BadRequest("organization name is too long")
	}
	orgType, err := cleanOrgType(in.OrgType)
	if err != nil {
		return OrgView{}, err
	}
	timezone, err := cleanTimezone(in.Timezone)
	if err != nil {
		return OrgView{}, err
	}
	country, err := refdata.CheckCountry(in.Country, true)
	if err != nil {
		return OrgView{}, httpx.BadRequest(err.Error())
	}
	currency, err := refdata.CheckCurrency(in.Currency, true)
	if err != nil {
		return OrgView{}, httpx.BadRequest(err.Error())
	}
	if country == "" && currency == "" {
		country, currency = "US", "USD"
	} else if country == "" {
		return OrgView{}, httpx.BadRequest("country is required when a currency is set")
	} else if currency == "" {
		currency = refdata.DefaultCurrency(country)
		if currency == "" {
			return OrgView{}, httpx.BadRequest("currency is required for that country")
		}
	}
	legalName := strings.TrimSpace(in.LegalName)
	if legalName == "" {
		legalName = name
	}
	location := strings.TrimSpace(in.Location)
	address := strings.TrimSpace(in.Address)
	regNo := strings.TrimSpace(in.RegistrationNumber)
	taxID := strings.TrimSpace(in.TaxID)
	if len(legalName) > 200 || len(location) > 200 || len(address) > 400 || len(regNo) > 80 || len(taxID) > 80 {
		return OrgView{}, httpx.BadRequest("one of the organization fields is too long")
	}
	fields, err := cleanCustomFields(in.CustomFields)
	if err != nil {
		return OrgView{}, err
	}
	rawFields, _ := json.Marshal(fields)
	uid := httpx.UserID(ctx)
	if uid == "" {
		return OrgView{}, httpx.Unauthorized("sign in required")
	}
	hash := httpx.SessionHash(ctx)
	var out OrgView
	err = s.Store.WithUser(ctx, uid, func(tx pgx.Tx) error {
		slug := auth.Slugify(name)
		var tenantID string
		for attempt := 0; ; attempt++ {
			trySlug := slug
			if attempt > 0 {
				trySlug = slug + "-" + randomSuffix()
			}
			if _, err := tx.Exec(ctx, "savepoint org_tenant"); err != nil {
				return err
			}
			qerr := tx.QueryRow(ctx, `
				insert into tenants (name, slug, country, currency, org_type, timezone, location, legal_name,
				  registration_number, tax_id, address, custom_fields, created_by)
				values ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12::jsonb,$13)
				returning id`,
				name, trySlug, country, currency, orgType, timezone, location, legalName,
				regNo, taxID, address, string(rawFields), uid).Scan(&tenantID)
			if qerr == nil {
				if _, err := tx.Exec(ctx, "release savepoint org_tenant"); err != nil {
					return err
				}
				break
			}
			var pgErr *pgconn.PgError
			if !errors.As(qerr, &pgErr) || pgErr.Code != "23505" || attempt >= 5 {
				return qerr
			}
			if _, err := tx.Exec(ctx, "rollback to savepoint org_tenant"); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, "release savepoint org_tenant"); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, "select set_config('app.tenant_id', $1, true), set_config('app.user_id', $2, true)", tenantID, uid); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `insert into memberships (tenant_id, user_id, role) values ($1,$2,'owner')`, tenantID, uid); err != nil {
			return err
		}
		if err := seedOrganizationTx(ctx, tx, tenantID, name, country, currency, timezone); err != nil {
			return err
		}
		// Make the company owner a staff member too, so Today/Time/Leave/Pay
		// tabs work without a separate linking step.
		var ownerName, ownerEmail string
		_ = tx.QueryRow(ctx, `select coalesce(name,''), coalesce(email,'') from users where id=$1`, uid).Scan(&ownerName, &ownerEmail)
		first, last := splitOwnerName(ownerName)
		if first == "" {
			first = "Owner"
		}
		var leID string
		_ = tx.QueryRow(ctx, `select id::text from legal_entities where tenant_id=$1 and code='MAIN' limit 1`, tenantID).Scan(&leID)
		var empID string
		if qerr := tx.QueryRow(ctx, `
			insert into employees (tenant_id, first_name, last_name, email, status, start_date, legal_entity_id, custom_fields)
			values ($1,$2,$3,nullif($4,''),'active',current_date,nullif($5,'')::uuid,'{}'::jsonb)
			returning id`, tenantID, first, last, ownerEmail, leID).Scan(&empID); qerr == nil && empID != "" {
			_, _ = tx.Exec(ctx, `update memberships set employee_id=$1::uuid where tenant_id=$2 and user_id=$3`, empID, tenantID, uid)
		}
		if hash != "" {
			if err := setSessionFamilyTenant(ctx, tx, uid, hash, tenantID); err != nil {
				return err
			}
		}
		if err := audit.Write(ctx, tx, tenantID, "organization.create", "organization", tenantID, nil,
			map[string]any{"name": name, "org_type": orgType}); err != nil {
			return err
		}
		row := tx.QueryRow(ctx, `select `+orgCols+` from tenants where id=$1`, tenantID)
		o, err := scanOrg(row)
		if err != nil {
			return err
		}
		out = o
		return nil
	})
	if err != nil {
		return OrgView{}, err
	}
	if s.Sessions != nil && hash != "" {
		s.Sessions.Forget(ctx, hash)
	}
	return out, nil
}

// setSessionFamilyTenant switches every live token in the caller's session
// family to the chosen organization.
func setSessionFamilyTenant(ctx context.Context, tx pgx.Tx, userID, tokenHash, tenantID string) error {
	var familyID string
	err := tx.QueryRow(ctx, `select coalesce(family_id::text,'') from sessions where token_hash=$1 and user_id=$2`, tokenHash, userID).Scan(&familyID)
	if err != nil {
		return err
	}
	if familyID != "" {
		_, err = tx.Exec(ctx, `update sessions set tenant_id=$3::uuid where user_id=$1 and family_id=$2::uuid and revoked_at is null`, userID, familyID, tenantID)
		return err
	}
	_, err = tx.Exec(ctx, `update sessions set tenant_id=$3::uuid where token_hash=$2 and user_id=$1`, userID, tokenHash, tenantID)
	return err
}

// SwitchOrg changes the active organization for this session family after
// checking that the caller has an active membership there.
func (s *Service) SwitchOrg(ctx context.Context, tenantID string) (OrgView, string, error) {
	tenantID = strings.TrimSpace(tenantID)
	if tenantID == "" {
		return OrgView{}, "", httpx.BadRequest("organization id required")
	}
	uid := httpx.UserID(ctx)
	hash := httpx.SessionHash(ctx)
	if uid == "" || hash == "" {
		return OrgView{}, "", httpx.Unauthorized("sign in required")
	}
	var out OrgView
	var role string
	err := s.Store.WithUser(ctx, uid, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `select role from memberships where user_id=$1 and tenant_id=$2 and status='active'`, uid, tenantID).Scan(&role); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return httpx.Forbidden("you are not a member of that organization")
			}
			return err
		}
		if err := setSessionFamilyTenant(ctx, tx, uid, hash, tenantID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "select set_config('app.tenant_id', $1, true), set_config('app.user_id', $2, true)", tenantID, uid); err != nil {
			return err
		}
		o, err := scanOrg(tx.QueryRow(ctx, `select `+orgCols+` from tenants where id=$1`, tenantID))
		if err != nil {
			return err
		}
		out = o
		return audit.Write(ctx, tx, tenantID, "organization.switch", "organization", tenantID, nil, map[string]any{"role": role})
	})
	if err != nil {
		return OrgView{}, "", err
	}
	// The cached session still names the old organization. Drop it so the
	// next request uses the new one on every replica.
	if s.Sessions != nil {
		s.Sessions.Forget(ctx, hash)
	}
	return out, role, nil
}

// Me returns identity, active organization, role, and effective permissions.
func (s *Service) Me(ctx context.Context) (map[string]any, error) {
	uid := httpx.UserID(ctx)
	tid := httpx.TenantID(ctx)
	res := map[string]any{
		"user_id":     uid,
		"tenant_id":   tid,
		"role":        httpx.Role(ctx),
		"role_rank":   httpx.RoleRank(ctx),
		"actor":       httpx.ActorType(ctx),
		"permissions": httpx.Permissions(ctx),
	}
	var email, name string
	_ = s.Store.WithUser(ctx, uid, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select coalesce(email,''), coalesce(name,'') from users where id=$1`, uid).Scan(&email, &name)
	})
	res["email"] = email
	res["name"] = name
	if tid != "" {
		if org, err := s.GetOrganization(ctx); err == nil {
			res["organization"] = org
		}
	}
	return res, nil
}

// Team and location are optional organization groupings.
type TeamInput struct {
	Name         string `json:"name"`
	Code         string `json:"code"`
	DepartmentID string `json:"department_id"`
	Description  string `json:"description"`
}

type TeamView struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Code         string `json:"code"`
	DepartmentID string `json:"department_id,omitempty"`
	Description  string `json:"description"`
}

type LocationInput struct {
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Country  string `json:"country"`
	City     string `json:"city"`
	Address  string `json:"address"`
	Timezone string `json:"timezone"`
}

type LocationView struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Country  string `json:"country"`
	City     string `json:"city"`
	Address  string `json:"address"`
	Timezone string `json:"timezone"`
}

func (s *Service) ListTeams(ctx context.Context) ([]TeamView, error) {
	if err := httpx.RequirePermission(ctx, "org.read"); err != nil {
		return nil, err
	}
	out := []TeamView{}
	err := s.Store.WithTenant(ctx, httpx.TenantID(ctx), httpx.UserID(ctx), func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `select id::text, name, code, coalesce(department_id::text,''), description from org_teams where tenant_id=$1 and active order by name`, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var t TeamView
			if err := rows.Scan(&t.ID, &t.Name, &t.Code, &t.DepartmentID, &t.Description); err != nil {
				return err
			}
			out = append(out, t)
		}
		return rows.Err()
	})
	return out, err
}

func (s *Service) CreateTeam(ctx context.Context, in TeamInput) (TeamView, error) {
	if err := httpx.RequirePermission(ctx, "org.update"); err != nil {
		return TeamView{}, err
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return TeamView{}, httpx.BadRequest("team name required")
	}
	if len(name) > 120 || len(in.Description) > 400 || len(in.Code) > 40 {
		return TeamView{}, httpx.BadRequest("team field is too long")
	}
	var out TeamView
	err := s.Store.WithTenant(ctx, httpx.TenantID(ctx), httpx.UserID(ctx), func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into org_teams (tenant_id, name, code, department_id, description)
			values ($1,$2,$3,nullif($4,'')::uuid,$5)
			returning id::text, name, code, coalesce(department_id::text,''), description`,
			httpx.TenantID(ctx), name, strings.TrimSpace(in.Code), in.DepartmentID, strings.TrimSpace(in.Description)).
			Scan(&out.ID, &out.Name, &out.Code, &out.DepartmentID, &out.Description)
		if qerr != nil {
			var pgErr *pgconn.PgError
			if errors.As(qerr, &pgErr) && pgErr.Code == "23505" {
				return httpx.Conflict("a team with that name already exists")
			}
			return qerr
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "team.create", "team", out.ID, nil, map[string]any{"name": name})
	})
	return out, err
}

func (s *Service) DeleteTeam(ctx context.Context, id string) error {
	if err := httpx.RequirePermission(ctx, "org.update"); err != nil {
		return err
	}
	return s.Store.WithTenant(ctx, httpx.TenantID(ctx), httpx.UserID(ctx), func(tx pgx.Tx) error {
		var name string
		qerr := tx.QueryRow(ctx, `delete from org_teams where id=$1 and tenant_id=$2 returning name`, id, httpx.TenantID(ctx)).Scan(&name)
		if qerr != nil {
			if errors.Is(qerr, pgx.ErrNoRows) {
				return httpx.NotFound("team not found")
			}
			return qerr
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "team.delete", "team", id, map[string]any{"name": name}, nil)
	})
}

func (s *Service) ListLocations(ctx context.Context) ([]LocationView, error) {
	if err := httpx.RequirePermission(ctx, "org.read"); err != nil {
		return nil, err
	}
	out := []LocationView{}
	err := s.Store.WithTenant(ctx, httpx.TenantID(ctx), httpx.UserID(ctx), func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `select id::text, name, kind, country, city, address, timezone from org_locations where tenant_id=$1 and active order by name`, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var l LocationView
			if err := rows.Scan(&l.ID, &l.Name, &l.Kind, &l.Country, &l.City, &l.Address, &l.Timezone); err != nil {
				return err
			}
			out = append(out, l)
		}
		return rows.Err()
	})
	return out, err
}

func (s *Service) CreateLocation(ctx context.Context, in LocationInput) (LocationView, error) {
	if err := httpx.RequirePermission(ctx, "org.update"); err != nil {
		return LocationView{}, err
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return LocationView{}, httpx.BadRequest("location name required")
	}
	kind := strings.TrimSpace(in.Kind)
	if kind == "" {
		kind = "office"
	}
	if len(name) > 120 || len(kind) > 40 || len(in.City) > 120 || len(in.Address) > 300 || len(in.Timezone) > 64 {
		return LocationView{}, httpx.BadRequest("location field is too long")
	}
	country, err := refdata.CheckCountry(in.Country, true)
	if err != nil {
		return LocationView{}, httpx.BadRequest(err.Error())
	}
	timezone, err := refdata.CheckTimezone(in.Timezone, true)
	if err != nil {
		return LocationView{}, httpx.BadRequest(err.Error())
	}
	var out LocationView
	err = s.Store.WithTenant(ctx, httpx.TenantID(ctx), httpx.UserID(ctx), func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into org_locations (tenant_id, name, kind, country, city, address, timezone)
			values ($1,$2,$3,$4,$5,$6,$7)
			returning id::text, name, kind, country, city, address, timezone`,
			httpx.TenantID(ctx), name, kind, country, strings.TrimSpace(in.City), strings.TrimSpace(in.Address), timezone).
			Scan(&out.ID, &out.Name, &out.Kind, &out.Country, &out.City, &out.Address, &out.Timezone)
		if qerr != nil {
			var pgErr *pgconn.PgError
			if errors.As(qerr, &pgErr) && pgErr.Code == "23505" {
				return httpx.Conflict("a location with that name already exists")
			}
			return qerr
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "location.create", "location", out.ID, nil, map[string]any{"name": name})
	})
	return out, err
}

func (s *Service) DeleteLocation(ctx context.Context, id string) error {
	if err := httpx.RequirePermission(ctx, "org.update"); err != nil {
		return err
	}
	return s.Store.WithTenant(ctx, httpx.TenantID(ctx), httpx.UserID(ctx), func(tx pgx.Tx) error {
		var name string
		qerr := tx.QueryRow(ctx, `delete from org_locations where id=$1 and tenant_id=$2 returning name`, id, httpx.TenantID(ctx)).Scan(&name)
		if qerr != nil {
			if errors.Is(qerr, pgx.ErrNoRows) {
				return httpx.NotFound("location not found")
			}
			return qerr
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "location.delete", "location", id, map[string]any{"name": name}, nil)
	})
}

// Structure returns the optional and required organization structures.
func (s *Service) Structure(ctx context.Context) (map[string]any, error) {
	if err := httpx.RequirePermission(ctx, "org.read"); err != nil {
		return nil, err
	}
	teams, err := s.ListTeams(ctx)
	if err != nil {
		return nil, err
	}
	locations, err := s.ListLocations(ctx)
	if err != nil {
		return nil, err
	}
	out := map[string]any{"teams": teams, "locations": locations}
	err = s.Store.WithTenant(ctx, httpx.TenantID(ctx), httpx.UserID(ctx), func(tx pgx.Tx) error {
		// departments
		depts := []map[string]any{}
		r, err := tx.Query(ctx, `select id::text, name, coalesce(code,''), coalesce(parent_id::text,'') from departments where tenant_id=$1 order by name`, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		for r.Next() {
			var id, name, code, parent string
			if err := r.Scan(&id, &name, &code, &parent); err != nil {
				r.Close()
				return err
			}
			depts = append(depts, map[string]any{"id": id, "name": name, "code": code, "parent_id": parent})
		}
		r.Close()
		out["departments"] = depts
		// entities
		ents := []map[string]any{}
		r, err = tx.Query(ctx, `select id::text, code, name, country, currency, fiscal_year_start_month, timezone, active from legal_entities where tenant_id=$1 order by code`, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		for r.Next() {
			var id, code, name, country, currency, tz string
			var fym int
			var active bool
			if err := r.Scan(&id, &code, &name, &country, &currency, &fym, &tz, &active); err != nil {
				r.Close()
				return err
			}
			ents = append(ents, map[string]any{"id": id, "code": code, "name": name, "country": country, "currency": currency,
				"fiscal_year_start_month": fym, "timezone": tz, "active": active})
		}
		r.Close()
		out["entities"] = ents
		// cost centres
		ccs := []map[string]any{}
		r, err = tx.Query(ctx, `select id::text, code, name, active from cost_centers where tenant_id=$1 order by code`, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		for r.Next() {
			var id, code, name string
			var active bool
			if err := r.Scan(&id, &code, &name, &active); err != nil {
				r.Close()
				return err
			}
			ccs = append(ccs, map[string]any{"id": id, "code": code, "name": name, "active": active})
		}
		r.Close()
		out["cost_centers"] = ccs
		// projects
		projs := []map[string]any{}
		r, err = tx.Query(ctx, `select id::text, code, name, active from projects where tenant_id=$1 order by code`, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		for r.Next() {
			var id, code, name string
			var active bool
			if err := r.Scan(&id, &code, &name, &active); err != nil {
				r.Close()
				return err
			}
			projs = append(projs, map[string]any{"id": id, "code": code, "name": name, "active": active})
		}
		r.Close()
		out["projects"] = projs
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// requireAny permits access when the caller has at least one of the keys.
func requireAny(ctx context.Context, keys ...string) error {
	for _, k := range keys {
		if httpx.HasPermission(ctx, k) {
			return nil
		}
	}
	return httpx.Forbidden("you do not have permission to do that")
}

var _ = http.MethodGet
