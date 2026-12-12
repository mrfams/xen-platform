-- 0008_leave_balances: per-employee, per-kind leave entitlement and use.
-- One row per employee+kind+year. ent_hundredths is the full entitlement
-- in hundredths of a day (2500 = 25 days). Used days come from approved
-- leave_requests in that calendar year; pending days are shown apart.
-- Grants are adjustment rows (positive = grant/adjust, negative = reduce).
-- Accrual plans stay rule data; nothing here hardcodes a policy.

create table leave_balances (
  id               uuid primary key default gen_random_uuid(),
  tenant_id        uuid not null references tenants (id) on delete cascade,
  employee_id      uuid not null references employees (id) on delete cascade,
  kind             text not null default 'pto',
  year             int not null,
  ent_hundredths   bigint not null default 0 check (ent_hundredths >= 0),
  carryover_hundredths bigint not null default 0,
  created_at       timestamptz not null default now(),
  updated_at       timestamptz not null default now(),
  unique (tenant_id, employee_id, kind, year)
);

create trigger leave_balances_updated_at before update on leave_balances
  for each row execute function app.set_updated_at();
create index leave_balances_idx on leave_balances (tenant_id, employee_id, year);

create table leave_adjustments (
  id               uuid primary key default gen_random_uuid(),
  tenant_id        uuid not null references tenants (id) on delete cascade,
  employee_id      uuid not null references employees (id) on delete cascade,
  kind             text not null default 'pto',
  year             int not null,
  delta_hundredths bigint not null check (delta_hundredths <> 0),
  reason           text,
  created_at       timestamptz not null default now()
);
create index leave_adjustments_idx on leave_adjustments (tenant_id, employee_id, kind, year);

alter table leave_balances enable row level security;
alter table leave_balances force row level security;
create policy leave_balances_tenant on leave_balances
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table leave_adjustments enable row level security;
alter table leave_adjustments force row level security;
create policy leave_adjustments_tenant on leave_adjustments
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
