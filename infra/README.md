# Flow infrastructure (Terraform)

Target: Google Cloud Run in the EU (europe-west1) for API, agent, web and
admin web. Neon Postgres, Upstash Redis, Cloudflare R2 and Resend stay as
managed services. All runtime secrets live in Google Secret Manager.

## Layout

- `modules/cloudrun` — one Cloud Run service with Secret Manager env vars,
  autoscaling, liveness probe and a dedicated service account.
- `envs/prod` — production wiring (Artifact Registry, service accounts,
  secret containers, Cloud Run services, public invoker bindings).
- `envs/staging` — copy of prod with staging names and a separate database
  (create after prod is proven).

## Use

```bash
cd infra/envs/prod
cp terraform.tfvars.example terraform.tfvars   # fill project id and image tags
terraform init
terraform plan
terraform apply
```

Before the first apply, create the secrets in Secret Manager (see
`docs/engineering/SECRETS.md`) and add values for each secret name listed in
`main.tf`. Terraform creates the secret containers and grants the service
account read access; it does not store secret values.

## State

Use a GCS backend in `backend.tf` (bucket with versioning and restricted
IAM). Do not commit `terraform.tfstate`.
