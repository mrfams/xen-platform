# Access Reviews and Joiner/Mover/Leaver (item 4.5)

Version: 1.0-draft, 2026-12-26. Owner: CTO. Review: quarterly.

## Quarterly access review (Flow internal)

Run in the first month of each quarter. Reviewer: CTO. Approver: CEO.

1. Export the user list for each system:
   - GitHub organization members and outside collaborators.
   - Google Cloud IAM members (project and Secret Manager).
   - Neon project members and database roles.
   - Cloudflare, Upstash, Resend, Trigger.dev, Sentry, Langfuse, Stripe
     dashboard users.
   - Xen Admin staff accounts (`xen_admin` schema).
   - Production database read access (break-glass accounts).
2. Compare each person to the current roster and role. Remove anyone who
   does not need access. Least privilege: no shared accounts.
3. Check MFA is on for every account (GitHub, Google, vendor dashboards).
   Admin app requires MFA for privileged staff.
4. Check service accounts and API keys: list, owner, last used; revoke
   unused keys.
5. Record the result below and file evidence (export screenshots or CSV
   names only, no secrets).

## Tenant privileged access review (per customer, yearly or on request)

1. List members with owner, admin, payroll_admin, security_admin roles and
   custom roles with write permissions (`GET /v1/members`, `/v1/org/roles`).
2. Send the list to the customer's owner to confirm or remove.
3. Record confirmation date.

## Joiner / Mover / Leaver process

- Joiner: request from manager -> CTO approves -> access granted at the
  minimum role; MFA enrolled on day one; confidentiality agreement signed.
- Mover: manager updates role; old access removed in the same ticket;
  privileged access needs CTO re-approval.
- Leaver: on the last day, revoke SSO/Google, GitHub, cloud, vendor
  dashboards, Xen Admin staff account; rotate any shared secret the person
  could read; record ticket. Target: all access removed within 24 hours.
- Customer-side leaver: customer admin suspends or removes the member in
  Flow (`/v1/members/{id}/suspend`), which revokes their sessions.

## Review log

| Quarter | Reviewer | Date | Removed | Notes |
| --- | --- | --- | --- | --- |
| (pending first review) |  |  |  |  |
