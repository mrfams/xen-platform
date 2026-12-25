-- Asset disposal posts to these accounts by default. Add them to existing
-- organizations; new organizations get them in their startup chart.
insert into accounts (tenant_id, code, name, type, normal)
select t.id, '4070', 'Gain on Disposal', 'income', 'credit'
from tenants t
on conflict (tenant_id, code) do nothing;

insert into accounts (tenant_id, code, name, type, normal)
select t.id, '5048', 'Loss on Disposal', 'expense', 'debit'
from tenants t
on conflict (tenant_id, code) do nothing;
