-- 0017_payroll_complete: pay groups, pensions, loans, statutory leave,
-- tax-free components, benefit waiting periods, costing splits, accruals.
-- Everything is tenant data. No country law lives in Go.

-- Per-person worker facts the engines need. worker_type is free text
-- ('employee', 'contractor', ...). date_of_birth drives pension
-- auto-enrolment age checks. pay_group_id pins a person to a pay group.
alter table employees add column if not exists worker_type text not null default '';
alter table employees add column if not exists date_of_birth date;
alter table employees add column if not exists pay_group_id uuid;

-- Pay groups: which people get paid together. A group names one legal
-- entity, one currency, one pay frequency and one worker type. NULL
-- entity/frequency/worker_type means "any".
create table pay_groups (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  code          text not null,
  name          text not null default '',
  entity_id     uuid references legal_entities (id) on delete set null,
  currency      text not null default '',
  frequency     text not null default '' check (frequency in ('','weekly','biweekly','semimonthly','monthly')),
  worker_type   text not null default '',
  active        boolean not null default true,
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now(),
  unique (tenant_id, code)
);
create trigger pay_groups_updated_at before update on pay_groups
  for each row execute function app.set_updated_at();
alter table pay_groups enable row level security;
alter table pay_groups force row level security;
create policy pay_groups_tenant on pay_groups
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table employees add constraint employees_pay_group_fk
  foreign key (pay_group_id) references pay_groups (id) on delete set null;

-- A run may name a pay group. NULL keeps the legacy behavior (everybody).
alter table pay_runs add column if not exists pay_group_id uuid references pay_groups (id) on delete set null;
alter table pay_runs add column if not exists accrual_journal_id uuid;
alter table pay_runs add column if not exists accrued_date date;

-- Pension schemes as data. salary_sacrifice means the employee share is
-- taken pre-tax (it reduces taxable pay). Auto-enrolment limits are
-- scheme data: min_age/max_age whole years, min_earnings_cents per
-- period, only_worker_types free text (empty = all).
create table pension_schemes (
  id                uuid primary key default gen_random_uuid(),
  tenant_id         uuid not null references tenants (id) on delete cascade,
  code              text not null,
  name              text not null default '',
  salary_sacrifice  boolean not null default false,
  auto_enrol        boolean not null default false,
  min_age           int not null default 0 check (min_age >= 0),
  max_age           int not null default 0 check (max_age >= 0),
  min_earnings_cents bigint not null default 0 check (min_earnings_cents >= 0),
  only_worker_types text not null default '',
  employee_bps      bigint not null default 0 check (employee_bps >= 0),
  employer_bps      bigint not null default 0 check (employer_bps >= 0),
  active            boolean not null default true,
  created_at        timestamptz not null default now(),
  updated_at        timestamptz not null default now(),
  unique (tenant_id, code)
);
create trigger pension_schemes_updated_at before update on pension_schemes
  for each row execute function app.set_updated_at();
alter table pension_schemes enable row level security;
alter table pension_schemes force row level security;
create policy pension_schemes_tenant on pension_schemes
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

-- One enrollment row per person per scheme. opt_out is a dated fact.
create table pension_enrollments (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid not null references tenants (id) on delete cascade,
  employee_id uuid not null references employees (id) on delete cascade,
  scheme_id   uuid not null references pension_schemes (id) on delete cascade,
  employee_bps bigint not null default 0 check (employee_bps >= 0),
  employer_bps bigint not null default 0 check (employer_bps >= 0),
  salary_sacrifice boolean not null default false,
  status      text not null default 'active' check (status in ('active','opted_out','ended')),
  opt_out_date date,
  effective_from date not null default current_date,
  effective_to   date,
  created_at  timestamptz not null default now(),
  updated_at  timestamptz not null default now(),
  unique (tenant_id, employee_id, scheme_id)
);
create trigger pension_enrollments_updated_at before update on pension_enrollments
  for each row execute function app.set_updated_at();
create index pension_enrollments_idx on pension_enrollments (tenant_id, employee_id, status);
alter table pension_enrollments enable row level security;
alter table pension_enrollments force row level security;
create policy pension_enrollments_tenant on pension_enrollments
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

