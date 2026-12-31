# Load testing

Version: 1.0, 2026-12-27.

## Nightly baseline

`.github/workflows/nightly-load.yml` runs the k6 API scenario
(`tests/load/k6/api.js`) every night at 02:00 UTC against staging.

The job is off until the repository or staging environment sets:

- Variable `LOAD_TEST_ENABLED=true` (repository or `staging` environment).
- Secret `STAGING_BASE_URL` (for example `https://api.staging.example`).

A manual run can pass `base_url`, `vus`, and `duration` inputs. Inputs override
the secret URL for a one-off test.

## Thresholds

The k6 script fails the job when any threshold is missed:

- `http_req_failed < 1%`
- `http_req_duration p95 < 300 ms`
- `api_errors < 1%`

The baseline is a small org: 20 virtual users for 2 minutes. The script signs
up a new tenant per iteration, logs in, lists employees and pay runs, then logs
out. Use `VUS=200 DURATION=15m` for a mid-tier capacity check.

## Run locally

```bash
k6 run -e BASE_URL=http://localhost:8080 tests/load/k6/api.js
```

## Baselines to keep

- Record the k6 summary (p50, p95, p99, error rate) from each nightly run in the
  release ticket.
- Raise the VU count only after the last three nightly runs pass.
- A regression of more than 20% on p95 or any new error class is a release
  blocker until explained.
