-- Tenant scoping guard: two tables added in 0105/0106 carry tenant_id but had
-- no row-level security. Add the standard tenant policy to both.
-- tenant_purge_log is read and written by the API under the tenant context of
-- the purged company. agent_usage is only queried by the agent service, which
-- connects as the DB owner (same as the other agent_* tables, migration 0020);
-- the policy is ready for a restricted role.

alter table tenant_purge_log enable row level security;
alter table tenant_purge_log force row level security;
drop policy if exists tenant_purge_log_tenant on tenant_purge_log;
create policy tenant_purge_log_tenant on tenant_purge_log
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table agent_usage enable row level security;
drop policy if exists agent_usage_tenant on agent_usage;
create policy agent_usage_tenant on agent_usage
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
