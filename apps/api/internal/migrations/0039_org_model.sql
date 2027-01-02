-- 0039_org_model: universal organization model.
-- Organizations (tenants) get descriptive profile fields, custom fields,
-- configurable roles/permissions, invitations, ownership transfers, and
-- optional teams/locations. Each organization starts with one legal entity.
-- All new business tables use the same tenant RLS pattern as the rest.

-- ----------------------------------------------------- organization profile

alter table tenants add column if not exists org_type text not null default '';
alter table tenants add column if not exists timezone text not null default 'UTC';
alter table tenants add column if not exists legal_name text not null default '';
alter table tenants add column if not exists registration_number text not null default '';
alter table tenants add column if not exists tax_id text not null default '';
alter table tenants add column if not exists location text not null default '';
alter table tenants add column if not exists address text not null default '';
alter table tenants add column if not exists custom_fields jsonb not null default '[]'::jsonb;
alter table tenants add column if not exists created_by uuid references users (id) on delete set null;

alter table legal_entities add column if not exists legal_name text not null default '';
alter table legal_entities add column if not exists registration_number text not null default '';
alter table legal_entities add column if not exists tax_id text not null default '';
alter table legal_entities add column if not exists address text not null default '';
alter table legal_entities add column if not exists timezone text not null default '';
alter table legal_entities add column if not exists bank_details text not null default '';

-- -------------------------------------------------- memberships hardening

alter table sessions add column if not exists tenant_id uuid references tenants (id) on delete set null;

-- Older sessions used the first membership. Keep them attached to it.
update sessions s
set tenant_id = (
  select m.tenant_id from memberships m
  where m.user_id = s.user_id and m.status = 'active'
  order by m.created_at asc limit 1
)
where s.tenant_id is null and s.kind = 'session';

alter table memberships drop constraint if exists memberships_role_check;
update memberships set role = 'employee' where role = 'member';
update module_permissions set role = 'employee' where role = 'member';
alter table memberships add constraint memberships_role_check check (role <> '' and length(role) <= 64);

alter table memberships drop constraint if exists memberships_status_check;
update memberships set status = 'suspended' where status = 'deactivated';
alter table memberships add constraint memberships_status_check check (status in ('active', 'suspended', 'removed'));

-- ------------------------------------------------------------- org roles

create table if not exists org_roles (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid not null references tenants (id) on delete cascade,
  key         text not null,
  name        text not null,
  description text not null default '',
  rank        int not null default 20,
  is_system   boolean not null default false,
  created_at  timestamptz not null default now(),
  updated_at  timestamptz not null default now(),
  unique (tenant_id, key)
);
create trigger org_roles_updated_at before update on org_roles
  for each row execute function app.set_updated_at();
create index if not exists org_roles_tenant_idx on org_roles (tenant_id);

create table if not exists role_permissions (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid not null references tenants (id) on delete cascade,
  role_key    text not null,
  permission  text not null,
  created_at  timestamptz not null default now(),
  unique (tenant_id, role_key, permission)
);
create index if not exists role_permissions_tenant_idx on role_permissions (tenant_id, role_key);

create table if not exists membership_permissions (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid not null references tenants (id) on delete cascade,
  user_id     uuid not null references users (id) on delete cascade,
  permission  text not null,
  effect      text not null check (effect in ('allow', 'deny')),
  created_at  timestamptz not null default now(),
  unique (tenant_id, user_id, permission)
);
create index if not exists membership_permissions_tenant_idx on membership_permissions (tenant_id, user_id);

-- Seed default roles and permission bundles for existing organizations
-- before RLS is forced on these tables. New organizations are seeded in Go.
insert into org_roles (tenant_id, key, name, description, rank, is_system)
select t.id, v.key, v.name, v.description, v.rank, true
from tenants t
cross join (values
  ('owner',    'Owner',               'Full control of the organization, including ownership transfer.', 5),
  ('admin',    'Administrator',       'Administers people, settings, money, and payroll.', 4),
  ('manager',  'Manager',             'Prepares and approves work in their areas and manages people.', 3),
  ('employee', 'Employee',            'Works in the organization. Can read records and ask Xeem for help.', 2),
  ('external', 'External collaborator','Outside collaborator. Sees only the organization profile unless granted more.', 0),
  ('viewer',   'Viewer',              'Read-only access to records.', 1)
) as v(key, name, description, rank)
on conflict (tenant_id, key) do nothing;

