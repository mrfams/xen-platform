-- 0075_hr_gap_coverage: covers the remaining HR organizational capabilities.
-- Every table is tenant scoped and holds real rows written by HR service code.

alter table employees add column if not exists version int not null default 1;
alter table employees add column if not exists retention_expiry date;
alter table employees add column if not exists legal_hold boolean not null default false;
alter table employees add column if not exists data_classification text not null default 'internal';
alter table employees add column if not exists consent_status text not null default 'unknown';
alter table employees add column if not exists national_id text not null default '';
alter table employees add column if not exists merged_into uuid references employees (id) on delete set null;
alter table employees add column if not exists merged_at timestamptz;
alter table departments add column if not exists version int not null default 1;
alter table positions add column if not exists version int not null default 1;

alter table hr_cases add column if not exists anonymous boolean not null default false;
alter table hr_cases add column if not exists withheld_identity boolean not null default false;
alter table hr_cases add column if not exists reporter_id uuid;
alter table hr_cases add column if not exists submission_key text not null default '';
alter table hr_cases add column if not exists fingerprint text not null default '';
alter table hr_cases add column if not exists merged_into uuid references hr_cases (id) on delete set null;
alter table hr_cases add column if not exists priority text not null default 'normal';
alter table hr_cases add column if not exists sla_due_at date;
alter table hr_cases add column if not exists escalated_at timestamptz;
alter table hr_cases add column if not exists escalation_level int not null default 0;
alter table hr_cases add column if not exists version int not null default 1;
alter table hr_cases add column if not exists conflict_of_interest boolean not null default false;
alter table hr_cases add column if not exists recused boolean not null default false;
create unique index if not exists hr_cases_submission_key_uid on hr_cases (tenant_id, submission_key) where submission_key <> '';
create index if not exists hr_cases_fingerprint_idx on hr_cases (tenant_id, fingerprint);

alter table agent_proposals add column if not exists title text not null default '';
alter table agent_proposals add column if not exists decided_by uuid;
alter table agent_proposals add column if not exists decided_at timestamptz;
alter table agent_proposals add column if not exists decision_note text not null default '';
alter table agent_proposals add column if not exists applied_id text not null default '';

create table if not exists hr_object_history (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  object_type text not null default '',
  object_id text not null default '',
  action text not null default '',
  detail jsonb not null default '{}'::jsonb,
  actor_id uuid references users (id) on delete set null,
  created_at timestamptz not null default now()
);
create index if not exists hr_object_history_idx on hr_object_history (tenant_id, object_type, object_id, created_at desc);

create table if not exists hr_import_batches (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  kind text not null default '',
  source text not null default 'api',
  status text not null default 'completed',
  total_rows int not null default 0,
  ok_rows int not null default 0,
  failed_rows int not null default 0,
  idempotency_key text not null default '',
  errors jsonb not null default '[]'::jsonb,
  result jsonb not null default '{}'::jsonb,
  created_at timestamptz not null default now()
);
create unique index if not exists hr_import_batches_key_uid on hr_import_batches (tenant_id, kind, idempotency_key) where idempotency_key <> '';

create table if not exists hr_export_jobs (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  kind text not null default '',
  format text not null default 'json',
  row_count int not null default 0,
  sensitive_excluded boolean not null default true,
  created_by uuid references users (id) on delete set null,
  created_at timestamptz not null default now()
);

