# Xeem Vendor and Subprocessor Register

Version: 1.0-draft. Review: yearly and on any vendor incident.
Owner: CTO. Public subprocessor list: publish from this register after
legal review (item 4.7).

| Vendor | Purpose | Data categories | Criticality | DPA | Security report | Review date |
| --- | --- | --- | --- | --- | --- | --- |
| Neon | Managed Postgres | All tenant data | Critical | Pending | Pending | (set) |
| Upstash | Redis rate limits | IP, tenant ID, path counts (no PII payload) | High | Pending | Pending | (set) |
| Google Cloud | Cloud Run hosting, Secret Manager | Runtime data in memory, secrets | Critical | Pending | Google SOC 2/ISO public | (set) |
| Cloudflare R2 | File storage | Uploaded files | High | Pending | Pending | (set) |
| Resend | Transactional email | Email address, message body | High | Pending | Pending | (set) |
| Trigger.dev | Background jobs | Job payloads (tenant IDs, amounts) | Medium | Pending | Pending | (set) |
| Anthropic / OpenAI / Google / DeepSeek | LLM inference (one or more) | Chat prompts, tool results (tenant context) | High | Pending | Pending | (set) |
| Sentry | Error tracking | Error text, request ID, release, path | Medium | Pending | Pending | (set) |
| Langfuse | LLM traces and cost | Prompts, outputs, model, latency | Medium | Pending | Pending | (set) |
| Stripe | Billing (D7) | Billing contact, payment metadata | High | Pending | Stripe SOC 2 public | (set) |
| Vanta / Drata | Compliance automation (deferred D5) | Control evidence | Medium | N/A yet | Pending | deferred |
| Pen test firm | Annual penetration test (1.11) | Test artefacts | Medium | N/A yet | Pending | not started |

## Rules

- No production customer data may flow to a vendor before a DPA is signed.
- AI providers must be under a data-processing agreement with no training
  on customer data, or processing must be configured off.
- Keep this table current before publishing the trust page.