insert into role_permissions (tenant_id, role_key, permission)
select t.id, g.role_key, g.permission
from tenants t
cross join (values
  -- owner: every permission
  ('owner','org.read'),('owner','org.update'),('owner','org.delete'),
  ('owner','members.read'),('owner','members.invite'),('owner','members.manage'),
  ('owner','roles.manage'),('owner','ownership.transfer'),('owner','api_keys.manage'),('owner','audit.read'),
  ('owner','finance.read'),('owner','finance.create'),('owner','finance.update'),('owner','finance.delete'),
  ('owner','finance.approve'),('owner','finance.post'),('owner','finance.pay'),
  ('owner','payroll.read'),('owner','payroll.prepare'),('owner','payroll.approve'),('owner','payroll.pay'),
  ('owner','people.read'),('owner','people.manage'),('owner','people.sensitive'),
  ('owner','approvals.decide'),('owner','agents.use'),('owner','agents.actions'),
  -- administrator: everything except deleting the organization and transferring ownership
  ('admin','org.read'),('admin','org.update'),
  ('admin','members.read'),('admin','members.invite'),('admin','members.manage'),
  ('admin','roles.manage'),('admin','api_keys.manage'),('admin','audit.read'),
  ('admin','finance.read'),('admin','finance.create'),('admin','finance.update'),('admin','finance.delete'),
  ('admin','finance.approve'),('admin','finance.post'),('admin','finance.pay'),
  ('admin','payroll.read'),('admin','payroll.prepare'),('admin','payroll.approve'),('admin','payroll.pay'),
  ('admin','people.read'),('admin','people.manage'),('admin','people.sensitive'),
  ('admin','approvals.decide'),('admin','agents.use'),('admin','agents.actions'),
  -- manager: prepares and approves in their areas
  ('manager','org.read'),('manager','members.read'),
  ('manager','finance.read'),('manager','finance.create'),('manager','finance.update'),
  ('manager','finance.approve'),('manager','finance.post'),
  ('manager','payroll.read'),('manager','payroll.prepare'),('manager','payroll.approve'),
  ('manager','people.read'),('manager','people.manage'),('manager','people.sensitive'),
  ('manager','approvals.decide'),('manager','agents.use'),('manager','agents.actions'),
  -- employee
  ('employee','org.read'),('employee','finance.read'),('employee','payroll.read'),('employee','people.read'),
  ('employee','agents.use'),
  -- external collaborator
  ('external','org.read'),
  -- viewer
  ('viewer','org.read'),('viewer','members.read'),('viewer','finance.read'),('viewer','payroll.read'),('viewer','people.read')
) as g(role_key, permission)
on conflict (tenant_id, role_key, permission) do nothing;

alter table org_roles enable row level security;
alter table org_roles force row level security;
create policy org_roles_tenant on org_roles
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table role_permissions enable row level security;
alter table role_permissions force row level security;
create policy role_permissions_tenant on role_permissions
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table membership_permissions enable row level security;
alter table membership_permissions force row level security;
create policy membership_permissions_tenant on membership_permissions
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

-- ------------------------------------------------------------ invitations

