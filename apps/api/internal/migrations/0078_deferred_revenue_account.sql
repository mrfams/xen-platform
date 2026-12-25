-- Deferred revenue recognition posts to account 2090 by default. Add it to
-- existing organizations; new organizations get it in their startup chart.
insert into accounts (tenant_id, code, name, type, normal)
select t.id, '2090', 'Deferred Revenue', 'liability', 'credit'
from tenants t
on conflict (tenant_id, code) do nothing;
