-- Inventory and intercompany need three default accounts that the startup
-- chart now creates. Add them to organizations made before this change.
insert into accounts (tenant_id, code, name, type, normal)
select t.id, v.code, v.name, v.type, v.normal
from tenants t
cross join (values
  ('1150', 'Intercompany Interest Receivable', 'asset', 'debit'),
  ('1200', 'Intercompany Receivable', 'asset', 'debit'),
  ('1300', 'Inventory', 'asset', 'debit'),
  ('4020', 'Interest Income', 'income', 'credit'),
  ('5045', 'Cost of Goods Sold', 'expense', 'debit')
) as v(code, name, type, normal)
on conflict (tenant_id, code) do nothing;
