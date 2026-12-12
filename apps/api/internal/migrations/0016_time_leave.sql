-- 0016_time_leave: leave types as data, clock punches, late rules,
-- flex balances, shift templates and rotations.
-- Leave kinds stay free text on leave_requests (the old check list of
-- pto/sick/unpaid/other is dropped). A leave_type row carries the paid
-- percent, whether days reduce worked days, tax flags are rule data
-- elsewhere, and entitlement defaults. Payroll reads paid leave percent
-- from leave_types; unknown kinds keep the old behavior (100 percent
-- paid, no worked-day cut) so old tenants never break.

alter table leave_requests drop constraint if exists leave_requests_kind_check;

create table leave_types (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid not null references tenants (id) on delete cascade,
  code        text not null,
  name        text not null default '',
  paid_bps    int not null default 10000 check (paid_bps between 0 and 10000),
  counts_worked int not null default 0 check (counts_worked in (0, 1)),
  default_ent_hundredths bigint not null default 0 check (default_ent_hundredths >= 0),
  accrual_per_month_hundredths bigint not null default 0 check (accrual_per_month_hundredths >= 0),
  carryover_cap_hundredths bigint not null default 0 check (carryover_cap_hundredths >= 0),
  created_at  timestamptz not null default now(),
  updated_at  timestamptz not null default now(),
  unique (tenant_id, code)
);
create trigger leave_types_updated_at before update on leave_types
  for each row execute function app.set_updated_at();
alter table leave_types enable row level security;
alter table leave_types force row level security;
create policy leave_types_tenant on leave_types
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

-- Clock punches. work_minutes is the computed worked time from the
-- punch pair (Go computes: out minus in minus break). late_minutes is
-- how far past the shift start the punch-in was (0 when on time).
create table clock_punches (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  employee_id   uuid not null references employees (id) on delete cascade,
  punch_in      timestamptz not null,
  punch_out     timestamptz,
  break_minutes int not null default 0 check (break_minutes >= 0),
  work_minutes  int not null default 0 check (work_minutes >= 0),
  late_minutes  int not null default 0 check (late_minutes >= 0),
  note          text,
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now(),
  check (punch_out is null or punch_out > punch_in)
);
create trigger clock_punches_updated_at before update on clock_punches
  for each row execute function app.set_updated_at();
create index clock_punches_idx on clock_punches (tenant_id, employee_id, punch_in);
alter table clock_punches enable row level security;
alter table clock_punches force row level security;
create policy clock_punches_tenant on clock_punches
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

-- Attendance rules as data: allowed late minutes before a deduction,
-- grace minutes, and the deduction rate in bps of the hourly rate.
create table attendance_rules (
  id           uuid primary key default gen_random_uuid(),
  tenant_id    uuid not null references tenants (id) on delete cascade,
  code         text not null default 'default',
  grace_minutes int not null default 0 check (grace_minutes >= 0),
  deduct_bps   int not null default 0 check (deduct_bps >= 0),
  created_at   timestamptz not null default now(),
  updated_at   timestamptz not null default now(),
  unique (tenant_id, code)
);
create trigger attendance_rules_updated_at before update on attendance_rules
  for each row execute function app.set_updated_at();
alter table attendance_rules enable row level security;
alter table attendance_rules force row level security;
create policy attendance_rules_tenant on attendance_rules
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

-- Flexitime: debit/credit minutes from time entries. Balance is the
-- sum; caps live in the report, never hardcode.
create table flex_entries (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  employee_id   uuid not null references employees (id) on delete cascade,
  entry_date    date not null,
  minutes       int not null,
  source        text not null default 'time_entry',
  note          text,
  created_at    timestamptz not null default now()
);
create index flex_entries_idx on flex_entries (tenant_id, employee_id, entry_date);
alter table flex_entries enable row level security;
alter table flex_entries force row level security;
create policy flex_entries_tenant on flex_entries
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

-- Shift templates and rotations (the roster plan).
create table shift_templates (
  id        uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  code      text not null,
  name      text not null default '',
  kind      text not null default 'regular',
  hours     numeric(8,2) not null check (hours >= 0),
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  unique (tenant_id, code)
);
create trigger shift_templates_updated_at before update on shift_templates
  for each row execute function app.set_updated_at();
alter table shift_templates enable row level security;
alter table shift_templates force row level security;
create policy shift_templates_tenant on shift_templates
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

create table shift_rotations (
  id             uuid primary key default gen_random_uuid(),
  tenant_id      uuid not null references tenants (id) on delete cascade,
  employee_id    uuid not null references employees (id) on delete cascade,
  template_id    uuid not null references shift_templates (id) on delete cascade,
  start_date     date not null,
  repeat_days    int not null default 7 check (repeat_days > 0),
  created_at     timestamptz not null default now(),
  updated_at     timestamptz not null default now()
);
create trigger shift_rotations_updated_at before update on shift_rotations
  for each row execute function app.set_updated_at();
create index shift_rotations_idx on shift_rotations (tenant_id, employee_id, start_date);
alter table shift_rotations enable row level security;
alter table shift_rotations force row level security;
create policy shift_rotations_tenant on shift_rotations
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

insert into leave_types (tenant_id, code, name, paid_bps, counts_worked, default_ent_hundredths)
select t.id, v.code, v.name, v.paid_bps, v.counts_worked, v.ent
from tenants t
cross join (values
  ('pto','Annual leave',10000,1,2500),
  ('sick','Sick leave',10000,1,1000),
  ('unpaid','Unpaid leave',0,0,0),
  ('other','Other leave',10000,1,0)
) as v(code,name,paid_bps,counts_worked,ent)
where not exists (select 1 from leave_types lt where lt.tenant_id=t.id and lt.code=v.code);
