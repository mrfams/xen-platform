-- Phase 5: sensitive HR cases.
--
-- A case is grievance, disciplinary, investigation, incident, appeal
-- or absence. Case data is not normal HR data. Access needs the
-- hr_case module permission. With no permission row, only owner and
-- admin may read or write. The agent may never read case data.
-- Every read of a case writes one row to hr_case_access_log.
-- A closed case never changes.

create table if not exists hr_cases (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  kind          text not null default 'grievance'
                check (kind in ('grievance','disciplinary','investigation','incident','appeal','absence')),
  title         text not null,
  detail        text not null default '',
  employee_id   uuid references employees (id) on delete set null,
  status        text not null default 'open'
                check (status in ('open','in_progress','closed')),
  outcome       text not null default '' check (outcome in ('','upheld','not_upheld','resolved','withdrawn')),
  outcome_note  text not null default '',
  opened_by     uuid references users (id) on delete set null,
  opened_at     timestamptz not null default now(),
  due_on        date,
  closed_by     uuid references users (id) on delete set null,
  closed_at     timestamptz,
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now()
);
create index if not exists hr_cases_idx on hr_cases (tenant_id, employee_id, status, opened_at desc);
drop trigger if exists hr_cases_updated_at on hr_cases;
create trigger hr_cases_updated_at before update on hr_cases
  for each row execute function app.set_updated_at();

create table if not exists hr_case_events (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid not null references tenants (id) on delete cascade,
  case_id     uuid not null references hr_cases (id) on delete cascade,
  kind        text not null default 'note'
              check (kind in ('note','meeting','evidence','decision','appeal','letter')),
  body        text not null default '',
  actor_id    uuid references users (id) on delete set null,
  created_at  timestamptz not null default now()
);
create index if not exists hr_case_events_idx on hr_case_events (tenant_id, case_id, created_at);

create table if not exists hr_case_access_log (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid not null references tenants (id) on delete cascade,
  case_id     uuid references hr_cases (id) on delete cascade,
  user_id     uuid references users (id) on delete set null,
  action      text not null check (action in ('list','read','create','event','close','access_log')),
  role        text not null default '',
  created_at  timestamptz not null default now()
);
create index if not exists hr_case_access_log_idx on hr_case_access_log (tenant_id, case_id, created_at desc);

alter table hr_cases enable row level security;
alter table hr_cases force row level security;
drop policy if exists hr_cases_tenant on hr_cases;
create policy hr_cases_tenant on hr_cases
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table hr_case_events enable row level security;
alter table hr_case_events force row level security;
drop policy if exists hr_case_events_tenant on hr_case_events;
create policy hr_case_events_tenant on hr_case_events
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table hr_case_access_log enable row level security;
alter table hr_case_access_log force row level security;
drop policy if exists hr_case_access_log_tenant on hr_case_access_log;
create policy hr_case_access_log_tenant on hr_case_access_log
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
