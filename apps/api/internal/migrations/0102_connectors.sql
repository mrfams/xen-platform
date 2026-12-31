-- 0102_connectors: tenant integrations (bank feed, Stripe billing, Slack,
-- Google Workspace directory) plus billing state from Stripe. Secrets (feed
-- token, Stripe signing secret, Slack webhook URL, service account key) are
-- sealed like other stored credentials and never returned.

create table if not exists connectors (
  tenant_id    uuid not null references tenants (id) on delete cascade,
  kind         text not null check (kind in ('bank_feed','stripe','slack','google_workspace')),
  enabled      boolean not null default false,
  config       jsonb not null default '{}'::jsonb,
  secret_sealed text not null default '',
  last_run_at  timestamptz,
  last_status  text not null default '',
  last_error   text not null default '',
  updated_by   uuid references users (id) on delete set null,
  updated_at   timestamptz not null default now(),
  primary key (tenant_id, kind)
);

alter table connectors enable row level security;
alter table connectors force row level security;
drop policy if exists connectors_tenant on connectors;
create policy connectors_tenant on connectors
  using (tenant_id = app.current_tenant())
  with check (tenant_id = app.current_tenant());

create table if not exists billing_events (
  tenant_id   uuid not null references tenants (id) on delete cascade,
  event_id    text not null,
  type        text not null,
  payload     jsonb not null default '{}'::jsonb,
  received_at timestamptz not null default now(),
  primary key (tenant_id, event_id)
);

alter table billing_events enable row level security;
alter table billing_events force row level security;
drop policy if exists billing_events_tenant on billing_events;
create policy billing_events_tenant on billing_events
  using (tenant_id = app.current_tenant())
  with check (tenant_id = app.current_tenant());

create table if not exists tenant_billing (
  tenant_id            uuid primary key references tenants (id) on delete cascade,
  stripe_customer_id   text not null default '',
  plan                 text not null default '',
  status               text not null default '',
  current_period_end   timestamptz,
  updated_at           timestamptz not null default now()
);

alter table tenant_billing enable row level security;
alter table tenant_billing force row level security;
drop policy if exists tenant_billing_tenant on tenant_billing;
create policy tenant_billing_tenant on tenant_billing
  using (tenant_id = app.current_tenant())
  with check (tenant_id = app.current_tenant());
