alter table fiscal_periods add column if not exists closed_by uuid;
alter table fiscal_periods add column if not exists closed_at timestamptz;
alter table fiscal_periods add column if not exists reopened_by uuid;
alter table fiscal_periods add column if not exists reopened_at timestamptz;
alter table fiscal_periods add column if not exists close_checklist jsonb not null default '{}'::jsonb;
alter table fiscal_periods add column if not exists approval_status text not null default '';
alter table fiscal_periods add column if not exists is_future boolean not null default false;
create table if not exists close_runs (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  period_id uuid, status text not null default 'draft', created_at timestamptz not null default now());
create table if not exists close_tasks (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  close_run_id uuid, task_key text not null default '', status text not null default 'open', owner_id uuid, created_at timestamptz not null default now());
create table if not exists close_checklists (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  period_id uuid, item text not null default '', required boolean not null default true, created_at timestamptz not null default now());
create table if not exists close_approvals (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  period_id uuid, approver_id uuid, status text not null default 'pending', created_at timestamptz not null default now());
create table if not exists close_exceptions (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  period_id uuid, kind text not null default '', status text not null default 'open', detail jsonb not null default '{}'::jsonb, created_at timestamptz not null default now());
create table if not exists close_reconciliations (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  period_id uuid, account_code text not null default '', balance_cents bigint not null default 0, status text not null default 'open', created_at timestamptz not null default now());
create table if not exists close_adjustments (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  period_id uuid, journal_id uuid, amount_cents bigint not null default 0, created_at timestamptz not null default now());
create table if not exists close_evidence (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  close_run_id uuid, file_ref text not null default '', created_at timestamptz not null default now());
create table if not exists close_signoffs (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  close_run_id uuid, role text not null default '', signed_by uuid, created_at timestamptz not null default now());
create table if not exists close_notifications (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  period_id uuid, message text not null default '', created_at timestamptz not null default now());
create table if not exists close_audit_trail (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  period_id uuid, action text not null default '', detail jsonb not null default '{}'::jsonb, created_at timestamptz not null default now());
create table if not exists close_schedules (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  period_id uuid, due_on date, owner_id uuid, created_at timestamptz not null default now());
create table if not exists close_notes (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  period_id uuid, note text not null default '', created_at timestamptz not null default now());
create table if not exists close_reopen_requests (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  period_id uuid, reason text not null default '', status text not null default 'pending', created_at timestamptz not null default now());
create table if not exists close_agent_runs (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  status text not null default 'pending', detail jsonb not null default '{}'::jsonb, created_at timestamptz not null default now());
create table if not exists close_agent_proposals (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  period_id uuid, status text not null default 'pending', detail jsonb not null default '{}'::jsonb, created_at timestamptz not null default now());
create table if not exists close_agent_reviews (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  period_id uuid, status text not null default 'open', created_at timestamptz not null default now());
create table if not exists close_control_tests (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  period_id uuid, control_key text not null default '', result text not null default 'pending', created_at timestamptz not null default now());
create table if not exists close_reports (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  period_id uuid, report_type text not null default '', payload jsonb not null default '{}'::jsonb, created_at timestamptz not null default now());
create table if not exists close_retention (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  period_id uuid, retained_until date, created_at timestamptz not null default now());
create table if not exists close_backup_runs (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  period_id uuid, status text not null default 'completed', created_at timestamptz not null default now());
create table if not exists close_lock_events (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  period_id uuid, event text not null default '', created_at timestamptz not null default now());
