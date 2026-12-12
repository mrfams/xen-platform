-- 0010_hr_payroll_complete: benefits, garnishments, recurring pay components,
-- departments/managers, documents, onboarding, profile changes, holidays,
-- timesheet approval, run types. All codes/kinds are data (free text where
-- a tenant may invent its own). Money stays integer cents.

-- ---------- People structure ----------

create table departments (
  id         uuid primary key default gen_random_uuid(),
  tenant_id  uuid not null references tenants (id) on delete cascade,
  name       text not null,
  code       text,
  parent_id  uuid references departments (id) on delete set null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  unique (tenant_id, code)
);
create trigger departments_updated_at before update on departments
  for each row execute function app.set_updated_at();
create index departments_idx on departments (tenant_id, parent_id);

alter table employees add column if not exists phone text;
alter table employees add column if not exists job_title text;
alter table employees add column if not exists employee_number text;
alter table employees add column if not exists department_id uuid references departments (id) on delete set null;
alter table employees add column if not exists manager_id uuid references employees (id) on delete set null;
create index employees_dept_idx on employees (tenant_id, department_id);
create index employees_manager_idx on employees (tenant_id, manager_id);

create table employee_role_history (
  id             uuid primary key default gen_random_uuid(),
  tenant_id      uuid not null references tenants (id) on delete cascade,
  employee_id    uuid not null references employees (id) on delete cascade,
  field          text not null,
  old_value      text,
  new_value      text,
  effective_from date not null default current_date,
  changed_by     uuid references users (id) on delete set null,
  created_at     timestamptz not null default now()
);
create index role_history_idx on employee_role_history (tenant_id, employee_id, created_at desc);

create table employee_documents (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid not null references tenants (id) on delete cascade,
  employee_id uuid not null references employees (id) on delete cascade,
  doc_type    text not null default 'other',
  title       text not null,
  issuer      text,
  issue_date  date,
  expiry_date date,
  reference   text,
  note        text,
  created_at  timestamptz not null default now(),
  updated_at  timestamptz not null default now()
);
create trigger employee_documents_updated_at before update on employee_documents
  for each row execute function app.set_updated_at();
create index employee_documents_idx on employee_documents (tenant_id, employee_id, expiry_date);

create table onboarding_steps (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  employee_id   uuid not null references employees (id) on delete cascade,
  step_key      text not null default 'step',
  label         text not null,
  due_date      date,
  status        text not null default 'pending' check (status in ('pending','done','skipped')),
  completed_at  timestamptz,
  completed_by  uuid references users (id) on delete set null,
  note          text,
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now(),
  unique (tenant_id, employee_id, step_key)
);
create trigger onboarding_steps_updated_at before update on onboarding_steps
  for each row execute function app.set_updated_at();
create index onboarding_steps_idx on onboarding_steps (tenant_id, employee_id, status);

create table profile_change_requests (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  employee_id   uuid not null references employees (id) on delete cascade,
  field         text not null,
  new_value     text not null default '',
  status        text not null default 'pending' check (status in ('pending','approved','rejected')),
  requested_by  uuid references users (id) on delete set null,
  decided_by    uuid references users (id) on delete set null,
  decided_at    timestamptz,
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now()
);
create trigger profile_changes_updated_at before update on profile_change_requests
  for each row execute function app.set_updated_at();
create index profile_changes_idx on profile_change_requests (tenant_id, employee_id, status);

create table public_holidays (
  id           uuid primary key default gen_random_uuid(),
  tenant_id    uuid not null references tenants (id) on delete cascade,
  country      text not null default '',
  region       text not null default '',
  name         text not null,
  holiday_date date not null,
  recurring    bool not null default false,
  created_at   timestamptz not null default now(),
  unique (tenant_id, country, region, name, holiday_date)
);
create index public_holidays_idx on public_holidays (tenant_id, holiday_date);

-- ---------- Timesheet approval ----------

alter table time_entries add column if not exists status text not null default 'approved'
  check (status in ('pending','approved','rejected'));
alter table time_entries add column if not exists approved_by uuid references users (id) on delete set null;
alter table time_entries add column if not exists approved_at timestamptz;
create index time_entries_status_idx on time_entries (tenant_id, employee_id, work_date, status);

-- ---------- Pay completeness ----------

create table benefit_plans (
  id         uuid primary key default gen_random_uuid(),
  tenant_id  uuid not null references tenants (id) on delete cascade,
  code       text not null,
  name       text not null,
  kind       text not null default 'deduction' check (kind in ('pretax','deduction','employer_cost')),
  active     bool not null default true,
  note       text,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  unique (tenant_id, code)
);
create trigger benefit_plans_updated_at before update on benefit_plans
  for each row execute function app.set_updated_at();

