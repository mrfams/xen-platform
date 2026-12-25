-- 0072_hr_org_membership_scope: department-level membership scoping.
alter table memberships
  add column if not exists department_id uuid references departments (id) on delete set null;

create index if not exists memberships_department_idx on memberships (tenant_id, department_id);