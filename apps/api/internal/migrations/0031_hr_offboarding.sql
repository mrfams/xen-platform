-- Offboarding: a planned exit with a checklist that must be finished
-- before the person leaves. The checklist is the control: the exit
-- cannot complete while a required step is open.

-- Why a contract ended. Kept so history explains itself.
alter table contracts add column if not exists ended_reason text;

create table if not exists offboarding_cases (
  id                uuid primary key default gen_random_uuid(),
  tenant_id         uuid not null references tenants (id) on delete cascade,
  employee_id       uuid not null references employees (id) on delete cascade,
  last_working_day  date not null,
  reason            text not null default 'resignation',
  status            text not null default 'planned'
                    check (status in ('planned','in_progress','completed','cancelled')),
  note              text,
  started_by        uuid references users (id) on delete set null,
  completed_at      timestamptz,
  completed_by      uuid references users (id) on delete set null,
  created_at        timestamptz not null default now(),
  updated_at        timestamptz not null default now()
);
create index if not exists offboarding_cases_idx on offboarding_cases (tenant_id, employee_id, status);
create unique index if not exists offboarding_cases_open_idx
  on offboarding_cases (tenant_id, employee_id)
  where status in ('planned','in_progress');
create trigger offboarding_cases_updated_at before update on offboarding_cases
  for each row execute function app.set_updated_at();

create table if not exists offboarding_tasks (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  case_id       uuid not null references offboarding_cases (id) on delete cascade,
  employee_id   uuid not null references employees (id) on delete cascade,
  task_key      text not null,
  label         text not null,
  due_date      date,
  status        text not null default 'pending'
                check (status in ('pending','done','waived')),
  required      boolean not null default true,
  owner_role    text,
  completed_at  timestamptz,
  completed_by  uuid references users (id) on delete set null,
  note          text,
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now(),
  unique (tenant_id, case_id, task_key)
);
create index if not exists offboarding_tasks_idx on offboarding_tasks (tenant_id, employee_id, status);
create trigger offboarding_tasks_updated_at before update on offboarding_tasks
  for each row execute function app.set_updated_at();

alter table offboarding_cases enable row level security;
alter table offboarding_tasks enable row level security;
drop policy if exists offboarding_cases_tenant on offboarding_cases;
create policy offboarding_cases_tenant on offboarding_cases
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
drop policy if exists offboarding_tasks_tenant on offboarding_tasks;
create policy offboarding_tasks_tenant on offboarding_tasks
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
