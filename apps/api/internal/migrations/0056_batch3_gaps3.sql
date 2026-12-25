alter table leave_balances add column if not exists expiry_date date;

create table if not exists leave_year_close (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid not null references employees (id) on delete cascade,
  kind text not null,
  from_year int not null,
  to_year int not null,
  remaining_hundredths bigint not null default 0,
  carried_hundredths bigint not null default 0,
  closed_by uuid,
  closed_at timestamptz not null default now()
);

alter table leave_requests add column if not exists start_time time;
alter table leave_requests add column if not exists end_time time;
alter table leave_requests add column if not exists half_day boolean not null default false;
alter table leave_requests add column if not exists hours numeric(8,2);
