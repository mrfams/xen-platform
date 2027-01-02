package app

import (
	"context"
	"net/mail"
	"net/url"
	"strings"

	"github.com/jackc/pgx/v5"

	"xeem/api/internal/httpx"
	"xeem/api/internal/payroll"
	"xeem/api/internal/samlsp"
)

// SSOConfig is the admin view of a tenant's SSO settings. The OIDC client
// secret is never returned; HasSecret only says whether one is stored. The
// SAML IdP certificate is public and is returned.
type SSOConfig struct {
	Enabled   bool     `json:"enabled"`
	Enforced  bool     `json:"enforced"`
	Protocol  string   `json:"protocol"`
	Issuer    string   `json:"issuer"`
	ClientID  string   `json:"client_id"`
	HasSecret bool     `json:"has_secret"`
	Domains   []string `json:"domains"`

	SamlIdpEntityID string `json:"saml_idp_entity_id"`
	SamlIdpSSOURL   string `json:"saml_idp_sso_url"`
	SamlIdpCertPEM  string `json:"saml_idp_cert_pem"`
}

type SSOConfigInput struct {
	Enabled      bool     `json:"enabled"`
	Enforced     bool     `json:"enforced"`
	Protocol     string   `json:"protocol"`
	Issuer       string   `json:"issuer"`
	ClientID     string   `json:"client_id"`
	ClientSecret string   `json:"client_secret"`
	Domains      []string `json:"domains"`

	SamlIdpEntityID string `json:"saml_idp_entity_id"`
	SamlIdpSSOURL   string `json:"saml_idp_sso_url"`
	SamlIdpCertPEM  string `json:"saml_idp_cert_pem"`
}

func validSSODomain(d string) bool {
	if len(d) < 3 || len(d) > 253 || !strings.Contains(d, ".") {
		return false
	}
	for _, r := range d {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '.' || r == '-' {
			continue
		}
		return false
	}
	return !strings.HasPrefix(d, ".") && !strings.HasSuffix(d, ".") && !strings.Contains(d, "..")
}

// GetSSOConfig reads the tenant settings. Admin only.
func (s *Service) GetSSOConfig(ctx context.Context) (SSOConfig, error) {
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return SSOConfig{}, err
	}
	out := SSOConfig{Domains: []string{}, Protocol: "oidc"}
	err := s.Store.WithTenant(ctx, httpx.TenantID(ctx), httpx.UserID(ctx), func(tx pgx.Tx) error {
		var sealed string
		qerr := tx.QueryRow(ctx, `
			select enabled, enforced, protocol, issuer, client_id, client_secret_sealed,
			       saml_idp_entity_id, saml_idp_sso_url, saml_idp_cert_pem
			from tenant_sso where tenant_id=$1`, httpx.TenantID(ctx)).
			Scan(&out.Enabled, &out.Enforced, &out.Protocol, &out.Issuer, &out.ClientID, &sealed,
				&out.SamlIdpEntityID, &out.SamlIdpSSOURL, &out.SamlIdpCertPEM)
		if qerr != nil && qerr != pgx.ErrNoRows {
			return qerr
		}
		out.HasSecret = sealed != ""
		rows, err := tx.Query(ctx, `select domain from sso_domains where tenant_id=$1 order by domain`, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var d string
			if err := rows.Scan(&d); err != nil {
				return err
			}
			out.Domains = append(out.Domains, d)
		}
		return rows.Err()
	})
	return out, err
}

