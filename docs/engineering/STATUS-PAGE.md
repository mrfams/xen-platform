# Xeem Status Page and Incident Communication (item 2.6)

Version: 1.0-draft, 2026-12-26. Owner: CTO.

## Components shown on the public status page

- Web app (app.<domain>)
- API (api.<domain>)
- Agent / chat (agent.<domain>)
- Sign-in (password + Google)
- Payroll processing
- Background jobs and email delivery

Each component has a simple three-state badge: Operational, Degraded,
Outage. The page also shows scheduled maintenance windows at least 48 hours
ahead.

## Monitoring

- External uptime check every 60s from at least 2 regions on:
  - API `GET /healthz` (expect 200 and `status=ok`) and `GET /readyz`.
  - Web `GET /` (expect 200).
  - Synthetic signup/login/me/logout: `tools/synthetic-check.mjs` every
    5 minutes from a cron runner (GitHub Actions schedule or a managed
    check). Use `SYNTHETIC_BASE_URL`.
- A test failure opens an incident on the status page automatically once
  the provider (Better Stack / Checkly) is connected. OPEN: provider account
  needed.

## Incident communication templates

**Investigating**
> We are investigating a problem with [component] that started at [time UTC].
> Some users may see [symptom]. We will update you in 30 minutes or sooner.

**Identified**
> We found the cause of the [component] problem: [short plain cause]. We are
> applying a fix now and will update you when service is restored.

**Monitoring**
> A fix is in place and [component] looks normal. We are watching for 30
> minutes before marking this resolved.

**Resolved**
> The [component] problem is resolved as of [time UTC]. Duration: [x] minutes.
> Cause: [short plain cause]. We will publish a post-incident review for
> significant incidents at [link or "on request"].

Rules: plain words, no customer data, no blame, no speculation about
security incidents until legal/CTO approves. For a confirmed data breach,
the communication is led by the CTO under the incident policy.