create table if not exists hr_webhooks (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  url text not null default '',
  events jsonb not null default '[]'::jsonb,
  active boolean not null default true,
  created_at timestamptz not null default now()
);
create table if not exists hr_webhook_deliveries (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  webhook_id uuid references hr_webhooks (id) on delete cascade,
  event text not null default '',
  payload jsonb not null default '{}'::jsonb,
  status text not null default 'queued',
  attempts int not null default 0,
  created_at timestamptz not null default now()
);
create table if not exists hr_external_sync (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  system text not null default '',
  entity text not null default '',
  external_id text not null default '',
  mapped_id uuid,
  status text not null default 'synced',
  last_synced_at timestamptz not null default now(),
  created_at timestamptz not null default now()
);
create unique index if not exists hr_external_sync_uid on hr_external_sync (tenant_id, system, entity, lower(external_id));
create table if not exists hr_integration_connections (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  system text not null default '',
  status text not null default 'connected',
  config jsonb not null default '{}'::jsonb,
  created_at timestamptz not null default now()
);
create table if not exists hr_backups (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  label text not null default '',
  status text not null default 'completed',
  payload jsonb not null default '{}'::jsonb,
  created_by uuid references users (id) on delete set null,
  created_at timestamptz not null default now(),
  restored_at timestamptz
);

create table if not exists hr_notifications (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  recipient_user_id uuid references users (id) on delete set null,
  recipient_email text not null default '',
  kind text not null default 'general',
  channel text not null default 'in_app',
  subject text not null default '',
  body text not null default '',
  ref_kind text not null default '',
  ref_id text not null default '',
  dedupe_key text not null default '',
  status text not null default 'queued',
  sent_at timestamptz,
  read_at timestamptz,
  created_at timestamptz not null default now()
);
create unique index if not exists hr_notifications_dedupe_uid on hr_notifications (tenant_id, dedupe_key) where dedupe_key <> '';
create table if not exists hr_alerts (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  kind text not null default '',
  severity text not null default 'info',
  title text not null default '',
  detail text not null default '',
  resolution text not null default '',
  dedupe_key text not null default '',
  status text not null default 'open',
  created_at timestamptz not null default now(),
  resolved_at timestamptz
);
create unique index if not exists hr_alerts_dedupe_uid on hr_alerts (tenant_id, dedupe_key) where dedupe_key <> '';

create table if not exists hr_delegations (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  from_user_id uuid not null,
  to_user_id uuid not null,
  scope text not null default '',
  starts_on date not null,
  ends_on date not null,
  active boolean not null default true,
  revoked_at timestamptz,
  created_by uuid references users (id) on delete set null,
  created_at timestamptz not null default now()
);
create table if not exists hr_joint_approvals (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  ref_kind text not null default '',
  ref_id text not null default '',
  approver_id uuid not null,
  decision text not null default 'approved',
  created_at timestamptz not null default now()
);
create unique index if not exists hr_joint_approvals_uid on hr_joint_approvals (tenant_id, ref_kind, ref_id, approver_id);

create table if not exists hr_permission_rules (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  role text not null default '',
  object_type text not null default '',
  scope_kind text not null default '',
  scope_id text not null default '',
  can_read boolean not null default false,
  can_write boolean not null default false,
  created_at timestamptz not null default now()
);
create unique index if not exists hr_permission_rules_uid on hr_permission_rules (tenant_id, role, object_type, scope_kind, scope_id);

create table if not exists hr_feedback (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  from_employee_id uuid,
  to_employee_id uuid,
  requested_by uuid references users (id) on delete set null,
  kind text not null default 'peer',
  body text not null default '',
  request_note text not null default '',
  status text not null default 'requested',
  response_body text not null default '',
  responded_at timestamptz,
  created_at timestamptz not null default now()
);
create table if not exists hr_one_to_ones (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  manager_employee_id uuid,
  employee_id uuid,
  scheduled_on date,
  agenda text not null default '',
  notes text not null default '',
  status text not null default 'scheduled',
  created_at timestamptz not null default now()
);

create table if not exists hr_locked_periods (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  period_start date not null,
  period_end date not null,
  reason text not null default '',
  locked_by uuid references users (id) on delete set null,
  created_at timestamptz not null default now()
);
create table if not exists hr_translations (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  entity_type text not null default '',
  entity_id text not null default '',
  locale text not null default '',
  field text not null default 'name',
  value text not null default '',
  created_at timestamptz not null default now()
);
create unique index if not exists hr_translations_uid on hr_translations (tenant_id, entity_type, entity_id, locale, field);
create table if not exists hr_simulations (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  name text not null default '',
  kind text not null default '',
  params jsonb not null default '{}'::jsonb,
  result jsonb not null default '{}'::jsonb,
  created_by uuid references users (id) on delete set null,
  created_at timestamptz not null default now()
);