// SaveSSOConfig validates and stores tenant OIDC settings. An empty
// client_secret keeps the existing one. Domains are globally unique so a
// login can route to one tenant.
func (s *Service) SaveSSOConfig(ctx context.Context, in SSOConfigInput) (SSOConfig, error) {
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return SSOConfig{}, err
	}
	protocol := strings.ToLower(strings.TrimSpace(in.Protocol))
	if protocol == "" {
		protocol = "oidc"
	}
	if protocol != "oidc" && protocol != "saml" {
		return SSOConfig{}, httpx.BadRequest("protocol must be oidc or saml")
	}
	issuer := strings.TrimRight(strings.TrimSpace(in.Issuer), "/")
	clientID := strings.TrimSpace(in.ClientID)
	httpsOrLocal := func(raw string) bool {
		u, err := url.Parse(raw)
		return err == nil && u.Host != "" && (u.Scheme == "https" || (s.Cfg.Env != "production" && u.Scheme == "http"))
	}
	if issuer != "" && !httpsOrLocal(issuer) {
		return SSOConfig{}, httpx.BadRequest("issuer must be an https URL (http is allowed only outside production)")
	}
	samlEntity := strings.TrimSpace(in.SamlIdpEntityID)
	samlSSO := strings.TrimSpace(in.SamlIdpSSOURL)
	samlCert := strings.TrimSpace(in.SamlIdpCertPEM)
	if protocol == "saml" {
		if samlSSO != "" && !httpsOrLocal(samlSSO) {
			return SSOConfig{}, httpx.BadRequest("SAML IdP sign-on URL must be an https URL (http is allowed only outside production)")
		}
		if samlCert != "" {
			if _, err := samlsp.ParseCertificate(samlCert); err != nil {
				return SSOConfig{}, httpx.BadRequest("SAML IdP certificate is not valid: " + err.Error())
			}
		}
		if in.Enabled && (samlEntity == "" || samlSSO == "" || samlCert == "") {
			return SSOConfig{}, httpx.BadRequest("SAML IdP entity id, sign-on URL and certificate are required when SSO is enabled")
		}
	}
	if protocol == "oidc" && in.Enabled && (issuer == "" || clientID == "") {
		return SSOConfig{}, httpx.BadRequest("issuer and client_id are required when SSO is enabled")
	}
	seen := map[string]bool{}
	domains := make([]string, 0, len(in.Domains))
	for _, d := range in.Domains {
		d = strings.ToLower(strings.TrimSpace(d))
		if !validSSODomain(d) {
			return SSOConfig{}, httpx.BadRequest("invalid email domain: " + d)
		}
		if seen[d] {
			continue
		}
		seen[d] = true
		domains = append(domains, d)
	}
	if in.Enabled && len(domains) == 0 {
		return SSOConfig{}, httpx.BadRequest("add at least one email domain")
	}
	secret := strings.TrimSpace(in.ClientSecret)
	sealed := ""
	if secret != "" {
		var err error
		sealed, err = payroll.SealFieldValue(secret)
		if err != nil {
			return SSOConfig{}, httpx.BadRequest("client secret could not be stored securely (XEEM_FIELD_KEY is not configured)")
		}
	}
	err := s.Store.WithTenant(ctx, httpx.TenantID(ctx), httpx.UserID(ctx), func(tx pgx.Tx) error {
		if sealed == "" {
			// Keep the current secret when the field is left blank.
			_ = tx.QueryRow(ctx, `select client_secret_sealed from tenant_sso where tenant_id=$1`, httpx.TenantID(ctx)).Scan(&sealed)
		}
		if _, err := tx.Exec(ctx, `
			insert into tenant_sso (tenant_id, enabled, enforced, protocol, issuer, client_id, client_secret_sealed,
			                         saml_idp_entity_id, saml_idp_sso_url, saml_idp_cert_pem, updated_by, updated_at)
			values ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,nullif($11,'')::uuid,now())
			on conflict (tenant_id) do update set
			  enabled=excluded.enabled, enforced=excluded.enforced, protocol=excluded.protocol,
			  issuer=excluded.issuer, client_id=excluded.client_id, client_secret_sealed=excluded.client_secret_sealed,
			  saml_idp_entity_id=excluded.saml_idp_entity_id, saml_idp_sso_url=excluded.saml_idp_sso_url,
			  saml_idp_cert_pem=excluded.saml_idp_cert_pem,
			  updated_by=excluded.updated_by, updated_at=now()`,
			httpx.TenantID(ctx), in.Enabled, in.Enforced, protocol, issuer, clientID, sealed,
			samlEntity, samlSSO, samlCert, httpx.UserID(ctx)); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `delete from sso_domains where tenant_id=$1`, httpx.TenantID(ctx)); err != nil {
			return err
		}
		for _, d := range domains {
			if _, err := tx.Exec(ctx, `insert into sso_domains (domain, tenant_id) values ($1,$2)`, d, httpx.TenantID(ctx)); err != nil {
				return httpx.Conflict("domain is already used by another organization: " + d)
			}
		}
		return nil
	})
	if err != nil {
		return SSOConfig{}, err
	}
	return s.GetSSOConfig(ctx)
}

