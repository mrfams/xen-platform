-- 0004_accounting: chart of accounts, periods, journals, invoices, bills, payments.

create table periods (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid not null references tenants (id) on delete cascade,
  label       text not null,
  start_date  date not null,
  end_date    date not null,
  status      text not null default 'open' check (status in ('open','closed','locked')),
  created_at  timestamptz not null default now(),
  updated_at  timestamptz not null default now(),
  unique (tenant_id, label),
  check (end_date >= start_date)
);

create trigger periods_updated_at before update on periods
  for each row execute function app.set_updated_at();
create index periods_tenant_idx on periods (tenant_id, start_date);

create table accounts (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  code          text not null,
  name          text not null,
  type          text not null check (type in ('asset','liability','equity','income','expense')),
  normal        text not null default 'debit' check (normal in ('debit','credit')),
  parent_code   text,
  active        bool not null default true,
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now(),
  unique (tenant_id, code)
);

create trigger accounts_updated_at before update on accounts
  for each row execute function app.set_updated_at();
create index accounts_tenant_idx on accounts (tenant_id, type, code);

create table journals (
  id              uuid primary key default gen_random_uuid(),
  tenant_id       uuid not null references tenants (id) on delete cascade,
  number          text not null,
  period_id       uuid references periods (id) on delete set null,
  journal_date    date not null,
  memo            text,
  status          text not null default 'draft' check (status in ('draft','posted','reversed','voided')),
  source_type     text,
  source_id       text,
  reversal_of     uuid references journals (id) on delete set null,
  idempotency_key text,
  created_by      uuid references users (id) on delete set null,
  created_at      timestamptz not null default now(),
  updated_at      timestamptz not null default now(),
  unique (tenant_id, number)
);

create trigger journals_updated_at before update on journals
  for each row execute function app.set_updated_at();
create index journals_tenant_idx on journals (tenant_id, journal_date desc);
create unique index journals_idem_idx on journals (tenant_id, idempotency_key)
  where idempotency_key is not null and status <> 'voided';

create table journal_lines (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  journal_id    uuid not null references journals (id) on delete cascade,
  account_id    uuid not null references accounts (id) on delete restrict,
  debit_cents   bigint not null default 0 check (debit_cents >= 0),
  credit_cents  bigint not null default 0 check (credit_cents >= 0),
  memo          text,
  created_at    timestamptz not null default now(),
  check (debit_cents = 0 or credit_cents = 0),
  check (debit_cents <> 0 or credit_cents <> 0)
);

create index journal_lines_journal_idx on journal_lines (tenant_id, journal_id);
create index journal_lines_account_idx on journal_lines (tenant_id, account_id);

create table invoices (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  number        text not null,
  customer_name text not null,
  customer_email text,
  issue_date    date not null,
  due_date      date not null,
  status        text not null default 'draft'
                check (status in ('draft','sent','partial','paid','void','overdue')),
  currency      text not null default 'USD',
  journal_id    uuid references journals (id) on delete set null,
  memo          text,
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now(),
  unique (tenant_id, number),
  check (due_date >= issue_date)
);

create trigger invoices_updated_at before update on invoices
  for each row execute function app.set_updated_at();
create index invoices_tenant_idx on invoices (tenant_id, due_date);

create table invoice_lines (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  invoice_id    uuid not null references invoices (id) on delete cascade,
  description   text not null,
  quantity      numeric(12,2) not null check (quantity > 0),
  unit_cents    bigint not null check (unit_cents >= 0),
  tax_cents     bigint not null default 0 check (tax_cents >= 0),
  created_at    timestamptz not null default now()
);

create index invoice_lines_invoice_idx on invoice_lines (tenant_id, invoice_id);

create table bills (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  number        text not null,
  vendor_name   text not null,
  issue_date    date not null,
  due_date      date not null,
  status        text not null default 'draft'
                check (status in ('draft','approved','partial','paid','void')),
  currency      text not null default 'USD',
  journal_id    uuid references journals (id) on delete set null,
  memo          text,
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now(),
  unique (tenant_id, number),
  check (due_date >= issue_date)
);

create trigger bills_updated_at before update on bills
  for each row execute function app.set_updated_at();
create index bills_tenant_idx on bills (tenant_id, due_date);

create table bill_lines (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  bill_id       uuid not null references bills (id) on delete cascade,
  description   text not null,
  quantity      numeric(12,2) not null check (quantity > 0),
  unit_cents    bigint not null check (unit_cents >= 0),
  created_at    timestamptz not null default now()
);

create index bill_lines_bill_idx on bill_lines (tenant_id, bill_id);

create table payments (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  kind          text not null check (kind in ('invoice_payment','bill_payment')),
  invoice_id    uuid references invoices (id) on delete cascade,
  bill_id       uuid references bills (id) on delete cascade,
  amount_cents  bigint not null check (amount_cents > 0),
  paid_date     date not null,
  method        text,
  journal_id    uuid references journals (id) on delete set null,
  created_by    uuid references users (id) on delete set null,
  created_at    timestamptz not null default now(),
  check ((kind = 'invoice_payment' and invoice_id is not null and bill_id is null)
      or (kind = 'bill_payment' and bill_id is not null and invoice_id is null))
);

create index payments_tenant_idx on payments (tenant_id, paid_date desc);
create index payments_invoice_idx on payments (tenant_id, invoice_id);
create index payments_bill_idx on payments (tenant_id, bill_id);

-- Link pay runs to their journal (FK added after journals exist).
alter table pay_runs
  add constraint pay_runs_journal_fk
  foreign key (journal_id) references journals (id) on delete set null;

-- RLS

alter table periods enable row level security;
alter table periods force row level security;
create policy periods_tenant on periods using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table accounts enable row level security;
alter table accounts force row level security;
create policy accounts_tenant on accounts using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table journals enable row level security;
alter table journals force row level security;
create policy journals_tenant on journals using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table journal_lines enable row level security;
alter table journal_lines force row level security;
create policy journal_lines_tenant on journal_lines using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table invoices enable row level security;
alter table invoices force row level security;
create policy invoices_tenant on invoices using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table invoice_lines enable row level security;
alter table invoice_lines force row level security;
create policy invoice_lines_tenant on invoice_lines using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table bills enable row level security;
alter table bills force row level security;
create policy bills_tenant on bills using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table bill_lines enable row level security;
alter table bill_lines force row level security;
create policy bill_lines_tenant on bill_lines using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table payments enable row level security;
alter table payments force row level security;
create policy payments_tenant on payments using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
