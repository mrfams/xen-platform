-- 0005_agents: runs, actions, approvals.

create table agent_runs (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  agent_id      uuid references agent_identities (id) on delete set null,
  goal          text not null,
  status        text not null default 'running'
                check (status in ('running','waiting_approval','completed','failed','cancelled')),
  transcript    jsonb not null default '[]'::jsonb,
  cost_usd      numeric(12,4),
  latency_ms    bigint,
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now()
);

create trigger agent_runs_updated_at before update on agent_runs
  for each row execute function app.set_updated_at();
create index agent_runs_tenant_idx on agent_runs (tenant_id, created_at desc);

create table agent_actions (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  run_id        uuid references agent_runs (id) on delete cascade,
  tool_key      text not null,
  risk          text not null check (risk in ('read','write_draft','write_direct')),
  status        text not null default 'pending'
                check (status in ('pending','approved','rejected','executed','undone','failed','expired')),
  payload       jsonb not null default '{}'::jsonb,
  evidence      jsonb not null default '{}'::jsonb,
  before        jsonb,
  after         jsonb,
  result_ref    text,
  error         text,
  expires_at    timestamptz,
  decided_by    uuid references users (id) on delete set null,
  decided_at    timestamptz,
  created_at    timestamptz not null default now()
);

create index agent_actions_tenant_idx on agent_actions (tenant_id, status, created_at desc);
create index agent_actions_run_idx on agent_actions (tenant_id, run_id);

create table approvals (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  entity_type   text not null,
  entity_id     text not null,
  action_id     uuid references agent_actions (id) on delete cascade,
  step          text not null default 'approve',
  status        text not null default 'pending' check (status in ('pending','approved','rejected')),
  decided_by    uuid references users (id) on delete set null,
  decided_at    timestamptz,
  created_at    timestamptz not null default now()
);

create index approvals_tenant_idx on approvals (tenant_id, status, created_at desc);

-- RLS

alter table agent_runs enable row level security;
alter table agent_runs force row level security;
create policy agent_runs_tenant on agent_runs using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table agent_actions enable row level security;
alter table agent_actions force row level security;
create policy agent_actions_tenant on agent_actions using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table approvals enable row level security;
alter table approvals force row level security;
create policy approvals_tenant on approvals using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