create table if not exists hr_org_restructures (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  kind text not null default '',
  name text not null default '',
  source_entity_id uuid,
  target_entity_id uuid,
  source_dept_id uuid,
  target_dept_id uuid,
  effective_date date,
  status text not null default 'planned',
  detail jsonb not null default '{}'::jsonb,
  created_by uuid references users (id) on delete set null,
  created_at timestamptz not null default now(),
  executed_at timestamptz
);
create table if not exists hr_succession_plans (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  position_id uuid,
  incumbent_employee_id uuid,
  successor_employee_id uuid,
  readiness text not null default 'ready_later',
  status text not null default 'active',
  created_at timestamptz not null default now()
);
create table if not exists hr_career_paths (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  name text not null default '',
  description text not null default '',
  created_at timestamptz not null default now()
);
create table if not exists hr_career_path_steps (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  path_id uuid not null references hr_career_paths (id) on delete cascade,
  role_title text not null default '',
  experience_months int not null default 0,
  sort_order int not null default 0
);

create table if not exists hr_case_investigations (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  case_id uuid not null references hr_cases (id) on delete cascade,
  lead_id uuid references users (id) on delete set null,
  plan text not null default '',
  status text not null default 'open',
  opened_at timestamptz not null default now(),
  closed_at timestamptz
);
create table if not exists hr_case_witnesses (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  case_id uuid not null references hr_cases (id) on delete cascade,
  name text not null default '',
  contact text not null default '',
  statement text not null default '',
  interviewed_at timestamptz,
  created_at timestamptz not null default now()
);
create table if not exists hr_case_evidence (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  case_id uuid not null references hr_cases (id) on delete cascade,
  kind text not null default 'document',
  title text not null default '',
  reference text not null default '',
  checksum text not null default '',
  custody_by uuid references users (id) on delete set null,
  received_at timestamptz not null default now()
);
create table if not exists hr_case_hearings (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  case_id uuid not null references hr_cases (id) on delete cascade,
  scheduled_at timestamptz,
  panel text not null default '',
  outcome text not null default '',
  notes text not null default '',
  created_at timestamptz not null default now()
);
create table if not exists hr_case_sanctions (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  case_id uuid not null references hr_cases (id) on delete cascade,
  kind text not null default '',
  detail text not null default '',
  effective_from date,
  decided_by uuid references users (id) on delete set null,
  created_at timestamptz not null default now()
);
create table if not exists hr_case_mediation (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  case_id uuid not null references hr_cases (id) on delete cascade,
  mediator text not null default '',
  session_at timestamptz,
  agreement text not null default '',
  status text not null default 'open',
  created_at timestamptz not null default now()
);
create table if not exists hr_case_whistleblower (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  case_id uuid not null references hr_cases (id) on delete cascade,
  protected_disclosure boolean not null default true,
  retaliation_flag boolean not null default false,
  retaliation_detail text not null default '',
  created_at timestamptz not null default now()
);
create table if not exists hr_case_correspondence (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  case_id uuid not null references hr_cases (id) on delete cascade,
  direction text not null default 'outbound',
  recipient text not null default '',
  subject text not null default '',
  body text not null default '',
  status text not null default 'queued',
  created_at timestamptz not null default now()
);
create table if not exists hr_case_sla_events (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  case_id uuid not null references hr_cases (id) on delete cascade,
  kind text not null default '',
  detail text not null default '',
  created_at timestamptz not null default now()
);
create table if not exists hr_case_deadline_extensions (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  case_id uuid not null references hr_cases (id) on delete cascade,
  requested_due date not null,
  reason text not null default '',
  status text not null default 'pending',
  requested_by uuid references users (id) on delete set null,
  decided_by uuid references users (id) on delete set null,
  decided_at timestamptz,
  created_at timestamptz not null default now()
);

