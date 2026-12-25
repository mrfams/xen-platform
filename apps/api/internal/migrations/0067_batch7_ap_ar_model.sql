alter table parties add column if not exists branch text not null default '';
alter table parties add column if not exists location text not null default '';
alter table parties add column if not exists parent_party_id uuid;
alter table parties add column if not exists status text not null default 'active';
alter table parties add column if not exists classification text not null default '';
alter table parties add column if not exists suspended boolean not null default false;
alter table parties add column if not exists deleted_at timestamptz;
alter table parties add column if not exists credit_limit_cents bigint not null default 0;
alter table parties add column if not exists currency text not null default '';
alter table parties add column if not exists tax_exempt boolean not null default false;
alter table bills add column if not exists currency text not null default '';
alter table bills add column if not exists exchange_rate numeric(18,6) not null default 1;
alter table bills add column if not exists duplicate_of uuid;
alter table bills add column if not exists hold boolean not null default false;
alter table bills add column if not exists recurring boolean not null default false;
alter table invoices add column if not exists currency text not null default '';
alter table invoices add column if not exists exchange_rate numeric(18,6) not null default 1;
alter table invoices add column if not exists credit_hold boolean not null default false;
alter table invoices add column if not exists recurring boolean not null default false;
alter table invoices add column if not exists e_invoice_status text not null default '';
alter table invoices add column if not exists delivery_note text not null default '';
alter table expense_claims add column if not exists currency text not null default '';
alter table expense_claims add column if not exists exchange_rate numeric(18,6) not null default 1;
alter table expense_claims add column if not exists policy_exception boolean not null default false;
alter table expense_claims add column if not exists duplicate_of uuid;
create table if not exists party_branches (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  party_id uuid, name text not null default '', address text not null default '', created_at timestamptz not null default now());
create table if not exists party_contacts (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  party_id uuid, name text not null default '', email text not null default '', phone text not null default '', created_at timestamptz not null default now());
create table if not exists party_bank_accounts (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  party_id uuid, bank_name text not null default '', account_ref text not null default '', verified boolean not null default false, created_at timestamptz not null default now());
create table if not exists party_statements (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  party_id uuid, period_start date, period_end date, created_at timestamptz not null default now());
create table if not exists duplicate_reviews (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  entity text not null default '', entity_id uuid, status text not null default 'open', created_at timestamptz not null default now());
create table if not exists supplier_credit_notes (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  party_id uuid, amount_cents bigint not null default 0, status text not null default 'draft', created_at timestamptz not null default now());
create table if not exists supplier_returns (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  party_id uuid, bill_id uuid, amount_cents bigint not null default 0, created_at timestamptz not null default now());
create table if not exists payment_allocations (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  payment_id uuid, bill_id uuid, invoice_id uuid, amount_cents bigint not null default 0, created_at timestamptz not null default now());
create table if not exists payment_batches (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  status text not null default 'draft', total_cents bigint not null default 0, created_at timestamptz not null default now());
create table if not exists payment_batch_approvals (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  batch_id uuid, approved_by uuid, created_at timestamptz not null default now());
create table if not exists bank_files (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  batch_id uuid, file_ref text not null default '', created_at timestamptz not null default now());
create table if not exists failed_payments (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  payment_id uuid, reason text not null default '', status text not null default 'failed', created_at timestamptz not null default now());
create table if not exists advance_payments (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  party_id uuid, amount_cents bigint not null default 0, created_at timestamptz not null default now());
create table if not exists customer_refunds (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  party_id uuid, invoice_id uuid, amount_cents bigint not null default 0, status text not null default 'pending', created_at timestamptz not null default now());
create table if not exists unapplied_cash (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  party_id uuid, amount_cents bigint not null default 0, created_at timestamptz not null default now());
create table if not exists write_offs (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  party_id uuid, invoice_id uuid, amount_cents bigint not null default 0, approved_by uuid, created_at timestamptz not null default now());
create table if not exists recovery_records (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  party_id uuid, amount_cents bigint not null default 0, created_at timestamptz not null default now());
create table if not exists dunning_letters (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  party_id uuid, invoice_id uuid, status text not null default 'queued', created_at timestamptz not null default now());
create table if not exists collection_queue (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  party_id uuid, invoice_id uuid, status text not null default 'open', created_at timestamptz not null default now());
create table if not exists promise_to_pay (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  party_id uuid, promised_on date, amount_cents bigint not null default 0, created_at timestamptz not null default now());
create table if not exists expense_policy_limits (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  category text not null default '', limit_cents bigint not null default 0, created_at timestamptz not null default now());
create table if not exists expense_receipts (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  claim_id uuid, file_ref text not null default '', ocr_text text not null default '', created_at timestamptz not null default now());
create table if not exists per_diem_rates (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  country_code text not null default '', rate_cents bigint not null default 0, created_at timestamptz not null default now());
create table if not exists mileage_rates (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  rate_cents bigint not null default 0, created_at timestamptz not null default now());
create table if not exists reimbursement_batches (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  status text not null default 'draft', created_at timestamptz not null default now());
create table if not exists petty_cash (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  name text not null default '', float_cents bigint not null default 0, balance_cents bigint not null default 0, created_at timestamptz not null default now());
create table if not exists cash_counts (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  petty_cash_id uuid, counted_cents bigint not null default 0, counted_on date, created_at timestamptz not null default now());
create table if not exists cash_drawers (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  name text not null default '', balance_cents bigint not null default 0, created_at timestamptz not null default now());
create table if not exists imprest_floats (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  name text not null default '', amount_cents bigint not null default 0, created_at timestamptz not null default now());
create table if not exists cash_positions (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  as_of date, balance_cents bigint not null default 0, created_at timestamptz not null default now());
create table if not exists bank_feed_rules (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  pattern text not null default '', target_account text not null default '', created_at timestamptz not null default now());
create table if not exists bank_feed_duplicates (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  line_ref text not null default '', created_at timestamptz not null default now());
create table if not exists bank_match_tolerances (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  tolerance_cents bigint not null default 0, created_at timestamptz not null default now());
create table if not exists tax_jurisdictions (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  code text not null default '', name text not null default '', created_at timestamptz not null default now());
create table if not exists tax_returns (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  period_start date, period_end date, status text not null default 'draft', created_at timestamptz not null default now());
create table if not exists tax_exemptions (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  party_id uuid, reason text not null default '', created_at timestamptz not null default now());
create table if not exists withholding_tax (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  party_id uuid, rate_bps int not null default 0, created_at timestamptz not null default now());
create table if not exists accounting_disputes (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  entity text not null default '', entity_id uuid, status text not null default 'open', created_at timestamptz not null default now());
create table if not exists exception_queue (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  kind text not null default '', entity_id uuid, status text not null default 'open', created_at timestamptz not null default now());
create table if not exists duplicate_payment_recoveries (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  payment_id uuid, amount_cents bigint not null default 0, status text not null default 'open', created_at timestamptz not null default now());
create table if not exists accounting_agent_proposals (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  status text not null default 'pending', detail jsonb not null default '{}'::jsonb, created_at timestamptz not null default now());
create table if not exists accounting_agent_actions (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  proposal_id uuid, status text not null default 'pending', created_at timestamptz not null default now());
create table if not exists intercompany_settlements (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  from_entity_id uuid, to_entity_id uuid, amount_cents bigint not null default 0, status text not null default 'open', created_at timestamptz not null default now());
create table if not exists multi_org_allocations (
  id uuid primary key default gen_random_uuid(), tenant_id uuid not null references tenants (id) on delete cascade,
  entity_id uuid, percent numeric(9,4) not null default 0, created_at timestamptz not null default now());
