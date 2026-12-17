-- 0025_payroll_calendar_payments: payroll calendar (cut-off + approval
-- deadline per pay group), custom cycle length, and failed-payment
-- tracking on the payment batch (Phases 4-5). RLS pattern as 0024.
-- Money stays integer cents; no rates live here.

-- Custom frequency: cycle length in days for freq = 'custom'.
alter table pay_cycles add column if not exists custom_days int not null default 0;

-- One calendar row per pay group (or one row for the whole tenant
-- when pay_group_id is null). Cut-off = last input day of a period.
-- Approval deadline = pay date minus this many days.
create table payroll_calendars (
  tenant_id    uuid not null,
  id           uuid primary key default gen_random_uuid(),
  pay_group_id uuid references pay_groups (id) on delete cascade,
  cutoff_days_before_period_end int not null default 3 check (cutoff_days_before_period_end >= 0),
  approval_days_before_pay int not null default 2 check (approval_days_before_pay >= 0),
  reminder_email text not null default '',
  active       boolean not null default true,
  created_at   timestamptz not null default now(),
  updated_at   timestamptz not null default now()
);
create index payroll_calendars_idx on payroll_calendars (tenant_id, pay_group_id, active);
-- One calendar per pay group per tenant (null group = whole tenant).
-- NULLS NOT DISTINCT makes the tenant-wide row unique too.
create unique index payroll_calendars_once on payroll_calendars (tenant_id, pay_group_id) nulls not distinct;

alter table payroll_calendars enable row level security;
alter table payroll_calendars force row level security;
create policy payroll_calendars_tenant on payroll_calendars
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

create trigger payroll_calendars_updated_at before update on payroll_calendars
  for each row execute function app.set_updated_at();

-- Failed payments: one row per employee in a run whose net pay could
-- not go out (no account, zero net, or marked failed after sending).
-- Retry creates a new batch file; this row keeps the failure history.
create table payroll_payment_failures (
  tenant_id    uuid not null,
  id           uuid primary key default gen_random_uuid(),
  pay_run_id   uuid not null references pay_runs (id) on delete cascade,
  employee_id  uuid not null references employees (id) on delete cascade,
  amount_cents bigint not null default 0 check (amount_cents >= 0),
  reason       text not null default '',
  status       text not null default 'open' check (status in ('open','retrying','resolved')),
  created_at   timestamptz not null default now(),
  updated_at   timestamptz not null default now()
);
create index payroll_payment_failures_idx on payroll_payment_failures (tenant_id, pay_run_id, status);
-- At most one open failure row per employee in one run (retry-safe).
create unique index payroll_payment_failures_once on payroll_payment_failures (pay_run_id, employee_id);

alter table payroll_payment_failures enable row level security;
alter table payroll_payment_failures force row level security;
create policy payroll_payment_failures_tenant on payroll_payment_failures
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

create trigger payroll_payment_failures_updated_at before update on payroll_payment_failures
  for each row execute function app.set_updated_at();
