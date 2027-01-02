# Xeem Subprocessors (public list source)

Version: 1.0-draft, 2026-12-26. Published page: `/subprocessors`.
Keep this file and the web page in sync. Vendor details and review dates
live in `docs/compliance/VENDOR-REGISTER.md`.

| Provider | Purpose | Data | Region |
| --- | --- | --- | --- |
| Neon | Managed Postgres database | All workspace data | EU (primary) |
| Google Cloud | Cloud Run hosting, Secret Manager | Runtime data, secrets | EU (europe-west1) |
| Upstash | Redis for rate limits | IP address, tenant ID, path counts | EU |
| Cloudflare R2 | File storage | Uploaded chat files | EU |
| Resend | Service email delivery | Email address, message text | US / EU |
| Trigger.dev | Scheduled background jobs | Job payloads (tenant IDs, amounts) | EU / US |
| Anthropic, OpenAI, Google, DeepSeek | Chat and safety judge inference | Chat prompts and tool results needed for the task | US / EU |
| Sentry | Error tracking | Error text, request ID, release, path | US / EU |
| Langfuse | LLM traces, cost and quality | Prompts, model output, latency | EU |
| Stripe | Billing and payments | Billing contact, subscription and invoice metadata | US / EU |

Rules:
- Publish changes 30 days before a new subprocessor handles customer data
  (paid plans get email notice).
- Sign a DPA with each provider before it handles customer data.
- Remove providers from the list when no longer used, within 30 days.
