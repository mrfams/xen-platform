alter table employment_terms add column if not exists daily_rate_cents bigint not null default 0;
alter table employment_terms add column if not exists suspension_start date;
alter table employment_terms add column if not exists suspension_end date;
alter table pay_components add column if not exists country_code text not null default '';
alter table pay_components add column if not exists payment_frequency text not null default '';
alter table pay_components add column if not exists suspended_from date;
alter table pay_components add column if not exists suspended_to date;
alter table pay_components add column if not exists max_cents bigint not null default 0;
alter table pay_components add column if not exists priority int not null default 0;
alter table pay_components add column if not exists eligibility_rules jsonb not null default '{}'::jsonb;
alter table pay_components add column if not exists work_category text not null default '';
alter table pay_components add column if not exists per_day boolean not null default false;
alter table pay_components add column if not exists daily_limit_cents bigint not null default 0;
alter table pay_components add column if not exists statutory_treatment text not null default '';
alter table pay_runs add column if not exists config_snapshot jsonb not null default '{}'::jsonb;
alter table pay_runs add column if not exists period_closed boolean not null default false;
alter table pay_runs add column if not exists posting_status text not null default '';
alter table pay_runs add column if not exists partial_post_state jsonb not null default '{}'::jsonb;
alter table pay_run_lines add column if not exists time_entry_id uuid;
alter table pay_run_lines add column if not exists currency text not null default '';
alter table pay_run_lines add column if not exists base_currency text not null default '';
alter table pay_run_lines add column if not exists exchange_rate numeric(18,6) not null default 1;
create table if not exists comp_eligibility_rules (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  component_id uuid,
  country_code text not null default '',
  role_code text not null default '',
  work_category text not null default '',
  classification text not null default '',
  created_at timestamptz not null default now()
);
create table if not exists comp_job_templates (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  job_title text not null default '',
  component_id uuid,
  amount_cents bigint not null default 0,
  created_at timestamptz not null default now()
);
create table if not exists comp_proration_rules (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  method text not null default 'calendar_days',
  created_at timestamptz not null default now()
);
create table if not exists comp_retro_runs (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  period_start date,
  period_end date,
  status text not null default 'pending',
  created_at timestamptz not null default now()
);
create table if not exists comp_suspensions (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  starts_on date,
  ends_on date,
  status text not null default 'active',
  created_at timestamptz not null default now()
);
create table if not exists bonus_plans (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  name text not null default '',
  eligibility_rules jsonb not null default '{}'::jsonb,
  created_at timestamptz not null default now()
);
create table if not exists bonus_awards (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  plan_id uuid,
  amount_cents bigint not null default 0,
  status text not null default 'pending',
  created_at timestamptz not null default now()
);
create table if not exists bonus_pools (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  name text not null default '',
  pool_cents bigint not null default 0,
  created_at timestamptz not null default now()
);
create table if not exists bonus_installments (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  award_id uuid references bonus_awards (id) on delete cascade,
  amount_cents bigint not null default 0,
  due_on date,
  paid_on date,
  created_at timestamptz not null default now()
);
create table if not exists bonus_disputes (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  award_id uuid,
  status text not null default 'open',
  created_at timestamptz not null default now()
);
create table if not exists bonus_corrections (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  award_id uuid,
  amount_cents bigint not null default 0,
  created_at timestamptz not null default now()
);
create table if not exists performance_bonus_links (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  review_id uuid,
  award_id uuid,
  created_at timestamptz not null default now()
);
create table if not exists commission_plans (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  name text not null default '',
  version int not null default 1,
  effective_from date,
  threshold_cents bigint not null default 0,
  tiers jsonb not null default '[]'::jsonb,
  created_at timestamptz not null default now()
);
create table if not exists commission_tiers (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  plan_id uuid references commission_plans (id) on delete cascade,
  threshold_cents bigint not null default 0,
  rate_bps int not null default 0,
  created_at timestamptz not null default now()
);
create table if not exists sales_transactions (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  amount_cents bigint not null default 0,
  currency text not null default '',
  refund_cents bigint not null default 0,
  department_id uuid,
  split_percent numeric(9,4) not null default 100,
  created_at timestamptz not null default now()
);
create table if not exists commission_reversals (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  transaction_id uuid,
  amount_cents bigint not null default 0,
  created_at timestamptz not null default now()
);
create table if not exists commission_calculations (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  plan_id uuid,
  amount_cents bigint not null default 0,
  created_at timestamptz not null default now()
);
create table if not exists allowance_rules (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  component_id uuid,
  per_day boolean not null default false,
  daily_limit_cents bigint not null default 0,
  role_code text not null default '',
  work_category text not null default '',
  approval_required boolean not null default false,
  created_at timestamptz not null default now()
);
create table if not exists allowance_eligibility (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  component_id uuid,
  effective_from date,
  effective_to date,
  created_at timestamptz not null default now()
);
create table if not exists benefit_in_kind (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  kind text not null default '',
  amount_cents bigint not null default 0,
  evidence_url text not null default '',
  created_at timestamptz not null default now()
);
create table if not exists benefit_conversions (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  approved_by uuid,
  amount_cents bigint not null default 0,
  created_at timestamptz not null default now()
);
create table if not exists vehicle_benefits (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  asset_id uuid,
  value_cents bigint not null default 0,
  created_at timestamptz not null default now()
);
create table if not exists payroll_expense_claims (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  claim_id uuid,
  amount_cents bigint not null default 0,
  currency text not null default '',
  exchange_rate numeric(18,6) not null default 1,
  status text not null default 'pending',
  settled boolean not null default false,
  created_at timestamptz not null default now()
);
create table if not exists expense_policy_limits (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  category text not null default '',
  limit_cents bigint not null default 0,
  created_at timestamptz not null default now()
);
create table if not exists loan_suspensions (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  loan_id uuid,
  starts_on date,
  ends_on date,
  created_at timestamptz not null default now()
);
create table if not exists loan_adjustments (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  loan_id uuid,
  amount_cents bigint not null default 0,
  kind text not null default '',
  created_at timestamptz not null default now()
);
create table if not exists deduction_balances (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  component_id uuid,
  balance_cents bigint not null default 0,
  created_at timestamptz not null default now()
);
create table if not exists payroll_adjustments (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  amount_cents bigint not null default 0,
  status text not null default 'pending',
  created_at timestamptz not null default now()
);
create table if not exists final_settlements (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  total_cents bigint not null default 0,
  status text not null default 'calculated',
  created_at timestamptz not null default now()
);
create table if not exists cost_centre_allocations (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  cost_center_id uuid,
  percent numeric(9,4) not null default 0,
  effective_from date,
  effective_to date,
  created_at timestamptz not null default now()
);
create table if not exists payroll_account_mappings (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  component_code text not null default '',
  account_code text not null default '',
  active boolean not null default true,
  created_at timestamptz not null default now()
);
create table if not exists closed_accounting_periods (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  period_start date,
  period_end date,
  created_at timestamptz not null default now()
);
create table if not exists payroll_posting_jobs (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  run_id uuid,
  status text not null default 'pending',
  detail jsonb not null default '{}'::jsonb,
  created_at timestamptz not null default now()
);
create table if not exists payroll_fx_rates (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  from_currency text not null default '',
  to_currency text not null default '',
  rate numeric(18,6) not null default 1,
  effective_date date,
  created_at timestamptz not null default now()
);
create table if not exists payment_scheme_setups (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  scheme text not null default '',
  bank_account text not null default '',
  created_at timestamptz not null default now()
);
create table if not exists comp_agent_proposals (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  status text not null default 'pending',
  detail jsonb not null default '{}'::jsonb,
  created_at timestamptz not null default now()
);
create table if not exists comp_agent_anomalies (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  kind text not null default '',
  status text not null default 'open',
  created_at timestamptz not null default now()
);
create table if not exists comp_agent_explanations (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  detail text not null default '',
  created_at timestamptz not null default now()
);
create table if not exists comp_agent_instructions (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  authority_user_id uuid,
  instruction text not null default '',
  conflict boolean not null default false,
  created_at timestamptz not null default now()
);
create table if not exists comp_agent_runs (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  status text not null default 'pending',
  checkpoint jsonb not null default '{}'::jsonb,
  created_at timestamptz not null default now()
);
create table if not exists multi_country_payroll (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  country_code text not null default '',
  employer_entity_id uuid,
  work_location text not null default '',
  currency text not null default '',
  created_at timestamptz not null default now()
);
