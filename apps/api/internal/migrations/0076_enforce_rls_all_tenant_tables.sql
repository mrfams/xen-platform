-- 0076_enforce_rls_all_tenant_tables: close the RLS gap.

-- Every public table that carries tenant_id must have row-level security
-- enabled and forced, with a tenant policy. Earlier capability migrations
-- created tenant tables without the RLS block. This migration finds them
-- from the catalog and applies the same policy shape the core tables use
-- (tenant rows only, plus global rows where tenant_id is null, as the
-- existing platform tables do).

do $$
declare
  t record;
  pol_name text;
begin
  for t in
    select c.relname
    from pg_class c
    join pg_namespace n on n.oid = c.relnamespace
    where n.nspname = 'public'
      and c.relkind = 'r'
      and exists (
        select 1 from information_schema.columns col
        where col.table_schema = 'public' and col.table_name = c.relname
          and col.column_name = 'tenant_id'
      )
  loop
    execute format('alter table public.%I enable row level security', t.relname);
    execute format('alter table public.%I force row level security', t.relname);
    if not exists (
      select 1 from pg_policies p
      where p.schemaname = 'public' and p.tablename = t.relname
    ) then
      pol_name := t.relname || '_tenant';
      execute format(
        'create policy %I on public.%I using (tenant_id = app.current_tenant() or tenant_id is null) with check (tenant_id = app.current_tenant() or tenant_id is null)',
        pol_name, t.relname
      );
    end if;
  end loop;
end $$;
