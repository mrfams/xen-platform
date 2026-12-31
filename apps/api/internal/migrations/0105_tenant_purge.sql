-- 0105_tenant_purge: manual purge of a closed company with a two-person rule.
-- An owner asks for the purge after the 30-day restore window. A different
-- owner approves. The purge itself is a hard delete; the log row stays to
-- show that it happened (it has no foreign key to tenants).

create table if not exists tenant_purge_requests (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  requested_by  uuid references users (id) on delete set null,
  reason        text not null default '',
  status        text not null default 'pending' check (status in ('pending','approved','rejected')),
  decided_by    uuid references users (id) on delete set null,
  decided_at    timestamptz,
  created_at    timestamptz not null default now()
);

alter table tenant_purge_requests enable row level security;
alter table tenant_purge_requests force row level security;
drop policy if exists tenant_purge_requests_tenant on tenant_purge_requests;
create policy tenant_purge_requests_tenant on tenant_purge_requests
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

create table if not exists tenant_purge_log (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null,
  slug          text not null default '',
  name          text not null default '',
  reason        text not null default '',
  requested_by  uuid,
  approved_by   uuid,
  requested_at  timestamptz,
  purged_at     timestamptz not null default now()
);
