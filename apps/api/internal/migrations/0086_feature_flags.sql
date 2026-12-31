-- 0086: app-level feature flags (per tenant or global).
create table if not exists feature_flags (
  key text not null,
  tenant_id uuid references tenants (id) on delete cascade,
  enabled boolean not null default false,
  rollout_bps int not null default 10000,
  description text not null default '',
  updated_at timestamptz not null default now(),
  primary key (key, tenant_id)
);
create index if not exists idx_feature_flags_tenant on feature_flags (tenant_id);
