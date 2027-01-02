# Cloud Monitoring alert policies for Xeem production (item 2.5).
# Email channel for v1; swap or add PagerDuty when that account exists.
# Apply after the Cloud Run services exist.

variable "alert_email" {
  type        = string
  description = "Email address for v1 alert notifications"
  default     = ""
}

resource "google_monitoring_notification_channel" "email" {
  count        = var.alert_email == "" ? 0 : 1
  display_name = "Xeem CTO email"
  type         = "email"
  labels = {
    email_address = var.alert_email
  }
}

locals {
  channels = var.alert_email == "" ? [] : [google_monitoring_notification_channel.email[0].name]
}

# API 5xx ratio above 2% for 5 minutes.
resource "google_monitoring_alert_policy" "api_5xx" {
  display_name = "Xeem API 5xx rate > 2% (5m)"
  combiner     = "OR"
  conditions {
    display_name = "Cloud Run xeem-api 5xx ratio"
    condition_threshold {
      filter          = "resource.type=\"cloud_run_revision\" AND resource.labels.service_name=\"xeem-api\" AND metric.type=\"run.googleapis.com/request_count\" AND metric.labels.response_code_class=\"5xx\""
      comparison      = "COMPARISON_GT"
      threshold_value = 0.02
      duration        = "300s"
      aggregations {
        alignment_period   = "60s"
        per_series_aligner = "ALIGN_RATE"
      }
    }
  }
  notification_channels = local.channels
  documentation {
    content  = "API returns 5xx. Open docs/engineering/RUNBOOK.md > Incident quick steps. Check Cloud Logging for xeem-api errors and recent deploy."
  }
}

# API p95 latency above 1 second for 10 minutes.
resource "google_monitoring_alert_policy" "api_latency" {
  display_name = "Xeem API p95 latency > 1s (10m)"
  combiner     = "OR"
  conditions {
    display_name = "Cloud Run xeem-api request latency p95"
    condition_threshold {
      filter          = "resource.type=\"cloud_run_revision\" AND resource.labels.service_name=\"xeem-api\" AND metric.type=\"run.googleapis.com/request_latencies\""
      comparison      = "COMPARISON_GT"
      threshold_value = 1000
      duration        = "600s"
      aggregations {
        alignment_period   = "60s"
        per_series_aligner = "ALIGN_PERCENTILE_95"
      }
    }
  }
  notification_channels = local.channels
  documentation {
    content = "API is slow. Check DB pool (xeem_db_pool_acquired_conns), Upstash latency, slow queries, and Cloud Run CPU/memory. Runbook: docs/engineering/RUNBOOK.md."
  }
}

# Uptime check on /healthz from multiple regions.
resource "google_monitoring_uptime_check_config" "api_health" {
  display_name     = "Xeem API /healthz"
  timeout          = "10s"
  period           = "60s"
  selected_regions = ["USA_VA", "EUROPE_WEST_2", "ASIA_SINGAPORE"]

  http_check {
    path         = "/healthz"
    port         = 443
    use_ssl      = true
    validate_ssl = true
  }

  monitored_resource {
    type = "uptime_url"
    labels = {
      project_id = var.project_id
      host       = replace(var.api_url, "https://", "")
    }
  }
}

resource "google_monitoring_alert_policy" "api_uptime" {
  display_name = "Xeem API uptime check failing"
  combiner     = "OR"
  conditions {
    display_name = "Uptime check failed"
    condition_threshold {
      filter          = "metric.type=\"monitoring.googleapis.com/uptime_check/check_passed\" AND resource.type=\"uptime_url\" AND metric.labels.check_id=\"${google_monitoring_uptime_check_config.api_health.uptime_check_id}\""
      comparison      = "COMPARISON_LT"
      threshold_value = 1
      duration        = "120s"
      aggregations {
        alignment_period     = "120s"
        per_series_aligner   = "ALIGN_NEXT_OLDER"
        cross_series_reducer = "REDUCE_COUNT_FALSE"
        group_by_fields      = ["resource.label.host"]
      }
    }
  }
  notification_channels = local.channels
  documentation {
    content = "API /healthz is down. Check Cloud Run status, DB availability (Neon), recent deploy, then run restore/rollback per docs/engineering/RUNBOOK.md."
  }
}

# Web uptime check.
resource "google_monitoring_uptime_check_config" "web_home" {
  display_name     = "Xeem web /"
  timeout          = "10s"
  period           = "60s"
  selected_regions = ["USA_VA", "EUROPE_WEST_2"]

  http_check {
    path         = "/"
    port         = 443
    use_ssl      = true
    validate_ssl = true
  }

  monitored_resource {
    type = "uptime_url"
    labels = {
      project_id = var.project_id
      host       = replace(var.web_url, "https://", "")
    }
  }
}

# Synthetic check schedule (tools/synthetic-check.mjs) runs from GitHub
# Actions cron against staging/prod and reports failures to the same email
# channel by opening an issue or calling the status page webhook.
