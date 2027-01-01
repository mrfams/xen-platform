-- Tenant scoping guard for worker_types (created in 0108).
-- The table was created with tenant_id but without row-level security.

alter table worker_types enable row level security;
alter table worker_types force row level security;
drop policy if exists worker_types_tenant on worker_types;
create policy worker_types_tenant on worker_types
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
