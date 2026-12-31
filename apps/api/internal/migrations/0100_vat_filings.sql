-- 0100_vat_filings: one row per VAT return period, with the numbers copied at
-- the time it was filed. A filed return is a record of what was sent to the
-- tax office; it never changes. Drafts can be recreated after the range moves.

create table if not exists vat_filings (
  id           uuid primary key default gen_random_uuid(),
  tenant_id    uuid not null references tenants (id) on delete cascade,
  from_date    date not null,
  to_date      date not null,
  status       text not null default 'draft' check (status in ('draft','filed')),
  rows         jsonb not null default '[]'::jsonb,
  output_cents bigint not null default 0,
  input_cents  bigint not null default 0,
  net_cents    bigint not null default 0,
  reference    text not null default '',
  note         text not null default '',
  created_by   uuid references users (id) on delete set null,
  filed_by     uuid references users (id) on delete set null,
  filed_at     timestamptz,
  created_at   timestamptz not null default now(),
  check (to_date >= from_date)
);

-- No index here on purpose: migrations run in one transaction, so a plain
-- CREATE INDEX would lock the table. One company has a few filings a year.
-- When the table is large, add it with CONCURRENTLY as an ops step:
--   create index concurrently if not exists vat_filings_tenant_idx on vat_filings (tenant_id, to_date desc);

alter table vat_filings enable row level security;
alter table vat_filings force row level security;
create policy vat_filings_tenant on vat_filings
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
