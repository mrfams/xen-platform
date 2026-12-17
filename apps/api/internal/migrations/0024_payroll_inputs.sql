-- 0024_payroll_inputs: every pay input in one shape (P2.1).
-- Source + period + approval status + audit for every input:
-- compensation, attendance, shifts, overtime, leave, commissions,
-- bonuses, expenses, loans, manual, agent-prepared, external.
-- The engine folds approved inputs into CalcInput the same way
-- regardless of origin. pay_adjustments rows stay valid (legacy
-- manual adjustments); new inputs also mirror into adjustments
-- when consumed so old reports keep working.
-- RLS pattern as 0013. Money stays integer cents.

create table payroll_inputs (
  tenant_id    uuid not null,
  id           uuid primary key default gen_random_uuid(),
  employee_id  uuid not null references employees (id) on delete cascade,
  employment_id uuid references employments (id) on delete cascade,
  source       text not null default 'manual' check (source in ('compensation','attendance','shifts','overtime','leave','commission','bonus','expense','loan','manual','agent','external')),
  kind         text not null default 'earning' check (kind in ('earning','pretax','deduction','employer_cost')),
  code         text not null default 'input',
  amount_cents bigint not null default 0 check (amount_cents >= 0),
  quantity_hundredths bigint not null default 0 check (quantity_hundredths >= 0),
  period_start date not null,
  period_end   date not null,
  status       text not null default 'pending' check (status in ('pending','approved','rejected','consumed')),
  note         text not null default '',
  consumed_run_id uuid references pay_runs (id) on delete set null,
  created_by   uuid,
  approved_by  uuid,
  approved_at  timestamptz,
  created_at   timestamptz not null default now(),
  updated_at   timestamptz not null default now()
);
create index payroll_inputs_idx on payroll_inputs (tenant_id, employee_id, period_start, status);
create index payroll_inputs_run_idx on payroll_inputs (consumed_run_id);

alter table payroll_inputs enable row level security;
alter table payroll_inputs force row level security;
create policy payroll_inputs_tenant on payroll_inputs
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

create trigger payroll_inputs_updated_at before update on payroll_inputs
  for each row execute function app.set_updated_at();
