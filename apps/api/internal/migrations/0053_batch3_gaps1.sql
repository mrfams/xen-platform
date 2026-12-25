alter table candidates add column if not exists possible_duplicate boolean not null default false;
alter table candidates add column if not exists duplicate_of uuid references candidates (id) on delete set null;

alter table employees add column if not exists address text not null default '';
create table if not exists employee_address_history (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid not null references employees (id) on delete cascade,
  old_address text not null default '',
  new_address text not null default '',
  changed_by uuid,
  changed_at timestamptz not null default now()
);

alter table clock_punches add column if not exists exception text not null default '';

alter table timesheet_lines add column if not exists unscheduled boolean not null default false;
