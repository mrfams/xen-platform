-- 0022_statutory_lines: pay computed as DATA lines, not country code.
-- Each country pack version (e.g. gm/2026) is a set of dated rows in
-- rules+rule_versions carrying metadata in params JSON:
--   statutory: true, line_order, side (worker|employer|both),
--   base (taxable|gross), cumulative (bool), account_code, tax_group,
--   slot (legacy column alias: federal|state|fica|futa, "" = none),
--   exempt_flag (fed_exempt|fica_exempt|state_exempt|futa_exempt),
--   source, effective_from/effective_to on the version row.
-- The engine loops over a tenant's installed lines for the period;
-- no country name appears in the calculation path. Paid lines store
-- amounts; payslips store the pack version and never recalculate.
-- RLS pattern as 0013. Money stays integer cents.

-- One paid line stores every statutory amount it paid.
create table pay_run_line_amounts (
  tenant_id    uuid not null,
  pay_run_line_id uuid not null references pay_run_lines (id) on delete cascade,
  rule_code    text not null,
  rule_version text not null default '',
  side         text not null default 'worker' check (side in ('worker','employer','both','none')),
  amount_cents bigint not null default 0,
  account_code text not null default '',
  pack_key     text not null default '',
  created_at   timestamptz not null default now(),
  primary key (tenant_id, pay_run_line_id, rule_code)
);
create index pay_run_line_amounts_idx on pay_run_line_amounts (tenant_id, pay_run_line_id);

alter table pay_run_line_amounts enable row level security;
alter table pay_run_line_amounts force row level security;
create policy pay_run_line_amounts_tenant on pay_run_line_amounts
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

create trigger pay_run_line_amounts_updated_at before update on pay_run_line_amounts
  for each row execute function app.set_updated_at();

-- The pack version that priced a paid line (never recalculated).
alter table payslips add column if not exists pack_version text not null default '';

-- Residency gate for tax groups: a non-resident rate applies only with a
-- confirmed residency document. Document facts here; rates stay in packs.
create table employee_permit_documents (
  tenant_id    uuid not null,
  employee_id  uuid not null references employees (id) on delete cascade,
  doc_type     text not null default '',
  doc_number   text not null default '',
  issuing_country text not null default '',
  status       text not null default 'unknown' check (status in ('valid','expiring','expired','unknown')),
  issued_on    date,
  expires_on   date,
  created_at   timestamptz not null default now(),
  updated_at   timestamptz not null default now(),
  primary key (tenant_id, employee_id, doc_type, doc_number)
);
create index employee_permit_documents_idx on employee_permit_documents (tenant_id, employee_id, expires_on);

alter table employee_permit_documents enable row level security;
alter table employee_permit_documents force row level security;
create policy employee_permit_documents_tenant on employee_permit_documents
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

create trigger employee_permit_documents_updated_at before update on employee_permit_documents
  for each row execute function app.set_updated_at();
