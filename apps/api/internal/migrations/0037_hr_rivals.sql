-- 0037: rival-parity HR additions (built after competitor research).
--
-- Additive only. New tables mirror the existing tenant pattern:
-- tenant_id FK, forced RLS, tenant policy, set_updated_at trigger
-- where rows are updated. The agent is blocked in the service layer
-- from deciding swaps (a person must decide roster changes), so no
-- agent path exists here. History is never overwritten: a decided
-- swap keeps its row forever; the shift itself moves once.

-- ---- shift swaps and open-shift pickups ----
-- A request names whose shift (by date + kind) is offered, or an
-- open shift (employee null) anyone may pick up. A manager decides;
-- on approval the future shift rows move in the same transaction.
create table if not exists shift_requests (
  id             uuid primary key default gen_random_uuid(),
  tenant_id      uuid not null references tenants (id) on delete cascade,
  kind           text not null default 'swap' check (kind in ('swap','pickup','drop')),
  status         text not null default 'pending' check (status in ('pending','approved','rejected','cancelled')),
  from_employee  uuid references employees (id) on delete set null,
  to_employee    uuid references employees (id) on delete set null,
  work_date      date not null,
  shift_kind     text not null default 'regular',
  note           text not null default '',
  requested_by   uuid references users (id) on delete set null,
  decided_by     uuid references users (id) on delete set null,
  decided_note   text not null default '',
  decided_at     timestamptz,
  created_at     timestamptz not null default now(),
  updated_at     timestamptz not null default now()
);
create index if not exists shift_requests_idx
  on shift_requests (tenant_id, status, work_date);
create trigger shift_requests_updated_at before update on shift_requests
  for each row execute function app.set_updated_at();
alter table shift_requests enable row level security;
alter table shift_requests force row level security;
drop policy if exists shift_requests_tenant on shift_requests;
create policy shift_requests_tenant on shift_requests
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

-- ---- talent pools (candidate CRM) ----
create table if not exists talent_pools (
  id         uuid primary key default gen_random_uuid(),
  tenant_id  uuid not null references tenants (id) on delete cascade,
  name       text not null,
  note       text not null default '',
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  unique (tenant_id, name)
);
create trigger talent_pools_updated_at before update on talent_pools
  for each row execute function app.set_updated_at();
alter table talent_pools enable row level security;
alter table talent_pools force row level security;
drop policy if exists talent_pools_tenant on talent_pools;
create policy talent_pools_tenant on talent_pools
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

create table if not exists talent_pool_members (
  id           uuid primary key default gen_random_uuid(),
  tenant_id    uuid not null references tenants (id) on delete cascade,
  pool_id      uuid not null references talent_pools (id) on delete cascade,
  candidate_id uuid not null references candidates (id) on delete cascade,
  added_by     uuid references users (id) on delete set null,
  created_at   timestamptz not null default now(),
  unique (tenant_id, pool_id, candidate_id)
);
alter table talent_pool_members enable row level security;
alter table talent_pool_members force row level security;
drop policy if exists talent_pool_members_tenant on talent_pool_members;
create policy talent_pool_members_tenant on talent_pool_members
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

-- ---- employee referrals ----
-- referrer is an employee. A referral bonus is money: the amount is
-- data recorded here; paying it still goes through payroll/expenses
-- by a person. The agent can read the list but never decide or pay.
create table if not exists employee_referrals (
  id           uuid primary key default gen_random_uuid(),
  tenant_id    uuid not null references tenants (id) on delete cascade,
  referrer_id  uuid references employees (id) on delete set null,
  candidate_id uuid references candidates (id) on delete set null,
  job_id       uuid references jobs (id) on delete set null,
  referred_name text not null default '',
  referred_email text not null default '',
  status       text not null default 'new'
               check (status in ('new','in_process','hired','rejected','paid')),
  bonus_cents  bigint not null default 0 check (bonus_cents >= 0),
  note         text not null default '',
  created_at   timestamptz not null default now(),
  updated_at   timestamptz not null default now()
);
create index if not exists employee_referrals_idx
  on employee_referrals (tenant_id, status, created_at desc);
create trigger employee_referrals_updated_at before update on employee_referrals
  for each row execute function app.set_updated_at();
alter table employee_referrals enable row level security;
alter table employee_referrals force row level security;
drop policy if exists employee_referrals_tenant on employee_referrals;
create policy employee_referrals_tenant on employee_referrals
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

-- ---- peer recognition ----
create table if not exists recognitions (
  id           uuid primary key default gen_random_uuid(),
  tenant_id    uuid not null references tenants (id) on delete cascade,
  from_user_id uuid references users (id) on delete set null,
  from_name    text not null default '',
  to_employee  uuid not null references employees (id) on delete cascade,
  message      text not null default '',
  created_at   timestamptz not null default now()
);
create index if not exists recognitions_idx
  on recognitions (tenant_id, to_employee, created_at desc);
alter table recognitions enable row level security;
alter table recognitions force row level security;
drop policy if exists recognitions_tenant on recognitions;
create policy recognitions_tenant on recognitions
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

-- ---- surveys: kind, status, scored anonymous answers ----
alter table surveys add column if not exists kind text not null default 'custom'
  check (kind in ('custom','pulse','engagement','onboarding','exit','dei'));
alter table surveys add column if not exists status text not null default 'open'
  check (status in ('open','closed'));
alter table surveys add column if not exists min_group int not null default 3
  check (min_group >= 1);
-- score 0..10 is set only for eNPS-style questions; null elsewhere.
alter table survey_responses add column if not exists score int
  check (score is null or (score >= 0 and score <= 10));
-- department snapshot at answer time (group reporting only; the row
-- still carries no person id, so answers stay anonymous).
alter table survey_responses add column if not exists department_id uuid
  references departments (id) on delete set null;

-- ---- goals: cascade, cycle, due date ----
alter table employee_goals add column if not exists parent_id uuid
  references employee_goals (id) on delete set null;
alter table employee_goals add column if not exists cycle_id uuid
  references performance_cycles (id) on delete set null;
alter table employee_goals add column if not exists due_on date;
alter table employee_goals add column if not exists kind text not null default 'individual'
  check (kind in ('individual','company','team'));
create index if not exists employee_goals_parent_idx
  on employee_goals (tenant_id, parent_id);

-- ---- clock punches: how and where ----
alter table clock_punches add column if not exists method text not null default 'web'
  check (method in ('web','mobile','kiosk','qr','badge','biometric','api'));
alter table clock_punches add column if not exists place_name text not null default '';
alter table clock_punches add column if not exists lat numeric(9,6);
alter table clock_punches add column if not exists lng numeric(9,6);
alter table clock_punches add column if not exists out_method text not null default '';
alter table clock_punches add column if not exists out_place_name text not null default '';
alter table clock_punches add column if not exists out_lat numeric(9,6);
alter table clock_punches add column if not exists out_lng numeric(9,6);
