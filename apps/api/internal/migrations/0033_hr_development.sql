-- Phase 4: hiring, performance and learning.
--
-- Additive only. jobs, candidates, candidate_interviews,
-- performance_cycles, performance_reviews, employee_goals, courses and
-- course_enrolments already exist (0015). This migration adds what they
-- did not have: offers with approval, interview scorecards, review
-- criteria and form kinds, skills/qualifications with expiry, and
-- required training rules. History is never overwritten.

-- ---------- interview scorecards ----------
-- One scorecard per interviewer per interview. A person cannot score
-- the same interview twice; a correction is a new row is wrong, so the
-- existing row is updated and the audit log keeps the change.
create table if not exists interview_scorecards (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  interview_id  uuid not null references candidate_interviews (id) on delete cascade,
  candidate_id  uuid not null references candidates (id) on delete cascade,
  assessor      text not null,
  assessor_user uuid references users (id) on delete set null,
  overall       int not null check (overall between 1 and 5),
  recommend     boolean not null default false,
  strengths     text not null default '',
  concerns      text not null default '',
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now(),
  unique (tenant_id, interview_id, assessor)
);
create index if not exists interview_scorecards_idx on interview_scorecards (tenant_id, candidate_id, created_at);
drop trigger if exists interview_scorecards_updated_at on interview_scorecards;
create trigger interview_scorecards_updated_at before update on interview_scorecards
  for each row execute function app.set_updated_at();

-- ---------- offers ----------
-- draft -> pending_approval -> approved -> sent -> accepted -> hired
-- A rejected, declined, expired or withdrawn offer never hires.
-- The person who creates an offer cannot approve it.
create table if not exists candidate_offers (
  id                uuid primary key default gen_random_uuid(),
  tenant_id         uuid not null references tenants (id) on delete cascade,
  candidate_id      uuid not null references candidates (id) on delete cascade,
  job_id            uuid references jobs (id) on delete set null,
  job_title         text not null default '',
  department_id     uuid references departments (id) on delete set null,
  manager_id        uuid references employees (id) on delete set null,
  legal_entity_id   uuid references legal_entities (id) on delete set null,
  annual_cents      bigint not null default 0 check (annual_cents >= 0),
  currency          text not null default '',
  start_date        date,
  probation_end_date date,
  notice_days       int not null default 0 check (notice_days >= 0),
  contract_type_code text not null default 'permanent',
  terms             jsonb not null default '{}'::jsonb,
  status            text not null default 'draft'
                    check (status in ('draft','pending_approval','approved','rejected','sent','accepted','declined','withdrawn','hired','expired')),
  created_by        uuid references users (id) on delete set null,
  approved_by       uuid references users (id) on delete set null,
  approved_at       timestamptz,
  rejection_reason  text not null default '',
  sent_at           timestamptz,
  expires_on        date,
  decided_at        timestamptz,
  decision_note     text not null default '',
  employee_id       uuid references employees (id) on delete set null,
  employment_id     uuid references employments (id) on delete set null,
  contract_id       uuid references contracts (id) on delete set null,
  created_at        timestamptz not null default now(),
  updated_at        timestamptz not null default now(),
  check (probation_end_date is null or start_date is null or probation_end_date >= start_date)
);
create index if not exists candidate_offers_idx on candidate_offers (tenant_id, candidate_id, status);
drop trigger if exists candidate_offers_updated_at on candidate_offers;
create trigger candidate_offers_updated_at before update on candidate_offers
  for each row execute function app.set_updated_at();

-- ---------- reference checks ----------
create table if not exists candidate_references (
  id           uuid primary key default gen_random_uuid(),
  tenant_id    uuid not null references tenants (id) on delete cascade,
  candidate_id uuid not null references candidates (id) on delete cascade,
  referee_name text not null default '',
  referee_role text not null default '',
  status       text not null default 'pending'
               check (status in ('pending','completed','declined')),
  outcome      text not null default '',
  note         text not null default '',
  checked_by   uuid references users (id) on delete set null,
  checked_at   timestamptz,
  created_at   timestamptz not null default now(),
  updated_at   timestamptz not null default now()
);
create index if not exists candidate_references_idx on candidate_references (tenant_id, candidate_id);
drop trigger if exists candidate_references_updated_at on candidate_references;
create trigger candidate_references_updated_at before update on candidate_references
  for each row execute function app.set_updated_at();

-- ---------- performance: criteria and form kinds ----------
-- A review form stays data. kind says whose words it holds: self,
-- manager, peer or final. performance_improvement is a separate flag,
-- never a rating.
alter table performance_cycles add column if not exists kind text not null default 'annual'
  check (kind in ('annual','probation','project','performance_improvement'));
alter table performance_cycles add column if not exists self_review_due date;
alter table performance_cycles add column if not exists manager_review_due date;

create table if not exists performance_criteria (
  id         uuid primary key default gen_random_uuid(),
  tenant_id  uuid not null references tenants (id) on delete cascade,
  cycle_id   uuid references performance_cycles (id) on delete cascade,
  code       text not null,
  name       text not null,
  guidance   text not null default '',
  weight     int not null default 1 check (weight > 0),
  sort_order int not null default 0,
  created_at timestamptz not null default now(),
  unique (tenant_id, code)
);
create index if not exists performance_criteria_idx on performance_criteria (tenant_id, cycle_id, sort_order);
alter table performance_criteria enable row level security;
alter table performance_criteria force row level security;
drop policy if exists performance_criteria_tenant on performance_criteria;
create policy performance_criteria_tenant on performance_criteria
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

-- Review lifecycle: draft (self) -> submitted -> manager_draft ->
-- calibrated -> acknowledged -> closed. Existing rows keep working:
-- 'draft', 'submitted' and 'calibrated' stay allowed.
alter table performance_reviews drop constraint if exists performance_reviews_status_check;
alter table performance_reviews add constraint performance_reviews_status_check
  check (status in ('draft','submitted','manager_draft','calibrated','acknowledged','closed'));
alter table performance_reviews add column if not exists reviewer_kind text not null default 'manager'
  check (reviewer_kind in ('self','manager','peer','final'));
alter table performance_reviews add column if not exists self_summary text not null default '';
alter table performance_reviews add column if not exists manager_summary text not null default '';
alter table performance_reviews add column if not exists strengths text not null default '';
alter table performance_reviews add column if not exists improvements text not null default '';
alter table performance_reviews add column if not exists pip boolean not null default false;
alter table performance_reviews add column if not exists pip_summary text not null default '';
alter table performance_reviews add column if not exists acknowledge_note text not null default '';
alter table performance_reviews add column if not exists acknowledged_at timestamptz;
alter table performance_reviews add column if not exists calibrated_by uuid references users (id) on delete set null;
alter table performance_reviews add column if not exists closed_at timestamptz;
alter table performance_reviews add column if not exists updated_at timestamptz not null default now();
drop trigger if exists performance_reviews_updated_at on performance_reviews;
create trigger performance_reviews_updated_at before update on performance_reviews
  for each row execute function app.set_updated_at();

-- One employee, one cycle, one form kind, one reviewer. Self is the
-- employee. Peers and managers stay separate rows, never guessed.
-- The old unique constraint (tenant, cycle, employee) must go first,
-- or a self form and a manager form could never both exist.
alter table performance_reviews drop constraint if exists performance_reviews_tenant_id_cycle_id_employee_id_key;
drop index if exists performance_reviews_tenant_cycle_employee_key;
create unique index if not exists performance_reviews_form_key
  on performance_reviews (tenant_id, cycle_id, employee_id, reviewer_kind, coalesce(reviewer_id, '00000000-0000-0000-0000-000000000000'::uuid));

create table if not exists performance_scores (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid not null references tenants (id) on delete cascade,
  review_id   uuid not null references performance_reviews (id) on delete cascade,
  criterion_id uuid references performance_criteria (id) on delete set null,
  label       text not null default '',
  rating      int not null check (rating between 1 and 5),
  note        text not null default '',
  created_at  timestamptz not null default now()
);
create unique index if not exists performance_scores_key
  on performance_scores (tenant_id, review_id, coalesce(criterion_id, '00000000-0000-0000-0000-000000000000'::uuid), label);
create index if not exists performance_scores_idx on performance_scores (tenant_id, review_id);
alter table performance_scores enable row level security;
alter table performance_scores force row level security;
drop policy if exists performance_scores_tenant on performance_scores;
create policy performance_scores_tenant on performance_scores
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

-- ---------- skills, qualifications, certifications ----------
create table if not exists employee_skills (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  employee_id   uuid not null references employees (id) on delete cascade,
  kind          text not null default 'skill'
                check (kind in ('skill','qualification','certification','licence')),
  name          text not null,
  level         text not null default '' check (level in ('','beginner','working','advanced','expert','licensed')),
  issuer        text not null default '',
  reference     text not null default '',
  issued_on     date,
  expires_on    date,
  verified      boolean not null default false,
  verified_by   uuid references users (id) on delete set null,
  verified_at   timestamptz,
  document_id   uuid references employee_documents (id) on delete set null,
  note          text not null default '',
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now(),
  check (expires_on is null or issued_on is null or expires_on >= issued_on),
  unique (tenant_id, employee_id, kind, name)
);
create index if not exists employee_skills_idx on employee_skills (tenant_id, employee_id, kind, expires_on);
drop trigger if exists employee_skills_updated_at on employee_skills;
create trigger employee_skills_updated_at before update on employee_skills
  for each row execute function app.set_updated_at();

-- ---------- training rules ----------
-- Required by role, department or employment. A rule never invents a
-- deadline: due_after_days is set by the employer, and enrolment is
-- created only when a manager applies the rule or on hire if asked.
alter table courses add column if not exists description text not null default '';
alter table courses add column if not exists active boolean not null default true;
alter table courses add column if not exists years_valid int not null default 0 check (years_valid >= 0);
alter table courses add column if not exists updated_at timestamptz not null default now();
drop trigger if exists courses_updated_at on courses;
create trigger courses_updated_at before update on courses
  for each row execute function app.set_updated_at();

create table if not exists course_requirements (
  id             uuid primary key default gen_random_uuid(),
  tenant_id      uuid not null references tenants (id) on delete cascade,
  course_id      uuid not null references courses (id) on delete cascade,
  applies_to     text not null default 'all'
                 check (applies_to in ('all','department','job_title','classification','worker_type')),
  match_value    text not null default '',
  due_after_days int not null default 30 check (due_after_days >= 0),
  repeat_yearly  boolean not null default false,
  active         boolean not null default true,
  note           text not null default '',
  created_at     timestamptz not null default now(),
  updated_at     timestamptz not null default now(),
  unique (tenant_id, course_id, applies_to, match_value)
);
create index if not exists course_requirements_idx on course_requirements (tenant_id, applies_to, match_value);
drop trigger if exists course_requirements_updated_at on course_requirements;
create trigger course_requirements_updated_at before update on course_requirements
  for each row execute function app.set_updated_at();

alter table course_enrolments add column if not exists due_on date;
alter table course_enrolments add column if not exists required boolean not null default false;
alter table course_enrolments add column if not exists requirement_id uuid references course_requirements (id) on delete set null;
alter table course_enrolments add column if not exists started_at timestamptz;
alter table course_enrolments add column if not exists updated_at timestamptz not null default now();
drop trigger if exists course_enrolments_updated_at on course_enrolments;
create trigger course_enrolments_updated_at before update on course_enrolments
  for each row execute function app.set_updated_at();

-- ---------- row level security for the new tables ----------
-- Existing tables already have policies. Force RLS on the new ones.
alter table interview_scorecards enable row level security;
alter table interview_scorecards force row level security;
drop policy if exists interview_scorecards_tenant on interview_scorecards;
create policy interview_scorecards_tenant on interview_scorecards
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table candidate_offers enable row level security;
alter table candidate_offers force row level security;
drop policy if exists candidate_offers_tenant on candidate_offers;
create policy candidate_offers_tenant on candidate_offers
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table candidate_references enable row level security;
alter table candidate_references force row level security;
drop policy if exists candidate_references_tenant on candidate_references;
create policy candidate_references_tenant on candidate_references
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table employee_skills enable row level security;
alter table employee_skills force row level security;
drop policy if exists employee_skills_tenant on employee_skills;
create policy employee_skills_tenant on employee_skills
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table course_requirements enable row level security;
alter table course_requirements force row level security;
drop policy if exists course_requirements_tenant on course_requirements;
create policy course_requirements_tenant on course_requirements
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
