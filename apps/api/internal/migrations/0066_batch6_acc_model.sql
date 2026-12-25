alter table accounts add column if not exists parent_id uuid;
alter table accounts add column if not exists currency text not null default '';
alter table accounts add column if not exists restricted boolean not null default false;
alter table accounts add column if not exists control_account boolean not null default false;
alter table accounts add column if not exists active boolean not null default true;
alter table accounts add column if not exists mapping_code text not null default '';
alter table journals add column if not exists status text not null default 'posted';
alter table journals add column if not exists currency text not null default '';
alter table journals add column if not exists base_currency text not null default '';
alter table journals add column if not exists exchange_rate numeric(18,6) not null default 1;
alter table journals add column if not exists submitted_by uuid;
alter table journals add column if not exists approved_by uuid;
alter table journals add column if not exists approved_at timestamptz;
alter table journals add column if not exists reversal_of uuid;
alter table journals add column if not exists period_id uuid;
alter table journals add column if not exists rounding_account_id uuid;
alter table journal_lines add column if not exists line_order int not null default 0;
alter table journal_lines add column if not exists currency text not null default '';
alter table journal_lines add column if not exists foreign_amount_cents bigint not null default 0;
alter table journal_lines add column if not exists exchange_rate numeric(18,6) not null default 1;
alter table journal_lines add column if not exists dimension jsonb not null default '{}'::jsonb;
alter table fiscal_periods add column if not exists fiscal_year int;
alter table fiscal_periods add column if not exists calendar_type text not null default '';
alter table fixed_assets add column if not exists acquisition_journal_id uuid;
alter table fixed_assets add column if not exists capitalisation_date date;
alter table fixed_assets add column if not exists in_service_date date;
alter table fixed_assets add column if not exists method text not null default 'straight_line';
alter table fixed_assets add column if not exists residual_cents bigint not null default 0;
alter table fixed_assets add column if not exists impairment_cents bigint not null default 0;
alter table fixed_assets add column if not exists component_of uuid;
alter table fixed_assets add column if not exists transfer_date date;
alter table fixed_assets add column if not exists location_id uuid;
alter table bank_reconciliations add column if not exists reopened_at timestamptz;
alter table bank_reconciliations add column if not exists matched_by uuid;
alter table invoices add column if not exists currency text not null default '';
alter table invoices add column if not exists exchange_rate numeric(18,6) not null default 1;
alter table bills add column if not exists currency text not null default '';
alter table bills add column if not exists exchange_rate numeric(18,6) not null default 1;
create table if not exists account_mappings (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  account_id uuid,
  mapping_type text not null default '',
  mapping_code text not null default '',
  created_at timestamptz not null default now()
);
create table if not exists journal_rounding_policies (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  tolerance_cents bigint not null default 0,
  rounding_account_id uuid,
  created_at timestamptz not null default now()
);
create table if not exists journal_drafts (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  journal_id uuid,
  lines jsonb not null default '[]'::jsonb,
  status text not null default 'draft',
  created_at timestamptz not null default now()
);
create table if not exists journal_attachments (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  journal_id uuid,
  file_name text not null default '',
  created_at timestamptz not null default now()
);
create table if not exists fiscal_calendars (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  name text not null default '',
  calendar_type text not null default 'standard',
  fiscal_year_start_month int not null default 1,
  created_at timestamptz not null default now()
);
create table if not exists opening_balance_migrations (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  status text not null default 'pending',
  mapping jsonb not null default '{}'::jsonb,
  created_at timestamptz not null default now()
);
create table if not exists accrual_schedules (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  account_id uuid,
  amount_cents bigint not null default 0,
  start_date date,
  end_date date,
  status text not null default 'active',
  created_at timestamptz not null default now()
);
create table if not exists prepayment_schedules (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  account_id uuid,
  amount_cents bigint not null default 0,
  start_date date,
  end_date date,
  status text not null default 'active',
  created_at timestamptz not null default now()
);
create table if not exists asset_acquisitions (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  asset_id uuid,
  amount_cents bigint not null default 0,
  journal_id uuid,
  created_at timestamptz not null default now()
);
create table if not exists asset_depreciation_schedules (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  asset_id uuid,
  period_date date,
  amount_cents bigint not null default 0,
  created_at timestamptz not null default now()
);
create table if not exists asset_impairments (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  asset_id uuid,
  amount_cents bigint not null default 0,
  created_at timestamptz not null default now()
);
create table if not exists asset_transfers (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  asset_id uuid,
  from_location text not null default '',
  to_location text not null default '',
  created_at timestamptz not null default now()
);
create table if not exists consolidation_groups (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  name text not null default '',
  created_at timestamptz not null default now()
);
create table if not exists consolidation_ownerships (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  group_id uuid,
  entity_id uuid,
  ownership_percent numeric(9,4) not null default 0,
  created_at timestamptz not null default now()
);
create table if not exists intercompany_matches (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  from_entity_id uuid,
  to_entity_id uuid,
  amount_cents bigint not null default 0,
  created_at timestamptz not null default now()
);
create table if not exists consolidation_eliminations (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  group_id uuid,
  amount_cents bigint not null default 0,
  created_at timestamptz not null default now()
);
create table if not exists financial_statements (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  statement_type text not null default '',
  period_start date,
  period_end date,
  payload jsonb not null default '{}'::jsonb,
  created_at timestamptz not null default now()
);
create table if not exists accounting_policies (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  framework text not null default 'accrual',
  organisation_type text not null default '',
  created_at timestamptz not null default now()
);
create table if not exists accounting_agent_proposals (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  status text not null default 'pending',
  detail jsonb not null default '{}'::jsonb,
  created_at timestamptz not null default now()
);
create table if not exists accounting_agent_reviews (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  kind text not null default '',
  status text not null default 'open',
  created_at timestamptz not null default now()
);
create table if not exists accounting_anomalies (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  journal_id uuid,
  status text not null default 'open',
  created_at timestamptz not null default now()
);
create table if not exists backup_restore_runs (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  kind text not null default '',
  status text not null default 'completed',
  created_at timestamptz not null default now()
);
create table if not exists data_retention_policies (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  entity text not null default '',
  retention_days int not null default 0,
  created_at timestamptz not null default now()
);
create table if not exists grants (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  name text not null default '',
  amount_cents bigint not null default 0,
  restricted boolean not null default false,
  created_at timestamptz not null default now()
);
create table if not exists donations (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  amount_cents bigint not null default 0,
  restriction text not null default '',
  created_at timestamptz not null default now()
);
