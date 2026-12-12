-- 0012_accounting_complete: credit notes, bank reconciliation, budgets,
-- fixed assets, FX rates, recurring journals, parties, opening balances.
-- Big-player accounting surface. All tenant tables use forced RLS.

-- Parties (customers / vendors). Invoices and bills may link to a party;
-- free-text name remains allowed for one-off documents.
create table parties (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  kind          text not null check (kind in ('customer','vendor')),
  name          text not null,
  email         text,
  tax_id        text,
  address       text,
  terms_days    int not null default 30 check (terms_days >= 0),
  currency      text not null default 'USD',
  active        bool not null default true,
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now(),
  unique (tenant_id, kind, name)
);
create trigger parties_updated_at before update on parties
  for each row execute function app.set_updated_at();
create index parties_tenant_idx on parties (tenant_id, kind, name);

alter table invoices add column if not exists party_id uuid references parties (id) on delete set null;
alter table invoices add column if not exists fx_rate_micros bigint;
alter table bills    add column if not exists party_id uuid references parties (id) on delete set null;
alter table bills    add column if not exists fx_rate_micros bigint;
alter table bill_lines add column if not exists tax_cents bigint not null default 0 check (tax_cents >= 0);
alter table bill_lines add column if not exists account_code text;
alter table invoice_lines add column if not exists account_code text;
alter table payments add column if not exists bank_account_code text;

-- Credit notes: reduce AR (and revenue/tax) for goods returned or price cuts.
create table credit_notes (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  number        text not null,
  invoice_id    uuid references invoices (id) on delete set null,
  party_id      uuid references parties (id) on delete set null,
  customer_name text not null,
  reason        text not null default 'return',
  issue_date    date not null,
  status        text not null default 'draft' check (status in ('draft','issued','void')),
  currency      text not null default 'USD',
  journal_id    uuid references journals (id) on delete set null,
  memo          text,
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now(),
  unique (tenant_id, number)
);
create trigger credit_notes_updated_at before update on credit_notes
  for each row execute function app.set_updated_at();
create index credit_notes_tenant_idx on credit_notes (tenant_id, issue_date desc);

create table credit_note_lines (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  credit_note_id uuid not null references credit_notes (id) on delete cascade,
  description   text not null,
  quantity      numeric(12,2) not null check (quantity > 0),
  unit_cents    bigint not null check (unit_cents >= 0),
  tax_cents     bigint not null default 0 check (tax_cents >= 0),
  account_code  text,
  created_at    timestamptz not null default now()
);
create index credit_note_lines_cn_idx on credit_note_lines (tenant_id, credit_note_id);

-- Bank reconciliation: statement lines matched against journal lines.
create table bank_reconciliations (
  id                     uuid primary key default gen_random_uuid(),
  tenant_id              uuid not null references tenants (id) on delete cascade,
  bank_account_code      text not null default '1010',
  statement_date         date not null,
  statement_balance_cents bigint not null,
  created_by             uuid references users (id) on delete set null,
  created_at             timestamptz not null default now(),
  updated_at             timestamptz not null default now()
);
create trigger bank_reconciliations_updated_at before update on bank_reconciliations
  for each row execute function app.set_updated_at();
create index bank_reconciliations_tenant_idx on bank_reconciliations (tenant_id, statement_date desc);

create table bank_lines (
  id              uuid primary key default gen_random_uuid(),
  tenant_id       uuid not null references tenants (id) on delete cascade,
  reconciliation_id uuid not null references bank_reconciliations (id) on delete cascade,
  txn_date        date not null,
  description     text not null default '',
  amount_cents    bigint not null, -- signed: deposit positive, withdrawal negative
  matched_journal_id uuid references journals (id) on delete set null,
  matched         bool not null default false,
  created_at      timestamptz not null default now()
);
create index bank_lines_rec_idx on bank_lines (tenant_id, reconciliation_id, txn_date);

-- Budgets: planned amount per account per month of a fiscal year.
create table budgets (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid not null references tenants (id) on delete cascade,
  name        text not null,
  year        int not null,
  status      text not null default 'draft' check (status in ('draft','active','closed')),
  created_at  timestamptz not null default now(),
  updated_at  timestamptz not null default now(),
  unique (tenant_id, name, year)
);
create trigger budgets_updated_at before update on budgets
  for each row execute function app.set_updated_at();

create table budget_lines (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  budget_id     uuid not null references budgets (id) on delete cascade,
  account_code  text not null,
  month         int not null check (month between 1 and 12),
  amount_cents  bigint not null,
  created_at    timestamptz not null default now(),
  unique (budget_id, account_code, month)
);
create index budget_lines_budget_idx on budget_lines (tenant_id, budget_id);

-- Fixed assets with straight-line depreciation.
create table fixed_assets (
  id                    uuid primary key default gen_random_uuid(),
  tenant_id             uuid not null references tenants (id) on delete cascade,
  name                  text not null,
  asset_account_code    text not null default '1510',
  accum_account_code    text not null default '1520',
  expense_account_code  text not null default '5040',
  cost_cents            bigint not null check (cost_cents >= 0),
  salvage_cents         bigint not null default 0 check (salvage_cents >= 0),
  acquired_date         date not null,
  useful_life_months    int not null check (useful_life_months > 0),
  method                text not null default 'straight_line' check (method in ('straight_line')),
  status                text not null default 'active' check (status in ('active','disposed')),
  disposed_date         date,
  created_at            timestamptz not null default now(),
  updated_at            timestamptz not null default now(),
  check (salvage_cents <= cost_cents)
);
create trigger fixed_assets_updated_at before update on fixed_assets
  for each row execute function app.set_updated_at();
create index fixed_assets_tenant_idx on fixed_assets (tenant_id, status);

create table depreciation_entries (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  asset_id      uuid not null references fixed_assets (id) on delete cascade,
  period_month  text not null, -- YYYY-MM
  amount_cents  bigint not null check (amount_cents >= 0),
  journal_id    uuid references journals (id) on delete set null,
  created_at    timestamptz not null default now(),
  unique (asset_id, period_month)
);
create index depreciation_entries_tenant_idx on depreciation_entries (tenant_id, period_month);

-- FX rates as data: 1 unit of base = rate_micros/1e6 units of quote.
create table fx_rates (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  base_currency text not null,
  quote_currency text not null,
  rate_micros   bigint not null check (rate_micros > 0),
  effective_date date not null,
  source        text not null default 'manual',
  created_at    timestamptz not null default now(),
  unique (tenant_id, base_currency, quote_currency, effective_date)
);
create index fx_rates_lookup_idx on fx_rates (tenant_id, base_currency, quote_currency, effective_date desc);

-- Recurring journals (templates the worker/agent posts on schedule).
create table recurring_journals (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  name          text not null,
  memo          text not null default '',
  lines         jsonb not null default '[]'::jsonb,
  frequency     text not null default 'monthly' check (frequency in ('monthly','weekly')),
  next_date     date not null,
  last_run_date date,
  active        bool not null default true,
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now(),
  unique (tenant_id, name)
);
create trigger recurring_journals_updated_at before update on recurring_journals
  for each row execute function app.set_updated_at();
create index recurring_journals_due_idx on recurring_journals (tenant_id, next_date) where active;

-- Opening balances: debit-positive cents per account at go-live.
create table opening_balances (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  account_code  text not null,
  balance_cents bigint not null, -- debit positive, credit negative
  as_of_date    date not null,
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now(),
  unique (tenant_id, account_code, as_of_date)
);
create trigger opening_balances_updated_at before update on opening_balances
  for each row execute function app.set_updated_at();

-- RLS
alter table parties enable row level security;
alter table parties force row level security;
create policy parties_tenant on parties using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table credit_notes enable row level security;
alter table credit_notes force row level security;
create policy credit_notes_tenant on credit_notes using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table credit_note_lines enable row level security;
alter table credit_note_lines force row level security;
create policy credit_note_lines_tenant on credit_note_lines using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table bank_reconciliations enable row level security;
alter table bank_reconciliations force row level security;
create policy bank_reconciliations_tenant on bank_reconciliations using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table bank_lines enable row level security;
alter table bank_lines force row level security;
create policy bank_lines_tenant on bank_lines using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table budgets enable row level security;
alter table budgets force row level security;
create policy budgets_tenant on budgets using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table budget_lines enable row level security;
alter table budget_lines force row level security;
create policy budget_lines_tenant on budget_lines using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table fixed_assets enable row level security;
alter table fixed_assets force row level security;
create policy fixed_assets_tenant on fixed_assets using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table depreciation_entries enable row level security;
alter table depreciation_entries force row level security;
create policy depreciation_entries_tenant on depreciation_entries using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table fx_rates enable row level security;
alter table fx_rates force row level security;
create policy fx_rates_tenant on fx_rates using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table recurring_journals enable row level security;
alter table recurring_journals force row level security;
create policy recurring_journals_tenant on recurring_journals using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table opening_balances enable row level security;
alter table opening_balances force row level security;
create policy opening_balances_tenant on opening_balances using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
