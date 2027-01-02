# Xeem Webhooks

Version: 1.0, 2026-12-27.

Xeem sends signed webhook events so external systems can react to tenant
events. Delivery is at least once. Receivers must treat `delivery_id` as the
idempotency key.

## Manage webhooks

- `POST /v1/webhooks` — body `{ "url": "https://...", "events": ["invoice.created"], "secret": "optional-16-plus-chars" }`.
  The URL must be public `https://` (no localhost, private IPs, or credentials
  in the URL). Events must be lowercase names like `invoice.created`, or `*`.
  If `secret` is empty, Xeem generates a 64-character hex secret. The response
  returns `{ "id": "...", "secret": "..." }` once. Store it safely.
- `GET /v1/webhooks` — list webhooks (secrets are never returned).
- `GET /v1/webhooks/deliveries` — recent deliveries with status, attempts, and last error.
- `POST /v1/webhooks/{event}/test` — queue a test event.
- `POST /v1/webhooks/deliveries/{id}/replay` — queue a failed delivery again.

Webhooks use the `accounting` module guard and need an API key or user with
the right permission. Read-only keys cannot create webhooks.

## Delivery request

```http
POST /your-endpoint HTTP/1.1
Content-Type: application/json
X-Xeem-Event: invoice.created
X-Xeem-Delivery-Id: 7f1c...
X-Xeem-Timestamp: 1798322760
X-Xeem-Signature: sha256=...

{"event":"invoice.created","delivery_id":"7f1c...","tenant_id":"...","data":{...}}
```

### Verify the signature

1. Read the raw request body bytes.
2. Read `X-Xeem-Timestamp` and `X-Xeem-Signature`.
3. Reject the request when the timestamp is older than 5 minutes (replay guard).
4. Compute `HMAC-SHA256(secret, timestamp + "." + raw_body)`.
5. Compare in constant time with the hex value after `sha256=`.

Node example:

```js
import crypto from "node:crypto";
export function verifyXeemWebhook(secret, timestamp, rawBody, header) {
  const age = Math.abs(Math.floor(Date.now() / 1000) - Number(timestamp));
  if (!Number.isFinite(age) || age > 300) return false;
  const expected = "sha256=" + crypto.createHmac("sha256", secret)
    .update(timestamp).update(".").update(rawBody).digest("hex");
  const a = Buffer.from(header || ""), b = Buffer.from(expected);
  return a.length === b.length && crypto.timingSafeEqual(a, b);
}
```

## Retries and dead letters

- Attempts: up to 5.
- Backoff after failures: 1 min, 5 min, 30 min, 2 h.
- After the 5th failure the delivery status becomes `failed`.
- Fix the receiver, then call replay to set it back to `pending` with a fresh
  attempt count.

## Security rules

- Only public `https` targets are accepted at create time.
- At dial time the host is resolved and every address must be public. Private,
  loopback, link-local, carrier-grade NAT, and benchmark ranges are refused,
  so DNS rebinding cannot reach internal services.
- `XEEM_WEBHOOK_ALLOW_PRIVATE=1` exists only for local tests and is rejected
  when `ENV=production`.
- Each retry signs again with a new timestamp.

## Events

| Event | When | Payload fields |
| --- | --- | --- |
| `invoice.created` | A sales invoice is created | `invoice_id`, `number`, `customer_name`, `total_cents` |
| `invoice.payment` | A payment is recorded against an invoice | `invoice_id`, `amount_cents`, `date`, `method` |
| `invoice.paid` | The invoice balance reaches zero | `invoice_id` |
| `journal.posted` | Any journal is posted (manual, invoice, payment, payroll) | `journal_id`, `number` |

Subscribe with exact event names or `*` (all events). Test events are sent
through `POST /v1/webhooks/{event}/test`. More events are added in later
releases; receivers must ignore unknown event names and unknown fields.

## Limits

- Payloads are small JSON objects. Do not put secrets in them.
- The receiver must answer `2xx` within 10 seconds.
- A slow or failing receiver never blocks the API request that raised the event;
delivery happens in the background worker.