create table benefit_enrollments (
  id                uuid primary key default gen_random_uuid(),
  tenant_id         uuid not null references tenants (id) on delete cascade,
  employee_id       uuid not null references employees (id) on delete cascade,
  plan_id           uuid not null references benefit_plans (id) on delete cascade,
  calc_type         text not null default 'fixed' check (calc_type in ('fixed','pct_gross','pct_taxable')),
  employee_cents    bigint not null default 0 check (employee_cents >= 0),
  employee_bps      bigint not null default 0 check (employee_bps >= 0),
  employer_cents    bigint not null default 0 check (employer_cents >= 0),
  employer_bps      bigint not null default 0 check (employer_bps >= 0),
  annual_cap_cents  bigint not null default 0 check (annual_cap_cents >= 0),
  effective_from    date not null default current_date,
  effective_to      date,
  status            text not null default 'active' check (status in ('active','ended')),
  created_at        timestamptz not null default now(),
  updated_at        timestamptz not null default now()
);
create trigger benefit_enrollments_updated_at before update on benefit_enrollments
  for each row execute function app.set_updated_at();
create index benefit_enrollments_idx on benefit_enrollments (tenant_id, employee_id, status);

create table garnishments (
  id                   uuid primary key default gen_random_uuid(),
  tenant_id            uuid not null references tenants (id) on delete cascade,
  employee_id          uuid not null references employees (id) on delete cascade,
  code                 text not null default 'garnishment',
  creditor             text,
  priority             int not null default 100,
  calc_type            text not null default 'fixed' check (calc_type in ('fixed','pct_disposable')),
  amount_cents         bigint not null default 0 check (amount_cents >= 0),
  pct_bps              bigint not null default 0 check (pct_bps >= 0),
  per_period_cap_cents bigint not null default 0 check (per_period_cap_cents >= 0),
  total_cap_cents      bigint not null default 0 check (total_cap_cents >= 0),
  effective_from       date not null default current_date,
  effective_to         date,
  status               text not null default 'active' check (status in ('active','ended')),
  note                 text,
  created_at           timestamptz not null default now(),
  updated_at           timestamptz not null default now()
);
create trigger garnishments_updated_at before update on garnishments
  for each row execute function app.set_updated_at();
create index garnishments_idx on garnishments (tenant_id, employee_id, priority);

create table pay_components (
  id             uuid primary key default gen_random_uuid(),
  tenant_id      uuid not null references tenants (id) on delete cascade,
  employee_id    uuid not null references employees (id) on delete cascade,
  code           text not null default 'component',
  kind           text not null check (kind in ('earning','pretax','deduction','employer_cost')),
  calc_type      text not null default 'fixed' check (calc_type in ('fixed','pct_gross','pct_base')),
  amount_cents   bigint not null default 0 check (amount_cents >= 0),
  pct_bps        bigint not null default 0 check (pct_bps >= 0),
  effective_from date not null default current_date,
  effective_to   date,
  status         text not null default 'active' check (status in ('active','ended')),
  note           text,
  created_at     timestamptz not null default now(),
  updated_at     timestamptz not null default now()
);
create trigger pay_components_updated_at before update on pay_components
  for each row execute function app.set_updated_at();
create index pay_components_idx on pay_components (tenant_id, employee_id, status);

alter table pay_runs add column if not exists run_type text not null default 'regular'
  check (run_type in ('regular','off_cycle','bonus','retro'));

alter table pay_run_lines add column if not exists garnishment_cents bigint not null default 0;

-- ---------- RLS ----------

alter table departments enable row level security;
alter table departments force row level security;
create policy departments_tenant on departments using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table employee_role_history enable row level security;
alter table employee_role_history force row level security;
create policy role_history_tenant on employee_role_history using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table employee_documents enable row level security;
alter table employee_documents force row level security;
create policy employee_documents_tenant on employee_documents using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table onboarding_steps enable row level security;
alter table onboarding_steps force row level security;
create policy onboarding_steps_tenant on onboarding_steps using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table profile_change_requests enable row level security;
alter table profile_change_requests force row level security;
create policy profile_changes_tenant on profile_change_requests using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table public_holidays enable row level security;
alter table public_holidays force row level security;
create policy public_holidays_tenant on public_holidays using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table benefit_plans enable row level security;
alter table benefit_plans force row level security;
create policy benefit_plans_tenant on benefit_plans using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table benefit_enrollments enable row level security;
alter table benefit_enrollments force row level security;
create policy benefit_enrollments_tenant on benefit_enrollments using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table garnishments enable row level security;
alter table garnishments force row level security;
create policy garnishments_tenant on garnishments using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table pay_components enable row level security;
alter table pay_components force row level security;
create policy pay_components_tenant on pay_components using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
