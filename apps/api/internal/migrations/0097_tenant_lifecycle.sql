-- 0097_tenant_lifecycle: a company can be paused (suspended), closed, or
-- deleted, and an owner can restore it for 30 days after deletion. The old
-- check allowed only active/suspended/closed, so DELETE /v1/tenant failed.
--
-- The status check was added twice in history with generated names, so drop
-- every check constraint on tenants that mentions status, then add one.

do $$
declare c record;
begin
  for c in
    select conname
    from pg_constraint
    where conrelid = 'tenants'::regclass
      and contype = 'c'
      and pg_get_constraintdef(oid) like '%status%'
  loop
    execute format('alter table tenants drop constraint %I', c.conname);
  end loop;
end $$;

alter table tenants
  add constraint tenants_status_check
  check (status in ('active', 'suspended', 'closed', 'deleted'));

alter table tenants add column if not exists status_changed_at timestamptz not null default now();
alter table tenants add column if not exists status_changed_by uuid references users (id) on delete set null;
alter table tenants add column if not exists deleted_at timestamptz;

-- No index here on purpose: migrations run in one transaction, so a plain
-- CREATE INDEX would lock the tenants table and CONCURRENTLY cannot run in a
-- transaction. The status and restore-window queries scan tens of thousands of
-- rows at most today. When the table is large, add these with CONCURRENTLY as
-- an ops step (documented in RUNBOOK under "Company pause and restore"):
--   create index concurrently if not exists tenants_status_idx on tenants (status);
--   create index concurrently if not exists tenants_deleted_at_idx on tenants (deleted_at) where deleted_at is not null;
