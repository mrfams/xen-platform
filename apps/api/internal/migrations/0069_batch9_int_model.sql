create table if not exists integration_runs (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  kind text not null default '', status text not null default 'completed', detail jsonb not null default '{}'::jsonb, created_at timestamptz not null default now());
create table if not exists integration_imports (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  source text not null default '', status text not null default 'completed', created_at timestamptz not null default now());
create table if not exists integration_exports (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  target text not null default '', status text not null default 'completed', created_at timestamptz not null default now());
create table if not exists integration_mappings (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  source_field text not null default '', target_field text not null default '', created_at timestamptz not null default now());
create table if not exists integration_errors (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  integration_id uuid, message text not null default '', status text not null default 'open', created_at timestamptz not null default now());
create table if not exists integration_webhooks (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  url text not null default '', event text not null default '', status text not null default 'active', created_at timestamptz not null default now());
create table if not exists integration_events (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  event_type text not null default '', payload jsonb not null default '{}'::jsonb, created_at timestamptz not null default now());
create table if not exists integration_audit (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  action text not null default '', detail jsonb not null default '{}'::jsonb, created_at timestamptz not null default now());
create table if not exists integration_retries (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  integration_id uuid, attempt int not null default 1, status text not null default 'pending', created_at timestamptz not null default now());
create table if not exists integration_conflicts (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  entity text not null default '', status text not null default 'open', detail jsonb not null default '{}'::jsonb, created_at timestamptz not null default now());
create table if not exists integration_staging (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  payload jsonb not null default '{}'::jsonb, status text not null default 'pending', created_at timestamptz not null default now());
create table if not exists integration_validation (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  entity text not null default '', result text not null default 'pending', detail jsonb not null default '{}'::jsonb, created_at timestamptz not null default now());
create table if not exists integration_transformations (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  name text not null default '', rule jsonb not null default '{}'::jsonb, created_at timestamptz not null default now());
create table if not exists integration_schedules (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  name text not null default '', cron text not null default '', created_at timestamptz not null default now());
create table if not exists integration_logs (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  level text not null default 'info', message text not null default '', created_at timestamptz not null default now());
create table if not exists integration_dead_letters (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  payload jsonb not null default '{}'::jsonb, reason text not null default '', created_at timestamptz not null default now());
create table if not exists integration_security (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  key_name text not null default '', status text not null default 'active', created_at timestamptz not null default now());
create table if not exists integration_version (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  version text not null default '', created_at timestamptz not null default now());
create table if not exists integration_batch_runs (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  batch_key text not null default '', status text not null default 'completed', created_at timestamptz not null default now());
create table if not exists integration_recovery (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  status text not null default 'completed', detail jsonb not null default '{}'::jsonb, created_at timestamptz not null default now());
create table if not exists integration_metrics (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  metric text not null default '', value numeric not null default 0, created_at timestamptz not null default now());
create table if not exists integration_alerts (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  message text not null default '', severity text not null default 'info', created_at timestamptz not null default now());
create table if not exists integration_reconciliation (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  entity text not null default '', status text not null default 'open', created_at timestamptz not null default now());
create table if not exists integration_backups (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  status text not null default 'completed', created_at timestamptz not null default now());
create table if not exists integration_retention (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  entity text not null default '', days int not null default 0, created_at timestamptz not null default now());
create table if not exists integration_access (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  user_id uuid, permission text not null default '', created_at timestamptz not null default now());
create table if not exists integration_status (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  status text not null default 'healthy', created_at timestamptz not null default now());
create table if not exists integration_connectors (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  name text not null default '', status text not null default 'active', created_at timestamptz not null default now());
create table if not exists integration_endpoints (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  path text not null default '', method text not null default 'GET', created_at timestamptz not null default now());
create table if not exists integration_payloads (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  payload jsonb not null default '{}'::jsonb, created_at timestamptz not null default now());
create table if not exists integration_jobs (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  job_type text not null default '', status text not null default 'completed', created_at timestamptz not null default now());
create table if not exists integration_queues (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  queue_name text not null default '', status text not null default 'active', created_at timestamptz not null default now());
create table if not exists integration_workers (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  name text not null default '', status text not null default 'active', created_at timestamptz not null default now());
create table if not exists integration_failover (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  status text not null default 'active', created_at timestamptz not null default now());
create table if not exists integration_rollback (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  status text not null default 'completed', created_at timestamptz not null default now());
create table if not exists integration_validation_rules (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  name text not null default '', rule jsonb not null default '{}'::jsonb, created_at timestamptz not null default now());
create table if not exists integration_notifications (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  message text not null default '', status text not null default 'sent', created_at timestamptz not null default now());
create table if not exists integration_reports (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  report_type text not null default '', payload jsonb not null default '{}'::jsonb, created_at timestamptz not null default now());
create table if not exists integration_diagnostics (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  detail jsonb not null default '{}'::jsonb, created_at timestamptz not null default now());
create table if not exists integration_health_checks (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  status text not null default 'healthy', created_at timestamptz not null default now());
create table if not exists integration_test_runs (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  status text not null default 'completed', created_at timestamptz not null default now());
create table if not exists integration_sanitization (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  detail jsonb not null default '{}'::jsonb, created_at timestamptz not null default now());
create table if not exists integration_encryption (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  algorithm text not null default 'aes', created_at timestamptz not null default now());
create table if not exists integration_signing (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  algorithm text not null default 'rsa', created_at timestamptz not null default now());
create table if not exists integration_rate_limits (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  limit_per_min int not null default 100, created_at timestamptz not null default now());
create table if not exists integration_throttling (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  status text not null default 'active', created_at timestamptz not null default now());
create table if not exists integration_caching (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  key_name text not null default '', value jsonb not null default '{}'::jsonb, created_at timestamptz not null default now());
create table if not exists integration_tracing (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  trace_id text not null default '', created_at timestamptz not null default now());
create table if not exists integration_logging (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  level text not null default 'info', message text not null default '', created_at timestamptz not null default now());
create table if not exists integration_monitoring (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  status text not null default 'healthy', created_at timestamptz not null default now());
create table if not exists integration_billing (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  amount_cents bigint not null default 0, created_at timestamptz not null default now());
create table if not exists integration_subscriptions (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  name text not null default '', status text not null default 'active', created_at timestamptz not null default now());
create table if not exists integration_tenants (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  name text not null default '', created_at timestamptz not null default now());
create table if not exists integration_users (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  user_id uuid, role text not null default '', created_at timestamptz not null default now());
create table if not exists integration_roles (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  name text not null default '', permissions jsonb not null default '[]'::jsonb, created_at timestamptz not null default now());
create table if not exists integration_permissions (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  name text not null default '', created_at timestamptz not null default now());
create table if not exists integration_audit_trail (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  action text not null default '', detail jsonb not null default '{}'::jsonb, created_at timestamptz not null default now());
create table if not exists integration_change_log (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  entity text not null default '', change text not null default '', created_at timestamptz not null default now());
create table if not exists integration_sync_state (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  entity text not null default '', last_sync_at timestamptz, status text not null default 'idle', created_at timestamptz not null default now());
