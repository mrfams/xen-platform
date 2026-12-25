-- 0073_hr_org_tenant_status: operational status for organizations.
alter table tenants
  add column if not exists status text not null default 'active'
  check (status in ('active','suspended','closed'));