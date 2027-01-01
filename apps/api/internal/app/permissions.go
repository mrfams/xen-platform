package app

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/httpx"
	"flow/api/internal/sessioncache"
)

// PermissionDef is one granular action an organization can grant.
type PermissionDef struct {
	Key         string `json:"key"`
	Group       string `json:"group"`
	Label       string `json:"label"`
	Description string `json:"description"`
}

// PermissionCatalog is the full list of permissions. Roles are bundles of
// these keys; a member can also get an allow or deny override for one key.
var PermissionCatalog = []PermissionDef{
	{"org.read", "Organization", "View organization", "See the organization profile, structure, and legal entities."},
	{"org.update", "Organization", "Edit organization", "Change the organization profile, structure, legal entities, and settings."},
	{"org.delete", "Organization", "Delete organization", "Close the organization. Only an owner can do this."},
	{"members.read", "People and access", "View members", "See members, invitations, and roles."},
	{"members.invite", "People and access", "Invite people", "Create, resend, and cancel invitations and invitation links."},
	{"members.manage", "People and access", "Manage members", "Change roles, suspend, restore, or remove members."},
	{"roles.manage", "People and access", "Manage roles and permissions", "Create roles, change role permissions, and set member overrides."},
	{"ownership.transfer", "People and access", "Transfer ownership", "Start or cancel an ownership transfer. Only an owner can do this."},
	{"api_keys.manage", "People and access", "Manage API keys", "Create and revoke API keys."},
	{"audit.read", "People and access", "View audit log", "Read the organization audit trail."},
	{"finance.read", "Finance", "View finance", "See invoices, bills, journals, accounts, and reports."},
	{"finance.create", "Finance", "Create finance records", "Create invoices, bills, journals, parties, and related records."},
	{"finance.update", "Finance", "Change finance records", "Change draft finance records."},
	{"finance.delete", "Finance", "Delete finance records", "Delete or void finance records."},
	{"finance.approve", "Finance", "Approve finance work", "Approve bills, journals, and other finance items."},
	{"finance.post", "Finance", "Post finance work", "Post approved items to the ledger and lock periods."},
	{"finance.pay", "Finance", "Pay and move money", "Record payments and send money."},
	{"payroll.read", "Payroll", "View payroll", "See pay runs, payslips, and payroll reports."},
	{"payroll.prepare", "Payroll", "Prepare payroll", "Create, calculate, and change pay runs."},
	{"payroll.approve", "Payroll", "Approve payroll", "Approve pay runs and payment batches."},
	{"payroll.pay", "Payroll", "Pay payroll", "Post pay runs and send payroll payments."},
	{"people.read", "People", "View people records", "See employee profiles, teams, and basic HR records."},
	{"people.manage", "People", "Manage people records", "Create and change employee records, leave, and org assignments."},
	{"people.sensitive", "People", "View sensitive people records", "See HR cases, investigations, and restricted employee data."},
	{"approvals.decide", "Approvals", "Decide approvals", "Approve or reject items in Waiting."},
	{"agents.use", "Agents", "Use Flow agents", "Ask the agent for help and let it draft work."},
	{"agents.actions", "Agents", "Run agent actions", "Let the agent prepare changes and run tools within its limits. A person still approves."},
}

// DefaultRole is the starting bundle for a role in a new organization.
type DefaultRole struct {
	Key         string
	Name        string
	Description string
	Rank        int
	Permissions []string
}

func keysAll() []string {
	out := make([]string, 0, len(PermissionCatalog))
	for _, p := range PermissionCatalog {
		out = append(out, p.Key)
	}
	return out
}

func keysExcept(except ...string) []string {
	skip := map[string]bool{}
	for _, e := range except {
		skip[e] = true
	}
	var out []string
	for _, p := range PermissionCatalog {
		if !skip[p.Key] {
			out = append(out, p.Key)
		}
	}
	return out
}

