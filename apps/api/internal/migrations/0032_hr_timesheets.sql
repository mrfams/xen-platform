-- Timesheets.
--
-- Payroll already reads approved time_entries first, then the roster.
-- So a timesheet is the control in front of that: a manager builds it
-- from clock punches, roster and leave, corrects it, approves it, and
-- only then are approved time_entries written for payroll to read.
-- One path. No second payroll input.

create table if not exists hr_time_rules (
  id                              uuid primary key default gen_random_uuid(),
  tenant_id                       uuid not null references tenants (id) on delete cascade,
  code                            text not null,
  name                            text not null,
  overtime_after_daily_hundredths  int not null default 0,
  overtime_after_weekly_hundredths int not null default 0,
  round_to_minutes                int not null default 1,
  active                          boolean not null default true,
  note                            text,
  created_at                      timestamptz not null default now(),
  updated_at                      timestamptz not null default now(),
  unique (tenant_id, code)
);
create trigger hr_time_rules_updated_at before update on hr_time_rules
  for each row execute function app.set_updated_at();

create table if not exists timesheets (
  id                  uuid primary key default gen_random_uuid(),
  tenant_id           uuid not null references tenants (id) on delete cascade,
  employee_id         uuid not null references employees (id) on delete cascade,
  period_start        date not null,
  period_end          date not null,
  status              text not null default 'draft'
                      check (status in ('draft','submitted','approved','rejected','locked')),
  regular_hundredths  int not null default 0,
  overtime_hundredths int not null default 0,
  other_hundredths    int not null default 0,
  absence_days        int not null default 0,
  worked_minutes      int not null default 0,
  source_hash         text not null default '',
  submitted_by        uuid references users (id) on delete set null,
  submitted_at        timestamptz,
  approved_by         uuid references users (id) on delete set null,
  approved_at         timestamptz,
  rejected_reason     text,
  pay_run_id          uuid,
  note                text,
  created_at          timestamptz not null default now(),
  updated_at          timestamptz not null default now(),
  check (period_end >= period_start),
  unique (tenant_id, employee_id, period_start, period_end)
);
create index if not exists timesheets_idx on timesheets (tenant_id, status, period_start);
create trigger timesheets_updated_at before update on timesheets
  for each row execute function app.set_updated_at();

create table if not exists timesheet_lines (
  id               uuid primary key default gen_random_uuid(),
  tenant_id        uuid not null references tenants (id) on delete cascade,
  timesheet_id     uuid not null references timesheets (id) on delete cascade,
  work_date        date not null,
  kind             text not null default 'regular',
  hours_hundredths int not null default 0,
  source           text not null default 'manual'
                   check (source in ('clock','shift','time_entry','leave','manual')),
  source_id        uuid,
  note             text,
  created_at       timestamptz not null default now(),
  updated_at       timestamptz not null default now(),
  check (hours_hundredths >= 0)
);
create unique index if not exists timesheet_lines_key
  on timesheet_lines (timesheet_id, work_date, kind, source);
create trigger timesheet_lines_updated_at before update on timesheet_lines
  for each row execute function app.set_updated_at();

alter table hr_time_rules enable row level security;
alter table timesheets enable row level security;
alter table timesheet_lines enable row level security;

drop policy if exists hr_time_rules_tenant on hr_time_rules;
create policy hr_time_rules_tenant on hr_time_rules
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
drop policy if exists timesheets_tenant on timesheets;
create policy timesheets_tenant on timesheets
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
drop policy if exists timesheet_lines_tenant on timesheet_lines;
create policy timesheet_lines_tenant on timesheet_lines
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
