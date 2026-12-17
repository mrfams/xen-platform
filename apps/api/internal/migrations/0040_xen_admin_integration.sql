-- 0040_xen_admin_integration: platform status fields managed by Xen Admin.
alter table tenants add column if not exists status text not null default 'active'
  check (status in ('active','suspended','closed'));
alter table users add column if not exists status text not null default 'active'
  check (status in ('active','suspended','pending_deletion'));
create index if not exists tenants_status_idx on tenants (status);
create index if not exists users_status_idx on users (status);
