-- 0030_hr_foundation: contracts, working arrangements, employment
-- classifications, and effective-dated employment attributes.
--
-- Design rule: this migration is additive. Payroll reads employees
-- directly today, so no column is removed or renamed. employments
-- becomes the dated truth; employees keeps a compatibility copy until
-- a later phase switches the reads.

-- ---------- contract types (organisations define their own) ----------
create table if not exists contract_types (
  tenant_id   uuid not null references tenants (id) on delete cascade,
  code        text not null,
  name        text not null,
  kind        text not null default 'custom',
  is_custom   bool not null default true,
  active      bool not null default true,
  created_at  timestamptz not null default now(),
  updated_at  timestamptz not null default now(),
  primary key (tenant_id, code)
);
alter table contract_types enable row level security;
alter table contract_types force row level security;
create policy contract_types_tenant on contract_types
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
create trigger contract_types_updated_at before update on contract_types
  for each row execute function app.set_updated_at();

-- ---------- contracts ----------
-- A contract is its own record. It is never the person and never the
-- employment. Amendments and renewals keep the old row and add a new
-- one, so history is never overwritten.
create table if not exists contracts (
  tenant_id          uuid not null references tenants (id) on delete cascade,
  id                 uuid primary key default gen_random_uuid(),
  employee_id        uuid not null references employees (id) on delete cascade,
  employment_id      uuid references employments (id) on delete cascade,
  contract_type_code text not null default '',
  reference          text not null default '',
  title              text not null default '',
  start_date         date not null,
  end_date           date,
  probation_end_date date,
  notice_days        int not null default 0,
  status             text not null default 'draft'
                     check (status in ('draft','active','expired','terminated','renewed','cancelled')),
  signed_at          date,
  document_id        uuid references employee_documents (id) on delete set null,
  supersedes_id      uuid references contracts (id) on delete set null,
  terms              jsonb not null default '{}'::jsonb,
  created_by         uuid,
  created_at         timestamptz not null default now(),
  updated_at         timestamptz not null default now()
);
create index if not exists contracts_emp_idx on contracts (tenant_id, employee_id, status);
create index if not exists contracts_end_idx on contracts (tenant_id, end_date) where end_date is not null;
create unique index if not exists contracts_ref_idx on contracts (tenant_id, reference) where reference <> '';
alter table contracts enable row level security;
alter table contracts force row level security;
create policy contracts_tenant on contracts
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
create trigger contracts_updated_at before update on contracts
  for each row execute function app.set_updated_at();

-- ---------- contract amendments ----------
create table if not exists contract_amendments (
  tenant_id      uuid not null references tenants (id) on delete cascade,
  id             uuid primary key default gen_random_uuid(),
  contract_id    uuid not null references contracts (id) on delete cascade,
  effective_from date not null,
  summary        text not null default '',
  changes        jsonb not null default '{}'::jsonb,
  status         text not null default 'draft'
                 check (status in ('draft','pending','approved','applied','rejected')),
  requested_by   uuid,
  decided_by     uuid,
  decided_at     timestamptz,
  reason         text not null default '',
  created_at     timestamptz not null default now(),
  updated_at     timestamptz not null default now()
);
create index if not exists contract_amendments_idx on contract_amendments (tenant_id, contract_id, status);
alter table contract_amendments enable row level security;
alter table contract_amendments force row level security;
create policy contract_amendments_tenant on contract_amendments
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
create trigger contract_amendments_updated_at before update on contract_amendments
  for each row execute function app.set_updated_at();

-- ---------- working arrangements ----------
-- Not every organisation works Monday to Friday. These are data, so a
-- hospital, a mine and a school can each define what they use.
create table if not exists working_arrangements (
  tenant_id              uuid not null references tenants (id) on delete cascade,
  code                   text not null,
  name                   text not null,
  kind                   text not null default 'custom'
                         check (kind in ('fixed','flexible','rotating','split','night','on_call',
                                         'part_time','hourly','daily','weekly','remote','hybrid','custom')),
  hours_per_week_hundredths int not null default 0,
  days_per_week          int not null default 0,
  active                 bool not null default true,
  created_at             timestamptz not null default now(),
  updated_at             timestamptz not null default now(),
  primary key (tenant_id, code)
);
alter table working_arrangements enable row level security;
alter table working_arrangements force row level security;
create policy working_arrangements_tenant on working_arrangements
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
create trigger working_arrangements_updated_at before update on working_arrangements
  for each row execute function app.set_updated_at();

-- ---------- employment classifications ----------
-- Employee, contractor, intern, apprentice, casual, volunteer and any
-- custom class the organisation needs. is_employee decides whether the
-- person goes through payroll as staff.
create table if not exists employment_classifications (
  tenant_id   uuid not null references tenants (id) on delete cascade,
  code        text not null,
  name        text not null,
  is_employee bool not null default true,
  active      bool not null default true,
  created_at  timestamptz not null default now(),
  updated_at  timestamptz not null default now(),
  primary key (tenant_id, code)
);
alter table employment_classifications enable row level security;
alter table employment_classifications force row level security;
create policy employment_classifications_tenant on employment_classifications
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
create trigger employment_classifications_updated_at before update on employment_classifications
  for each row execute function app.set_updated_at();

