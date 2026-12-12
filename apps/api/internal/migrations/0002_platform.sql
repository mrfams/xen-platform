-- 0002_platform: agent identities, auth tokens, outbox, meta-model, engines, packs, capabilities.

-- ---------------------------------------------------------- agent_identities

create table agent_identities (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid not null references tenants (id) on delete cascade,
  name        text not null,
  role        text not null default 'agent',
  enabled     bool not null default true,
  created_at  timestamptz not null default now(),
  updated_at  timestamptz not null default now()
);

create trigger agent_identities_updated_at before update on agent_identities
  for each row execute function app.set_updated_at();
create index agent_identities_tenant_idx on agent_identities (tenant_id);

-- ------------------------------------------------------------- auth_tokens

create table auth_tokens (
  id          uuid primary key default gen_random_uuid(),
  user_id     uuid not null references users (id) on delete cascade,
  kind        text not null check (kind in ('verify_email', 'password_reset', 'invite')),
  token_hash  text not null unique,
  expires_at  timestamptz not null,
  used_at     timestamptz,
  created_at  timestamptz not null default now()
);

create index auth_tokens_user_idx on auth_tokens (user_id);

-- ------------------------------------------------------------------ outbox

create table outbox (
  id           uuid primary key default gen_random_uuid(),
  tenant_id    uuid references tenants (id) on delete cascade,
  kind         text not null check (kind in ('email', 'job')),
  payload      jsonb not null,
  status       text not null default 'pending'
               check (status in ('pending', 'sent', 'failed', 'dead')),
  attempts     int not null default 0,
  available_at timestamptz not null default now(),
  sent_at      timestamptz,
  last_error   text,
  idempotency_key text,
  created_at   timestamptz not null default now()
);

create index outbox_tenant_idx on outbox (tenant_id);
create index outbox_due_idx on outbox (status, available_at, attempts);
create unique index outbox_idem_idx on outbox (tenant_id, idempotency_key)
  where idempotency_key is not null;

-- --------------------------------------------------------------- object_defs

create table object_defs (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid references tenants (id) on delete cascade,
  key         text not null,
  label       text not null,
  is_core     bool not null default false,
  created_at  timestamptz not null default now(),
  updated_at  timestamptz not null default now(),
  unique (tenant_id, key)
);

create trigger object_defs_updated_at before update on object_defs
  for each row execute function app.set_updated_at();
create index object_defs_tenant_idx on object_defs (tenant_id);

-- ---------------------------------------------------------------- field_defs

create table field_defs (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid references tenants (id) on delete cascade,
  object_key  text not null,
  key         text not null,
  label       text not null,
  type        text not null check (type in ('text','number','bool','date','money','json')),
  required    bool not null default false,
  is_core     bool not null default false,
  created_at  timestamptz not null default now(),
  updated_at  timestamptz not null default now(),
  unique (tenant_id, object_key, key)
);

create trigger field_defs_updated_at before update on field_defs
  for each row execute function app.set_updated_at();
create index field_defs_tenant_idx on field_defs (tenant_id);

-- ------------------------------------------------------------------- modules

create table modules (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid not null references tenants (id) on delete cascade,
  key         text not null,
  enabled     bool not null default true,
  created_at  timestamptz not null default now(),
  updated_at  timestamptz not null default now(),
  unique (tenant_id, key)
);

create trigger modules_updated_at before update on modules
  for each row execute function app.set_updated_at();
create index modules_tenant_idx on modules (tenant_id);

-- --------------------------------------------------------------------- rules

create table rules (
  id          uuid primary key default gen_random_uuid(),
  code        text not null,
  scope       text not null default 'tenant',
  tenant_id   uuid references tenants (id) on delete cascade,
  country     text,
  region      text,
  module      text not null default 'payroll',
  status      text not null default 'draft'
              check (status in ('draft','approved','archived')),
  active_version_id uuid,
  created_at  timestamptz not null default now(),
  updated_at  timestamptz not null default now(),
  unique (tenant_id, code, scope, country, region)
);

