# Xeem public API and typed client

Version: 1.0, 2026-12-27.

## Base URL and content

- Send JSON with `Content-Type: application/json`. Responses are JSON.
- Errors use `{ "error": { "code": "...", "message": "..." } }`.
- Every response carries an `X-Request-Id` header. Give it to support for logs.
- OpenAPI document: `GET /openapi.json`. It is generated from the Go router.

## Authentication

Two ways to call the API:

1. **API key (recommended for server-to-server).** Create a key in the app or
   with `POST /v1/api-keys` while signed in with step-up. The raw key starts
   with `xeem_sk_` and is shown once. Send it as `Authorization: Bearer xeem_sk_...`.
   Keys can be read-only (`scopes: ["read"]`) or full access (empty scopes).
   Revoke a key with `POST /v1/api-keys/{id}/revoke`.
2. **OAuth2 client credentials.** Use the API key id as `client_id` and the raw
   key as `client_secret`:

   ```bash
   curl -X POST https://api.example.com/v1/oauth/token \
     -H 'Content-Type: application/x-www-form-urlencoded' \
     -d 'grant_type=client_credentials' \
     -u "$KEY_ID:$XEEM_API_KEY"
   ```

   Response: `{ "access_token": "xeem_sk_...", "token_type": "Bearer", "scope": "read" }`.
   The token is the same API key, so revocation and scopes work the same way.
   Basic auth, form fields, and JSON bodies are accepted.
   Only `client_credentials` is supported. OAuth2 clients must store the key
   secret and get a token as needed.

Do not use user session cookies from server code. User cookies are for the web
app only and need CSRF protection.

## Scopes and permissions

- Read-only keys (`scopes: ["read"]`) can call `GET` routes and are refused on
  writes, money actions, exports, and admin changes.
- Full keys inherit the creating user's permissions. Agents never bypass this.
- Sensitive payroll and tax data needs the `people.sensitive` permission on the
  user who created the key.
- Step-up (`X-MFA-Code`) is not required for API keys used as tokens unless the
  tenant policy asks for it on sensitive actions; API keys are bound to a
  tenant and revocable.

## Typed client

`packages/contracts` has a small zero-dependency TypeScript client and the
generated route table (currently 605 routes).

```ts
import { XeemClient } from "@xeem/contracts";

const xeem = new XeemClient({ baseUrl: "https://api.example.com", apiKey: process.env.XEEM_API_KEY });
const emps = await xeem.employees.list({ query: { limit: 50 } });
const invoice = await xeem.invoices.create({ customer_name: "Acme", lines: [] }, { idempotencyKey: "inv-1042" });
const hook = await xeem.webhooks.create({ url: "https://acme.example/hooks/xeem", events: ["invoice.created"] });
await xeem.webhooks.replay(deliveryId);
```

- Pass `idempotencyKey` on writes that create money movements.
- `XeemApiError` carries `status`, `code`, `message`, and the raw `body`.
- Regenerate routes and check client paths after router changes:

  ```bash
  node tools/gen-contract-client.mjs
  node tools/gen-contract-client.mjs --check
  npx tsc -p packages/contracts/tsconfig.json --noEmit
  ```

CI runs both checks. A route used by the client that is not registered in the
Go router fails the check.

## Webhooks

See `docs/engineering/WEBHOOKS.md` for event names, signing, retries, and
replay.

## Limits

- API keys and OAuth tokens are tenant-scoped. Never call two tenants from one
  key.
- Rate limits are enforced per tenant and per IP in production. `429` responses
  include `Retry-After`.
- Pagination uses `limit` and `offset` where a list route supports it.
- API version is `/v1`. Breaking changes go to a new path prefix.

## Typed client and the web app

The web app keeps its own cookie-session fetch wrapper (`apps/web/lib/api.ts`).
That wrapper sends httpOnly session cookies with CSRF double-submit, which is
for browsers only. The typed `XeemClient` uses API keys or access tokens
(Bearer) and is meant for server-to-server code, scripts and MCP-style
clients. `docs/engineering/API-REFERENCE.md` lists every route and is
generated from the Go router by `node tools/gen-api-reference.mjs`.
