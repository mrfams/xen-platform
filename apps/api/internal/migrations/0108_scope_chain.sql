-- 0108_scope_chain.sql
-- Scope chain for rule lookup (WS-7, WS-8): person > worker type >
-- department > cost center > project > legal entity > company > country >
-- region > global. Columns are nullable; an empty value means "applies to
-- all". Specificity ordering happens in the application query.

alter table rules add column if not exists department_id uuid;
alter table rules add column if not exists cost_center_id uuid;
alter table rules add column if not exists project_id uuid;
alter table rules add column if not exists legal_entity_id uuid;
alter table rules add column if not exists person_id uuid;
alter table rules add column if not exists worker_type text;
alter table rules add column if not exists worker_type_id uuid;

create index if not exists rules_scope_idx on rules (tenant_id, code, department_id, legal_entity_id, person_id);

-- Per-person tax profile extensions beyond boolean exemptions.
alter table employee_tax_profiles add column if not exists tax_code text;
alter table employee_tax_profiles add column if not exists student_loan_plan text;
alter table employee_tax_profiles add column if not exists student_loan_threshold_cents bigint not null default 0;
alter table employee_tax_profiles add column if not exists tax_threshold_cents bigint not null default 0;

-- Worker types as data.
create table if not exists worker_types (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid references tenants (id) on delete cascade,
  code text not null,
  name text not null,
  tax_profile jsonb not null default '{}'::jsonb,
  benefits_eligible boolean not null default true,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  unique (tenant_id, code)
);
create index if not exists worker_types_tenant_idx on worker_types (tenant_id, code);

-- Comp component tax treatment + eligibility (WS-4).
alter table pay_components add column if not exists tax_treatment text not null default 'taxable'
  check (tax_treatment in ('taxable','pre_tax','post_tax','employer_cost'));
alter table pay_components add column if not exists eligible_worker_types text[] not null default '{}';
alter table pay_components add column if not exists eligible_departments uuid[] not null default '{}';
alter table pay_components add column if not exists eligible_cost_centers uuid[] not null default '{}';

create trigger worker_types_updated_at before update on worker_types
  for each row execute function app.set_updated_at();
-- Locale on user and tenant (WS-5).
alter table users add column if not exists locale text not null default 'en';
alter table tenants add column if not exists locale text not null default 'en';
