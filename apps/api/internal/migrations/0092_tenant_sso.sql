-- 0092: per-tenant OIDC single sign-on config and email-domain routing.

create table if not exists tenant_sso (
  tenant_id           uuid primary key references tenants (id) on delete cascade,
  enabled             boolean not null default false,
  enforced            boolean not null default false,
  issuer              text not null default '',
  client_id           text not null default '',
  client_secret_sealed text not null default '',
  updated_by          uuid references users (id) on delete set null,
  updated_at          timestamptz not null default now()
);

alter table public.tenant_sso enable row level security;
alter table public.tenant_sso force row level security;
drop policy if exists tenant_sso_tenant on public.tenant_sso;
create policy tenant_sso_tenant on public.tenant_sso
  using (tenant_id = app.current_tenant())
  with check (tenant_id = app.current_tenant());

create table if not exists sso_domains (
  domain    text primary key,
  tenant_id uuid not null references tenant_sso (tenant_id) on delete cascade,
  created_at timestamptz not null default now()
);

alter table public.sso_domains enable row level security;
alter table public.sso_domains force row level security;
drop policy if exists sso_domains_tenant on public.sso_domains;
create policy sso_domains_tenant on public.sso_domains
  using (tenant_id = app.current_tenant())
  with check (tenant_id = app.current_tenant());

-- Public sign-in start must find a tenant from an email domain before any
-- session exists. The policy exposes only the row whose domain was placed in
-- the request-scoped GUC.
drop policy if exists sso_domains_lookup on public.sso_domains;
create policy sso_domains_lookup on public.sso_domains
  for select
  using (domain = nullif(current_setting('app.sso_domain', true), ''));
