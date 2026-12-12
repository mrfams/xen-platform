-- 0006_rules_unique: pack reinstall must update rules, not duplicate them.
-- The old unique (tenant_id, code, scope, country, region) never conflicts
-- when country/region are NULL, so each reinstall inserted a new rule row
-- and the rules engine could keep resolving the oldest expression.

-- 1. Dedupe: keep the newest row per identity (coalesce treats NULL as '').
delete from rules r
using rules keep
where r.id <> keep.id
  and coalesce(r.tenant_id::text, '') = coalesce(keep.tenant_id::text, '')
  and r.code = keep.code
  and r.scope = keep.scope
  and coalesce(r.country, '') = coalesce(keep.country, '')
  and coalesce(r.region, '') = coalesce(keep.region, '')
  and r.created_at < keep.created_at;

-- 2. Replace the broken unique constraint with an expression index that
--    treats NULL country/region as ''.
do $$
declare
  con text;
begin
  select conname into con
  from pg_constraint
  where conrelid = 'rules'::regclass and contype = 'u'
    and pg_get_constraintdef(oid) like '%(tenant_id, code, scope, country, region)%';
  if con is not null then
    execute 'alter table rules drop constraint ' || con;
  end if;
end $$;

create unique index rules_identity_uq on rules (
  (coalesce(tenant_id::text, '')),
  code,
  scope,
  (coalesce(country, '')),
  (coalesce(region, ''))
);
