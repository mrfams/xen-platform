# Flow SLO, SLI, and Error Budget policy (item 2.7)

Version: 1.0-draft, 2026-12-26. Owner: CTO. Review: monthly.

## Service Level Indicators and Objectives (v1)

| Service | SLI | Target | Window |
| --- | --- | --- | --- |
| API availability | non-5xx responses / all requests | 99.9% | 30 days rolling |
| API latency | p95 of read requests | < 300 ms | 30 days |
| API latency | p95 of write requests | < 800 ms | 30 days |
| Agent chat | successful chat turns / all turns | 99.5% | 30 days |
| Login | successful logins / attempts | 99.5% | 30 days |
| Web | pages serving 2xx/3xx | 99.9% | 30 days |
| Background jobs (outbox) | jobs processed < 5 min after enqueue | 99% | 24 hours |
| Backups | successful restore drill | 100% monthly | 30 days |

## Error budget policy

- Error budget = 100% - SLO. For 99.9% in 30 days: about 43 minutes.
- Burn rate > 14.4x for 1 hour (2% of monthly budget in 1h) = page on-call.
- Burn rate > 6x for 6 hours (5% of budget) = ticket to CTO next day.
- When 50% of the monthly budget is used: feature work slows; reliability
  fixes come first until burn rate is back to normal.
- When 100% is used: freeze risky deploys until review with CTO; only fixes
  and rollbacks ship.

## Customer SLA tiers (draft, legal review needed)

- Standard: 99.5% monthly uptime; support by email, 1 business day.
- Business: 99.9% monthly uptime; support 8x5 with 4-hour response.
- Enterprise: 99.9% with 99.95% target; 24x7 for SEV1; 1-hour response;
  DPA + security addendum.

SLA credits: 10% of monthly fee for each full 0.5% below target up to 50%.
Legal review is open (item 4.7).

## Measurement

- Source: `/metrics` RED metrics scraped every 60s + Cloud Run request
  metrics in Cloud Monitoring. Uptime checks from two regions.
- OPEN: SLO dashboard live and reviewed (needs Grafana Cloud / Cloud
  Monitoring keys).
