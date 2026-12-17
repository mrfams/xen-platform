-- 0027: effective-dated employee eligibility attributes (section 7)
-- and the payroll leave-type catalog (section 9). Values are data;
-- pack rules decide legal treatment. RLS pattern as 0025.

create table employee_attributes (
  tenant_id    uuid not null,
  id           uuid primary key default gen_random_uuid(),
  employee_id  uuid not null references employees (id) on delete cascade,
  key          text not null,
  value        text not null,
  from_date    date not null,
  to_date      date,
  source       text not null default '',
  created_at   timestamptz not null default now(),
  updated_at   timestamptz not null default now(),
  check (to_date is null or to_date >= from_date)
);
create index employee_attributes_idx on employee_attributes (tenant_id, employee_id, key, from_date);

alter table employee_attributes enable row level security;
alter table employee_attributes force row level security;
create policy employee_attributes_tenant on employee_attributes
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
create trigger employee_attributes_updated_at before update on employee_attributes
  for each row execute function app.set_updated_at();

create table payroll_leave_types (
  tenant_id    uuid not null,
  code         text not null,
  name         text not null,
  paid         boolean not null default true,
  accrues      boolean not null default false,
  carry_over_max_days int not null default 0 check (carry_over_max_days >= 0),
  encashable   boolean not null default false,
  active       boolean not null default true,
  created_at   timestamptz not null default now(),
  updated_at   timestamptz not null default now(),
  primary key (tenant_id, code)
);
alter table payroll_leave_types enable row level security;
alter table payroll_leave_types force row level security;
create policy payroll_leave_types_tenant on payroll_leave_types
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
create trigger payroll_leave_types_updated_at before update on payroll_leave_types
  for each row execute function app.set_updated_at();
