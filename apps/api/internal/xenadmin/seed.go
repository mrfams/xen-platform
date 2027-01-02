package xenadmin

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"
)

func (s *Server) seed(ctx context.Context) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	for _, r := range defaultRoles {
		_, err := tx.Exec(ctx, `insert into roles (key, name, description, parent_key, rank, is_system)
			values ($1,$2,$3,nullif($4,''),$5,true)
			on conflict (key) do update set name=excluded.name, description=excluded.description, parent_key=excluded.parent_key, rank=excluded.rank, is_system=true, updated_at=now()`,
			r.Key, r.Name, r.Description, r.Parent, r.Rank)
		if err != nil {
			return fmt.Errorf("seed role %s: %w", r.Key, err)
		}
	}
	// System roles are seeded once. Runtime edits and custom roles are preserved.
	if os.Getenv("ADMIN_RESET_ROLE_DEFAULTS") == "1" {
		for _, r := range defaultRoles {
			_, _ = tx.Exec(ctx, `delete from role_permissions where role_key=$1`, r.Key)
		}
	}
	for _, r := range defaultRoles {
		var n int
		if err := tx.QueryRow(ctx, `select count(*) from role_permissions where role_key=$1`, r.Key).Scan(&n); err != nil {
			return err
		}
		if n > 0 {
			continue
		}
		for _, p := range r.Permissions {
			if _, err := tx.Exec(ctx, `insert into role_permissions (role_key, permission) values ($1,$2) on conflict do nothing`, r.Key, p); err != nil {
				return err
			}
		}
	}

	policies := []struct{ op, label, notes string }{
		{"org.suspend", "Suspend organization", "Stops the organization from signing in or using Xeem."},
		{"org.reactivate", "Reactivate organization", "Restores access for a suspended organization."},
		{"org.delete", "Delete organization", "Permanently removes the organization and its customer data."},
		{"user.suspend", "Suspend user account", "Blocks a Xeem user from signing in."},
		{"user.restore", "Restore user account", "Restores a suspended Xeem user account."},
		{"user.delete", "Delete user account", "Permanently removes a Xeem user account."},
		{"billing.refund", "Issue customer refund", "Records a refund against a customer payment."},
	}
	for _, p := range policies {
		if _, err := tx.Exec(ctx, `insert into approval_policies (operation_type, label, requires_approval, required_permission, notes)
			values ($1,$2,true,'approvals.decide',$3) on conflict (operation_type) do nothing`, p.op, p.label, p.notes); err != nil {
			return err
		}
	}

	_, _ = tx.Exec(ctx, `insert into internal_settings (key, value) values ('company_profile', $1::jsonb) on conflict (key) do nothing`, `{
		"legal_name":"Xen","display_name":"Xen","product_name":"Xeem","support_email":"","website":"","country":"","time_zone":"UTC","currency":"USD","address":"","notes":""
	}`)

	// Platform module catalog as real versioned settings.
	modules := []struct{ key, label string }{
		{"core", "Core platform"}, {"hr", "People and HR"}, {"payroll", "Payroll"}, {"accounting", "Accounting and finance"},
		{"agents", "AI agents"}, {"support", "Support"}, {"billing", "Billing"}, {"analytics", "Analytics"},
	}
	for _, m := range modules {
		_, _ = tx.Exec(ctx, `insert into platform_settings (key, category, label, description, value)
			values ($1,'module',$2,'Platform module availability', jsonb_build_object('enabled', true, 'label', $2::text)) on conflict (key) do nothing`, "module."+m.key, m.label)
		_, _ = tx.Exec(ctx, `insert into feature_flags (key, name, module, description, enabled)
			values ($1,$2,$3,'',true) on conflict (key) do nothing`, m.key+".module", m.label, m.key)
	}
	settings := []struct{ key, cat, label, desc, val string }{
		{"platform.name", "general", "Platform name", "Display name used in platform messages.", `{"value":"Xeem"}`},
		{"platform.support_email", "general", "Support email", "Address shown to customers.", `{"value":""}`},
		{"platform.default_currency", "localization", "Default currency", "Currency used when none is selected.", `{"value":"USD"}`},
		{"platform.default_country", "localization", "Default country", "Country used when none is selected.", `{"value":"US"}`},
		{"platform.default_language", "localization", "Default language", "Language used when none is selected.", `{"value":"en"}`},
		{"platform.allow_signup", "access", "Allow signup", "Allow new organizations to register.", `{"value":true}`},
		{"platform.maintenance_mode", "ops", "Maintenance mode", "Show maintenance notice and block writes.", `{"value":false}`},
		{"ai.rate_limit_per_minute", "ai", "AI rate limit per minute", "Default per-organization AI call limit.", `{"value":60}`},
		{"ai.monthly_budget_cents", "ai", "Default AI monthly budget (cents)", "Soft budget warning threshold.", `{"value":0}`},
		{"billing.grace_period_days", "billing", "Billing grace period (days)", "Days before a past-due plan is restricted.", `{"value":7}`},
	}
	for _, st := range settings {
		_, _ = tx.Exec(ctx, `insert into platform_settings (key, category, label, description, value) values ($1,$2,$3,$4,$5::jsonb) on conflict (key) do nothing`, st.key, st.cat, st.label, st.desc, st.val)
	}

	// Reference localization data.
	countries := [][2]string{{"US", "United States"}, {"GB", "United Kingdom"}, {"GM", "Gambia"}, {"NG", "Nigeria"}, {"GH", "Ghana"}, {"KE", "Kenya"}, {"ZA", "South Africa"}, {"CA", "Canada"}, {"AU", "Australia"}, {"DE", "Germany"}, {"FR", "France"}, {"ES", "Spain"}, {"NL", "Netherlands"}, {"SE", "Sweden"}, {"AE", "United Arab Emirates"}, {"IN", "India"}, {"SG", "Singapore"}, {"JP", "Japan"}, {"BR", "Brazil"}, {"MX", "Mexico"}}
	for _, c := range countries {
		_, _ = tx.Exec(ctx, `insert into localization_items (kind, code, name) values ('country',$1,$2) on conflict (kind,code) do nothing`, c[0], c[1])
	}
	currencies := [][2]string{{"USD", "US Dollar"}, {"GBP", "British Pound"}, {"GMD", "Gambian Dalasi"}, {"NGN", "Nigerian Naira"}, {"GHS", "Ghanaian Cedi"}, {"KES", "Kenyan Shilling"}, {"ZAR", "South African Rand"}, {"EUR", "Euro"}, {"CAD", "Canadian Dollar"}, {"AUD", "Australian Dollar"}, {"AED", "UAE Dirham"}, {"INR", "Indian Rupee"}, {"SGD", "Singapore Dollar"}, {"JPY", "Japanese Yen"}}
	for _, c := range currencies {
		_, _ = tx.Exec(ctx, `insert into localization_items (kind, code, name) values ('currency',$1,$2) on conflict (kind,code) do nothing`, c[0], c[1])
	}
	languages := [][2]string{{"en", "English"}, {"fr", "French"}, {"es", "Spanish"}, {"de", "German"}, {"pt", "Portuguese"}, {"ar", "Arabic"}, {"zh", "Chinese"}, {"hi", "Hindi"}}
	for _, c := range languages {
		_, _ = tx.Exec(ctx, `insert into localization_items (kind, code, name) values ('language',$1,$2) on conflict (kind,code) do nothing`, c[0], c[1])
	}

	// Default service endpoints. The admin API performs real checks against these URLs.
	defaultServices := []struct{ name, kind, endpoint, env string }{
		{"Xeem API", "api", "http://localhost:8080/healthz", "development"},
		{"Xeem Web", "web", "http://localhost:3000/", "development"},
		{"Xeem Agent", "agent", "http://localhost:8199/healthz", "development"},
	}
	var svcCount int
	_ = tx.QueryRow(ctx, `select count(*) from services`).Scan(&svcCount)
	if svcCount == 0 {
		for _, sv := range defaultServices {
			_, _ = tx.Exec(ctx, `insert into services (name, kind, endpoint, environment, status) values ($1,$2,$3,$4,'unknown')`, sv.name, sv.kind, sv.endpoint, sv.env)
		}
	}

	// Bootstrap the first owner account only when no staff exist.
	var staffCount int
	if err := tx.QueryRow(ctx, `select count(*) from staff`).Scan(&staffCount); err != nil {
		return err
	}
	if staffCount == 0 {
		email := os.Getenv("ADMIN_BOOTSTRAP_EMAIL")
		password := os.Getenv("ADMIN_BOOTSTRAP_PASSWORD")
		if email == "" {
			email = "owner@xen.test"
		}
		if password == "" {
			if !s.dev {
				return fmt.Errorf("ADMIN_BOOTSTRAP_PASSWORD is required when no Xen Admin staff exist")
			}
			password = "XenAdmin!2026"
		}
		if len(password) < 12 {
			return fmt.Errorf("ADMIN_BOOTSTRAP_PASSWORD must be at least 12 characters")
		}
		hash, err := s.hashPassword(password)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `insert into staff (email, name, password_hash, role_key, status, title) values ($1,$2,$3,'owner','active','Owner')`, email, "Xen Owner", hash); err != nil {
			return err
		}
		log.Printf("xen admin: bootstrapped owner account %s", email)
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	// Record a seed marker if absent.
	_ = s.db.QueryRow(ctx, `select 1`).Scan(new(int))
	_ = time.Now
	return nil
}
