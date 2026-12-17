-- 0021_onboarding: one setup record per company for the agent-led start.
-- The agent service filters by tenant_id. Data is a small JSON object:
-- status, answers (country, who you pay, how often), and a "later" list.

create table agent_onboarding (
  tenant_id  uuid primary key references tenants(id) on delete cascade,
  user_id    uuid not null references users(id) on delete cascade,
  data       jsonb not null default '{}'::jsonb,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);
create trigger agent_onboarding_updated_at before update on agent_onboarding for each row execute function app.set_updated_at();
