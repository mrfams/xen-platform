-- 0096: per-company quotas. A row is optional: a company with no row uses
-- the code defaults in internal/quota. Limits exist so one heavy company
-- cannot fill the shared database and slow the rest.
create table if not exists tenant_quotas (
  tenant_id   uuid primary key references tenants (id) on delete cascade,
  max_members int not null default 50 check (max_members between 1 and 100000),
  max_employees int not null default 500 check (max_employees between 1 and 100000),
  max_agent_runs_month int not null default 2000 check (max_agent_runs_month between 1 and 1000000),
  updated_by  uuid references users (id) on delete set null,
  updated_at  timestamptz not null default now()
);

alter table public.tenant_quotas enable row level security;
alter table public.tenant_quotas force row level security;
drop policy if exists tenant_quotas_tenant on public.tenant_quotas;
create policy tenant_quotas_tenant on public.tenant_quotas
  using (tenant_id = app.current_tenant())
  with check (tenant_id = app.current_tenant());
