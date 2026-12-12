-- 0001_core: identity, tenancy, audit and row-level security.

create extension if not exists pgcrypto;

create schema if not exists app;

-- Current tenant for this transaction. Empty string means "no tenant".
create or replace function app.current_tenant() returns uuid
language sql stable as $$
  select nullif(current_setting('app.tenant_id', true), '')::uuid
$$;

-- Current user for this transaction. Used by login and agent actions.
create or replace function app.current_user() returns uuid
language sql stable as $$
  select nullif(current_setting('app.user_id', true), '')::uuid
$$;

create or replace function app.set_updated_at() returns trigger
language plpgsql as $$
begin
  new.updated_at = now();
  return new;
end
$$;

-- ---------------------------------------------------------------- tenants

create table tenants (
  id          uuid primary key default gen_random_uuid(),
  name        text not null,
  slug        text not null unique,
  country     text not null default 'US',
  currency    text not null default 'USD',
  created_at  timestamptz not null default now(),
  updated_at  timestamptz not null default now()
);

create trigger tenants_updated_at before update on tenants
  for each row execute function app.set_updated_at();

-- ------------------------------------------------------------------ users

create table users (
  id                uuid primary key default gen_random_uuid(),
  email             text not null,
  name              text not null default '',
  password_hash     text,
  email_verified_at timestamptz,
  created_at        timestamptz not null default now(),
  updated_at        timestamptz not null default now()
);

create unique index users_email_unique on users (lower(email));

create trigger users_updated_at before update on users
  for each row execute function app.set_updated_at();

-- ------------------------------------------------------------ memberships

create table memberships (
  id         uuid primary key default gen_random_uuid(),
  tenant_id  uuid not null references tenants (id) on delete cascade,
  user_id    uuid not null references users (id) on delete cascade,
  role       text not null default 'member'
             check (role in ('owner', 'admin', 'manager', 'member', 'viewer')),
  created_at timestamptz not null default now(),
  unique (tenant_id, user_id)
);

create index memberships_tenant_idx on memberships (tenant_id);
create index memberships_user_idx on memberships (user_id);

-- --------------------------------------------------------------- sessions

create table sessions (
  id         uuid primary key default gen_random_uuid(),
  user_id    uuid not null references users (id) on delete cascade,
  token_hash text not null unique,
  expires_at timestamptz not null,
  revoked_at timestamptz,
  created_at timestamptz not null default now()
);

create index sessions_user_idx on sessions (user_id);

-- --------------------------------------------------------------- api_keys

create table api_keys (
  id           uuid primary key default gen_random_uuid(),
  tenant_id    uuid not null references tenants (id) on delete cascade,
  name         text not null,
  key_hash     text not null unique,
  scopes       text[] not null default '{}',
  created_by   uuid references users (id) on delete set null,
  last_used_at timestamptz,
  revoked_at   timestamptz,
  created_at   timestamptz not null default now()
);

create index api_keys_tenant_idx on api_keys (tenant_id);

-- -------------------------------------------------------------- audit_log

create table audit_log (
  id          bigint generated always as identity primary key,
  tenant_id   uuid not null references tenants (id) on delete cascade,
  actor_type  text not null check (actor_type in ('user', 'agent', 'system')),
  actor_id    uuid,
  action      text not null,
  entity_type text not null,
  entity_id   text,
  before      jsonb,
  after       jsonb,
  request_id  text,
  created_at  timestamptz not null default now()
);

create index audit_log_tenant_idx on audit_log (tenant_id, created_at desc);
create index audit_log_entity_idx on audit_log (tenant_id, entity_type, entity_id);

-- ------------------------------------------------------------------- RLS
--
-- The app role is the table owner, so we FORCE row-level security.
-- Every request sets app.tenant_id and app.user_id inside a transaction.

alter table memberships enable row level security;
alter table memberships force row level security;

create policy memberships_tenant on memberships
  using (tenant_id = app.current_tenant() or user_id = app.current_user())
  with check (tenant_id = app.current_tenant() or user_id = app.current_user());

alter table api_keys enable row level security;
alter table api_keys force row level security;

create policy api_keys_tenant on api_keys
  using (tenant_id = app.current_tenant())
  with check (tenant_id = app.current_tenant());

alter table audit_log enable row level security;
alter table audit_log force row level security;

create policy audit_log_tenant on audit_log
  using (tenant_id = app.current_tenant())
  with check (tenant_id = app.current_tenant());