var DefaultRoles = []DefaultRole{
	{Key: "owner", Name: "Owner", Description: "Full control of the organization, including ownership transfer.", Rank: 5, Permissions: keysAll()},
	{Key: "admin", Name: "Administrator", Description: "Administers people, settings, money, and payroll.", Rank: 4, Permissions: keysExcept("org.delete", "ownership.transfer")},
	{Key: "manager", Name: "Manager", Description: "Prepares and approves work in their areas and manages people.", Rank: 3, Permissions: []string{
		"org.read", "members.read",
		"finance.read", "finance.create", "finance.update", "finance.approve", "finance.post",
		"payroll.read", "payroll.prepare", "payroll.approve",
		"people.read", "people.manage", "people.sensitive",
		"approvals.decide", "agents.use", "agents.actions",
	}},
	{Key: "employee", Name: "Employee", Description: "Works in the organization. Can read records and ask Flow for help.", Rank: 2, Permissions: []string{
		"org.read", "finance.read", "payroll.read", "people.read", "agents.use",
	}},
	{Key: "external", Name: "External collaborator", Description: "Outside collaborator. Sees only the organization profile unless granted more.", Rank: 0, Permissions: []string{"org.read"}},
	{Key: "viewer", Name: "Viewer", Description: "Read-only access to records.", Rank: 1, Permissions: []string{
		"org.read", "members.read", "finance.read", "payroll.read", "people.read",
	}},
}

// DefaultRoleMap is used to look up a role's rank and label.
var DefaultRoleMap = func() map[string]DefaultRole {
	m := map[string]DefaultRole{}
	for _, r := range DefaultRoles {
		m[r.Key] = r
	}
	return m
}()

// IsValidPermission reports whether key is in the catalog.
func IsValidPermission(key string) bool {
	for _, p := range PermissionCatalog {
		if p.Key == key {
			return true
		}
	}
	return false
}

// seedOrganizationTx creates the default roles, role permission bundles, and
// the first legal entity for an organization. It must run with the tenant
// context set and the owning user active.
func seedOrganizationTx(ctx context.Context, tx pgx.Tx, tenantID, orgName, country, currency, timezone string) error {
	if strings.TrimSpace(timezone) == "" {
		timezone = "UTC"
	}
	for _, r := range DefaultRoles {
		if _, err := tx.Exec(ctx, `
			insert into org_roles (tenant_id, key, name, description, rank, is_system)
			values ($1,$2,$3,$4,$5,true)
			on conflict (tenant_id, key) do nothing`,
			tenantID, r.Key, r.Name, r.Description, r.Rank); err != nil {
			return err
		}
		for _, perm := range r.Permissions {
			if _, err := tx.Exec(ctx, `
				insert into role_permissions (tenant_id, role_key, permission)
				values ($1,$2,$3)
				on conflict (tenant_id, role_key, permission) do nothing`,
				tenantID, r.Key, perm); err != nil {
				return err
			}
		}
	}
	if _, err := tx.Exec(ctx, `
		insert into legal_entities (tenant_id, code, name, legal_name, country, currency, fiscal_year_start_month, timezone)
		values ($1,'MAIN',$2,$2,$3,$4,1,$5)
		on conflict (tenant_id, code) do nothing`, tenantID, orgName, strings.ToUpper(country), strings.ToUpper(currency), timezone); err != nil {
		return err
	}
	// Every organization starts with the standard chart of accounts, so a
	// company without a country pack can still post payroll and journals.
	// Installing a pack later keeps these rows (same codes, on conflict do nothing).
	defaultAccounts := [][4]string{
		{"1010", "Checking", "asset", "debit"},
		{"1100", "Accounts Receivable", "asset", "debit"},
		{"1150", "Intercompany Interest Receivable", "asset", "debit"},
		{"1200", "Intercompany Receivable", "asset", "debit"},
		{"1300", "Inventory", "asset", "debit"},
		{"1510", "Fixed Assets", "asset", "debit"},
		{"1520", "Accumulated Depreciation", "asset", "credit"},
		{"2010", "Accounts Payable", "liability", "credit"},
		{"2090", "Deferred Revenue", "liability", "credit"},
		{"2100", "Payroll Tax Payable", "liability", "credit"},
		{"2105", "VAT Payable", "liability", "credit"},
		{"2110", "Wages Payable", "liability", "credit"},
		{"3010", "Owner Capital", "equity", "credit"},
		{"4010", "Revenue", "income", "credit"},
		{"4020", "Interest Income", "income", "credit"},
		{"4070", "Gain on Disposal", "income", "credit"},
		{"4090", "FX Gain", "income", "credit"},
		{"5010", "Wages Expense", "expense", "debit"},
		{"5020", "Payroll Tax Expense", "expense", "debit"},
		{"5030", "Office Expense", "expense", "debit"},
		{"5040", "Depreciation Expense", "expense", "debit"},
		{"5045", "Cost of Goods Sold", "expense", "debit"},
		{"5048", "Loss on Disposal", "expense", "debit"},
		{"5050", "FX Loss", "expense", "debit"},
		{"5055", "Bad Debt Expense", "expense", "debit"},
	}
	for _, a := range defaultAccounts {
		if _, err := tx.Exec(ctx, `
			insert into accounts (tenant_id, code, name, type, normal) values ($1,$2,$3,$4,$5)
			on conflict (tenant_id, code) do nothing`,
			tenantID, a[0], a[1], a[2], a[3]); err != nil {
			return err
		}
	}
	// Default worker types so people forms use a picker, not free text.
	defaultWorkerTypes := [][2]string{
		{"employee", "Employee"},
		{"contractor", "Contractor"},
		{"intern", "Intern"},
		{"part_time", "Part-time"},
		{"volunteer", "Volunteer"},
	}
	for _, w := range defaultWorkerTypes {
		if _, err := tx.Exec(ctx, `
			insert into worker_types (tenant_id, code, name) values ($1,$2,$3)
			on conflict (tenant_id, code) do nothing`,
			tenantID, w[0], w[1]); err != nil {
			return err
		}
	}
	return nil
}

