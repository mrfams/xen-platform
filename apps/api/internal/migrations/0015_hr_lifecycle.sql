-- Phase 2 HR lifecycle: link a login to an employee row, widen the
-- status lifecycle, and add data-driven HR modules. Go code holds no
-- country, policy, or workflow content; all of it is tenant data.
-- status values: probation, active, on_leave, suspended, exited,
-- terminated (legacy name kept for rows created before 0015).

alter table memberships add column if not exists employee_id uuid references employees (id) on delete set null;
create unique index if not exists memberships_employee_unique
  on memberships (tenant_id, employee_id) where employee_id is not null;

alter table employees drop constraint if exists employees_status_check;
alter table employees add constraint employees_status_check
  check (status in ('probation','active','on_leave','suspended','exited','terminated'));
alter table employees add column if not exists emergency_contact text;
alter table employees add column if not exists nationality text;
alter table employees add column if not exists work_permit_ref text;
alter table employees add column if not exists work_permit_expiry date;

alter table employee_documents add column if not exists esign_status text not null default 'not_sent'
  check (esign_status in ('not_sent','sent','signed','declined','expired'));
alter table employee_documents add column if not exists version int not null default 1;

create table employee_status_history (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid not null references tenants (id) on delete cascade,
  employee_id uuid not null references employees (id) on delete cascade,
  old_status  text not null default '',
  new_status  text not null,
  reason      text,
  changed_by  uuid,
  created_at  timestamptz not null default now()
);
create index employee_status_history_idx on employee_status_history (tenant_id, employee_id, created_at);

-- Onboarding/offboarding workflow templates as data. A template matches
-- by entity country (empty = any) and worker type (empty = any). Tasks
-- are copied to onboarding_steps when a workflow starts for an employee.
create table workflow_templates (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid not null references tenants (id) on delete cascade,
  kind        text not null check (kind in ('onboarding','offboarding')),
  name        text not null,
  country     text not null default '',
  worker_type text not null default '',
  active      boolean not null default true,
  created_at  timestamptz not null default now(),
  updated_at  timestamptz not null default now()
);
create index workflow_templates_idx on workflow_templates (tenant_id, kind, country, worker_type);

create table workflow_template_tasks (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid not null references tenants (id) on delete cascade,
  template_id uuid not null references workflow_templates (id) on delete cascade,
  step_key    text not null,
  label       text not null,
  owner_role  text not null default 'hr' check (owner_role in ('hr','manager','employee','it')),
  due_after_days int not null default 0,
  sort_order  int not null default 0,
  unique (tenant_id, template_id, step_key)
);

alter table onboarding_steps add column if not exists owner_role text not null default 'hr';
alter table onboarding_steps add column if not exists kind text not null default 'onboarding';

-- Recruiting pipeline. Hiring a candidate creates one employee row and
-- records candidate_id on it; converting twice is rejected in Go.
create table jobs (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid not null references tenants (id) on delete cascade,
  title       text not null,
  department_id uuid references departments (id) on delete set null,
  status      text not null default 'open' check (status in ('open','closed','filled')),
  created_at  timestamptz not null default now(),
  updated_at  timestamptz not null default now()
);

create table candidates (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid not null references tenants (id) on delete cascade,
  job_id      uuid references jobs (id) on delete set null,
  first_name  text not null,
  last_name   text not null,
  email       text,
  stage       text not null default 'applied'
              check (stage in ('applied','screening','interview','offer','hired','rejected','withdrawn')),
  employee_id uuid references employees (id) on delete set null,
  created_at  timestamptz not null default now(),
  updated_at  timestamptz not null default now()
);
create index candidates_tenant_idx on candidates (tenant_id, job_id, stage);

create table candidate_interviews (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid not null references tenants (id) on delete cascade,
  candidate_id uuid not null references candidates (id) on delete cascade,
  scheduled_at timestamptz not null,
  interviewer text,
  outcome     text not null default '' ,
  created_at  timestamptz not null default now()
);

alter table employees add column if not exists candidate_id uuid references candidates (id) on delete set null;

-- Performance: goals, review cycles, ratings 1-5, feedback lines.
create table performance_cycles (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid not null references tenants (id) on delete cascade,
  name        text not null,
  period_start date not null,
  period_end  date not null,
  status      text not null default 'open' check (status in ('open','closed')),
  created_at  timestamptz not null default now()
);

create table performance_reviews (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid not null references tenants (id) on delete cascade,
  cycle_id    uuid not null references performance_cycles (id) on delete cascade,
  employee_id uuid not null references employees (id) on delete cascade,
  reviewer_id uuid references employees (id) on delete set null,
  rating      int check (rating between 1 and 5),
  summary     text,
  status      text not null default 'draft' check (status in ('draft','submitted','calibrated')),
  created_at  timestamptz not null default now(),
  unique (tenant_id, cycle_id, employee_id)
);

create table employee_goals (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid not null references tenants (id) on delete cascade,
  employee_id uuid not null references employees (id) on delete cascade,
  title       text not null,
  -- progress is hundredths of a percent (10000 = 100%).
  progress_hundredths int not null default 0 check (progress_hundredths between 0 and 10000),
  created_at  timestamptz not null default now()
);

-- Compensation bands and raise proposals. A proposal outside the band
-- is flagged, not blocked; applying it creates a dated term change.
create table salary_bands (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid not null references tenants (id) on delete cascade,
  job_level   text not null,
  department_id uuid references departments (id) on delete set null,
  min_cents   bigint not null check (min_cents >= 0),
  max_cents   bigint not null check (max_cents >= min_cents),
  created_at  timestamptz not null default now(),
  unique (tenant_id, job_level, department_id)
);

create table raise_proposals (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid not null references tenants (id) on delete cascade,
  employee_id uuid not null references employees (id) on delete cascade,
  propose_cents bigint not null check (propose_cents >= 0),
  effective_from date not null,
  outside_band boolean not null default false,
  status      text not null default 'draft' check (status in ('draft','approved','rejected','applied')),
  created_at  timestamptz not null default now()
);

-- Policies: published text plus per-employee acknowledgement rows.
-- Named hr_policies: plain policies is the agent policy-gate table (0002).
create table hr_policies (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid not null references tenants (id) on delete cascade,
  title       text not null,
  body        text not null default '',
  created_at  timestamptz not null default now()
);

create table hr_policy_acknowledgements (
  tenant_id   uuid not null,
  policy_id   uuid not null references hr_policies (id) on delete cascade,
  employee_id uuid not null references employees (id) on delete cascade,
  acknowledged_at timestamptz,
  primary key (tenant_id, policy_id, employee_id)
);

-- Learning: courses and enrolments; certificates reuse documents.
create table courses (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid not null references tenants (id) on delete cascade,
  title       text not null,
  created_at  timestamptz not null default now()
);

create table course_enrolments (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid not null references tenants (id) on delete cascade,
  course_id   uuid not null references courses (id) on delete cascade,
  employee_id uuid not null references employees (id) on delete cascade,
  status      text not null default 'enrolled' check (status in ('enrolled','in_progress','completed','expired')),
  completed_at timestamptz,
  unique (tenant_id, course_id, employee_id)
);

-- Surveys: questions are data; responses are anonymous (no employee id).
create table surveys (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid not null references tenants (id) on delete cascade,
  title       text not null,
  question    text not null default '',
  created_at  timestamptz not null default now()
);

create table survey_responses (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid not null references tenants (id) on delete cascade,
  survey_id   uuid not null references surveys (id) on delete cascade,
  answer      text not null,
  created_at  timestamptz not null default now()
);
create index survey_responses_idx on survey_responses (tenant_id, survey_id, answer);

-- RLS on every new tenant table (forced, same pattern as 0013/0014).
alter table employee_status_history enable row level security;
alter table employee_status_history force row level security;
create policy employee_status_history_tenant on employee_status_history
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table workflow_templates enable row level security;
alter table workflow_templates force row level security;
create policy workflow_templates_tenant on workflow_templates
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
create trigger workflow_templates_updated_at before update on workflow_templates
  for each row execute function app.set_updated_at();

alter table workflow_template_tasks enable row level security;
alter table workflow_template_tasks force row level security;
create policy workflow_template_tasks_tenant on workflow_template_tasks
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table jobs enable row level security;
alter table jobs force row level security;
create policy jobs_tenant on jobs
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
create trigger jobs_updated_at before update on jobs
  for each row execute function app.set_updated_at();

alter table candidates enable row level security;
alter table candidates force row level security;
create policy candidates_tenant on candidates
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
create trigger candidates_updated_at before update on candidates
  for each row execute function app.set_updated_at();

alter table candidate_interviews enable row level security;
alter table candidate_interviews force row level security;
create policy candidate_interviews_tenant on candidate_interviews
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table performance_cycles enable row level security;
alter table performance_cycles force row level security;
create policy performance_cycles_tenant on performance_cycles
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table performance_reviews enable row level security;
alter table performance_reviews force row level security;
create policy performance_reviews_tenant on performance_reviews
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table employee_goals enable row level security;
alter table employee_goals force row level security;
create policy employee_goals_tenant on employee_goals
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table salary_bands enable row level security;
alter table salary_bands force row level security;
create policy salary_bands_tenant on salary_bands
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table raise_proposals enable row level security;
alter table raise_proposals force row level security;
create policy raise_proposals_tenant on raise_proposals
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table hr_policies enable row level security;
alter table hr_policies force row level security;
create policy hr_policies_tenant on hr_policies
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table hr_policy_acknowledgements enable row level security;
alter table hr_policy_acknowledgements force row level security;
create policy hr_policy_acknowledgements_tenant on hr_policy_acknowledgements
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table courses enable row level security;
alter table courses force row level security;
create policy courses_tenant on courses
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table course_enrolments enable row level security;
alter table course_enrolments force row level security;
create policy course_enrolments_tenant on course_enrolments
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table surveys enable row level security;
alter table surveys force row level security;
create policy surveys_tenant on surveys
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table survey_responses enable row level security;
alter table survey_responses force row level security;
create policy survey_responses_tenant on survey_responses
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
