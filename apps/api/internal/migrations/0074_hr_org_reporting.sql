-- 0074_hr_org_reporting: matrix and dotted-line reporting.
alter table employees
  add column if not exists dotted_manager_id uuid references employees (id) on delete set null;

create table if not exists department_managers (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  department_id uuid not null references departments (id) on delete cascade,
  employee_id uuid not null references employees (id) on delete cascade,
  role text not null default 'manager',
  effective_from date,
  effective_to date,
  created_at timestamptz not null default now()
);

create index if not exists department_managers_dept_idx on department_managers (tenant_id, department_id);