create table if not exists invitations (
  id           uuid primary key default gen_random_uuid(),
  tenant_id    uuid not null references tenants (id) on delete cascade,
  email        text,
  kind         text not null default 'email' check (kind in ('email', 'link')),
  role_key     text not null,
  token_hash   text not null unique,
  status       text not null default 'pending'
               check (status in ('pending', 'accepted', 'declined', 'revoked', 'expired', 'exhausted')),
  max_uses     int not null default 1 check (max_uses >= 1 and max_uses <= 500),
  uses         int not null default 0 check (uses >= 0),
  expires_at   timestamptz not null,
  invited_by   uuid references users (id) on delete set null,
  accepted_by  uuid references users (id) on delete set null,
  accepted_at  timestamptz,
  created_at   timestamptz not null default now(),
  updated_at   timestamptz not null default now(),
  check ((kind = 'email' and email is not null and email <> '') or (kind = 'link'))
);
create index if not exists invitations_tenant_idx on invitations (tenant_id, created_at desc);
create trigger invitations_updated_at before update on invitations
  for each row execute function app.set_updated_at();

alter table invitations enable row level security;
alter table invitations force row level security;
create policy invitations_tenant on invitations
  using (
    tenant_id = app.current_tenant()
    or token_hash = nullif(current_setting('app.invite_token', true), '')
  )
  with check (
    tenant_id = app.current_tenant()
    or token_hash = nullif(current_setting('app.invite_token', true), '')
  );

-- ------------------------------------------------------ ownership transfers

create table if not exists ownership_transfers (
  id             uuid primary key default gen_random_uuid(),
  tenant_id      uuid not null references tenants (id) on delete cascade,
  from_user_id   uuid not null references users (id) on delete cascade,
  to_user_id     uuid not null references users (id) on delete cascade,
  status         text not null default 'pending'
                 check (status in ('pending', 'accepted', 'cancelled', 'expired')),
  expires_at     timestamptz not null,
  accepted_at    timestamptz,
  created_at     timestamptz not null default now(),
  updated_at     timestamptz not null default now()
);
create index if not exists ownership_transfers_tenant_idx on ownership_transfers (tenant_id, created_at desc);
create unique index if not exists ownership_transfers_pending_idx
  on ownership_transfers (tenant_id) where status = 'pending';
create trigger ownership_transfers_updated_at before update on ownership_transfers
  for each row execute function app.set_updated_at();

alter table ownership_transfers enable row level security;
alter table ownership_transfers force row level security;
create policy ownership_transfers_access on ownership_transfers
  using (tenant_id = app.current_tenant() or to_user_id = app.current_user())
  with check (tenant_id = app.current_tenant() or to_user_id = app.current_user());

-- ---------------------------------------------------- optional organization structure

create table if not exists org_teams (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  name          text not null,
  code          text not null default '',
  department_id uuid references departments (id) on delete set null,
  lead_employee_id uuid references employees (id) on delete set null,
  description   text not null default '',
  active        boolean not null default true,
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now(),
  unique (tenant_id, name)
);
create trigger org_teams_updated_at before update on org_teams
  for each row execute function app.set_updated_at();

create table if not exists org_locations (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid not null references tenants (id) on delete cascade,
  name        text not null,
  kind        text not null default 'office',
  country     text not null default '',
  city        text not null default '',
  address     text not null default '',
  timezone    text not null default '',
  active      boolean not null default true,
  created_at  timestamptz not null default now(),
  updated_at  timestamptz not null default now(),
  unique (tenant_id, name)
);
create trigger org_locations_updated_at before update on org_locations
  for each row execute function app.set_updated_at();

alter table org_teams enable row level security;
alter table org_teams force row level security;
create policy org_teams_tenant on org_teams
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table org_locations enable row level security;
alter table org_locations force row level security;
create policy org_locations_tenant on org_locations
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

-- ------------------------------------------- initial legal entity backfill

-- Insert one initial legal entity for every organization that has none.
-- The table has FORCE RLS, so lift FORCE for this controlled backfill and
-- restore it before the migration commits.
alter table legal_entities no force row level security;
insert into legal_entities (tenant_id, code, name, country, currency, fiscal_year_start_month, timezone)
select t.id, 'MAIN', t.name, t.country, t.currency, 1, t.timezone
from tenants t
where not exists (select 1 from legal_entities le where le.tenant_id = t.id)
on conflict (tenant_id, code) do nothing;
alter table legal_entities force row level security;
