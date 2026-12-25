-- 0077_pack_versioning: country packs live as versions in the database.
--
-- The JSON files in apps/api/internal/pack/packs are the seed data. The
-- platform catalog (pack_versions) stores every pack version that has ever
-- been known, with its effective dates and a checksum. Installing a pack for
-- a company records which catalog version was installed (pack_installs) and
-- writes dated rule versions. Payroll picks the rule version that applies to
-- the pay period, so a later pack change never rewrites history.

create table if not exists pack_versions (
  id            uuid primary key default gen_random_uuid(),
  pack_key      text not null,
  country       text not null default '',
  year          int not null default 0,
  version       int not null default 1,
  status        text not null default 'draft'
                check (status in ('draft','verified','published','retired')),
  effective_from date not null,
  effective_to  date,
  currency      text not null default '',
  checksum      text not null default '',
  data          jsonb not null default '{}'::jsonb,
  published_at  timestamptz,
  created_at    timestamptz not null default now(),
  unique (pack_key, version)
);

create index if not exists pack_versions_key_idx on pack_versions (pack_key, version desc);
create index if not exists pack_versions_country_idx on pack_versions (country, effective_from desc);

create table if not exists pack_installs (
  id              uuid primary key default gen_random_uuid(),
  tenant_id       uuid not null references tenants (id) on delete cascade,
  pack_version_id uuid not null references pack_versions (id) on delete restrict,
  installed_by    uuid references users (id) on delete set null,
  installed_at    timestamptz not null default now(),
  unique (tenant_id, pack_version_id)
);

create index if not exists pack_installs_tenant_idx on pack_installs (tenant_id);

alter table pack_installs enable row level security;
alter table pack_installs force row level security;
do $$
begin
  if not exists (
    select 1 from pg_policies
    where schemaname = 'public' and tablename = 'pack_installs'
  ) then
    create policy pack_installs_tenant on pack_installs
      using (tenant_id = app.current_tenant() or tenant_id is null)
      with check (tenant_id = app.current_tenant() or tenant_id is null);
  end if;
end $$;

alter table rule_versions
  add column if not exists pack_version_id uuid references pack_versions (id) on delete set null;
create index if not exists rule_versions_pack_version_idx on rule_versions (pack_version_id);

alter table pay_run_lines
  add column if not exists pack_version_id uuid references pack_versions (id) on delete set null;
