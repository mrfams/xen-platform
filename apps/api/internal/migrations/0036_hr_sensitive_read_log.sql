-- Phase 7: sensitive employee read log.
--
-- Every read that returns sensitive fields (date of birth, emergency
-- contact, nationality, work permit, bank last-4, pay terms) writes
-- one row here in the same transaction. A blocked or failed read
-- writes nothing. Rows are never updated or deleted by the service.
-- The agent never receives sensitive fields, so agent reads are
-- logged with exposed=false and an empty field list.

create table if not exists hr_sensitive_read_log (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid not null references tenants (id) on delete cascade,
  employee_id uuid references employees (id) on delete set null,
  reader_id   uuid references users (id) on delete set null,
  reader_role text not null default '',
  actor_type  text not null default 'user' check (actor_type in ('user','agent','system')),
  action      text not null default 'read' check (action in ('read','list','profile','self')),
  exposed     boolean not null default false,
  fields      jsonb not null default '[]'::jsonb,
  created_at  timestamptz not null default now()
);
create index if not exists hr_sensitive_read_log_idx
  on hr_sensitive_read_log (tenant_id, employee_id, created_at desc);
create index if not exists hr_sensitive_read_log_reader_idx
  on hr_sensitive_read_log (tenant_id, reader_id, created_at desc);

alter table hr_sensitive_read_log enable row level security;
alter table hr_sensitive_read_log force row level security;
drop policy if exists hr_sensitive_read_log_tenant on hr_sensitive_read_log;
create policy hr_sensitive_read_log_tenant on hr_sensitive_read_log
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