create trigger rules_updated_at before update on rules
  for each row execute function app.set_updated_at();
create index rules_tenant_idx on rules (tenant_id, module, code);

create table rule_versions (
  id              uuid primary key default gen_random_uuid(),
  tenant_id       uuid references tenants (id) on delete cascade,
  rule_id         uuid not null references rules (id) on delete cascade,
  version         int not null,
  expression      text not null,
  params          jsonb not null default '{}'::jsonb,
  test_cases      jsonb not null default '[]'::jsonb,
  effective_from  date,
  effective_to    date,
  source          text,
  created_by      uuid references users (id) on delete set null,
  created_at      timestamptz not null default now(),
  unique (rule_id, version)
);

create index rule_versions_rule_idx on rule_versions (rule_id, version desc);
create index rule_versions_tenant_idx on rule_versions (tenant_id);

alter table rules
  add constraint rules_active_version_fk
  foreign key (active_version_id) references rule_versions (id) on delete set null;

-- ----------------------------------------------------------------- workflows

create table workflow_defs (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid references tenants (id) on delete cascade,
  key         text not null,
  label       text not null,
  steps       jsonb not null default '[]'::jsonb,
  version     int not null default 1,
  created_at  timestamptz not null default now(),
  updated_at  timestamptz not null default now(),
  unique (tenant_id, key, version)
);

create trigger workflow_defs_updated_at before update on workflow_defs
  for each row execute function app.set_updated_at();
create index workflow_defs_tenant_idx on workflow_defs (tenant_id);

create table workflow_instances (
  id              uuid primary key default gen_random_uuid(),
  tenant_id       uuid not null references tenants (id) on delete cascade,
  def_id          uuid not null references workflow_defs (id) on delete cascade,
  entity_type     text not null,
  entity_id       text not null,
  state           text not null default 'open',
  current_step    text,
  history         jsonb not null default '[]'::jsonb,
  created_at      timestamptz not null default now(),
  updated_at      timestamptz not null default now()
);

create trigger workflow_instances_updated_at before update on workflow_instances
  for each row execute function app.set_updated_at();
create index workflow_instances_tenant_idx on workflow_instances (tenant_id, entity_type, entity_id);

-- ----------------------------------------------------------- document_templates

create table document_templates (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid references tenants (id) on delete cascade,
  key         text not null,
  kind        text not null,
  body        text not null,
  version     int not null default 1,
  active      bool not null default true,
  created_at  timestamptz not null default now(),
  updated_at  timestamptz not null default now(),
  unique (tenant_id, key, version)
);

create trigger document_templates_updated_at before update on document_templates
  for each row execute function app.set_updated_at();
create index document_templates_tenant_idx on document_templates (tenant_id);

-- ------------------------------------------------------------------ policies

create table policies (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid not null references tenants (id) on delete cascade,
  agent_id    uuid references agent_identities (id) on delete cascade,
  tool_key    text not null,
  risk        text not null check (risk in ('read','write_draft','write_direct')),
  amount_cap_cents bigint,
  enabled     bool not null default true,
  hours       jsonb,
  created_at  timestamptz not null default now(),
  updated_at  timestamptz not null default now(),
  unique (agent_id, tool_key)
);

create trigger policies_updated_at before update on policies
  for each row execute function app.set_updated_at();
create index policies_tenant_idx on policies (tenant_id, tool_key);

-- --------------------------------------------------------------------- packs

create table packs (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid references tenants (id) on delete cascade,
  key         text not null,
  name        text not null,
  kind        text not null check (kind in ('country','industry')),
  version     int not null default 1,
  source      text,
  created_at  timestamptz not null default now(),
  unique (tenant_id, key, version)
);

create index packs_tenant_idx on packs (tenant_id);

create table pack_items (
  id          uuid primary key default gen_random_uuid(),
  pack_id     uuid not null references packs (id) on delete cascade,
  kind        text not null,
  key         text not null,
  payload     jsonb not null,
  unique (pack_id, kind, key)
);

create index pack_items_pack_idx on pack_items (pack_id);

-- ---------------------------------------------------------------- capabilities

