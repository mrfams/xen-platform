# Flow Service Level Agreement (Template)

Version: 1.0-draft, 2026-12-26. Needs legal review before customer use.

## 1. Uptime commitment

Monthly uptime is measured per calendar month over the production web
application and API:

| Plan | Monthly uptime |
| --- | --- |
| Standard | 99.5% |
| Business | 99.9% |
| Enterprise | 99.9% (target 99.95%) |

Uptime = (total minutes in month minus unavailable minutes) / total minutes.
"Unavailable" means the production API returns 5xx on over 50% of requests
in 5 consecutive one-minute samples, excluding:
- scheduled maintenance announced 48 hours ahead;
- customer misuse, suspension, or customer-side network issues;
- force majeure;
- third-party services outside Flow's control? No — subprocessor outages
  count against Flow unless caused by force majeure.

## 2. Support response

| Severity | Example | Business | Enterprise |
| --- | --- | --- | --- |
| SEV1 | Service down, data breach, no workaround | 4 business hours | 1 hour, 24x7 |
| SEV2 | Major feature down, workaround hard | 8 business hours | 4 hours |
| SEV3 | Minor issue | 2 business days | 1 business day |
| SEV4 | Question or request | 3 business days | 2 business days |

## 3. Service credits

If monthly uptime falls below the target, Customer may request credits:
- 10% of monthly fee for each full 0.5% below target, up to 50%.
- Credits are applied to the next invoice and are the only remedy for
  missed uptime.
- Request within 30 days after the month ends, with affected times.

## 4. Exclusions and changes

- Flow may update this SLA with 30 days notice; changes do not apply
  retroactively.
- Emergency maintenance may be done without notice to protect security or
  availability, counted as unavailable only if it exceeds 30 minutes.
