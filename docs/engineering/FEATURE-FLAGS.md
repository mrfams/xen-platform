# Feature flags and kill switches

Feature flags are stored in `app_feature_flags`. Each flag is global
(`tenant_id` is null) or set for one tenant. A tenant row overrides the global
row for the same key.

## API

- `GET /v1/feature-flags` lists global flags plus the caller tenant's flags.
  `in_rollout` shows the answer for the caller tenant right now.
- `GET /v1/feature-flags/{key}` evaluates one flag for the caller tenant.
  A missing flag returns `enabled: false`.
- `POST /v1/feature-flags` sets a flag. It needs the admin role. Global flags
  need the owner role. `rollout_bps` is 0 to 10000 (basis points; 10000 is
  100 percent). If omitted it defaults to 10000. Every change writes an
  `audit_log` row with action `feature_flag.set` and the before and after
  values.

Evaluation: the flag must be `enabled`, and the tenant must fall inside the
rollout bucket. The bucket is a stable hash of tenant ID and key, so a tenant
does not flip between calls and does not need a session store.

## Risky feature kill switches

These built-in flags default to on. Set `enabled: false` on the tenant or
global row to turn the feature off. The endpoint returns HTTP 503 with code
`feature_disabled`.

| Key | Gates |
| --- | --- |
| `imports.csv` | `POST /v1/imports/csv` |
| `webhooks.outbound` | `POST /v1/webhooks/deliveries/{id}/replay` and `POST /v1/webhooks/{event}/test` |

When a gated feature has no row, it is allowed. That makes shipping a gate a
no-op until an operator sets the flag.

## Notes

- The platform admin app also has a table called `feature_flags`. The app API
  does not read or write that table. The migration copies old app rows when
  the old table has the app shape and leaves the admin table alone.
- To roll out a risky change: set a global flag to 10 percent
  (`rollout_bps: 1000`) or to one pilot tenant, watch errors, then raise the
  value or set 10000. To stop a problem fast, set `enabled: false`.
