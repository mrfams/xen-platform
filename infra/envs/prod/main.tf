terraform {
  required_version = ">= 1.6"
  required_providers {
    google = {
      source  = "hashicorp/google"
      version = "~> 6.0"
    }
  }
  # Use a versioned GCS bucket for shared state. Create it once, then uncomment.
  # backend "gcs" {
  #   bucket = "xeem-tfstate-prod"
  #   prefix = "prod"
  # }
}

provider "google" {
  project = var.project_id
  region  = var.region
}

locals {
  services = {
    api    = { port = 8080, min = 2, max = 50, memory = "1Gi", cpu = "1", health = "/readyz" }
    agent  = { port = 8199, min = 1, max = 30, memory = "1Gi", cpu = "1", health = "/healthz" }
    web    = { port = 3000, min = 1, max = 20, memory = "512Mi", cpu = "1", health = "/" }
    admin  = { port = 3100, min = 0, max = 5, memory = "512Mi", cpu = "1", health = "/" }
  }
}

resource "google_artifact_registry_repository" "flow" {
  location      = var.region
  repository_id = "flow"
  format        = "DOCKER"
  description   = "Xeem container images"
}

# ---- Service accounts ----

resource "google_service_account" "api" {
  account_id   = "xeem-api"
  display_name = "Xeem API"
}
resource "google_service_account" "agent" {
  account_id   = "xeem-agent"
  display_name = "Xeem agent"
}
resource "google_service_account" "web" {
  account_id   = "xeem-web"
  display_name = "Xeem web"
}

# ---- Secrets: containers only. Add versions with gcloud (see SECRETS.md). ----

locals {
  api_secrets = [
    "DATABASE_URL", "JWT_SECRET", "XEEM_INTERNAL_SECRET", "RESEND_API_KEY",
    "TRIGGER_SECRET_KEY", "UPSTASH_REDIS_REST_URL", "UPSTASH_REDIS_REST_TOKEN",
    "SENTRY_DSN", "XEEM_OIDC_SECRET",
  ]
  agent_secrets = [
    "DATABASE_URL", "ANTHROPIC_API_KEY", "OPENAI_API_KEY", "GOOGLE_API_KEY",
    "DEEPSEEK_API_KEY", "R2_ACCOUNT_ID", "R2_ACCESS_KEY_ID", "R2_SECRET_ACCESS_KEY",
    "R2_BUCKET", "SENTRY_DSN_AGENT", "LANGFUSE_PUBLIC_KEY", "LANGFUSE_SECRET_KEY",
  ]
}
resource "google_secret_manager_secret" "api" {
  for_each  = toset(local.api_secrets)
  secret_id = "xeem-${lower(replace(each.value, "_", "-"))}"
  replication { auto {} }
}
resource "google_secret_manager_secret" "agent" {
  for_each  = toset(local.agent_secrets)
  secret_id = "xeem-${lower(replace(each.value, "_", "-"))}"
  replication { auto {} }
}
resource "google_secret_manager_secret_iam_member" "api_reader" {
  for_each  = google_secret_manager_secret.api
  secret_id = each.value.id
  role      = "roles/secretmanager.secretAccessor"
  member    = "serviceAccount:${google_service_account.api.email}"
}
resource "google_secret_manager_secret_iam_member" "agent_reader" {
  for_each  = google_secret_manager_secret.agent
  secret_id = each.value.id
  role      = "roles/secretmanager.secretAccessor"
  member    = "serviceAccount:${google_service_account.agent.email}"
}

# ---- Cloud Run services ----

locals {
  api_secret_map   = { for k in local.api_secrets : k => google_secret_manager_secret.api[k].secret_id }
  agent_secret_map = { for k in local.agent_secrets : k => google_secret_manager_secret.agent[k].secret_id }
}

module "api" {
  source          = "../../modules/cloudrun"
  name            = "xeem-api"
  location        = var.region
  image           = "${var.region}-docker.pkg.dev/${var.project_id}/xeem/xeem-api:${var.image_tag}"
  service_account = google_service_account.api.email
  ports           = local.services.api.port
  min_instances   = local.services.api.min
  max_instances   = local.services.api.max
  memory          = local.services.api.memory
  cpu             = local.services.api.cpu
  health_path     = local.services.api.health
  env = {
    ENV                   = "production"
    PORT                  = "8080"
    APP_URL               = var.web_url
    CORS_ALLOWED_ORIGINS  = var.web_url
    RUN_MIGRATIONS        = "false"
    SENTRY_RELEASE        = var.image_tag
    OTEL_EXPORTER_OTLP_ENDPOINT = var.otlp_endpoint
    XEEM_FILING_ENABLED   = "false"
    XEEM_MFA_REQUIRED_FOR_PRIVILEGED = "true"
  }
  secrets = local.api_secret_map
  depends_on = [google_secret_manager_secret_iam_member.api_reader]
}

module "agent" {
  source          = "../../modules/cloudrun"
  name            = "xeem-agent"
  location        = var.region
  image           = "${var.region}-docker.pkg.dev/${var.project_id}/xeem/xeem-agent:${var.image_tag}"
  service_account = google_service_account.agent.email
  ports           = local.services.agent.port
  min_instances   = local.services.agent.min
  max_instances   = local.services.agent.max
  memory          = local.services.agent.memory
  cpu             = local.services.agent.cpu
  env = {
    ENV              = "production"
    AGENT_PORT       = "8199"
    XEEM_API_URL     = var.api_url
    WEB_ORIGIN       = var.web_url
    LANGFUSE_HOST    = "https://cloud.langfuse.com"
    SENTRY_RELEASE   = var.image_tag
  }
  secrets    = local.agent_secret_map
  depends_on = [google_secret_manager_secret_iam_member.agent_reader]
}

module "web" {
  source          = "../../modules/cloudrun"
  name            = "xeem-web"
  location        = var.region
  image           = "${var.region}-docker.pkg.dev/${var.project_id}/xeem/xeem-web:${var.image_tag}"
  service_account = google_service_account.web.email
  ports           = local.services.web.port
  min_instances   = local.services.web.min
  max_instances   = local.services.web.max
  memory          = local.services.web.memory
  cpu             = local.services.web.cpu
  health_path     = local.services.web.health
}

module "admin" {
  source          = "../../modules/cloudrun"
  name            = "xeem-admin"
  location        = var.region
  image           = "${var.region}-docker.pkg.dev/${var.project_id}/xeem/xeem-admin:${var.image_tag}"
  service_account = google_service_account.web.email
  ports           = local.services.admin.port
  min_instances   = local.services.admin.min
  max_instances   = local.services.admin.max
  memory          = local.services.admin.memory
  cpu             = local.services.admin.cpu
  health_path     = local.services.admin.health
}

# Custom domains: map app.example.com -> xeem-web, api.example.com -> xeem-api,
# agent.example.com -> xeem-agent with `gcloud run domain-mappings create` or a
# global HTTPS load balancer. TLS is automatic on Cloud Run domains.
