create table if not exists applications (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  candidate_id uuid not null references candidates (id) on delete cascade,
  job_id uuid references jobs (id) on delete set null,
  stage text not null default 'applied',
  created_at timestamptz not null default now()
);

alter table jobs add column if not exists version int not null default 1;
alter table jobs add column if not exists updated_at timestamptz not null default now();
create table if not exists job_versions (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  job_id uuid not null references jobs (id) on delete cascade,
  version int not null,
  old_title text not null default '',
  new_title text not null default '',
  old_department_id uuid,
  new_department_id uuid,
  changed_by uuid,
  changed_at timestamptz not null default now()
);
create or replace function app.log_job_version() returns trigger language plpgsql as $$
begin
  new.version := coalesce(old.version, 0) + 1;
  new.updated_at := now();
  insert into job_versions (tenant_id, job_id, version, old_title, new_title, old_department_id, new_department_id)
  values (new.tenant_id, new.id, new.version, coalesce(old.title,''), coalesce(new.title,''), old.department_id, new.department_id);
  return new;
end $$;
drop trigger if exists jobs_version_trigger on jobs;
create trigger jobs_version_trigger before update on jobs
  for each row execute function app.log_job_version();

alter table onboarding_steps add column if not exists required boolean not null default true;
alter table onboarding_steps add column if not exists critical boolean not null default false;
alter table onboarding_steps add column if not exists blocking boolean not null default false;
alter table onboarding_steps add column if not exists owner_user_id uuid;
alter table onboarding_steps add column if not exists assigned_to uuid;
alter table onboarding_steps add column if not exists approver_id uuid;

create table if not exists employee_locations (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid not null references employees (id) on delete cascade,
  location_id text not null,
  location_name text not null default '',
  primary_location boolean not null default false,
  effective_from date not null default current_date,
  effective_to date,
  created_at timestamptz not null default now()
);