create table capabilities (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid references tenants (id) on delete cascade,
  module      text not null,
  capability  text not null,
  description text not null default '',
  test_ref    text not null default '',
  created_at  timestamptz not null default now(),
  unique (tenant_id, module, capability)
);

create index capabilities_tenant_idx on capabilities (tenant_id, module);

-- -------------------------------------------------------------------- gap_log

create table gap_log (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid references tenants (id) on delete cascade,
  capability  text,
  detail      text not null,
  kind        text not null check (kind in ('configure','compose','extend','core_bug')),
  status      text not null default 'open',
  created_at  timestamptz not null default now()
);

create index gap_log_tenant_idx on gap_log (tenant_id, status);

-- ----------------------------------------------------------------------- RLS

alter table agent_identities enable row level security;
alter table agent_identities force row level security;
create policy agent_identities_tenant on agent_identities
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table outbox enable row level security;
alter table outbox force row level security;
create policy outbox_tenant on outbox
  using (tenant_id = app.current_tenant() or tenant_id is null)
  with check (tenant_id = app.current_tenant() or tenant_id is null);

alter table object_defs enable row level security;
alter table object_defs force row level security;
create policy object_defs_tenant on object_defs
  using (tenant_id = app.current_tenant() or tenant_id is null)
  with check (tenant_id = app.current_tenant() or tenant_id is null);

alter table field_defs enable row level security;
alter table field_defs force row level security;
create policy field_defs_tenant on field_defs
  using (tenant_id = app.current_tenant() or tenant_id is null)
  with check (tenant_id = app.current_tenant() or tenant_id is null);

alter table modules enable row level security;
alter table modules force row level security;
create policy modules_tenant on modules
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table rules enable row level security;
alter table rules force row level security;
create policy rules_tenant on rules
  using (tenant_id = app.current_tenant() or tenant_id is null)
  with check (tenant_id = app.current_tenant() or tenant_id is null);

alter table rule_versions enable row level security;
alter table rule_versions force row level security;
create policy rule_versions_tenant on rule_versions
  using (tenant_id = app.current_tenant() or tenant_id is null)
  with check (tenant_id = app.current_tenant() or tenant_id is null);

alter table workflow_defs enable row level security;
alter table workflow_defs force row level security;
create policy workflow_defs_tenant on workflow_defs
  using (tenant_id = app.current_tenant() or tenant_id is null)
  with check (tenant_id = app.current_tenant() or tenant_id is null);

alter table workflow_instances enable row level security;
alter table workflow_instances force row level security;
create policy workflow_instances_tenant on workflow_instances
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table document_templates enable row level security;
alter table document_templates force row level security;
create policy document_templates_tenant on document_templates
  using (tenant_id = app.current_tenant() or tenant_id is null)
  with check (tenant_id = app.current_tenant() or tenant_id is null);

alter table policies enable row level security;
alter table policies force row level security;
create policy policies_tenant on policies
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table packs enable row level security;
alter table packs force row level security;
create policy packs_tenant on packs
  using (tenant_id = app.current_tenant() or tenant_id is null)
  with check (tenant_id = app.current_tenant() or tenant_id is null);

alter table pack_items enable row level security;
alter table pack_items force row level security;
create policy pack_items_tenant on pack_items
  using (exists (select 1 from packs p where p.id = pack_items.pack_id and (p.tenant_id = app.current_tenant() or p.tenant_id is null)))
  with check (exists (select 1 from packs p where p.id = pack_items.pack_id and (p.tenant_id = app.current_tenant() or p.tenant_id is null)));

alter table capabilities enable row level security;
alter table capabilities force row level security;
create policy capabilities_tenant on capabilities
  using (tenant_id = app.current_tenant() or tenant_id is null)
  with check (tenant_id = app.current_tenant() or tenant_id is null);

alter table gap_log enable row level security;
alter table gap_log force row level security;
create policy gap_log_tenant on gap_log
  using (tenant_id = app.current_tenant() or tenant_id is null)
  with check (tenant_id = app.current_tenant() or tenant_id is null);
