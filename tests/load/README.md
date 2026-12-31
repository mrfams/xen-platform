# Flow Load and Capacity Tests (item 3.4)

Tool: k6 (`https://k6.io`). Scripts live in `tests/load/k6/`.

## Tiers

| Tier | Target | How |
| --- | --- | --- |
| Small org | 10 tenants, 10–100 users, p95 < 300ms, 0 errors | `k6 run -e VUS=20 -e DURATION=5m tests/load/k6/api.js` against staging |
| Mid | 10,000 tenants simulated (signup, login, list, payroll calc, chat) | `-e VUS=200 -e DURATION=15m`; seeded data via `apps/api/cmd/seed` |
| Scale | 100,000+ tenants data shape | Query plans on seeded data; index review; partition audit (`EXPLAIN ANALYZE` on top queries) |
| Soak | 6–24h for leaks and pool exhaustion | `-e VUS=30 -e DURATION=6h`; watch `flow_db_pool_*` and RSS |

## Run and record

1. Run against staging, never production (unless an approved test window).
2. Save the k6 summary to `docs/engineering/load/<date>-<tier>.md`.
3. Record: p50/p95/p99, error rate, RPS, DB pool usage, CPU/memory.
4. Any regression against the previous baseline blocks release.

## Noisy neighbour (item 6.7)

`tests/load/k6/noisy-neighbour.js` signs up two tenants. One tenant sends heavy
traffic to `/v1/employees`. The other tenant sends a few normal reads.

Pass: the quiet tenant stays at p95 < 400ms with failed rate < 1%. The noisy
tenant may get 429 or 403 from rate limits. The script prints how many noisy
requests were throttled. A zero count means rate limits may be off in that
environment.

```sh
k6 run -e BASE_URL=https://api.staging.example tests/load/k6/noisy-neighbour.js
```

## Status

Scripts drafted 2026-12-26. No run recorded yet: staging environment and
Upstash keys are not set up. OPEN until first report is committed.