// EffectivePermissions loads the caller's permissions for the active
// organization. Owner always gets every permission. Direct denies win over
// role grants and direct allows.
func (s *Service) EffectivePermissions(ctx context.Context, tenantID, userID, role string) ([]string, int, error) {
	if tenantID == "" {
		return nil, 0, nil
	}
	// Hot read: the same person calls many routes per page load. A short
	// cache skips the three permission queries; a role change clears it.
	if s.Sessions != nil {
		if p, ok := s.Sessions.GetPerms(ctx, tenantID, userID, role); ok {
			return p.List, p.Rank, nil
		}
	}
	var perms []string
	rank := DefaultRoleMap[role].Rank
	err := s.Store.WithTenant(ctx, tenantID, userID, func(tx pgx.Tx) error {
		if role == "owner" {
			perms = keysAll()
		} else {
			r, err := tx.Query(ctx, `select permission from role_permissions where tenant_id=$1 and role_key=$2 order by permission`, tenantID, role)
			if err != nil {
				return err
			}
			for r.Next() {
				var p string
				if err := r.Scan(&p); err != nil {
					r.Close()
					return err
				}
				perms = append(perms, p)
			}
			r.Close()
			if err := r.Err(); err != nil {
				return err
			}
		}
		var storedRank int
		if err := tx.QueryRow(ctx, `select rank from org_roles where tenant_id=$1 and key=$2`, tenantID, role).Scan(&storedRank); err == nil {
			rank = storedRank
		}
		if userID != "" {
			rows, err := tx.Query(ctx, `select permission, effect from membership_permissions where tenant_id=$1 and user_id=$2`, tenantID, userID)
			if err != nil {
				return err
			}
			allowed := map[string]bool{}
			for _, p := range perms {
				allowed[p] = true
			}
			for rows.Next() {
				var p, effect string
				if err := rows.Scan(&p, &effect); err != nil {
					rows.Close()
					return err
				}
				if effect == "deny" {
					delete(allowed, p)
				} else if effect == "allow" && IsValidPermission(p) {
					allowed[p] = true
				}
			}
			rows.Close()
			if err := rows.Err(); err != nil {
				return err
			}
			perms = make([]string, 0, len(allowed))
			for _, def := range PermissionCatalog {
				if allowed[def.Key] {
					perms = append(perms, def.Key)
				}
			}
		}
		return nil
	})
	if perms == nil {
		perms = []string{}
	}
	if err == nil && s.Sessions != nil {
		_ = s.Sessions.PutPerms(ctx, tenantID, userID, role, sessioncache.Perms{List: perms, Rank: rank})
	}
	return perms, rank, err
}

// roleExists checks a role key in the tenant, returning its rank and label.
func roleExists(ctx context.Context, tx pgx.Tx, tenantID, key string) (string, int, bool, error) {
	var name string
	var rank int
	err := tx.QueryRow(ctx, `select name, rank from org_roles where tenant_id=$1 and key=$2`, tenantID, key).Scan(&name, &rank)
	if err != nil {
		if strings.Contains(err.Error(), "no rows") {
			return "", 0, false, nil
		}
		return "", 0, false, err
	}
	return name, rank, true, nil
}

// RequirePerm is a small helper for service methods.
func RequirePerm(ctx context.Context, key string) error {
	return httpx.RequirePermission(ctx, key)
}
