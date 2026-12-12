-- 0009_shifts: planned hours per employee per day (the roster).
-- A shift is planned work. Payroll uses planned hours for hourly staff
-- when no clocked time entries exist for the period. Shift kind is free
-- text data (regular, overtime, night, weekend, on_call...). Hours are
-- numeric(8,2) like time_entries; this table is the plan, not the clock.

create table shifts (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  employee_id   uuid not null references employees (id) on delete cascade,
  work_date     date not null,
  hours         numeric(8,2) not null check (hours >= 0),
  kind          text not null default 'regular',
  note          text,
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now(),
  unique (tenant_id, employee_id, work_date, kind)
);

create trigger shifts_updated_at before update on shifts
  for each row execute function app.set_updated_at();
create index shifts_idx on shifts (tenant_id, employee_id, work_date);

alter table shifts enable row level security;
alter table shifts force row level security;
create policy shifts_tenant on shifts
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
