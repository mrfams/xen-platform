alter table hr_change_requests add column if not exists effective_to date;
alter table hr_change_requests add column if not exists end_date date;
alter table hr_change_requests add column if not exists expires_on date;

alter table positions add column if not exists allowance_cents bigint not null default 0;
alter table positions add column if not exists acting boolean not null default false;
alter table positions add column if not exists reports_to text not null default '';

alter table employee_assignments add column if not exists manager_id uuid;
alter table employee_assignments add column if not exists approver_id uuid;
alter table employee_assignments add column if not exists secondment boolean not null default false;
alter table employee_assignments add column if not exists secondment_end date;
alter table employee_assignments add column if not exists secondment_extension boolean not null default false;
alter table employee_assignments add column if not exists return_date date;

create table if not exists employee_equipment (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid not null references employees (id) on delete cascade,
  asset_name text not null,
  asset_code text not null default '',
  issued_on date not null default current_date,
  returned_on date,
  note text not null default '',
  created_at timestamptz not null default now()
);
