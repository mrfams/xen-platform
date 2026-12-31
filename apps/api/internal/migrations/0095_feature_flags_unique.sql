-- 0095: app-level feature flags get their own table. A platform admin schema
-- can also define a table called feature_flags with a different shape, so the
-- two must not share a name. Existing rows from the old app table are copied
-- only when it has the expected app columns.
create table if not exists app_feature_flags (
  key text not null,
  tenant_id uuid references tenants (id) on delete cascade,
  scope text generated always as (coalesce(tenant_id::text, '')) stored,
  enabled boolean not null default false,
  rollout_bps int not null default 10000 check (rollout_bps between 0 and 10000),
  description text not null default '',
  updated_at timestamptz not null default now(),
  primary key (key, scope)
);

alter table public.app_feature_flags enable row level security;
alter table public.app_feature_flags force row level security;
drop policy if exists app_feature_flags_tenant on public.app_feature_flags;
create policy app_feature_flags_tenant on public.app_feature_flags
  using (tenant_id = app.current_tenant() or tenant_id is null)
  with check (tenant_id = app.current_tenant() or tenant_id is null);

do $$
begin
  if exists (select 1 from information_schema.columns where table_schema = 'public' and table_name = 'feature_flags' and column_name = 'rollout_bps')
     and exists (select 1 from information_schema.columns where table_schema = 'public' and table_name = 'feature_flags' and column_name = 'tenant_id')
     and not exists (select 1 from information_schema.columns where table_schema = 'public' and table_name = 'feature_flags' and column_name = 'scope')
  then
    insert into app_feature_flags (key, tenant_id, enabled, rollout_bps, description, updated_at)
    select key, tenant_id, enabled, rollout_bps, description, updated_at from feature_flags
    on conflict (key, scope) do nothing;
  end if;
end $$;

insert into app_feature_flags (key, tenant_id, enabled, rollout_bps, description, updated_at)
values
  ('imports.csv', null, true, 10000, 'CSV import endpoints. Set enabled=false for a kill switch.', now()),
  ('webhooks.outbound', null, true, 10000, 'Outbound webhook replay and test sends. Set enabled=false for a kill switch.', now())
on conflict (key, scope) do nothing;
