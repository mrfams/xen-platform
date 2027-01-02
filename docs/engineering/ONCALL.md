# Xeem Alerts and On-Call (item 2.5)

Version: 1.0-draft, 2026-12-26. Owner: CTO.

## Alerts (source of truth: `infra/envs/prod/alerts.tf`)

| Alert | Condition | Severity | Runbook link |
| --- | --- | --- | --- |
| API 5xx rate | Cloud Run xeem-api 5xx / total > 2% for 5 min | SEV1 page | `RUNBOOK.md` > Incident quick steps |
| API p95 latency | p95 > 1s for 10 min | SEV2 page | `RUNBOOK.md` > Scaling and DB |
| Uptime check | `/healthz` fails from 2 regions | SEV1 page | `RUNBOOK.md` > Incident quick steps |
| DB pool saturation | `xeem_db_pool_acquired_conns` / total > 0.9 for 10 min | SEV2 page | `RUNBOOK.md` > Restore drill |
| Outbox backlog | no `outbox processed` log for 30 min AND old pending rows | SEV2 ticket | `RUNBOOK.md` > Background jobs |
| Job dead letters (Trigger.dev) | any job fails after retries | SEV2 ticket | Trigger.dev dashboard |
| Auth failure spike | login 401 rate > 20% for 10 min | SEV2 ticket | `RUNBOOK.md` > Incident quick steps |
| AI error rate | agent 5xx > 5% for 10 min | SEV2 ticket | Agent logs in Cloud Logging |
| R2 storage errors | agent 5xx on file routes | SEV3 ticket | Cloudflare dashboards |
| Disk / TLS | cert expiry < 14 days | SEV3 ticket | Cloud Run domain check |

Every alert must include a link to its runbook and a runbook must exist.
Cloud Monitoring policies are in `infra/envs/prod/alerts.tf`; the email /
paging notification channel is set with `alert_email` in `terraform.tfvars`
and later swapped to PagerDuty when the account exists.

## Escalation

1. On-call engineer (primary): acknowledge SEV1/SEV2 within 15 minutes.
2. CTO (secondary) after 15 minutes with no ack, or for SEV1.
3. CEO for legal/PR/data-breach decisions.

## On-call rotation (v1)

One engineer (CTO) on call until the team grows. Rotation tool:
PagerDuty free tier or a shared calendar for the first months. Handover
every Monday: open incidents, alerts muted, upcoming risky changes.

## Drill record

- Date: (pending first drill)
- Alert tested:
- Time to phone/email:
- Runbook link worked: yes/no
- Notes:
