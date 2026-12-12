-- 0018_accounting_complete: VAT tax codes as data, expenses, purchasing
-- (PO/GRN/3-way match), inventory, payment runs, AP approval policies,
-- recurring invoices, dunning, bank accounts + import rules, FX
-- revaluation, asset disposal fields/components, fiscal calendars,
-- department dimension, budget dimensions, saved reports, attachments,
-- intercompany loans, bank change requests, platform (webhooks, imports,
-- backups, alerts, sessions hardening, MFA, module permissions).
-- Everything is tenant data. No tax law lives in Go.

-- Department is the fourth journal dimension (0014 added the other three).
alter table journal_lines add column if not exists department_code text not null default '';
create index journal_lines_dept_idx on journal_lines (tenant_id, department_code);

-- Periods gain an entity scope and an optional fiscal calendar link.
alter table periods add column if not exists entity_code text not null default '';
alter table periods add column if not exists calendar_id uuid;

-- Bills gain maker/checker facts and a purchase order link.
alter table bills add column if not exists created_by uuid references users (id) on delete set null;
alter table bills add column if not exists approved_by uuid references users (id) on delete set null;
alter table bills add column if not exists approval_policy_code text not null default '';
alter table bills add column if not exists purchase_order_id uuid;
alter table bill_lines add column if not exists tax_code_code text not null default '';
alter table bill_lines add column if not exists po_line_id uuid;
alter table invoice_lines add column if not exists tax_code_code text not null default '';

-- ---------- VAT / sales tax codes as data ----------
-- rate_bps is the headline rate. compound_bps is a second tax charged on
-- (net + first tax) when compound_on_tax is true (the compound case);
-- when false the second tax is also charged on net only. reverse_charge
-- bills post Dr input-tax / Cr output-tax for the same amount (net zero
-- payable) instead of Dr expense tax / Cr payable.
create table tax_codes (
  id                uuid primary key default gen_random_uuid(),
  tenant_id         uuid not null references tenants (id) on delete cascade,
  code              text not null,
  name              text not null default '',
  rate_bps          bigint not null default 0 check (rate_bps >= 0),
  compound_bps      bigint not null default 0 check (compound_bps >= 0),
  compound_on_tax   boolean not null default false,
  reverse_charge    boolean not null default false,
  output_account_code text not null default '',
  input_account_code  text not null default '',
  active            boolean not null default true,
  created_at        timestamptz not null default now(),
  updated_at        timestamptz not null default now(),
  unique (tenant_id, code)
);
create trigger tax_codes_updated_at before update on tax_codes
  for each row execute function app.set_updated_at();
alter table tax_codes enable row level security;
alter table tax_codes force row level security;
create policy tax_codes_tenant on tax_codes
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

-- ---------- AP approval policy as data ----------
create table ap_policies (
  id                    uuid primary key default gen_random_uuid(),
  tenant_id             uuid not null references tenants (id) on delete cascade,
  code                  text not null,
  threshold_cents       bigint not null default 0 check (threshold_cents >= 0),
  required_approvals    int not null default 1 check (required_approvals >= 1),
  require_distinct      boolean not null default true,
  maker_checker         boolean not null default true,
  active                boolean not null default true,
  created_at            timestamptz not null default now(),
  updated_at            timestamptz not null default now(),
  unique (tenant_id, code)
);
create trigger ap_policies_updated_at before update on ap_policies
  for each row execute function app.set_updated_at();
alter table ap_policies enable row level security;
alter table ap_policies force row level security;
create policy ap_policies_tenant on ap_policies
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

create table bill_approvals (
  id           uuid primary key default gen_random_uuid(),
  tenant_id    uuid not null references tenants (id) on delete cascade,
  bill_id      uuid not null references bills (id) on delete cascade,
  approver_id  uuid not null references users (id) on delete cascade,
  policy_code  text not null default '',
  created_at   timestamptz not null default now()
);
create index bill_approvals_idx on bill_approvals (tenant_id, bill_id, created_at);
alter table bill_approvals enable row level security;
alter table bill_approvals force row level security;
create policy bill_approvals_tenant on bill_approvals
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

-- ---------- Purchasing: PO, goods receipt, 3-way match ----------
create table purchase_orders (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  number        text not null,
  vendor_name   text not null default '',
  party_id      uuid references parties (id) on delete set null,
  issue_date    date not null default current_date,
  status        text not null default 'draft' check (status in ('draft','ordered','received','cancelled')),
  currency      text not null default 'USD',
  created_by    uuid references users (id) on delete set null,
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now(),
  unique (tenant_id, number)
);
create trigger purchase_orders_updated_at before update on purchase_orders
  for each row execute function app.set_updated_at();
alter table purchase_orders enable row level security;
alter table purchase_orders force row level security;
create policy purchase_orders_tenant on purchase_orders
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

create table purchase_order_lines (
  id              uuid primary key default gen_random_uuid(),
  tenant_id       uuid not null references tenants (id) on delete cascade,
  purchase_order_id uuid not null references purchase_orders (id) on delete cascade,
  description     text not null default '',
  quantity_hundredths bigint not null check (quantity_hundredths > 0),
  unit_cents      bigint not null check (unit_cents >= 0),
  tax_code_code   text not null default '',
  account_code    text not null default '',
  received_hundredths bigint not null default 0 check (received_hundredths >= 0),
  created_at      timestamptz not null default now()
);
create index purchase_order_lines_po_idx on purchase_order_lines (tenant_id, purchase_order_id);
alter table purchase_order_lines enable row level security;
alter table purchase_order_lines force row level security;
create policy purchase_order_lines_tenant on purchase_order_lines
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table bills add constraint bills_po_fk
  foreign key (purchase_order_id) references purchase_orders (id) on delete set null;

create table goods_receipts (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  purchase_order_id uuid not null references purchase_orders (id) on delete restrict,
  number        text not null,
  receipt_date  date not null default current_date,
  status        text not null default 'draft' check (status in ('draft','posted')),
  created_by    uuid references users (id) on delete set null,
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now(),
  unique (tenant_id, number)
);
create trigger goods_receipts_updated_at before update on goods_receipts
  for each row execute function app.set_updated_at();
alter table goods_receipts enable row level security;
alter table goods_receipts force row level security;
create policy goods_receipts_tenant on goods_receipts
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

create table goods_receipt_lines (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid not null references tenants (id) on delete cascade,
  goods_receipt_id uuid not null references goods_receipts (id) on delete cascade,
  po_line_id  uuid not null references purchase_order_lines (id) on delete restrict,
  quantity_hundredths bigint not null check (quantity_hundredths > 0),
  created_at  timestamptz not null default now()
);
create index goods_receipt_lines_gr_idx on goods_receipt_lines (tenant_id, goods_receipt_id);
alter table goods_receipt_lines enable row level security;
alter table goods_receipt_lines force row level security;
create policy goods_receipt_lines_tenant on goods_receipt_lines
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

-- ---------- Inventory (FIFO / weighted average as data) ----------
create table inventory_items (
  id              uuid primary key default gen_random_uuid(),
  tenant_id       uuid not null references tenants (id) on delete cascade,
  code            text not null,
  name            text not null default '',
  valuation_method text not null default 'fifo' check (valuation_method in ('fifo','weighted_avg')),
  unit            text not null default '',
  active          boolean not null default true,
  created_at      timestamptz not null default now(),
  updated_at      timestamptz not null default now(),
  unique (tenant_id, code)
);
create trigger inventory_items_updated_at before update on inventory_items
  for each row execute function app.set_updated_at();
alter table inventory_items enable row level security;
alter table inventory_items force row level security;
create policy inventory_items_tenant on inventory_items
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

create table stock_moves (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  item_id       uuid not null references inventory_items (id) on delete restrict,
  kind          text not null check (kind in ('receipt','issue','adjustment')),
  quantity_hundredths bigint not null check (quantity_hundredths <> 0),
  unit_cents    bigint not null default 0 check (unit_cents >= 0),
  move_date     date not null default current_date,
  source_type   text not null default '',
  source_id     text not null default '',
  journal_id    uuid references journals (id) on delete set null,
  created_by    uuid references users (id) on delete set null,
  created_at    timestamptz not null default now()
);
create index stock_moves_idx on stock_moves (tenant_id, item_id, move_date, created_at);
alter table stock_moves enable row level security;
alter table stock_moves force row level security;
create policy stock_moves_tenant on stock_moves
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

-- ---------- Expenses ----------
create table expense_claims (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  number        text not null,
  employee_id   uuid references employees (id) on delete set null,
  claimant_name text not null default '',
  claim_date    date not null default current_date,
  status        text not null default 'draft' check (status in ('draft','approved','paid','rejected','void')),
  net_cents     bigint not null default 0 check (net_cents >= 0),
  tax_cents     bigint not null default 0 check (tax_cents >= 0),
  total_cents   bigint not null default 0 check (total_cents >= 0),
  paid_date     date,
  payment_method text not null default '',
  bank_account_code text not null default '',
  journal_id    uuid references journals (id) on delete set null,
  created_by    uuid references users (id) on delete set null,
  approved_by   uuid references users (id) on delete set null,
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now(),
  unique (tenant_id, number)
);
create trigger expense_claims_updated_at before update on expense_claims
  for each row execute function app.set_updated_at();
alter table expense_claims enable row level security;
alter table expense_claims force row level security;
create policy expense_claims_tenant on expense_claims
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

create table expense_lines (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  claim_id      uuid not null references expense_claims (id) on delete cascade,
  description   text not null default '',
  net_cents     bigint not null check (net_cents >= 0),
  tax_cents     bigint not null default 0 check (tax_cents >= 0),
  tax_code_code text not null default '',
  account_code  text not null default '',
  receipt_ref   text not null default '',
  created_at    timestamptz not null default now()
);
create index expense_lines_claim_idx on expense_lines (tenant_id, claim_id);
alter table expense_lines enable row level security;
alter table expense_lines force row level security;
create policy expense_lines_tenant on expense_lines
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

-- ---------- Payment runs ----------
create table payment_runs (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  number        text not null,
  run_date      date not null default current_date,
  bank_account_code text not null default '',
  status        text not null default 'draft' check (status in ('draft','executed','void')),
  total_cents   bigint not null default 0 check (total_cents >= 0),
  created_by    uuid references users (id) on delete set null,
  journal_id    uuid references journals (id) on delete set null,
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now(),
  unique (tenant_id, number)
);
create trigger payment_runs_updated_at before update on payment_runs
  for each row execute function app.set_updated_at();
alter table payment_runs enable row level security;
alter table payment_runs force row level security;
create policy payment_runs_tenant on payment_runs
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

create table payment_run_lines (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  payment_run_id uuid not null references payment_runs (id) on delete cascade,
  bill_id       uuid not null references bills (id) on delete restrict,
  amount_cents  bigint not null check (amount_cents > 0),
  created_at    timestamptz not null default now(),
  unique (payment_run_id, bill_id)
);
alter table payment_run_lines enable row level security;
alter table payment_run_lines force row level security;
create policy payment_run_lines_tenant on payment_run_lines
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

-- ---------- Receivables deep: credit limits, recurring invoices, dunning ----------
alter table parties add column if not exists credit_limit_cents bigint not null default 0 check (credit_limit_cents >= 0);
alter table parties add column if not exists credit_hold boolean not null default false;

create table recurring_invoices (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  code          text not null,
  customer_name text not null default '',
  party_id      uuid references parties (id) on delete set null,
  frequency     text not null default 'monthly' check (frequency in ('monthly','weekly')),
  next_date     date not null,
  last_run_date date,
  terms_days    int not null default 30 check (terms_days >= 0),
  memo          text,
  active        boolean not null default true,
  lines         jsonb not null default '[]',
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now(),
  unique (tenant_id, code)
);
create trigger recurring_invoices_updated_at before update on recurring_invoices
  for each row execute function app.set_updated_at();
alter table recurring_invoices enable row level security;
alter table recurring_invoices force row level security;
create policy recurring_invoices_tenant on recurring_invoices
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

create table dunning_levels (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  code          text not null,
  level         int not null check (level >= 0),
  min_days_overdue int not null default 0 check (min_days_overdue >= 0),
  message       text not null default '',
  created_at    timestamptz not null default now(),
  unique (tenant_id, code)
);
alter table dunning_levels enable row level security;
alter table dunning_levels force row level security;
create policy dunning_levels_tenant on dunning_levels
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

-- ---------- Bank deep: accounts + import rules ----------
create table bank_accounts (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  code          text not null,
  name          text not null default '',
  entity_code   text not null default '',
  currency      text not null default 'USD',
  account_code  text not null default '',
  opening_cents bigint not null default 0,
  active        boolean not null default true,
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now(),
  unique (tenant_id, code)
);
create trigger bank_accounts_updated_at before update on bank_accounts
  for each row execute function app.set_updated_at();
alter table bank_accounts enable row level security;
alter table bank_accounts force row level security;
create policy bank_accounts_tenant on bank_accounts
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

create table bank_import_rules (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  code          text not null,
  contains_text text not null default '',
  account_code  text not null default '',
  active        boolean not null default true,
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now(),
  unique (tenant_id, code)
);
create trigger bank_import_rules_updated_at before update on bank_import_rules
  for each row execute function app.set_updated_at();
alter table bank_import_rules enable row level security;
alter table bank_import_rules force row level security;
create policy bank_import_rules_tenant on bank_import_rules
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table bank_lines add column if not exists bank_account_id uuid references bank_accounts (id) on delete set null;
alter table bank_lines add column if not exists matched_rule_code text not null default '';
alter table bank_lines add column if not exists suggested_account_code text not null default '';

-- ---------- FX revaluation events ----------
create table fx_revaluation_events (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  event_date    date not null,
  base_currency text not null default '',
  account_code  text not null,
  foreign_amount_cents bigint not null,
  functional_currency text not null default '',
  old_rate_micros bigint not null default 0,
  new_rate_micros bigint not null default 0,
  old_base_cents bigint not null default 0,
  new_base_cents bigint not null default 0,
  gain_cents    bigint not null default 0,
  journal_id    uuid references journals (id) on delete set null,
  created_at    timestamptz not null default now(),
  unique (tenant_id, event_date, account_code, base_currency, foreign_amount_cents)
);
alter table fx_revaluation_events enable row level security;
alter table fx_revaluation_events force row level security;
create policy fx_revaluation_events_tenant on fx_revaluation_events
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

-- ---------- Fixed assets deep: components + disposal facts ----------
alter table fixed_assets add column if not exists disposal_proceeds_cents bigint not null default 0 check (disposal_proceeds_cents >= 0);
alter table fixed_assets add column if not exists disposal_gain_cents bigint not null default 0;
alter table fixed_assets add column if not exists disposal_journal_id uuid references journals (id) on delete set null;

create table asset_components (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  asset_id      uuid not null references fixed_assets (id) on delete cascade,
  name          text not null default '',
  cost_cents    bigint not null check (cost_cents >= 0),
  salvage_cents bigint not null default 0 check (salvage_cents >= 0),
  useful_life_months int not null check (useful_life_months > 0),
  acquired_date date not null default current_date,
  status        text not null default 'active' check (status in ('active','disposed')),
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now(),
  check (salvage_cents <= cost_cents)
);
create trigger asset_components_updated_at before update on asset_components
  for each row execute function app.set_updated_at();
alter table asset_components enable row level security;
alter table asset_components force row level security;
create policy asset_components_tenant on asset_components
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

-- ---------- Fiscal calendars per entity ----------
create table fiscal_calendars (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  entity_code   text not null default '',
  name          text not null,
  year_start_month int not null default 1 check (year_start_month between 1 and 12),
  year_start_day int not null default 1 check (year_start_day between 1 and 28),
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now(),
  unique (tenant_id, entity_code, name)
);
create trigger fiscal_calendars_updated_at before update on fiscal_calendars
  for each row execute function app.set_updated_at();
alter table fiscal_calendars enable row level security;
alter table fiscal_calendars force row level security;
create policy fiscal_calendars_tenant on fiscal_calendars
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

create table fiscal_periods (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  calendar_id   uuid not null references fiscal_calendars (id) on delete cascade,
  entity_code   text not null default '',
  label         text not null,
  period_number int not null check (period_number >= 1),
  is_year_end   boolean not null default false,
  start_date    date not null,
  end_date      date not null,
  status        text not null default 'open' check (status in ('open','locked')),
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now(),
  unique (tenant_id, calendar_id, label),
  check (end_date >= start_date)
);
create trigger fiscal_periods_updated_at before update on fiscal_periods
  for each row execute function app.set_updated_at();
alter table fiscal_periods enable row level security;
alter table fiscal_periods force row level security;
create policy fiscal_periods_tenant on fiscal_periods
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table periods add constraint periods_calendar_fk
  foreign key (calendar_id) references fiscal_calendars (id) on delete set null;

-- ---------- Budgets by dimension ----------
alter table budget_lines add column if not exists entity_code text not null default '';
alter table budget_lines add column if not exists cost_center_code text not null default '';
alter table budget_lines add column if not exists project_code text not null default '';
alter table budget_lines add column if not exists department_code text not null default '';
do $$
declare c text;
begin
  select con.conname into c from pg_constraint con
  join pg_class rel on rel.oid = con.conrelid
  where rel.relname = 'budget_lines' and con.contype = 'u'
    and pg_get_constraintdef(con.oid) ilike '%account_code%month%'
  order by con.conname limit 1;
  if c is not null then
    execute 'alter table budget_lines drop constraint ' || quote_ident(c);
  end if;
end $$;
create unique index if not exists budget_lines_dim_unique
  on budget_lines (budget_id, account_code, month, entity_code, cost_center_code, project_code, department_code);

-- ---------- Intercompany loans ----------
create table intercompany_loans (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  code          text not null,
  lender_entity_code text not null default '',
  borrower_entity_code text not null default '',
  currency      text not null default 'USD',
  principal_cents bigint not null check (principal_cents > 0),
  rate_bps      bigint not null default 0 check (rate_bps >= 0),
  start_date    date not null default current_date,
  due_date      date,
  status        text not null default 'active' check (status in ('active','settled')),
  disbursement_journal_id uuid references journals (id) on delete set null,
  repayment_journal_id uuid references journals (id) on delete set null,
  created_by    uuid references users (id) on delete set null,
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now(),
  unique (tenant_id, code)
);
create trigger intercompany_loans_updated_at before update on intercompany_loans
  for each row execute function app.set_updated_at();
alter table intercompany_loans enable row level security;
alter table intercompany_loans force row level security;
create policy intercompany_loans_tenant on intercompany_loans
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

-- ---------- Reports library: saved filters + attachments ----------
create table saved_reports (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  name          text not null,
  report_key    text not null,
  params        jsonb not null default '{}',
  created_by    uuid references users (id) on delete set null,
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now(),
  unique (tenant_id, name)
);
create trigger saved_reports_updated_at before update on saved_reports
  for each row execute function app.set_updated_at();
alter table saved_reports enable row level security;
alter table saved_reports force row level security;
create policy saved_reports_tenant on saved_reports
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

create table attachments (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  entity_type   text not null,
  entity_id     text not null,
  name          text not null,
  content_type  text not null default 'application/octet-stream',
  size_bytes    bigint not null default 0 check (size_bytes >= 0),
  data_base64   text not null default '',
  created_by    uuid references users (id) on delete set null,
  created_at    timestamptz not null default now()
);
create index attachments_entity_idx on attachments (tenant_id, entity_type, entity_id);
alter table attachments enable row level security;
alter table attachments force row level security;
create policy attachments_tenant on attachments
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

-- ---------- Bank change requests (self-service) ----------
create table bank_change_requests (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  employee_id   uuid not null references employees (id) on delete cascade,
  holder        text not null default '',
  routing_last4 text not null default '',
  account_last4 text not null default '',
  status        text not null default 'pending' check (status in ('pending','approved','rejected')),
  created_by    uuid references users (id) on delete set null,
  decided_by    uuid references users (id) on delete set null,
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now()
);
create trigger bank_change_requests_updated_at before update on bank_change_requests
  for each row execute function app.set_updated_at();
alter table bank_change_requests enable row level security;
alter table bank_change_requests force row level security;
create policy bank_change_requests_tenant on bank_change_requests
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

-- ---------- Platform: webhooks, imports, backups, alerts ----------
create table webhooks (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  url           text not null,
  events        text[] not null default '{}',
  secret        text not null default '',
  active        boolean not null default true,
  created_by    uuid references users (id) on delete set null,
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now()
);
create trigger webhooks_updated_at before update on webhooks
  for each row execute function app.set_updated_at();
alter table webhooks enable row level security;
alter table webhooks force row level security;
create policy webhooks_tenant on webhooks
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

create table webhook_deliveries (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  webhook_id    uuid not null references webhooks (id) on delete cascade,
  event         text not null,
  payload       jsonb not null default '{}',
  status        text not null default 'pending' check (status in ('pending','sent','failed')),
  attempts      int not null default 0,
  last_error    text not null default '',
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now()
);
create trigger webhook_deliveries_updated_at before update on webhook_deliveries
  for each row execute function app.set_updated_at();
alter table webhook_deliveries enable row level security;
alter table webhook_deliveries force row level security;
create policy webhook_deliveries_tenant on webhook_deliveries
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

create table import_batches (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  kind          text not null,
  status        text not null default 'done' check (status in ('done','failed')),
  total_rows    int not null default 0,
  ok_rows       int not null default 0,
  error_rows    int not null default 0,
  created_by    uuid references users (id) on delete set null,
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now()
);
create trigger import_batches_updated_at before update on import_batches
  for each row execute function app.set_updated_at();
alter table import_batches enable row level security;
alter table import_batches force row level security;
create policy import_batches_tenant on import_batches
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

create table import_errors (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  batch_id      uuid not null references import_batches (id) on delete cascade,
  row_number    int not null,
  message       text not null default '',
  raw           jsonb not null default '{}',
  created_at    timestamptz not null default now()
);
create index import_errors_batch_idx on import_errors (tenant_id, batch_id, row_number);
alter table import_errors enable row level security;
alter table import_errors force row level security;
create policy import_errors_tenant on import_errors
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

create table backup_runs (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  kind          text not null default 'manifest' check (kind in ('manifest','restore_drill')),
  status        text not null default 'completed' check (status in ('completed','failed')),
  manifest      jsonb not null default '{}',
  duration_ms   bigint not null default 0,
  note          text not null default '',
  created_by    uuid references users (id) on delete set null,
  created_at    timestamptz not null default now()
);
alter table backup_runs enable row level security;
alter table backup_runs force row level security;
create policy backup_runs_tenant on backup_runs
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

create table ops_alerts (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  kind          text not null,
  message       text not null default '',
  ref_id        text not null default '',
  acknowledged  boolean not null default false,
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now()
);
create trigger ops_alerts_updated_at before update on ops_alerts
  for each row execute function app.set_updated_at();
alter table ops_alerts enable row level security;
alter table ops_alerts force row level security;
create policy ops_alerts_tenant on ops_alerts
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

-- ---------- Identity hardening ----------
alter table users add column if not exists totp_secret text not null default '';
alter table users add column if not exists totp_enabled boolean not null default false;
alter table users add column if not exists external_idp_subject text not null default '';
create unique index if not exists users_external_subject_idx
  on users (external_idp_subject) where external_idp_subject <> '';

alter table sessions add column if not exists kind text not null default 'session'
  check (kind in ('session','mfa_challenge'));
alter table sessions add column if not exists family_id uuid;
alter table sessions add column if not exists replaced_by_hash text not null default '';

create table totp_recovery_codes (
  id          uuid primary key default gen_random_uuid(),
  user_id     uuid not null references users (id) on delete cascade,
  code_hash   text not null,
  used_at     timestamptz,
  created_at  timestamptz not null default now()
);
create index totp_recovery_user_idx on totp_recovery_codes (user_id);

alter table memberships add column if not exists status text not null default 'active'
  check (status in ('active','deactivated'));

-- ---------- Module permissions as data ----------
create table module_permissions (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  role          text not null,
  module        text not null,
  can_read      boolean not null default true,
  can_write     boolean not null default false,
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now(),
  unique (tenant_id, role, module)
);
create trigger module_permissions_updated_at before update on module_permissions
  for each row execute function app.set_updated_at();
alter table module_permissions enable row level security;
alter table module_permissions force row level security;
create policy module_permissions_tenant on module_permissions
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
