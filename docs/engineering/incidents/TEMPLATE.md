# Post-Incident Review Template (item 2.8)

Copy this file to `docs/engineering/incidents/YYYY-MM-DD-<short-title>.md`.

- Incident ID:
- Severity: SEV1 / SEV2 / SEV3 / SEV4
- Date and time (UTC):
- Author and reviewers:
- Customers affected (count, tenants, regions):

## Summary

Two or three plain sentences: what happened, for how long, and what fixed it.

## Impact

- User impact:
- Data impact (confidentiality, integrity, availability):
- Financial / contractual impact (SLA credits):
- Detection time and source (alert, customer report, internal):

## Timeline (UTC)

| Time | Event |
| --- | --- |
|  | Alert fired / incident declared |
|  | Cause identified |
|  | Mitigation applied |
|  | Service restored |
|  | Incident closed |

## Root cause

Technical cause and why existing controls did not prevent it. "Human
error" is not a root cause.

## What went well / What was hard

## Action items

| Action | Owner | Due date | Tracking link |
| --- | --- | --- | --- |
|  |  |  |  |

## Lessons for runbooks and alerts

- Runbook updated:
- Alert added or tuned:
- Test added to prevent repeat:
