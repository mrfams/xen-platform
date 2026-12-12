-- 0007_pay_adjustments: one-time and recurring-style pay adjustments per employee.
-- Kinds are data-driven: earning, pretax, deduction, employer_cost.
-- An adjustment is consumed by exactly one pay run (consumed_run_id).
-- Recalculating that same run re-includes its own consumed adjustments.

create table pay_adjustments (
  id              uuid primary key default gen_random_uuid(),
  tenant_id       uuid not null references tenants (id) on delete cascade,
  employee_id     uuid not null references employees (id) on delete cascade,
  code            text not null default 'adjustment',
  kind            text not null check (kind in ('earning','pretax','deduction','employer_cost')),
  amount_cents    bigint not null check (amount_cents > 0),
  effective_date  date not null,
  note            text,
  consumed_run_id uuid references pay_runs (id) on delete set null,
  created_at      timestamptz not null default now(),
  updated_at      timestamptz not null default now()
);

create trigger pay_adjustments_updated_at before update on pay_adjustments
  for each row execute function app.set_updated_at();
create index pay_adjustments_idx on pay_adjustments (tenant_id, employee_id, effective_date);
create index pay_adjustments_run_idx on pay_adjustments (consumed_run_id);

alter table pay_adjustments enable row level security;
alter table pay_adjustments force row level security;
create policy pay_adjustments_tenant on pay_adjustments
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
