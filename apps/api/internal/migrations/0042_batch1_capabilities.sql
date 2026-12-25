-- 0042_batch1_capabilities: Batch 1 (organisation / HR / complex employment)
-- capabilities and fixes.

-- Entity-scoped access: a membership can be limited to one legal entity.
alter table memberships add column if not exists entity_id uuid references legal_entities (id) on delete set null;
create index if not exists memberships_entity_idx on memberships (tenant_id, entity_id);

-- Legal-entity ownership context.
alter table legal_entities add column if not exists owner_tenant_id uuid references tenants (id) on delete set null;
alter table legal_entities add column if not exists ownership text not null default 'private';

-- Branches: manager and owning entity.
alter table org_locations add column if not exists manager_employee_id uuid references employees (id) on delete set null;
alter table org_locations add column if not exists entity_id uuid references legal_entities (id) on delete set null;

-- Dated assignments support location and allocation percent.
alter table employee_assignments add column if not exists location text;
alter table employee_assignments add column if not exists allocation_percent numeric(6,2) not null default 100;

-- Payroll line dimensions.
alter table pay_run_lines add column if not exists location text;

-- Employee structured fields: second nationality, duplicate marker and
-- incomplete-record flag for migrated data.
alter table employees add column if not exists second_nationality text;
alter table employees add column if not exists duplicate_of uuid references employees (id) on delete set null;
alter table employees add column if not exists possible_duplicate boolean not null default false;
alter table employees add column if not exists identity_verified boolean not null default false;
alter table employees add column if not exists incomplete boolean not null default false;

-- Department parent history (as-of org charts).
create table if not exists department_parent_history (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  department_id uuid not null references departments (id) on delete cascade,
  old_parent_id uuid references departments (id) on delete set null,
  new_parent_id uuid references departments (id) on delete set null,
  effective_from date not null default current_date,
  changed_by    uuid references users (id) on delete set null,
  created_at    timestamptz not null default now()
);
create index if not exists dept_parent_history_idx
  on department_parent_history (tenant_id, department_id, effective_from desc);

-- Matrix project membership / reporting.
create table if not exists project_memberships (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  employee_id   uuid not null references employees (id) on delete cascade,
  project_id    uuid not null references projects (id) on delete cascade,
  role          text not null default 'member',
  manager_employee_id uuid references employees (id) on delete set null,
  effective_from date not null default current_date,
  effective_to  date,
  created_at    timestamptz not null default now(),
  unique (tenant_id, employee_id, project_id, effective_from)
);

-- Board / governance membership model.
create table if not exists board_members (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  employee_id   uuid references employees (id) on delete set null,
  person_name   text not null default '',
  role          text not null default 'director',
  entity_id     uuid references legal_entities (id) on delete set null,
  appointed_on  date,
  ended_on      date,
  compensation_cents bigint not null default 0,
  active        boolean not null default true,
  created_at    timestamptz not null default now()
);

-- Secondment arrangement (temporary host, cost allocation, return date).
create table if not exists secondments (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  employee_id   uuid not null references employees (id) on delete cascade,
  host_entity_id uuid not null references legal_entities (id) on delete cascade,
  home_entity_id uuid references legal_entities (id) on delete set null,
  start_date    date not null,
  return_date   date,
  cost_allocation_percent numeric(6,2) not null default 100,
  status        text not null default 'active',
  created_at    timestamptz not null default now()
);

-- Misclassification warning table.
create table if not exists misclassification_warnings (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  employee_id   uuid not null references employees (id) on delete cascade,
  other_employee_id uuid,
  job_title     text not null default '',
  message       text not null default '',
  created_at    timestamptz not null default now()
);

-- Organisation split and cross-tenant transfer workflow tables.
create table if not exists org_splits (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  source_entity_id uuid references legal_entities (id) on delete set null,
  target_entity_id uuid references legal_entities (id) on delete set null,
  department_id uuid references departments (id) on delete set null,
  status        text not null default 'draft',
  effective_date date,
  note          text not null default '',
  created_by    uuid references users (id) on delete set null,
  created_at    timestamptz not null default now()
);
create table if not exists entity_transfers (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  split_id      uuid references org_splits (id) on delete set null,
  employee_id   uuid references employees (id) on delete set null,
  from_entity_id uuid references legal_entities (id) on delete set null,
  to_entity_id  uuid references legal_entities (id) on delete set null,
  status        text not null default 'pending',
  effective_date date,
  created_at    timestamptz not null default now()
);
create table if not exists data_transfers (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  target_tenant_id uuid,
  source_tenant_id uuid,
  scope         text not null default 'organisation',
  record_count  int not null default 0,
  status        text not null default 'pending',
  created_at    timestamptz not null default now()
);

-- Component definitions gain a non-taxable reimbursement kind.
alter table component_definitions drop constraint if exists component_definitions_kind_check;
alter table component_definitions add constraint component_definitions_kind_check
  check (kind in ('earning','pretax','deduction','employer_cost','reimbursement'));

alter table employments add column if not exists allowance text;
alter table bills add column if not exists legal_entity_id uuid references legal_entities (id) on delete set null;
alter table invoices add column if not exists legal_entity_id uuid references legal_entities (id) on delete set null;
