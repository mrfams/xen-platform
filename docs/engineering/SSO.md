# Per-tenant single sign-on (OIDC)

Xeem supports OpenID Connect (Authorization Code + PKCE) per organization.
SAML 2.0 is not supported yet. Use an identity provider that speaks OIDC
(Google Workspace, Microsoft Entra ID, Okta, Auth0, Keycloak and others).

## Admin setup

1. In the identity provider, create an OIDC web application.
2. Register the callback URL shown on the SSO settings page:
   `https://<api-host>/v1/auth/sso/callback`.
3. Open **Settings → Integrations → Single sign-on (OIDC)**.
4. Enter the issuer URL, client ID, client secret, and the email domains
   owned by this organization. Domains are unique across all tenants.
5. Turn on **Enable SSO**. Turn on **Require SSO for members** if password
   sign-in must stop for non-owner members.

The client secret is sealed with `XEEM_FIELD_KEY` (AES-GCM) and is never
returned by the API. Saving the config needs an admin session and, when
`MFARequiredForPrivileged` is on (production default), a fresh TOTP code in
`X-MFA-Code`.

## Sign-in

1. The login page sends `GET /v1/auth/sso/start?email=<work email>&next=/home`.
2. The API finds the tenant from the email domain (`sso_domains`), builds the
   provider, and stores state, nonce, PKCE verifier, tenant ID, and next path
   in a signed, httpOnly, short-lived cookie.
3. The identity provider redirects back to `GET /v1/auth/sso/callback`.
4. The API checks the state and cookie, exchanges the code, verifies the RS256
   ID token (issuer, audience, nonce, expiry, `email_verified`), and then
   requires an **active membership in that exact tenant**.
5. Xeem sets the normal httpOnly session cookies and writes an
   `auth.login_sso` audit row with the tenant ID.

`GET /v1/auth/sso/resolve?email=...` is a public read that says only whether
the domain has SSO turned on. It returns no tenant data beyond the slug.

## Login response

- `sso_not_configured`: no tenant claims this domain, or SSO is off.
- `sso_denied`: the provider returned an error or the user cancelled.
- `sso_state_missing` / `sso_state_invalid` / `sso_state_mismatch`: the
  sign-in cookie is missing, expired, or does not match the callback.
- `sso_exchange_failed` / `sso_token_invalid`: code exchange or ID token
  verification failed.
- `sso_no_account`: the verified email is not an active member of the tenant.

## Enforcement

When **Require SSO** is on, a non-owner member who signs in with a password
gets HTTP 409 and a message to use SSO. Owners keep password sign-in so an
organization can not lock itself out.

## Limits

- Two domain rows can not point at the same tenant twice; duplicates in one
  request are merged.
- The callback URL is built from the request host and `X-Forwarded-Proto` /
  `X-Forwarded-Host`. Set these headers correctly at the proxy.
- SCIM provisioning is separate; see `SCIM.md`.
- Real IdP proof (Okta/Entra trial) is still open. The API flow is proven in
  `TestTenantIsolationAndRoleMatrix` with a local fake IdP.
