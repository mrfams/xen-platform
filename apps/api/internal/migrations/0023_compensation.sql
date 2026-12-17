-- 0023_compensation: component definitions, structures, employments.
-- P1.1 component library as data (tenant definitions; formulas via
-- rulcalc, tested before save; audit on every override).
-- P1.3 compensation structures (packages) + assignments with dated
--    overrides, optional vs mandatory.
-- P1.4 employments: a person (employees row) may hold >1 employment;
--    each employment has terms + components; payroll runs per
--    employment and tax YTD is per person across employments.
-- RLS pattern as 0013. Money stays integer cents.

create table component_definitions (
  tenant_id    uuid not null,
  code         text not null,
  name         text not null default '',
  kind         text not null check (kind in ('earning','pretax','deduction','employer_cost')),
  category     text not null default 'earning',
  calc_type    text not null default 'fixed' check (calc_type in ('fixed','pct_gross','pct_base','formula')),
  expression   text not null default '',
  base_code    text not null default '',
  amount_cents bigint not null default 0 check (amount_cents >= 0),
  pct_bps      bigint not null default 0 check (pct_bps >= 0),
  min_cents    bigint not null default 0 check (min_cents >= 0),
  max_cents    bigint not null default 0 check (max_cents >= 0),
  recurring    bool not null default true,
  account_code text not null default '',
  calc_order   int not null default 100,
  currency     text not null default '',
  is_library   bool not null default false,
  active       bool not null default true,
  created_at   timestamptz not null default now(),
  updated_at   timestamptz not null default now(),
  primary key (tenant_id, code)
);
create index component_definitions_idx on component_definitions (tenant_id, kind, active);

alter table component_definitions enable row level security;
alter table component_definitions force row level security;
create policy component_definitions_tenant on component_definitions
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

create trigger component_definitions_updated_at before update on component_definitions
  for each row execute function app.set_updated_at();

create table compensation_structures (
  tenant_id    uuid not null,
  code         text not null,
  name         text not null default '',
  active       bool not null default true,
  created_at   timestamptz not null default now(),
  updated_at   timestamptz not null default now(),
  primary key (tenant_id, code)
);
create index compensation_structures_idx on compensation_structures (tenant_id, active);

alter table compensation_structures enable row level security;
alter table compensation_structures force row level security;
create policy compensation_structures_tenant on compensation_structures
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

create trigger compensation_structures_updated_at before update on compensation_structures
  for each row execute function app.set_updated_at();

create table compensation_structure_lines (
  tenant_id    uuid not null,
  structure_code text not null,
  component_code text not null,
  mandatory    bool not null default true,
  effective_from date not null default current_date,
  effective_to date,
  primary key (tenant_id, structure_code, component_code, effective_from)
);
create index comp_structure_lines_idx on compensation_structure_lines (tenant_id, structure_code);

alter table compensation_structure_lines enable row level security;
alter table compensation_structure_lines force row level security;
create policy comp_structure_lines_tenant on compensation_structure_lines
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

create trigger compensation_structure_lines_updated_at before update on compensation_structure_lines
  for each row execute function app.set_updated_at();

-- One employment = one job of one person. employment_terms /
-- pay_components gain employment_id (nullable = primary employment,
-- which keeps every old row valid).
create table employments (
  tenant_id    uuid not null,
  id           uuid primary key default gen_random_uuid(),
  employee_id  uuid not null references employees (id) on delete cascade,
  code         text not null default '',
  kind         text not null default 'permanent' check (kind in ('permanent','temporary','fixed_term','part_time','casual','hourly','daily','weekly','seasonal','contract','custom')),
  label        text not null default '',
  effective_from date not null default current_date,
  effective_to date,
  status       text not null default 'active' check (status in ('active','ended')),
  created_at   timestamptz not null default now(),
  updated_at   timestamptz not null default now()
);
create index employments_idx on employments (tenant_id, employee_id, status);

alter table employments enable row level security;
alter table employments force row level security;
create policy employments_tenant on employments
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

create trigger employments_updated_at before update on employments
  for each row execute function app.set_updated_at();

alter table employment_terms add column if not exists employment_id uuid references employments (id) on delete cascade;
alter table pay_components add column if not exists employment_id uuid references employments (id) on delete cascade;
alter table pay_components add column if not exists structure_code text not null default '';

create table component_overrides (
  tenant_id    uuid not null,
  id           uuid primary key default gen_random_uuid(),
  employee_id  uuid not null references employees (id) on delete cascade,
  employment_id uuid references employments (id) on delete cascade,
  component_code text not null,
  amount_cents bigint not null default 0 check (amount_cents >= 0),
  note         text not null default '',
  effective_from date not null default current_date,
  effective_to date,
  created_by   uuid,
  created_at   timestamptz not null default now()
);
create index component_overrides_idx on component_overrides (tenant_id, employee_id, component_code);

alter table component_overrides enable row level security;
alter table component_overrides force row level security;
create policy component_overrides_tenant on component_overrides
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

-- Multiple employments: one run can hold several lines for one person.
-- Old unique (tenant, run, employee) would block a second job line.
alter table pay_run_lines drop constraint if exists pay_run_lines_tenant_id_pay_run_id_employee_id_key;
alter table pay_run_lines add column if not exists employment_id uuid references employments (id) on delete set null;
create unique index if not exists pay_run_lines_primary_uniq
  on pay_run_lines (tenant_id, pay_run_id, employee_id) where employment_id is null;
create unique index if not exists pay_run_lines_job_uniq
  on pay_run_lines (tenant_id, pay_run_id, employment_id) where employment_id is not null;
