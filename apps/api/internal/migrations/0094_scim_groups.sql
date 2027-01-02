-- 0094: SCIM 2.0 Groups. Groups are mirrored from the identity provider
-- with their member user IDs. They do not grant Xeem permissions; user
-- roles stay controlled by User.role / the Xeem role extension.

create table if not exists scim_groups (
  id           uuid primary key default gen_random_uuid(),
  tenant_id    uuid not null references tenants (id) on delete cascade,
  display_name text not null,
  external_id  text,
  created_at   timestamptz not null default now(),
  updated_at   timestamptz not null default now(),
  unique (tenant_id, display_name),
  unique (tenant_id, external_id)
);

alter table public.scim_groups enable row level security;
alter table public.scim_groups force row level security;
drop policy if exists scim_groups_tenant on public.scim_groups;
create policy scim_groups_tenant on public.scim_groups
  using (tenant_id = app.current_tenant())
  with check (tenant_id = app.current_tenant());

create table if not exists scim_group_members (
  tenant_id uuid not null references tenants (id) on delete cascade,
  group_id  uuid not null references scim_groups (id) on delete cascade,
  user_id   uuid not null references users (id) on delete cascade,
  primary key (group_id, user_id)
);

alter table public.scim_group_members enable row level security;
alter table public.scim_group_members force row level security;
drop policy if exists scim_group_members_tenant on public.scim_group_members;
create policy scim_group_members_tenant on public.scim_group_members
  using (tenant_id = app.current_tenant())
  with check (tenant_id = app.current_tenant());