-- ---------- employment attributes (dated truth) ----------
alter table employments add column if not exists department_id  uuid references departments (id) on delete set null;
alter table employments add column if not exists position_id    uuid references positions (id) on delete set null;
alter table employments add column if not exists manager_id     uuid references employees (id) on delete set null;
alter table employments add column if not exists legal_entity_id uuid references legal_entities (id) on delete set null;
alter table employments add column if not exists cost_center_id uuid references cost_centers (id) on delete set null;
alter table employments add column if not exists project_id     uuid references projects (id) on delete set null;
alter table employments add column if not exists pay_group_id   uuid references pay_groups (id) on delete set null;
alter table employments add column if not exists job_title      text not null default '';
alter table employments add column if not exists location       text not null default '';
alter table employments add column if not exists worker_type    text not null default '';
alter table employments add column if not exists grade          text not null default '';
alter table employments add column if not exists level          text not null default '';
alter table employments add column if not exists classification_code text not null default '';
alter table employments add column if not exists arrangement_code    text not null default '';
alter table employments add column if not exists fte_hundredths  int not null default 10000;
alter table employments add column if not exists notice_days     int not null default 0;
alter table employments add column if not exists probation_end_date date;

create index if not exists employments_dept_idx on employments (tenant_id, department_id);
create index if not exists employments_manager_idx on employments (tenant_id, manager_id);

-- ---------- backfill: every person gets one employment ----------
-- Old rows stay valid: an employment with no attributes is still a
-- real employment. Nothing is deleted.
insert into employments (tenant_id, employee_id, code, kind, label, effective_from, status)
select e.tenant_id, e.id, coalesce(e.employee_number, ''), 'permanent', 'Primary employment',
       coalesce(e.start_date, current_date), 'active'
from employees e
where not exists (
  select 1 from employments m where m.tenant_id = e.tenant_id and m.employee_id = e.id
);

-- Copy the old person-level attributes into the single employment of
-- each person. Only where the person has exactly one employment, so a
-- multi-employment person is never given wrong data.
update employments m
set department_id  = coalesce(m.department_id, e.department_id),
    position_id    = coalesce(m.position_id, e.position_id),
    manager_id     = coalesce(m.manager_id, e.manager_id),
    legal_entity_id = coalesce(m.legal_entity_id, e.legal_entity_id),
    cost_center_id = coalesce(m.cost_center_id, e.cost_center_id),
    project_id     = coalesce(m.project_id, e.project_id),
    pay_group_id   = coalesce(m.pay_group_id, e.pay_group_id),
    job_title      = case when m.job_title = '' then coalesce(e.job_title, '') else m.job_title end,
    location       = case when m.location = '' then coalesce(e.location, '') else m.location end,
    worker_type    = case when m.worker_type = '' then coalesce(e.worker_type, '') else m.worker_type end
from employees e
where m.employee_id = e.id
  and m.tenant_id = e.tenant_id
  and (select count(*) from employments x where x.employee_id = e.id and x.tenant_id = e.tenant_id) = 1;

-- ---------- effective-dated change requests ----------
-- One path for transfer, manager change, position, grade, title,
-- classification, arrangement, location, cost centre and FTE. A change
-- is proposed, approved by a person, then applied on its effective
-- date. The old values are kept in from_value.
create table if not exists hr_change_requests (
  tenant_id      uuid not null references tenants (id) on delete cascade,
  id             uuid primary key default gen_random_uuid(),
  employee_id    uuid not null references employees (id) on delete cascade,
  employment_id  uuid references employments (id) on delete cascade,
  kind           text not null
                 check (kind in ('department','manager','position','grade','level','job_title',
                                 'classification','arrangement','location','cost_center','entity','fte','pay_group')),
  effective_from date not null,
  from_value     jsonb not null default '{}'::jsonb,
  to_value       jsonb not null default '{}'::jsonb,
  status         text not null default 'pending'
                 check (status in ('pending','approved','applied','rejected','cancelled')),
  reason         text not null default '',
  requested_by   uuid,
  decided_by     uuid,
  decided_at     timestamptz,
  applied_at     timestamptz,
  created_at     timestamptz not null default now(),
  updated_at     timestamptz not null default now()
);
create index if not exists hr_change_requests_idx on hr_change_requests (tenant_id, employee_id, status);
create index if not exists hr_change_requests_due_idx on hr_change_requests (tenant_id, effective_from)
  where status = 'approved';
alter table hr_change_requests enable row level security;
alter table hr_change_requests force row level security;
create policy hr_change_requests_tenant on hr_change_requests
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
create trigger hr_change_requests_updated_at before update on hr_change_requests
  for each row execute function app.set_updated_at();

-- ---------- default data for a new company ----------
-- Seeded per tenant on first use by the service, not here, because a
-- tenant may want its own names. See hr.EnsureFoundationDefaults.
