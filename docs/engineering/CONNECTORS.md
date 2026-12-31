# Connectors, billing webhooks and MCP access

Connectors bring outside data into Flow or send Flow notices out. A manager
or above saves them. The agent actor type is refused. Secrets are sealed with
`FLOW_FIELD_KEY` and never returned by the API.

Routes are listed in `docs/engineering/API-REFERENCE.md` (group "Connectors,
billing and MCP"). Main ones:

| Route | Use |
| --- | --- |
| `GET /v1/connectors` | List the four slots (secret shown only as `has_secret`). |
| `PUT /v1/connectors/{kind}` | Save one connector: `{enabled, config, secret}`. Blank secret keeps the stored one. |
| `POST /v1/connectors/bank_feed/sync` | Pull the feed CSV and import bank lines. |
| `POST /v1/connectors/google_workspace/sync` | Pull the Workspace directory and add missing employees. |
| `POST /v1/connectors/slack/test` | Send a test message (`{text}`). |
| `POST /v1/connectors/stripe/webhook/{tenant_id}` | Public. Stripe posts signed events here. |
| `GET /v1/billing` | Billing state from the last Stripe subscription event. |
| `POST /v1/mcp` | Model Context Protocol endpoint (JSON-RPC 2.0 over HTTP). |

## Kinds

- **bank_feed**: config `feed_url` (public https; http/local only with
  `FLOW_WEBHOOK_ALLOW_PRIVATE=1` in tests), optional `bank_account_id`,
  `stmt_balance_cents`. Secret is sent as `Authorization: Bearer ...`.
  The CSV needs columns `date, description, amount_cents` (or debit/credit).
  Each sync creates a reconciliation and imports the lines with the normal
  rules and matching.
- **stripe**: secret is the Stripe webhook signing secret (`whsec_...`).
  Events are verified with `Stripe-Signature` (HMAC-SHA256, 5-minute
  tolerance), stored once in `billing_events`, and subscription events update
  `tenant_billing` (customer, plan, status, period end). Retries are
  idempotent by event id.
- **slack**: secret is the incoming webhook URL. Only the test route sends
  today; connect it to alerts from Settings. The URL is validated as a public
  https URL.
- **google_workspace**: config `admin_email` and optional `domain`. Secret is
  the service account JSON key with domain-wide delegation for
  `https://www.googleapis.com/auth/admin.directory.user.readonly`. Sync adds
  active users that have no employee with that email. It never changes or
  deletes an existing employee.

## MCP access

`POST /v1/mcp` speaks MCP Streamable HTTP (JSON-RPC 2.0). It uses normal API
auth: `Authorization: Bearer flow_sk_...` or a session. Tenant isolation,
roles, permissions and key scopes apply to every call. Only read tools are
exposed:

- `list_employees` (needs `people.read`, sensitive fields follow permissions)
- `trial_balance` (needs `finance.read`)
- `list_invoices` (needs `finance.read`)

Methods: `initialize`, `notifications/initialized`, `ping`, `tools/list`,
`tools/call`. Agent API keys still cannot write.

## Not yet proven

External vendor accounts are needed before launch: Stripe test webhook,
Google Workspace directory sync, a real Slack workspace and a real bank feed
URL. Until then the code paths are covered by unit and DB tests only
(signature, duplicate events, billing update, bank CSV import, JWT build).
