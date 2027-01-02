-- Xen Admin internal platform schema. Separate schema from the Xeem customer platform.
-- The admin API connects as its own service and only touches customer tables through
-- explicit administrative workflows.
create schema if not exists xen_admin;
set search_path to xen_admin, public;

create table if not exists departments (
  id uuid primary key default gen_random_uuid(),
  name text not null,
  code text not null default '',
  description text not null default '',
  parent_id uuid references departments(id) on delete set null,
  head_id uuid,
  active boolean not null default true,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create table if not exists teams (
  id uuid primary key default gen_random_uuid(),
  department_id uuid references departments(id) on delete set null,
  name text not null,
  code text not null default '',
  description text not null default '',
  lead_id uuid,
  active boolean not null default true,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create table if not exists positions (
  id uuid primary key default gen_random_uuid(),
  title text not null,
  department_id uuid references departments(id) on delete set null,
  level text not null default '',
  description text not null default '',
  active boolean not null default true,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create table if not exists roles (
  key text primary key,
  name text not null,
  description text not null default '',
  parent_key text references roles(key) on delete set null,
  rank int not null default 10,
  is_system boolean not null default false,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create table if not exists role_permissions (
  role_key text not null references roles(key) on delete cascade,
  permission text not null,
  primary key (role_key, permission)
);

create table if not exists staff (
  id uuid primary key default gen_random_uuid(),
  email text not null,
  name text not null default '',
  password_hash text,
  role_key text not null references roles(key),
  status text not null default 'active' check (status in ('invited','active','suspended','disabled')),
  department_id uuid references departments(id) on delete set null,
  team_id uuid references teams(id) on delete set null,
  title text not null default '',
  employment_type text not null default 'full_time',
  phone text not null default '',
  location text not null default '',
  start_date date,
  end_date date,
  manager_id uuid references staff(id) on delete set null,
  mfa_enabled boolean not null default false,
  totp_secret text not null default '',
  last_login_at timestamptz,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);
create unique index if not exists staff_email_unique on staff (lower(email));

create table if not exists sessions (
  id uuid primary key default gen_random_uuid(),
  staff_id uuid not null references staff(id) on delete cascade,
  token_hash text not null unique,
  expires_at timestamptz not null,
  revoked_at timestamptz,
  ip text not null default '',
  user_agent text not null default '',
  mfa_verified boolean not null default false,
  last_seen_at timestamptz not null default now(),
  created_at timestamptz not null default now()
);
create index if not exists sessions_staff_idx on sessions (staff_id);

create table if not exists mfa_challenges (
  id uuid primary key default gen_random_uuid(),
  staff_id uuid not null references staff(id) on delete cascade,
  token_hash text not null unique,
  expires_at timestamptz not null,
  used_at timestamptz,
  created_at timestamptz not null default now()
);

create table if not exists mfa_recovery_codes (
  id uuid primary key default gen_random_uuid(),
  staff_id uuid not null references staff(id) on delete cascade,
  code_hash text not null,
  used_at timestamptz,
  created_at timestamptz not null default now()
);

create table if not exists access_grants (
  id uuid primary key default gen_random_uuid(),
  staff_id uuid not null references staff(id) on delete cascade,
  permission text not null,
  reason text not null default '',
  granted_by uuid references staff(id) on delete set null,
  expires_at timestamptz not null,
  revoked_at timestamptz,
  revoked_by uuid references staff(id) on delete set null,
  created_at timestamptz not null default now()
);
create index if not exists access_grants_staff_idx on access_grants (staff_id);

create table if not exists staff_documents (
  id uuid primary key default gen_random_uuid(),
  staff_id uuid not null references staff(id) on delete cascade,
  title text not null,
  kind text not null default 'document',
  reference text not null default '',
  notes text not null default '',
  status text not null default 'active',
  expires_at date,
  created_by uuid references staff(id) on delete set null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create table if not exists leave_requests (
  id uuid primary key default gen_random_uuid(),
  staff_id uuid not null references staff(id) on delete cascade,
  kind text not null default 'annual',
  start_date date not null,
  end_date date not null,
  days numeric(6,2) not null default 1,
  reason text not null default '',
  status text not null default 'pending' check (status in ('pending','approved','rejected','cancelled')),
  decided_by uuid references staff(id) on delete set null,
  decision_note text not null default '',
  decided_at timestamptz,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create table if not exists attendance_records (
  id uuid primary key default gen_random_uuid(),
  staff_id uuid not null references staff(id) on delete cascade,
  work_date date not null,
  status text not null default 'present' check (status in ('present','remote','leave','absent')),
  hours numeric(5,2) not null default 8,
  note text not null default '',
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create table if not exists policies (
  id uuid primary key default gen_random_uuid(),
  title text not null,
  category text not null default 'general',
  body text not null default '',
  version int not null default 1,
  status text not null default 'draft' check (status in ('draft','published','archived')),
  published_at timestamptz,
  created_by uuid references staff(id) on delete set null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create table if not exists compensation (
  id uuid primary key default gen_random_uuid(),
  staff_id uuid not null references staff(id) on delete cascade,
  base_cents bigint not null default 0,
  currency text not null default 'USD',
  pay_frequency text not null default 'monthly',
  effective_date date not null default current_date,
  notes text not null default '',
  created_by uuid references staff(id) on delete set null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create table if not exists projects (
  id uuid primary key default gen_random_uuid(),
  name text not null,
  code text not null default '',
  description text not null default '',
  owner_id uuid references staff(id) on delete set null,
  department_id uuid references departments(id) on delete set null,
  status text not null default 'planning' check (status in ('planning','active','on_hold','done','cancelled')),
  start_date date,
  target_date date,
  budget_cents bigint not null default 0,
  created_by uuid references staff(id) on delete set null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create table if not exists tasks (
  id uuid primary key default gen_random_uuid(),
  title text not null,
  description text not null default '',
  project_id uuid references projects(id) on delete set null,
  department_id uuid references departments(id) on delete set null,
  team_id uuid references teams(id) on delete set null,
  assignee_id uuid references staff(id) on delete set null,
  created_by uuid references staff(id) on delete set null,
  status text not null default 'todo' check (status in ('todo','in_progress','blocked','done','cancelled')),
  priority text not null default 'normal' check (priority in ('low','normal','high','urgent')),
  due_date date,
  completed_at timestamptz,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create table if not exists task_comments (
  id uuid primary key default gen_random_uuid(),
  task_id uuid not null references tasks(id) on delete cascade,
  author_id uuid references staff(id) on delete set null,
  body text not null,
  created_at timestamptz not null default now()
);

-- Customer platform overlays
create table if not exists organization_profiles (
  tenant_id uuid primary key references public.tenants(id) on delete cascade,
  health text not null default 'unknown' check (health in ('unknown','healthy','watch','at_risk','churn_risk')),
  onboarding_stage text not null default 'signed_up',
  success_manager_id uuid references staff(id) on delete set null,
  billing_email text not null default '',
  primary_contact text not null default '',
  internal_notes text not null default '',
  updated_by uuid references staff(id) on delete set null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create table if not exists org_notes (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references public.tenants(id) on delete cascade,
  author_id uuid references staff(id) on delete set null,
  kind text not null default 'note',
  body text not null,
  created_at timestamptz not null default now()
);

create table if not exists onboarding_events (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references public.tenants(id) on delete cascade,
  stage text not null,
  status text not null default 'pending',
  note text not null default '',
  created_by uuid references staff(id) on delete set null,
  created_at timestamptz not null default now()
);

create table if not exists feature_flags (
  key text primary key,
  name text not null,
  description text not null default '',
  module text not null default 'core',
  enabled boolean not null default false,
  rollout_percent int not null default 0 check (rollout_percent between 0 and 100),
  target_plans text[] not null default '{}',
  updated_by uuid references staff(id) on delete set null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create table if not exists org_entitlements (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references public.tenants(id) on delete cascade,
  feature_key text not null,
  enabled boolean not null default true,
  limit_value jsonb,
  source text not null default 'manual',
  expires_at timestamptz,
  updated_by uuid references staff(id) on delete set null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  unique (tenant_id, feature_key)
);

-- Commercial
create table if not exists plans (
  id uuid primary key default gen_random_uuid(),
  code text not null unique,
  name text not null,
  description text not null default '',
  price_cents bigint not null default 0,
  currency text not null default 'USD',
  billing_interval text not null default 'month' check (billing_interval in ('month','year')),
  trial_days int not null default 0,
  features jsonb not null default '[]'::jsonb,
  limits jsonb not null default '{}'::jsonb,
  active boolean not null default true,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create table if not exists subscriptions (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references public.tenants(id) on delete cascade,
  plan_id uuid not null references plans(id),
  status text not null default 'trialing' check (status in ('trialing','active','past_due','paused','cancelled')),
  quantity int not null default 1 check (quantity > 0),
  started_at timestamptz not null default now(),
  trial_ends_at timestamptz,
  current_period_start timestamptz not null default now(),
  current_period_end timestamptz,
  cancelled_at timestamptz,
  cancel_reason text not null default '',
  created_by uuid references staff(id) on delete set null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create table if not exists subscription_events (
  id uuid primary key default gen_random_uuid(),
  subscription_id uuid not null references subscriptions(id) on delete cascade,
  kind text not null,
  from_plan_id uuid references plans(id) on delete set null,
  to_plan_id uuid references plans(id) on delete set null,
  amount_cents bigint not null default 0,
  note text not null default '',
  actor_id uuid references staff(id) on delete set null,
  created_at timestamptz not null default now()
);

create sequence if not exists invoice_seq start 1;
create table if not exists invoices (
  id uuid primary key default gen_random_uuid(),
  number text not null unique default ('INV-' || lpad(nextval('xen_admin.invoice_seq')::text, 6, '0')),
  tenant_id uuid not null references public.tenants(id) on delete cascade,
  subscription_id uuid references subscriptions(id) on delete set null,
  issue_date date not null default current_date,
  due_date date not null default (current_date + 14),
  currency text not null default 'USD',
  subtotal_cents bigint not null default 0,
  tax_cents bigint not null default 0,
  total_cents bigint not null default 0,
  amount_paid_cents bigint not null default 0,
  status text not null default 'open' check (status in ('draft','open','paid','void','uncollectible')),
  notes text not null default '',
  created_by uuid references staff(id) on delete set null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create table if not exists invoice_lines (
  id uuid primary key default gen_random_uuid(),
  invoice_id uuid not null references invoices(id) on delete cascade,
  description text not null,
  quantity numeric(10,2) not null default 1,
  unit_cents bigint not null default 0,
  amount_cents bigint not null default 0,
  created_at timestamptz not null default now()
);

create sequence if not exists payment_seq start 1;
create table if not exists payments (
  id uuid primary key default gen_random_uuid(),
  reference text not null default ('PAY-' || lpad(nextval('xen_admin.payment_seq')::text, 6, '0')),
  invoice_id uuid references invoices(id) on delete set null,
  tenant_id uuid not null references public.tenants(id) on delete cascade,
  amount_cents bigint not null check (amount_cents > 0),
  currency text not null default 'USD',
  method text not null default 'bank',
  provider_ref text not null default '',
  status text not null default 'succeeded' check (status in ('pending','succeeded','failed','refunded','partially_refunded')),
  paid_at timestamptz,
  failure_reason text not null default '',
  created_by uuid references staff(id) on delete set null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create table if not exists refunds (
  id uuid primary key default gen_random_uuid(),
  payment_id uuid not null references payments(id) on delete restrict,
  tenant_id uuid not null references public.tenants(id) on delete cascade,
  amount_cents bigint not null check (amount_cents > 0),
  reason text not null default '',
  status text not null default 'pending' check (status in ('pending','completed','rejected')),
  requested_by uuid references staff(id) on delete set null,
  approved_by uuid references staff(id) on delete set null,
  created_at timestamptz not null default now(),
  decided_at timestamptz
);

create table if not exists credits (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references public.tenants(id) on delete cascade,
  amount_cents bigint not null check (amount_cents > 0),
  remaining_cents bigint not null check (remaining_cents >= 0),
  currency text not null default 'USD',
  reason text not null default '',
  expires_at date,
  created_by uuid references staff(id) on delete set null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create table if not exists discounts (
  id uuid primary key default gen_random_uuid(),
  code text not null unique,
  description text not null default '',
  kind text not null default 'percent' check (kind in ('percent','fixed')),
  percent_off int not null default 0 check (percent_off between 0 and 100),
  amount_off_cents bigint not null default 0,
  currency text not null default 'USD',
  max_redemptions int not null default 0,
  redemptions int not null default 0,
  active boolean not null default true,
  starts_at timestamptz,
  ends_at timestamptz,
  created_by uuid references staff(id) on delete set null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create table if not exists expenses (
  id uuid primary key default gen_random_uuid(),
  title text not null,
  category text not null default 'operations',
  vendor text not null default '',
  amount_cents bigint not null check (amount_cents > 0),
  currency text not null default 'USD',
  expense_date date not null default current_date,
  status text not null default 'pending' check (status in ('pending','approved','rejected','paid')),
  paid_at timestamptz,
  notes text not null default '',
  created_by uuid references staff(id) on delete set null,
  approved_by uuid references staff(id) on delete set null,
  approved_at timestamptz,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create table if not exists budgets (
  id uuid primary key default gen_random_uuid(),
  name text not null,
  category text not null default 'operations',
  period text not null default 'monthly',
  amount_cents bigint not null default 0,
  currency text not null default 'USD',
  starts_on date,
  ends_on date,
  notes text not null default '',
  created_by uuid references staff(id) on delete set null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

-- Support and success
create sequence if not exists ticket_seq start 1;
create table if not exists tickets (
  id uuid primary key default gen_random_uuid(),
  number text not null unique default ('TKT-' || lpad(nextval('xen_admin.ticket_seq')::text, 6, '0')),
  tenant_id uuid references public.tenants(id) on delete set null,
  requester_name text not null default '',
  requester_email text not null default '',
  subject text not null,
  description text not null default '',
  category text not null default 'general',
  priority text not null default 'normal' check (priority in ('low','normal','high','urgent')),
  status text not null default 'open' check (status in ('open','pending','in_progress','resolved','closed')),
  channel text not null default 'email',
  assignee_id uuid references staff(id) on delete set null,
  team_id uuid references teams(id) on delete set null,
  department_id uuid references departments(id) on delete set null,
  sla_due_at timestamptz,
  first_response_at timestamptz,
  resolved_at timestamptz,
  escalated boolean not null default false,
  escalation_reason text not null default '',
  created_by uuid references staff(id) on delete set null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create table if not exists ticket_messages (
  id uuid primary key default gen_random_uuid(),
  ticket_id uuid not null references tickets(id) on delete cascade,
  author_type text not null default 'staff' check (author_type in ('staff','customer','system')),
  author_id uuid references staff(id) on delete set null,
  author_name text not null default '',
  body text not null,
  internal boolean not null default false,
  created_at timestamptz not null default now()
);

create table if not exists success_tasks (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references public.tenants(id) on delete cascade,
  title text not null,
  description text not null default '',
  kind text not null default 'onboarding',
  assignee_id uuid references staff(id) on delete set null,
  due_date date,
  status text not null default 'open' check (status in ('open','done','blocked','cancelled')),
  priority text not null default 'normal',
  created_by uuid references staff(id) on delete set null,
  created_at timestamptz not null default now(),
  completed_at timestamptz,
  updated_at timestamptz not null default now()
);

create table if not exists feedback (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid references public.tenants(id) on delete set null,
  submitted_by_name text not null default '',
  submitted_by_email text not null default '',
  kind text not null default 'general',
  score int,
  body text not null default '',
  status text not null default 'new' check (status in ('new','reviewed','actioned','closed')),
  created_by uuid references staff(id) on delete set null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

-- AI operations
create table if not exists ai_providers (
  id uuid primary key default gen_random_uuid(),
  name text not null,
  kind text not null default 'anthropic' check (kind in ('anthropic','openai','google','deepseek','other')),
  base_url text not null default '',
  priority int not null default 10,
  status text not null default 'active' check (status in ('active','disabled')),
  key_last4 text not null default '',
  notes text not null default '',
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create table if not exists ai_provider_secrets (
  provider_id uuid primary key references ai_providers(id) on delete cascade,
  ciphertext text not null,
  updated_by uuid references staff(id) on delete set null,
  updated_at timestamptz not null default now()
);

create table if not exists ai_models (
  id uuid primary key default gen_random_uuid(),
  provider_id uuid not null references ai_providers(id) on delete cascade,
  name text not null,
  model_key text not null,
  context_window int not null default 0,
  input_cost_per_million_cents bigint not null default 0,
  output_cost_per_million_cents bigint not null default 0,
  status text not null default 'available' check (status in ('available','deprecated','disabled')),
  is_default boolean not null default false,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create table if not exists agents (
  id uuid primary key default gen_random_uuid(),
  key text not null unique,
  name text not null,
  description text not null default '',
  capabilities text[] not null default '{}',
  permissions text[] not null default '{}',
  tool_access text[] not null default '{}',
  config jsonb not null default '{}'::jsonb,
  status text not null default 'draft' check (status in ('draft','active','paused','retired')),
  current_version int not null default 1,
  created_by uuid references staff(id) on delete set null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create table if not exists agent_versions (
  id uuid primary key default gen_random_uuid(),
  agent_id uuid not null references agents(id) on delete cascade,
  version int not null,
  config jsonb not null default '{}'::jsonb,
  change_note text not null default '',
  created_by uuid references staff(id) on delete set null,
  created_at timestamptz not null default now(),
  unique (agent_id, version)
);

create table if not exists agent_executions (
  id uuid primary key default gen_random_uuid(),
  agent_key text not null default '',
  agent_id uuid references agents(id) on delete set null,
  tenant_id uuid references public.tenants(id) on delete set null,
  feature text not null default '',
  status text not null default 'success' check (status in ('running','success','failed','blocked')),
  input_tokens int not null default 0,
  output_tokens int not null default 0,
  cost_cents bigint not null default 0,
  duration_ms int not null default 0,
  error text not null default '',
  summary text not null default '',
  created_at timestamptz not null default now()
);

create table if not exists ai_usage (
  id uuid primary key default gen_random_uuid(),
  provider_id uuid references ai_providers(id) on delete set null,
  model_id uuid references ai_models(id) on delete set null,
  tenant_id uuid references public.tenants(id) on delete set null,
  feature text not null default '',
  agent_key text not null default '',
  input_tokens int not null default 0,
  output_tokens int not null default 0,
  cost_cents bigint not null default 0,
  source text not null default 'recorded',
  recorded_at timestamptz not null default now()
);

create table if not exists ai_policies (
  id uuid primary key default gen_random_uuid(),
  name text not null,
  scope text not null default 'global',
  policy_type text not null default 'approval',
  config jsonb not null default '{}'::jsonb,
  enabled boolean not null default true,
  updated_by uuid references staff(id) on delete set null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

-- Platform configuration and comms
create table if not exists platform_settings (
  key text primary key,
  category text not null default 'general',
  label text not null default '',
  description text not null default '',
  value jsonb not null default '{}'::jsonb,
  updated_by uuid references staff(id) on delete set null,
  updated_at timestamptz not null default now()
);

create table if not exists localization_items (
  id uuid primary key default gen_random_uuid(),
  kind text not null check (kind in ('country','currency','language')),
  code text not null,
  name text not null,
  enabled boolean not null default true,
  metadata jsonb not null default '{}'::jsonb,
  updated_by uuid references staff(id) on delete set null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  unique (kind, code)
);

create table if not exists integrations (
  id uuid primary key default gen_random_uuid(),
  name text not null,
  kind text not null default 'api',
  endpoint text not null default '',
  config jsonb not null default '{}'::jsonb,
  status text not null default 'disabled' check (status in ('connected','error','disabled')),
  last_checked_at timestamptz,
  last_error text not null default '',
  updated_by uuid references staff(id) on delete set null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create table if not exists notification_templates (
  id uuid primary key default gen_random_uuid(),
  key text not null unique,
  name text not null,
  channel text not null default 'email',
  subject text not null default '',
  body text not null default '',
  description text not null default '',
  active boolean not null default true,
  updated_by uuid references staff(id) on delete set null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create table if not exists announcements (
  id uuid primary key default gen_random_uuid(),
  title text not null,
  body text not null default '',
  audience text not null default 'all',
  audience_value text not null default '',
  channel text not null default 'in_app',
  status text not null default 'draft' check (status in ('draft','scheduled','published','archived')),
  publish_at timestamptz,
  published_at timestamptz,
  expires_at timestamptz,
  created_by uuid references staff(id) on delete set null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create table if not exists communications (
  id uuid primary key default gen_random_uuid(),
  kind text not null default 'announcement',
  subject text not null,
  body text not null default '',
  target_type text not null default 'all',
  target_value text not null default '',
  status text not null default 'queued' check (status in ('queued','sent','partial','failed')),
  sent_count int not null default 0,
  failed_count int not null default 0,
  created_by uuid references staff(id) on delete set null,
  created_at timestamptz not null default now(),
  sent_at timestamptz
);

create table if not exists org_announcements (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references public.tenants(id) on delete cascade,
  announcement_id uuid not null references announcements(id) on delete cascade,
  read_at timestamptz,
  created_at timestamptz not null default now(),
  unique (tenant_id, announcement_id)
);

create table if not exists notifications (
  id uuid primary key default gen_random_uuid(),
  staff_id uuid references staff(id) on delete cascade,
  tenant_id uuid references public.tenants(id) on delete cascade,
  kind text not null default 'info',
  title text not null,
  body text not null default '',
  link text not null default '',
  read_at timestamptz,
  created_at timestamptz not null default now()
);

create table if not exists config_versions (
  id bigint generated always as identity primary key,
  resource_type text not null,
  resource_id text not null,
  snapshot jsonb not null,
  changed_by uuid references staff(id) on delete set null,
  changed_at timestamptz not null default now(),
  note text not null default ''
);

-- Engineering and ops
create table if not exists services (
  id uuid primary key default gen_random_uuid(),
  name text not null,
  kind text not null default 'api',
  endpoint text not null default '',
  environment text not null default 'production',
  version text not null default '',
  status text not null default 'unknown' check (status in ('operational','degraded','down','maintenance','unknown')),
  last_checked_at timestamptz,
  last_error text not null default '',
  metadata jsonb not null default '{}'::jsonb,
  updated_by uuid references staff(id) on delete set null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create table if not exists deployments (
  id uuid primary key default gen_random_uuid(),
  service_id uuid references services(id) on delete set null,
  service_name text not null default '',
  version text not null,
  environment text not null default 'production',
  status text not null default 'deployed' check (status in ('deployed','rolled_back','failed','in_progress')),
  commit_ref text not null default '',
  notes text not null default '',
  deployed_by uuid references staff(id) on delete set null,
  deployed_at timestamptz not null default now(),
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create sequence if not exists incident_seq start 1;
create table if not exists incidents (
  id uuid primary key default gen_random_uuid(),
  number text not null unique default ('INC-' || lpad(nextval('xen_admin.incident_seq')::text, 6, '0')),
  title text not null,
  description text not null default '',
  severity text not null default 'sev3' check (severity in ('sev1','sev2','sev3','sev4')),
  status text not null default 'open' check (status in ('open','investigating','identified','monitoring','resolved')),
  service_id uuid references services(id) on delete set null,
  commander_id uuid references staff(id) on delete set null,
  impact text not null default '',
  root_cause text not null default '',
  resolution text not null default '',
  started_at timestamptz not null default now(),
  resolved_at timestamptz,
  created_by uuid references staff(id) on delete set null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create table if not exists incident_updates (
  id uuid primary key default gen_random_uuid(),
  incident_id uuid not null references incidents(id) on delete cascade,
  author_id uuid references staff(id) on delete set null,
  status text not null default 'open',
  body text not null,
  created_at timestamptz not null default now()
);

-- Growth
create table if not exists campaigns (
  id uuid primary key default gen_random_uuid(),
  name text not null,
  channel text not null default 'content',
  status text not null default 'planned' check (status in ('planned','active','paused','completed','cancelled')),
  goal text not null default '',
  budget_cents bigint not null default 0,
  spent_cents bigint not null default 0,
  starts_on date,
  ends_on date,
  owner_id uuid references staff(id) on delete set null,
  notes text not null default '',
  created_by uuid references staff(id) on delete set null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create table if not exists leads (
  id uuid primary key default gen_random_uuid(),
  name text not null,
  email text not null default '',
  organization text not null default '',
  source text not null default 'organic',
  status text not null default 'new' check (status in ('new','contacted','qualified','converted','lost')),
  campaign_id uuid references campaigns(id) on delete set null,
  owner_id uuid references staff(id) on delete set null,
  notes text not null default '',
  converted_tenant_id uuid references public.tenants(id) on delete set null,
  created_by uuid references staff(id) on delete set null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

-- Governance
create table if not exists approvals (
  id uuid primary key default gen_random_uuid(),
  operation_type text not null,
  title text not null,
  summary text not null default '',
  payload jsonb not null default '{}'::jsonb,
  requested_by uuid references staff(id) on delete set null,
  status text not null default 'pending' check (status in ('pending','approved','rejected','cancelled','executed','failed')),
  decided_by uuid references staff(id) on delete set null,
  decision_note text not null default '',
  decided_at timestamptz,
  executed_at timestamptz,
  result jsonb,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create table if not exists approval_policies (
  operation_type text primary key,
  label text not null default '',
  requires_approval boolean not null default true,
  required_permission text not null default 'approvals.decide',
  notes text not null default '',
  updated_by uuid references staff(id) on delete set null,
  updated_at timestamptz not null default now()
);

create table if not exists security_events (
  id uuid primary key default gen_random_uuid(),
  kind text not null,
  severity text not null default 'low' check (severity in ('low','medium','high','critical')),
  actor_staff_id uuid references staff(id) on delete set null,
  actor_email text not null default '',
  ip text not null default '',
  user_agent text not null default '',
  detail text not null default '',
  resource_type text not null default '',
  resource_id text not null default '',
  created_at timestamptz not null default now()
);

create table if not exists audit_log (
  id bigint generated always as identity primary key,
  actor_id uuid references staff(id) on delete set null,
  actor_email text not null default '',
  actor_name text not null default '',
  action text not null,
  resource_type text not null default '',
  resource_id text not null default '',
  outcome text not null default 'success',
  context jsonb not null default '{}'::jsonb,
  context_text text not null default '{}',
  ip text not null default '',
  prev_hash text not null default '',
  entry_hash text not null,
  created_at timestamptz not null default now()
);
create or replace function audit_no_change() returns trigger language plpgsql as $$
begin
  raise exception 'audit log is append-only';
end;
$$;
drop trigger if exists audit_log_no_update on audit_log;
create trigger audit_log_no_update before update or delete on audit_log
  for each row execute function audit_no_change();

create table if not exists data_access_log (
  id uuid primary key default gen_random_uuid(),
  staff_id uuid references staff(id) on delete set null,
  staff_email text not null default '',
  resource_type text not null,
  resource_id text not null,
  action text not null default 'view',
  reason text not null default '',
  created_at timestamptz not null default now()
);

create table if not exists retention_policies (
  id uuid primary key default gen_random_uuid(),
  name text not null,
  data_type text not null,
  retention_days int not null default 365 check (retention_days > 0),
  action text not null default 'delete' check (action in ('delete','anonymize','archive')),
  enabled boolean not null default false,
  notes text not null default '',
  updated_by uuid references staff(id) on delete set null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create table if not exists compliance_records (
  id uuid primary key default gen_random_uuid(),
  name text not null,
  framework text not null default '',
  status text not null default 'in_progress' check (status in ('compliant','in_progress','gap')),
  owner_id uuid references staff(id) on delete set null,
  review_date date,
  evidence text not null default '',
  notes text not null default '',
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create table if not exists assistant_runs (
  id uuid primary key default gen_random_uuid(),
  staff_id uuid references staff(id) on delete set null,
  playbook text not null default '',
  prompt text not null default '',
  status text not null default 'completed' check (status in ('completed','failed')),
  result jsonb not null default '{}'::jsonb,
  input_tokens int not null default 0,
  output_tokens int not null default 0,
  cost_cents bigint not null default 0,
  created_at timestamptz not null default now()
);

create table if not exists internal_settings (
  key text primary key,
  value jsonb not null default '{}'::jsonb,
  updated_by uuid references staff(id) on delete set null,
  updated_at timestamptz not null default now()
);