create table if not exists hr_job_channels (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  code text not null default '',
  name text not null default '',
  active boolean not null default true,
  created_at timestamptz not null default now()
);
create unique index if not exists hr_job_channels_uid on hr_job_channels (tenant_id, code);
create table if not exists hr_job_postings (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  job_id uuid references jobs (id) on delete cascade,
  channel_code text not null default '',
  url text not null default '',
  status text not null default 'published',
  posted_at timestamptz not null default now(),
  closed_at timestamptz
);
create table if not exists hr_privacy_notices (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  version text not null default '',
  body text not null default '',
  active boolean not null default true,
  created_at timestamptz not null default now()
);
create table if not exists candidate_consents (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  candidate_id uuid not null references candidates (id) on delete cascade,
  purpose text not null default '',
  notice_version text not null default '',
  granted boolean not null default false,
  granted_at timestamptz,
  withdrawn_at timestamptz,
  created_at timestamptz not null default now()
);

create table if not exists hr_onboarding_plans (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid not null references employees (id) on delete cascade,
  kind text not null default 'onboarding',
  status text not null default 'active',
  starts_on date,
  deferred_to date,
  buddy_employee_id uuid references employees (id) on delete set null,
  welcome_sent boolean not null default false,
  portal_provisioned boolean not null default false,
  cancelled_at timestamptz,
  cancel_reason text not null default '',
  created_by uuid references users (id) on delete set null,
  created_at timestamptz not null default now()
);
create unique index if not exists hr_onboarding_plans_active_uid on hr_onboarding_plans (tenant_id, employee_id, kind)
  where status not in ('cancelled','completed');
create table if not exists hr_onboarding_assets (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  plan_id uuid not null references hr_onboarding_plans (id) on delete cascade,
  employee_id uuid not null,
  kind text not null default 'equipment',
  asset_ref text not null default '',
  handoff_role text not null default '',
  status text not null default 'pending',
  created_at timestamptz not null default now()
);

create table if not exists hr_cross_border_assignments (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid not null references employees (id) on delete cascade,
  country text not null default '',
  work_permit_ref text not null default '',
  permit_expiry date,
  tax_registration text not null default '',
  status text not null default 'pending',
  created_at timestamptz not null default now()
);
create table if not exists hr_rating_distributions (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  cycle_id uuid not null references performance_cycles (id) on delete cascade,
  band text not null default '',
  min_pct int not null default 0,
  max_pct int not null default 100,
  created_at timestamptz not null default now()
);
create table if not exists hr_bias_checks (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  cycle_id uuid not null references performance_cycles (id) on delete cascade,
  protected_group text not null default '',
  avg_rating numeric(5,2) not null default 0,
  flagged boolean not null default false,
  created_at timestamptz not null default now()
);

create table if not exists hr_retention_policies (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  object_type text not null default '',
  retention_months int not null default 0,
  basis text not null default '',
  active boolean not null default true,
  created_at timestamptz not null default now()
);
create table if not exists hr_legal_holds (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  object_type text not null default '',
  object_id text not null default '',
  reason text not null default '',
  status text not null default 'active',
  placed_by uuid references users (id) on delete set null,
  placed_at timestamptz not null default now(),
  released_at timestamptz
);
create table if not exists hr_consent_records (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  subject_type text not null default '',
  subject_id text not null default '',
  purpose text not null default '',
  granted boolean not null default false,
  granted_at timestamptz,
  withdrawn_at timestamptz,
  evidence text not null default '',
  created_at timestamptz not null default now()
);
create table if not exists hr_data_subject_requests (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  subject_type text not null default '',
  subject_id text not null default '',
  kind text not null default 'access',
  status text not null default 'open',
  detail text not null default '',
  response jsonb not null default '{}'::jsonb,
  requested_by uuid references users (id) on delete set null,
  requested_at timestamptz not null default now(),
  completed_at timestamptz
);
