-- 0029: Phases 5-11 hardening. Money stays integer cents.
-- Phase 5: payment batch lifecycle (generated -> approved -> sent) with
-- preparer/approver separation and a hard one-live-batch-per-run rule.
-- Phase 6/10: filing preparation records (local only; no live filing).
-- Phase 7: document templates. Phase 9: deferred revenue + e-invoice state.

alter table payroll_payment_batches
  add column if not exists status text not null default 'generated'
    check (status in ('generated','approved','void')),
  add column if not exists prepared_by uuid,
  add column if not exists approved_by uuid,
  add column if not exists approved_at timestamptz,
  add column if not exists void_reason text not null default '';

-- One live (not void) batch per run. Re-generation with identical
-- content is idempotent in service code; different content while a
-- live batch exists is refused by this index plus the service check.
create unique index if not exists payroll_payment_batches_live_once
  on payroll_payment_batches (tenant_id, pay_run_id)
  where status <> 'void';

create table if not exists filing_preparations (
  tenant_id    uuid not null,
  id           uuid primary key default gen_random_uuid(),
  pack_key     text not null,
  tax_year     int  not null check (tax_year >= 2000 and tax_year <= 2100),
  status       text not null default 'prepared'
                 check (status in ('prepared','submitted_local','rejected_local')),
  ready        boolean not null default false,
  reasons      jsonb not null default '[]'::jsonb,
  employee_count int not null default 0 check (employee_count >= 0),
  gross_cents  bigint not null default 0,
  tax_cents    bigint not null default 0,
  net_cents    bigint not null default 0,
  content_hash text not null default '',
  receipt      text not null default '',
  prepared_by  uuid,
  submitted_by uuid,
  created_at   timestamptz not null default now(),
  updated_at   timestamptz not null default now(),
  unique (tenant_id, pack_key, tax_year)
);
create index if not exists filing_preparations_idx
  on filing_preparations (tenant_id, tax_year desc);

alter table filing_preparations enable row level security;
alter table filing_preparations force row level security;
create policy filing_preparations_tenant on filing_preparations
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
create trigger filing_preparations_updated_at before update on filing_preparations
  for each row execute function app.set_updated_at();

create table if not exists doc_templates (
  tenant_id  uuid not null,
  id         uuid primary key default gen_random_uuid(),
  code       text not null,
  name       text not null default '',
  kind       text not null default 'document'
               check (kind in ('document','letter','contract','certificate')),
  body       text not null default '',
  active     boolean not null default true,
  created_by uuid,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  unique (tenant_id, code)
);
alter table doc_templates enable row level security;
alter table doc_templates force row level security;
create policy doc_templates_tenant on doc_templates
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
create trigger doc_templates_updated_at before update on doc_templates
  for each row execute function app.set_updated_at();

-- Deferred revenue: one schedule per invoice line total, split into
-- monthly rows. Posting is idempotent per (schedule, period month).
create table if not exists deferred_revenue_schedules (
  tenant_id      uuid not null,
  id             uuid primary key default gen_random_uuid(),
  invoice_id     uuid not null references invoices (id) on delete cascade,
  total_cents    bigint not null check (total_cents > 0),
  months         int not null check (months >= 1 and months <= 120),
  start_date     date not null,
  revenue_code   text not null default '',
  deferred_code  text not null default '',
  created_by     uuid,
  created_at     timestamptz not null default now(),
  unique (tenant_id, invoice_id, start_date)
);
alter table deferred_revenue_schedules enable row level security;
alter table deferred_revenue_schedules force row level security;
create policy deferred_revenue_schedules_tenant on deferred_revenue_schedules
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

create table if not exists deferred_revenue_postings (
  tenant_id   uuid not null,
  id          uuid primary key default gen_random_uuid(),
  schedule_id uuid not null references deferred_revenue_schedules (id) on delete cascade,
  period_year int not null,
  period_month int not null check (period_month >= 1 and period_month <= 12),
  amount_cents bigint not null check (amount_cents >= 0),
  journal_id  uuid references journals (id) on delete set null,
  posted_at   timestamptz,
  created_at  timestamptz not null default now(),
  unique (tenant_id, schedule_id, period_year, period_month)
);
alter table deferred_revenue_postings enable row level security;
alter table deferred_revenue_postings force row level security;
create policy deferred_revenue_postings_tenant on deferred_revenue_postings
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

-- E-invoice state on the invoice itself. Payload is canonical JSON
-- built and hashed here; sending to an authority is out of scope.
alter table invoices
  add column if not exists einvoice_status text not null default ''
    check (einvoice_status in ('','prepared','issued','rejected')),
  add column if not exists einvoice_format text not null default '',
  add column if not exists einvoice_hash text not null default '',
  add column if not exists einvoice_payload jsonb,
  add column if not exists einvoice_issued_at timestamptz;
