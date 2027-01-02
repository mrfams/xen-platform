# Xeem Secrets and Key Rotation (item 1.9)

Rules:
- No secrets in git, in Docker images, or in `.env` files on servers.
- Production secrets live in Google Secret Manager. Cloud Run mounts them as
  env vars through Terraform secret references (`infra/envs/prod/main.tf`).
- Production startup fails closed: `config.Load` rejects missing or short
  `JWT_SECRET` / `XEEM_INTERNAL_SECRET`, missing Upstash REST credentials,
  and wildcard or localhost origins.
- CI runs `gitleaks` on every push. Do not bypass it.
- Secret values are never pasted in chat, tickets, or logs.

## Add or update a secret

```bash
printf '%s' "<value>" | gcloud secrets versions add xeem-<name> --data-file=-
```

Then redeploy the service (Cloud Run picks `latest` on new revision):
`gcloud run services update xeem-api --region=europe-west1`
or run the Terraform apply with a new `image_tag`.

## Rotation runbook

| Secret | Rotation | Steps | Impact |
| --- | --- | --- | --- |
| `JWT_SECRET` | yearly or on suspicion | Create new version; deploy API; verify login + existing sessions still OK (tokens are opaque DB sessions; secret is a signing/pepper guard) | Short rolling restart; no forced sign-out |
| `XEEM_INTERNAL_SECRET` | 90 days | 1) Generate 32+ random chars. 2) Add new Secret Manager version. 3) Update Trigger.dev job header to the new value. 4) Deploy API. 5) Old value stops working immediately | Worker calls fail until step 3+4 match; do step 3 within minutes |
| `UPSTASH_REDIS_REST_TOKEN` | 90 days | Create new token in Upstash; add new secret version; deploy; revoke old token | None (brief overlap possible) |
| `RESEND_API_KEY` | 90 days | Create new key in Resend; add version; deploy; delete old key | None |
| `ANTHROPIC/OPENAI/GOOGLE/DEEPSEEK_API_KEY` | 90 days | Create new key at provider; add version; deploy agent; delete old key | None |
| `R2_ACCESS_KEY_ID` / `R2_SECRET_ACCESS_KEY` | 90 days | Create new R2 API token; add versions; deploy agent; revoke old token | None |
| `SENTRY_DSN*` | on project change | Update secret/env; redeploy | Error reporting restarts |
| `LANGFUSE_PUBLIC_KEY` / `LANGFUSE_SECRET_KEY` | yearly | Create new key pair in Langfuse; add versions; deploy agent; revoke old | Trace gap of seconds |
| `DATABASE_URL` password | 90 days or on suspicion | Rotate password in Neon; update secret; redeploy API + agent + migrate job | Brief connection resets; use pooled URL |
| `ADMIN_SECRET_KEY` | on suspicion | Re-encrypts stored AI credentials; requires migration plan | Treat as high impact |
| `XEEM_OIDC_SECRET` | replaced by real OIDC (1.1) | Remove after 1.1 | — |

## Local development

`cp .env.example .env`. Development defaults are allowed only when
`ENV=development`. Never use production credentials on a laptop.

## Rotation drill (record after first run)

- Date:
- Secret rotated:
- Minutes to new value live:
- Errors seen:
- Verified by:
