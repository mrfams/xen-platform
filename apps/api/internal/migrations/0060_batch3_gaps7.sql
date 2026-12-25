create table if not exists access_provisioning (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid not null references employees (id) on delete cascade,
  role_code text not null default 'employee',
  status text not null default 'scheduled',
  scheduled_for date,
  activated_at timestamptz,
  created_at timestamptz not null default now()
);

alter table pay_runs add column if not exists cutoff_date date;
alter table pay_runs add column if not exists cutoff_at timestamptz;
alter table pay_runs add column if not exists is_supplementary boolean not null default false;
alter table pay_runs add column if not exists source_run_id uuid;
alter table pay_runs add column if not exists supplementary_of uuid;

create table if not exists employment_rescissions (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid not null references employees (id) on delete cascade,
  effective_date date not null,
  reason text not null default '',
  status text not null default 'recorded',
  created_at timestamptz not null default now()
);

create table if not exists employee_terms_history (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid not null references employees (id) on delete cascade,
  as_of date not null,
  snapshot jsonb not null default '{}'::jsonb,
  created_at timestamptz not null default now()
);

create table if not exists arrangement_change_policies (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  arrangement_code text not null,
  compensation_action text not null default '',
  hours_action text not null default '',
  benefit_action text not null default '',
  created_at timestamptz not null default now()
);

create table if not exists fte_compensation_rules (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  rule_name text not null default 'default',
  scale_salary_by_fte boolean not null default true,
  created_at timestamptz not null default now()
);

create table if not exists leave_carryovers (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid not null references employees (id) on delete cascade,
  from_year int not null,
  to_year int not null,
  days_hundredths bigint not null default 0,
  expires_on date,
  created_at timestamptz not null default now()
);

alter table leave_requests add column if not exists schedule_id uuid;
create table if not exists leave_schedule_reviews (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid not null references employees (id) on delete cascade,
  leave_request_id uuid,
  detail jsonb not null default '{}'::jsonb,
  created_at timestamptz not null default now()
);
create table if not exists leave_entitlement_ledger (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid not null references employees (id) on delete cascade,
  leave_type text not null default '',
  year int not null default 0,
  delta_hundredths bigint not null default 0,
  reason text not null default '',
  created_at timestamptz not null default now()
);

alter table shift_requests add column if not exists coverage_checked boolean not null default false;
alter table shift_requests add column if not exists rest_checked boolean not null default false;
create table if not exists shift_schedule_history (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid not null references employees (id) on delete cascade,
  shift_id uuid,
  action text not null default '',
  detail jsonb not null default '{}'::jsonb,
  created_at timestamptz not null default now()
);

alter table course_enrolments add column if not exists evidence_url text;
alter table course_enrolments add column if not exists evidence_document text;
alter table course_enrolments add column if not exists evidence_note text;
alter table course_enrolments add column if not exists department_id uuid;
alter table course_enrolments add column if not exists owner_id uuid;
alter table course_enrolments add column if not exists responsible_manager_id uuid;

alter table employee_skills add column if not exists restricted_activity text not null default '';
alter table employee_skills add column if not exists blocked boolean not null default false;
alter table employee_skills add column if not exists suspended boolean not null default false;
create table if not exists skill_expiry_notifications (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid not null,
  manager_id uuid,
  skill_id uuid,
  created_at timestamptz not null default now()
);

alter table employees add column if not exists secondary_manager_id uuid;
alter table employees add column if not exists dotted_line_manager_id uuid;
alter table employees add column if not exists project_supervisor_id uuid;
alter table employees add column if not exists approval_authority text not null default '';
alter table employments add column if not exists secondary_manager_id uuid;
alter table employments add column if not exists project_supervisor_id uuid;
create table if not exists employee_reporting (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid not null references employees (id) on delete cascade,
  manager_id uuid,
  kind text not null default 'dotted_line',
  approval_authority text not null default '',
  created_at timestamptz not null default now()
);

create table if not exists relocation_reviews (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid not null references employees (id) on delete cascade,
  from_country text not null default '',
  to_country text not null default '',
  hr_review text not null default 'pending',
  payroll_review text not null default 'pending',
  legal_review text not null default 'pending',
  created_at timestamptz not null default now()
);

alter table employee_attributes add column if not exists to_date date;
alter table employee_attributes add column if not exists end_date date;
create table if not exists work_location_assignments (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid not null references employees (id) on delete cascade,
  country_code text not null default '',
  location text not null default '',
  from_date date not null,
  to_date date,
  compliance_review text not null default 'pending',
  created_at timestamptz not null default now()
);
