-- 0109_worker_types_seed.sql
-- Seed the default worker types for every existing organization so the app
-- can show a picker instead of a free-text field. New organizations get the
-- same rows from seedOrganizationTx.

insert into worker_types (tenant_id, code, name)
select t.id, w.code, w.name
from tenants t
cross join (values
  ('employee', 'Employee'),
  ('contractor', 'Contractor'),
  ('intern', 'Intern'),
  ('part_time', 'Part-time'),
  ('volunteer', 'Volunteer')
) as w(code, name)
where not exists (
  select 1 from worker_types wt
  where wt.tenant_id = t.id and wt.code = w.code
);
