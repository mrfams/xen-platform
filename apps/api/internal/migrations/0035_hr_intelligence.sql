-- Phase 6: policy versions, country HR rules, custom HR records.
--
-- Policies already exist (hr_policies + acknowledgements, 0015).
-- This adds versions with effective dates, review dates and scope.
-- hr_policies stays the policy; the version row holds the text.
--
-- Country rules are versioned, effective-dated and draft until a
-- person signs. A rule with no source or no signature can never be
-- published. Parameters are tenant data (jsonb); this migration
-- invents no rates, days or amounts.
--
-- Custom record types and records sit on their own tables. They are
-- configured data, not a second workflow engine: each type carries
-- its field list and an ordered approval chain of roles.

-- ---------- policy versions ----------

create table if not exists hr_policy_versions (
  id             uuid primary key default gen_random_uuid(),
  tenant_id      uuid not null references tenants (id) on delete cascade,
  policy_id      uuid not null references hr_policies (id) on delete cascade,
  version        int not null check (version >= 1),
  title          text not null,
  body           text not null default '',
  status         text not null default 'draft'
                 check (status in ('draft','published','superseded')),
  effective_from date,
  effective_to   date,
  review_on      date,
  -- Scope: empty means everyone. Keys: country, classification_code,
  -- worker_type, location (text), department_id (uuid text).
  scope          jsonb not null default '{}'::jsonb,
  created_by     uuid references users (id) on delete set null,
  published_by   uuid references users (id) on delete set null,
  published_at   timestamptz,
  created_at     timestamptz not null default now(),
  updated_at     timestamptz not null default now(),
  unique (tenant_id, policy_id, version)
);
create index if not exists hr_policy_versions_idx
  on hr_policy_versions (tenant_id, policy_id, status, effective_from);
drop trigger if exists hr_policy_versions_updated_at on hr_policy_versions;
create trigger hr_policy_versions_updated_at before update on hr_policy_versions
  for each row execute function app.set_updated_at();

alter table hr_policy_versions enable row level security;
alter table hr_policy_versions force row level security;
drop policy if exists hr_policy_versions_tenant on hr_policy_versions;
create policy hr_policy_versions_tenant on hr_policy_versions
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

-- Acknowledgement for a version is separate from the policy row,
-- so publishing a new version starts again for everyone in scope.
alter table hr_policy_acknowledgements
  add column if not exists version_id uuid references hr_policy_versions (id) on delete cascade;
create index if not exists hr_policy_ack_version_idx
  on hr_policy_acknowledgements (tenant_id, version_id, employee_id);

-- ---------- country HR rules ----------

create table if not exists hr_country_rules (
  id             uuid primary key default gen_random_uuid(),
  tenant_id      uuid not null references tenants (id) on delete cascade,
  country_code   text not null,
  jurisdiction   text not null default 'national',
  topic          text not null,
  title          text not null,
  summary        text not null default '',
  parameters     jsonb not null default '{}'::jsonb,
  status         text not null default 'draft'
                 check (status in ('draft','published','superseded')),
  effective_from date,
  effective_to   date,
  review_on      date,
  source         text not null default '',
  signed_by      uuid references users (id) on delete set null,
  signed_at      timestamptz,
  created_by     uuid references users (id) on delete set null,
  created_at     timestamptz not null default now(),
  updated_at     timestamptz not null default now()
);
create index if not exists hr_country_rules_idx
  on hr_country_rules (tenant_id, country_code, topic, status, effective_from);
drop trigger if exists hr_country_rules_updated_at on hr_country_rules;
create trigger hr_country_rules_updated_at before update on hr_country_rules
  for each row execute function app.set_updated_at();

alter table hr_country_rules enable row level security;
alter table hr_country_rules force row level security;
drop policy if exists hr_country_rules_tenant on hr_country_rules;
create policy hr_country_rules_tenant on hr_country_rules
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

-- ---------- custom HR record types and records ----------

create table if not exists hr_custom_record_types (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid not null references tenants (id) on delete cascade,
  code        text not null,
  name        text not null,
  -- Field list: [{"key","label","type","required"}]. Type is a label
  -- only (text, number, date, cents, boolean); the service checks
  -- required keys are present.
  fields      jsonb not null default '[]'::jsonb,
  -- Ordered approval chain of role names, e.g. ["manager","admin"].
  approval_chain jsonb not null default '[]'::jsonb,
  active      boolean not null default true,
  created_by  uuid references users (id) on delete set null,
  created_at  timestamptz not null default now(),
  updated_at  timestamptz not null default now(),
  unique (tenant_id, code)
);
create index if not exists hr_custom_record_types_idx
  on hr_custom_record_types (tenant_id, active);
drop trigger if exists hr_custom_record_types_updated_at on hr_custom_record_types;
create trigger hr_custom_record_types_updated_at before update on hr_custom_record_types
  for each row execute function app.set_updated_at();

alter table hr_custom_record_types enable row level security;
alter table hr_custom_record_types force row level security;
drop policy if exists hr_custom_record_types_tenant on hr_custom_record_types;
create policy hr_custom_record_types_tenant on hr_custom_record_types
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

create table if not exists hr_custom_records (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid not null references tenants (id) on delete cascade,
  type_id     uuid not null references hr_custom_record_types (id) on delete cascade,
  type_code   text not null default '',
  employee_id uuid references employees (id) on delete set null,
  title       text not null,
  status      text not null default 'draft'
              check (status in ('draft','submitted','approved','rejected')),
  step        int not null default 0,
  data        jsonb not null default '{}'::jsonb,
  created_by  uuid references users (id) on delete set null,
  submitted_by uuid references users (id) on delete set null,
  submitted_at timestamptz,
  decided_by  uuid references users (id) on delete set null,
  decided_at  timestamptz,
  decision_note text not null default '',
  created_at  timestamptz not null default now(),
  updated_at  timestamptz not null default now()
);
create index if not exists hr_custom_records_idx
  on hr_custom_records (tenant_id, type_code, status, employee_id);
drop trigger if exists hr_custom_records_updated_at on hr_custom_records;
create trigger hr_custom_records_updated_at before update on hr_custom_records
  for each row execute function app.set_updated_at();

alter table hr_custom_records enable row level security;
alter table hr_custom_records force row level security;
drop policy if exists hr_custom_records_tenant on hr_custom_records;
create policy hr_custom_records_tenant on hr_custom_records
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
