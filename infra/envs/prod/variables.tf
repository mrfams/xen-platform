variable "project_id" {
  type        = string
  description = "Google Cloud project ID"
}
variable "region" {
  type        = string
  default     = "europe-west1"
  description = "Primary EU region (Ireland) for v1"
}
variable "image_tag" {
  type        = string
  description = "Image tag to deploy, e.g. a git SHA or release tag"
}
variable "web_url" {
  type        = string
  description = "Public URL of the web app, e.g. https://app.flow.example"
}
variable "api_url" {
  type        = string
  description = "Public URL of the API, e.g. https://api.flow.example"
}
variable "otlp_endpoint" {
  type        = string
  description = "OTLP/HTTP base URL for traces (empty = no export)"
  default     = ""
}
variable "alert_email" {
  type        = string
  description = "Email address for v1 alerts (empty = no email channel)"
  default     = ""
}
