-- 0090: SCIM 2.0 provisioning (tenant-scoped bearer tokens and external ids).

create table if not exists scim_tokens (
  id           uuid primary key default gen_random_uuid(),
  tenant_id    uuid not null references tenants (id) on delete cascade,
  name         text not null default '',
  token_hash   text not null unique,
  created_by   uuid references users (id) on delete set null,
  created_at   timestamptz not null default now(),
  last_used_at timestamptz,
  revoked_at   timestamptz
);

alter table public.scim_tokens enable row level security;
alter table public.scim_tokens force row level security;
drop policy if exists scim_tokens_tenant on public.scim_tokens;
create policy scim_tokens_tenant on public.scim_tokens
  using (tenant_id = app.current_tenant())
  with check (tenant_id = app.current_tenant());

create table if not exists scim_users (
  tenant_id   uuid not null references tenants (id) on delete cascade,
  user_id     uuid not null references users (id) on delete cascade,
  external_id text,
  created_at  timestamptz not null default now(),
  primary key (tenant_id, user_id),
  unique (tenant_id, external_id)
);

alter table public.scim_users enable row level security;
alter table public.scim_users force row level security;
drop policy if exists scim_users_tenant on public.scim_users;
create policy scim_users_tenant on public.scim_users
  using (tenant_id = app.current_tenant())
  with check (tenant_id = app.current_tenant());
