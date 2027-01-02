# SCIM 2.0 user provisioning

Version: 1.0, 2026-12-27.

Xeem supports SCIM 2.0 Users for Okta, Microsoft Entra ID, Google Workspace,
and other identity providers. SCIM creates Xeem accounts (user + active
membership). It does not create HR employee records.

## Create a SCIM token

An admin signs in with step-up (a current authenticator code) and calls:

```bash
curl -X POST https://api.example.com/v1/scim/tokens \
  -H "Authorization: Bearer $SESSION_OR_API_KEY" \
  -H "X-MFA-Code: 123456" \
  -H "Content-Type: application/json" \
  -d '{"name":"Okta"}'
```

Response: `{ "id": "...", "token": "xeem_scim_..." }`. The raw token is shown
once. Store it as the SCIM bearer token in the IdP. List tokens with
`GET /v1/scim/tokens` (no secrets). Revoke with
`POST /v1/scim/tokens/{id}/revoke`; old tokens stop at once.

SCIM tokens only work on `/scim/v2` paths. They cannot call `/v1` routes.
They never use browser cookies. Revoke a token if it leaks.

## IdP setup

Base URL: `https://api.example.com/scim/v2`.

| IdP | Setting |
| --- | --- |
| Okta | SCIM 2.0, Authentication mode "HTTP Header", Bearer token |
| Entra ID | Provisioning > Admin credentials > Secret Token |
| Google Workspace | User provisioning > SCIM, token |

Enable only "Create users", "Update user attributes", and "Deactivate users".
Group push is not supported yet.

## Mapping

| SCIM | Xeem |
| --- | --- |
| `userName` | account email (unique) |
| `name.givenName`, `name.familyName` | account name |
| `externalId` | stored per tenant for stable matching |
| `active: true` | membership status `active` (can sign in) |
| `active: false` | membership status `suspended` (blocked at next request) |
| `urn:ietf:params:scim:schemas:extension:xeem:2.0:User.role` | `admin`, `manager`, `member`, or `viewer` (default `member`) |

`owner` cannot be granted by SCIM. A missing `role` defaults to `member`.
New accounts have no password. The person must sign in with SSO or use
"forgot password" before password login works.

## Routes

- `GET /scim/v2/ServiceProviderConfig`
- `GET /scim/v2/ResourceTypes`
- `GET /scim/v2/Users` (`startIndex`, `count`; filters `userName eq`, `externalId eq`, `active eq`)
- `POST /scim/v2/Users`
- `GET /scim/v2/Users/{id}`
- `PUT /scim/v2/Users/{id}` (full replace)
- `PATCH /scim/v2/Users/{id}` (RFC 7644 PatchOp: `active`, `name.*`, `userName`, `externalId`, `role`)
- `DELETE /scim/v2/Users/{id}` (soft delete: membership `removed`)

Errors use `application/scim+json` with `schemas`, `status`, `scimType`, and
`detail`. Duplicate `userName` or `externalId` returns 409.

## Groups

SCIM Groups mirror identity-provider groups into Xeem (migration 0094).
A group has `displayName`, optional `externalId`, and `members` (Xeem user
IDs). Every member must be a user in the organization. Groups **do not**
grant Xeem permissions: user roles stay on the User resource (`role` or the
Xeem extension), so an IdP group push cannot raise access.

- `GET /scim/v2/Groups` (`startIndex`, `count`; filters `displayName eq`, `externalId eq`)
- `POST /scim/v2/Groups`
- `GET /scim/v2/Groups/{id}`
- `PUT /scim/v2/Groups/{id}` (full replace)
- `PATCH /scim/v2/Groups/{id}` (`displayName`, `externalId`, `members` add/remove/replace, including `members[value eq "<id>"]`)
- `DELETE /scim/v2/Groups/{id}`

Deleting a user removes that user from groups through the foreign key.

## Audit rows

All SCIM activity writes `audit_log` rows with tenant scope:

| Action | Actor type |
| --- | --- |
| `scim.token_create`, `scim.token_revoke` | `user` (the admin who made the token) |
| `scim.token_use` | `scim` (method and path in `after`) |
| `scim.user_create`, `scim.user_update`, `scim.user_delete` | `scim` |
| `scim.group_create`, `scim.group_update`, `scim.group_delete` | `scim` |

Migration 0093 adds `scim` to the allowed `audit_log.actor_type` values.

## Tests

`TestTenantIsolationAndRoleMatrix` (real Postgres) creates a token, provisions
a user with role `manager`, filters it, creates/filters/patches/deletes a
group, deactivates the user by PATCH, refuses the token outside `/scim`,
deletes the user, revokes the token, proves the revoked token gets 401, and
checks the audit rows and actor types.

## Limits and next steps

- No bulk operations.
- SCIM groups are a mirror only; they do not grant permissions.
- SCIM cannot change an owner; assign custom roles in the Xeem admin UI.
- Real IdP proof (Okta / Entra / Google Workspace trial) is still open.