// SSOProviderConfig returns the decrypted OIDC client for a tenant. Internal
// use by the sign-in flow; the secret never leaves the API.
func (s *Service) SSOProviderConfig(ctx context.Context, tenantID string) (issuer, clientID, secret string, enabled bool, err error) {
	var sealed string
	err = s.Store.WithTenant(ctx, tenantID, "", func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			select coalesce(issuer,''), coalesce(client_id,''), coalesce(client_secret_sealed,''), enabled
			from tenant_sso where tenant_id=$1`, tenantID).Scan(&issuer, &clientID, &sealed, &enabled)
		if qerr == pgx.ErrNoRows {
			return nil
		}
		if qerr != nil {
			return qerr
		}
		if sealed != "" {
			plain, derr := payroll.OpenFieldValue(sealed)
			if derr != nil {
				return derr
			}
			secret = plain
		}
		return nil
	})
	return issuer, clientID, secret, enabled, err
}

// ResolveSSODomain finds the tenant that owns an email domain. Public: called
// before any sign-in. It returns empty when no tenant claims the domain.
func (s *Service) ResolveSSODomain(ctx context.Context, email string) (tenantID, slug string, enabled bool, err error) {
	addr, perr := mail.ParseAddress(strings.TrimSpace(email))
	if perr != nil || addr.Address != strings.TrimSpace(email) {
		return "", "", false, httpx.BadRequest("enter a valid email address")
	}
	at := strings.LastIndex(addr.Address, "@")
	if at < 0 {
		return "", "", false, httpx.BadRequest("enter a valid email address")
	}
	domain := strings.ToLower(strings.TrimSpace(addr.Address[at+1:]))
	err = s.Store.WithUser(ctx, "", func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `select set_config('app.sso_domain', $1, true)`, domain); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `
			select t.id, t.slug, ss.enabled
			from sso_domains d
			join tenant_sso ss on ss.tenant_id=d.tenant_id
			join tenants t on t.id=d.tenant_id
			where d.domain=$1 and coalesce(t.status,'active')='active'`, domain).
			Scan(&tenantID, &slug, &enabled)
	})
	if err == pgx.ErrNoRows {
		return "", "", false, nil
	}
	return tenantID, slug, enabled, err
}

// ResolveSSODomainName finds the tenant that owns an email domain, without an
// email address. Public: the SAML metadata page uses it.
func (s *Service) ResolveSSODomainName(ctx context.Context, domain string) (tenantID, slug string, enabled bool, err error) {
	domain = strings.ToLower(strings.TrimSpace(domain))
	if !validSSODomain(domain) {
		return "", "", false, httpx.BadRequest("enter a valid email domain")
	}
	err = s.Store.WithUser(ctx, "", func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `select set_config('app.sso_domain', $1, true)`, domain); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `
			select t.id, t.slug, ss.enabled
			from sso_domains d
			join tenant_sso ss on ss.tenant_id=d.tenant_id
			join tenants t on t.id=d.tenant_id
			where d.domain=$1 and coalesce(t.status,'active')='active'`, domain).
			Scan(&tenantID, &slug, &enabled)
	})
	if err == pgx.ErrNoRows {
		return "", "", false, nil
	}
	return tenantID, slug, enabled, err
}

// SSOSettings returns the protocol and enabled flag for a tenant. Internal
// use by the sign-in flow and the metadata page.
func (s *Service) SSOSettings(ctx context.Context, tenantID string) (protocol string, enabled bool, err error) {
	protocol = "oidc"
	err = s.Store.WithTenant(ctx, tenantID, "", func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `select coalesce(nullif(protocol,''),'oidc'), enabled from tenant_sso where tenant_id=$1`, tenantID).Scan(&protocol, &enabled)
		if qerr == pgx.ErrNoRows {
			return nil
		}
		return qerr
	})
	return protocol, enabled, err
}

// SSOSamlConfig returns the SAML IdP values for a tenant (the certificate is
// public). Internal use by the sign-in flow.
func (s *Service) SSOSamlConfig(ctx context.Context, tenantID string) (idpEntityID, idpSSOURL, idpCertPEM string, enabled bool, err error) {
	err = s.Store.WithTenant(ctx, tenantID, "", func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			select coalesce(saml_idp_entity_id,''), coalesce(saml_idp_sso_url,''), coalesce(saml_idp_cert_pem,''), enabled
			from tenant_sso where tenant_id=$1`, tenantID).Scan(&idpEntityID, &idpSSOURL, &idpCertPEM, &enabled)
		if qerr == pgx.ErrNoRows {
			return nil
		}
		return qerr
	})
	return idpEntityID, idpSSOURL, idpCertPEM, enabled, err
}
