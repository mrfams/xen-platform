-- 0003_hr_payroll: employees, terms, pay elements, cycles, runs, lines, payslips, time and leave.

create table employees (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  first_name    text not null,
  last_name     text not null,
  email         text,
  phone         text,
  status        text not null default 'active' check (status in ('active','on_leave','terminated')),
  start_date    date not null,
  end_date      date,
  custom_fields jsonb not null default '{}'::jsonb,
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now()
);

create trigger employees_updated_at before update on employees
  for each row execute function app.set_updated_at();
create index employees_tenant_idx on employees (tenant_id, status);
create index employees_search_idx on employees (tenant_id, lower(last_name), lower(first_name));

create table employment_terms (
  id                uuid primary key default gen_random_uuid(),
  tenant_id         uuid not null references tenants (id) on delete cascade,
  employee_id       uuid not null references employees (id) on delete cascade,
  kind              text not null check (kind in ('salary','hourly')),
  amount_cents      bigint not null check (amount_cents >= 0),
  hours_per_period  numeric(10,2),
  fte               numeric(5,2) not null default 1 check (fte > 0 and fte <= 1),
  pay_frequency     text not null check (pay_frequency in ('weekly','biweekly','semimonthly','monthly')),
  effective_from    date not null,
  effective_to      date,
  created_at        timestamptz not null default now(),
  updated_at        timestamptz not null default now()
);

create trigger employment_terms_updated_at before update on employment_terms
  for each row execute function app.set_updated_at();
create index terms_employee_idx on employment_terms (tenant_id, employee_id, effective_from desc);

create table employee_bank (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  employee_id   uuid not null references employees (id) on delete cascade,
  account_holder text,
  routing_last4 text,
  account_last4 text,
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now(),
  unique (tenant_id, employee_id)
);

create trigger employee_bank_updated_at before update on employee_bank
  for each row execute function app.set_updated_at();
create index employee_bank_tenant_idx on employee_bank (tenant_id);

create table pay_elements (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid references tenants (id) on delete cascade,
  code          text not null,
  name          text not null,
  kind          text not null check (kind in ('earning','deduction','employer_cost','pretax')),
  taxable       bool not null default true,
  account_code  text,
  active        bool not null default true,
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now(),
  unique (tenant_id, code)
);

create trigger pay_elements_updated_at before update on pay_elements
  for each row execute function app.set_updated_at();
create index pay_elements_tenant_idx on pay_elements (tenant_id, kind);

create table pay_cycles (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  frequency     text not null check (frequency in ('weekly','biweekly','semimonthly','monthly')),
  anchor_date   date not null,
  label         text,
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now(),
  unique (tenant_id, frequency, anchor_date)
);

create trigger pay_cycles_updated_at before update on pay_cycles
  for each row execute function app.set_updated_at();
create index pay_cycles_tenant_idx on pay_cycles (tenant_id);

create table pay_runs (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  cycle_id      uuid references pay_cycles (id) on delete set null,
  label         text not null,
  period_start  date not null,
  period_end    date not null,
  pay_date      date not null,
  status        text not null default 'draft'
                check (status in ('draft','calculated','pending_approval','approved','posted','paid','voided','reversed')),
  totals        jsonb not null default '{}'::jsonb,
  journal_id    uuid,
  reversal_of   uuid references pay_runs (id) on delete set null,
  created_by    uuid references users (id) on delete set null,
  approved_by   uuid references users (id) on delete set null,
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now(),
  check (period_end >= period_start)
);

create trigger pay_runs_updated_at before update on pay_runs
  for each row execute function app.set_updated_at();
create index pay_runs_tenant_idx on pay_runs (tenant_id, period_start desc);

create table pay_run_lines (
  id                uuid primary key default gen_random_uuid(),
  tenant_id         uuid not null references tenants (id) on delete cascade,
  pay_run_id        uuid not null references pay_runs (id) on delete cascade,
  employee_id       uuid not null references employees (id) on delete cascade,
  gross_cents       bigint not null default 0,
  pretax_cents      bigint not null default 0,
  federal_tax_cents bigint not null default 0,
  state_tax_cents   bigint not null default 0,
  fica_cents        bigint not null default 0,
  other_deductions_cents bigint not null default 0,
  employer_cost_cents bigint not null default 0,
  net_cents         bigint not null default 0,
  breakdown         jsonb not null default '{}'::jsonb,
  rule_versions     jsonb not null default '{}'::jsonb,
  created_at        timestamptz not null default now(),
  unique (tenant_id, pay_run_id, employee_id)
);

create index pay_run_lines_run_idx on pay_run_lines (tenant_id, pay_run_id);

create table payslips (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  pay_run_line_id uuid not null references pay_run_lines (id) on delete cascade,
  employee_id   uuid not null references employees (id) on delete cascade,
  body          text not null,
  emailed_at    timestamptz,
  created_at    timestamptz not null default now(),
  unique (tenant_id, pay_run_line_id)
);

create index payslips_tenant_idx on payslips (tenant_id, employee_id);

create table time_entries (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  employee_id   uuid not null references employees (id) on delete cascade,
  work_date     date not null,
  hours         numeric(8,2) not null check (hours >= 0),
  kind          text not null default 'regular',
  note          text,
  created_at    timestamptz not null default now(),
  unique (tenant_id, employee_id, work_date, kind)
);

create index time_entries_idx on time_entries (tenant_id, employee_id, work_date);

create table leave_requests (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  employee_id   uuid not null references employees (id) on delete cascade,
  kind          text not null check (kind in ('pto','sick','unpaid','other')),
  start_date    date not null,
  end_date      date not null,
  status        text not null default 'pending' check (status in ('pending','approved','rejected')),
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now(),
  check (end_date >= start_date)
);

create trigger leave_requests_updated_at before update on leave_requests
  for each row execute function app.set_updated_at();
create index leave_requests_idx on leave_requests (tenant_id, employee_id, start_date);

-- RLS

alter table employees enable row level security;
alter table employees force row level security;
create policy employees_tenant on employees using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table employment_terms enable row level security;
alter table employment_terms force row level security;
create policy terms_tenant on employment_terms using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table employee_bank enable row level security;
alter table employee_bank force row level security;
create policy employee_bank_tenant on employee_bank using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table pay_elements enable row level security;
alter table pay_elements force row level security;
create policy pay_elements_tenant on pay_elements
  using (tenant_id = app.current_tenant() or tenant_id is null)
  with check (tenant_id = app.current_tenant() or tenant_id is null);

alter table pay_cycles enable row level security;
alter table pay_cycles force row level security;
create policy pay_cycles_tenant on pay_cycles using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table pay_runs enable row level security;
alter table pay_runs force row level security;
create policy pay_runs_tenant on pay_runs using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table pay_run_lines enable row level security;
alter table pay_run_lines force row level security;
create policy pay_run_lines_tenant on pay_run_lines using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table payslips enable row level security;
alter table payslips force row level security;
create policy payslips_tenant on payslips using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table time_entries enable row level security;
alter table time_entries force row level security;
create policy time_entries_tenant on time_entries using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table leave_requests enable row level security;
alter table leave_requests force row level security;
create policy leave_requests_tenant on leave_requests using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
