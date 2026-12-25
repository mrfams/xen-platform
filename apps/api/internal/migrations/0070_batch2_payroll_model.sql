alter table bank_change_requests add column if not exists relationship text not null default '';
alter table benefit_enrollments add column if not exists group_id uuid;
alter table benefit_plans add column if not exists eligibility_group text not null default '';
alter table component_definitions add column if not exists contribution_base text not null default '';
alter table component_definitions add column if not exists eligibility_condition text not null default '';
alter table component_definitions add column if not exists min_service_days int not null default 0;
alter table component_definitions add column if not exists social_security_treatment text not null default '';
alter table employee_attributes add column if not exists to_date date;
alter table employee_bank add column if not exists amount_cents bigint not null default 0;
alter table employee_bank add column if not exists currency text not null default '';
alter table employee_bank add column if not exists percent numeric(9,4) not null default 0;
alter table employee_bank add column if not exists relationship text not null default '';
alter table employees add column if not exists payment_method text not null default '';
alter table employees add column if not exists prior_ytd_income_cents bigint not null default 0;
alter table employees add column if not exists tax_registration_number text not null default '';
alter table employment_terms add column if not exists is_net boolean not null default false;
alter table employment_terms add column if not exists net_cents bigint not null default 0;
alter table garnishments add column if not exists dispute_status text not null default '';
alter table garnishments add column if not exists disputed boolean not null default false;
alter table garnishments add column if not exists hold boolean not null default false;
alter table journal_lines add column if not exists department_id uuid;
alter table journal_lines add column if not exists dept_code text not null default '';
alter table journal_lines add column if not exists entity_code text not null default '';
alter table pay_runs add column if not exists cycle_id uuid;
alter table payroll_calendars add column if not exists updated_at timestamptz not null default now();
alter table employee_tax_profiles add column if not exists prior_income_cents bigint not null default 0;
alter table pension_schemes add column if not exists contribution_ceiling_cents bigint not null default 0;
alter table pension_schemes add column if not exists exclude_components jsonb not null default '[]'::jsonb;
alter table pension_schemes add column if not exists pensionable_basis text not null default '';
alter table pension_schemes add column if not exists salary_ceiling_cents bigint not null default 0;
alter table rules add column if not exists effective_from date;
create table if not exists holidays (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  name text not null default '', holiday_date date, country_code text not null default '', created_at timestamptz not null default now());
create table if not exists org_holidays (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  name text not null default '', holiday_date date, created_at timestamptz not null default now());
create table if not exists public_holidays (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  name text not null default '', holiday_date date, country_code text not null default '', created_at timestamptz not null default now());
create table if not exists pension_scheme_rates (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  scheme_id uuid, rate_bps int not null default 0, effective_from date, created_at timestamptz not null default now());
