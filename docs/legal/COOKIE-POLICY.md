# Xeem Cookie Policy

Version: 1.0-draft, 2026-12-26. Needs legal review before publication.

Xeem uses only cookies and browser storage needed to run the service. We
do not use advertising or analytics tracking cookies.

## Cookies set by Xeem (first party, required)

| Name | Type | Purpose | Lifetime | HttpOnly |
| --- | --- | --- | --- | --- |
| `xeem_token` | Strictly necessary | Signed-in session | 15 minutes | Yes |
| `xeem_refresh` | Strictly necessary | Rotate the session; path `/v1/auth` | 7 days | Yes |
| `xeem_csrf` | Strictly necessary | Cross-site request forgery guard for writes | 7 days | No |
| `xeem_oidc` | Strictly necessary | Short-lived Google/OIDC sign-in state | 10 minutes | Yes |

In production all cookies are `Secure` and `SameSite=Lax`.

## Browser storage (local device only, not sent to servers)

- `xeem_tenant` — the active organisation ID (not a secret).
- UI preferences: theme, layout width, chat drafts, last open chat, mode.
- No session token is stored in localStorage.

## Third-party cookies

- None on the Xeem app or public site.
- Sentry and other providers do not set cookies on Xeem pages.

## Choices

- You can block or delete cookies in your browser. Blocking
  strictly necessary cookies breaks sign-in.
- We do not show a consent banner because we set no optional cookies. If
  optional cookies are added later, we will ask for consent first in
  regions that require it (EU/UK).

## Contact

Privacy questions: use the contact form and choose "General question".
