-- Agent recurring jobs: plain-English goals the agent runs on a schedule.
-- Execution is recorded here; the agent service performs the actual work
-- when a job comes due.

create table if not exists agent_recurring_jobs (
    id uuid primary key default gen_random_uuid(),
    tenant_id uuid not null references tenants(id) on delete cascade,
    name text not null,
    goal text not null,
    schedule text not null,           -- 'daily' | 'weekly' | 'monthly' | cron-ish text
    enabled boolean not null default true,
    last_run_at timestamptz,
    next_run_at timestamptz,
    created_by uuid references users(id),
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now()
);

-- The migrations runner wraps each file in a transaction, so a plain index
-- is allowed only on a brand-new empty table. The table is small (one row per
-- scheduled agent job), so the primary key is enough for now; add a
-- concurrent index later if it ever grows large.

alter table agent_recurring_jobs enable row level security;
alter table agent_recurring_jobs force row level security;

drop policy if exists agent_recurring_jobs_tenant on agent_recurring_jobs;
create policy agent_recurring_jobs_tenant on agent_recurring_jobs
    using (tenant_id = current_setting('app.tenant_id', true)::uuid)
    with check (tenant_id = current_setting('app.tenant_id', true)::uuid);
