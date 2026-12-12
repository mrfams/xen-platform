-- 0014_org_structure: legal entities, positions, cost centers, projects,
-- headcount plans, dated employee assignments, journal/payline dimensions.
-- All codes are data. Money stays integer cents. RLS pattern as 0013.

create table legal_entities (
  id         uuid primary key default gen_random_uuid(),
  tenant_id  uuid not null references tenants (id) on delete cascade,
  code       text not null,
  name       text not null,
  country    text not null default '',
  currency   text not null default '',
  fiscal_year_start_month int not null default 1 check (fiscal_year_start_month between 1 and 12),
  parent_id  uuid references legal_entities (id) on delete set null,
  elimination_account_code text not null default '',
  active     boolean not null default true,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  unique (tenant_id, code)
);
create index legal_entities_idx on legal_entities (tenant_id, parent_id);

create table positions (
  id           uuid primary key default gen_random_uuid(),
  tenant_id    uuid not null references tenants (id) on delete cascade,
  code         text not null,
  title        text not null,
  department_id uuid references departments (id) on delete set null,
  entity_id    uuid references legal_entities (id) on delete set null,
  job_level    text not null default '',
  fte          numeric(5,2) not null default 1 check (fte > 0),
  employee_id  uuid references employees (id) on delete set null,
  active       boolean not null default true,
  created_at   timestamptz not null default now(),
  updated_at   timestamptz not null default now(),
  unique (tenant_id, code)
);
create unique index positions_filled_idx on positions (tenant_id, employee_id)
  where employee_id is not null;
create index positions_idx on positions (tenant_id, department_id);

create table cost_centers (
  id        uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  code      text not null,
  name      text not null,
  owner_employee_id uuid references employees (id) on delete set null,
  department_id uuid references departments (id) on delete set null,
  active    boolean not null default true,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  unique (tenant_id, code)
);

create table projects (
  id        uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  code      text not null,
  name      text not null,
  owner_employee_id uuid references employees (id) on delete set null,
  active    boolean not null default true,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  unique (tenant_id, code)
);

create table headcount_plans (
  id        uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  department_id uuid references departments (id) on delete set null,
  entity_id uuid references legal_entities (id) on delete set null,
  period_month text not null,
  planned   int not null default 0 check (planned >= 0),
  planned_cost_cents bigint not null default 0,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  unique (tenant_id, department_id, entity_id, period_month)
);
create index headcount_plans_idx on headcount_plans (tenant_id, period_month);

create table employee_assignments (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  employee_id   uuid not null references employees (id) on delete cascade,
  department_id uuid references departments (id) on delete set null,
  entity_id     uuid references legal_entities (id) on delete set null,
  cost_center_id uuid references cost_centers (id) on delete set null,
  project_id    uuid references projects (id) on delete set null,
  position_id   uuid references positions (id) on delete set null,
  effective_from date not null,
  effective_to   date,
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now()
);
create index emp_assign_idx on employee_assignments (tenant_id, employee_id, effective_from desc);

alter table departments add column if not exists manager_employee_id uuid references employees (id) on delete set null;
alter table departments add column if not exists cost_center_id uuid references cost_centers (id) on delete set null;
alter table departments add column if not exists entity_id uuid references legal_entities (id) on delete set null;
alter table departments add column if not exists effective_from date;
alter table departments add column if not exists effective_to date;

alter table employees add column if not exists legal_entity_id uuid references legal_entities (id) on delete set null;
alter table employees add column if not exists cost_center_id uuid references cost_centers (id) on delete set null;
alter table employees add column if not exists project_id uuid references projects (id) on delete set null;
alter table employees add column if not exists position_id uuid references positions (id) on delete set null;

alter table journal_lines add column if not exists entity_code text not null default '';
alter table journal_lines add column if not exists cost_center_code text not null default '';
alter table journal_lines add column if not exists project_code text not null default '';
create index journal_lines_dims_idx on journal_lines (tenant_id, cost_center_code, project_code, entity_code);

alter table pay_run_lines add column if not exists department_id uuid;
alter table pay_run_lines add column if not exists entity_id uuid;
alter table pay_run_lines add column if not exists cost_center_id uuid;
alter table pay_run_lines add column if not exists project_id uuid;
alter table pay_run_lines add column if not exists position_id uuid;

alter table legal_entities enable row level security;
alter table legal_entities force row level security;
create policy legal_entities_tenant on legal_entities
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
create trigger legal_entities_updated_at before update on legal_entities
  for each row execute function app.set_updated_at();

alter table positions enable row level security;
alter table positions force row level security;
create policy positions_tenant on positions
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
create trigger positions_updated_at before update on positions
  for each row execute function app.set_updated_at();

alter table cost_centers enable row level security;
alter table cost_centers force row level security;
create policy cost_centers_tenant on cost_centers
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
create trigger cost_centers_updated_at before update on cost_centers
  for each row execute function app.set_updated_at();

alter table projects enable row level security;
alter table projects force row level security;
create policy projects_tenant on projects
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
create trigger projects_updated_at before update on projects
  for each row execute function app.set_updated_at();

alter table headcount_plans enable row level security;
alter table headcount_plans force row level security;
create policy headcount_plans_tenant on headcount_plans
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
create trigger headcount_plans_updated_at before update on headcount_plans
  for each row execute function app.set_updated_at();

alter table employee_assignments enable row level security;
alter table employee_assignments force row level security;
create policy employee_assignments_tenant on employee_assignments
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
create trigger employee_assignments_updated_at before update on employee_assignments
  for each row execute function app.set_updated_at();