-- Salary loans and advances. Recovery per period is data; the balance is
-- principal minus recoveries recorded in payslip breakdowns, and never
-- goes below zero. Recovery also stops at a disposable-pay floor.
create table employee_loans (
  id                 uuid primary key default gen_random_uuid(),
  tenant_id          uuid not null references tenants (id) on delete cascade,
  employee_id        uuid not null references employees (id) on delete cascade,
  code               text not null default 'loan',
  principal_cents    bigint not null check (principal_cents > 0),
  per_period_cents   bigint not null default 0 check (per_period_cents >= 0),
  fixed_cents        bigint not null default 0 check (fixed_cents >= 0),
  pct_bps            bigint not null default 0 check (pct_bps >= 0),
  note               text,
  effective_from     date not null default current_date,
  effective_to       date,
  status             text not null default 'active' check (status in ('active','settled','ended')),
  created_at         timestamptz not null default now(),
  updated_at         timestamptz not null default now()
);
create trigger employee_loans_updated_at before update on employee_loans
  for each row execute function app.set_updated_at();
create index employee_loans_idx on employee_loans (tenant_id, employee_id, status);
alter table employee_loans enable row level security;
alter table employee_loans force row level security;
create policy employee_loans_tenant on employee_loans
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

-- Statutory leave pay is rule data per country: leave_type_code names
-- the entitlement bucket, tax_rule names the tax rule that prices it.
-- The row exists so reports can list statutory kinds; payroll already
-- reads paid percent from leave_types.
create table statutory_leave_kinds (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  country       text not null default '',
  code          text not null,
  name          text not null default '',
  tax_rule      text not null default '',
  active        boolean not null default true,
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now(),
  unique (tenant_id, country, code)
);
create trigger statutory_leave_kinds_updated_at before update on statutory_leave_kinds
  for each row execute function app.set_updated_at();
alter table statutory_leave_kinds enable row level security;
alter table statutory_leave_kinds force row level security;
create policy statutory_leave_kinds_tenant on statutory_leave_kinds
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

-- Components get a tax-free flag. A tax-free earning is paid but does
-- not enter taxable pay (the meal allowance case). Default false keeps
-- old behavior byte-identical.
alter table pay_components add column if not exists tax_free boolean not null default false;

-- Benefits get a waiting period in days from effective_from.
alter table benefit_enrollments add column if not exists waiting_days int not null default 0 check (waiting_days >= 0);

-- Costing splits: the day-by-day assignment segments a run touched.
-- Posting pops these to split debit legs at a mid-period change.
create table pay_line_splits (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  pay_run_line_id uuid not null references pay_run_lines (id) on delete cascade,
  entity_id     uuid,
  cost_center_id uuid,
  project_id    uuid,
  department_id uuid,
  position_id   uuid,
  days          int not null check (days > 0),
  seg_start     date not null,
  seg_end       date not null,
  created_at    timestamptz not null default now()
);
create index pay_line_splits_idx on pay_line_splits (tenant_id, pay_run_line_id);
alter table pay_line_splits enable row level security;
alter table pay_line_splits force row level security;
create policy pay_line_splits_tenant on pay_line_splits
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

-- Stock/equity events as data: shares vested priced by a tax rule.
-- Amount taken as a deduction from net equals the rule tax on the vest
-- value (the sell-to-cover pattern). vest_value_cents is the gross fact.
create table equity_events (
  id              uuid primary key default gen_random_uuid(),
  tenant_id       uuid not null references tenants (id) on delete cascade,
  employee_id     uuid not null references employees (id) on delete cascade,
  code            text not null default 'vest',
  shares          bigint not null default 0 check (shares >= 0),
  price_cents     bigint not null default 0 check (price_cents >= 0),
  vest_value_cents bigint not null check (vest_value_cents >= 0),
  tax_rule        text not null default '',
  effective_date  date not null default current_date,
  note            text,
  consumed_run_id uuid references pay_runs (id) on delete set null,
  created_at      timestamptz not null default now(),
  updated_at      timestamptz not null default now()
);
create trigger equity_events_updated_at before update on equity_events
  for each row execute function app.set_updated_at();
create index equity_events_idx on equity_events (tenant_id, employee_id, effective_date);
alter table equity_events enable row level security;
alter table equity_events force row level security;
create policy equity_events_tenant on equity_events
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
