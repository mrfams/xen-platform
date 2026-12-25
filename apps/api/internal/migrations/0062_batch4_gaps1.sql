alter table shifts add column if not exists start_time time;
alter table shifts add column if not exists end_time time;
alter table shifts add column if not exists location_id uuid;
alter table shifts add column if not exists place_name text not null default '';
alter table shifts add column if not exists site_id uuid;
alter table shifts add column if not exists version int not null default 1;
alter table shifts add column if not exists published_at timestamptz;
alter table shifts add column if not exists effective_from date;
alter table shifts add column if not exists template_id uuid;
alter table shifts add column if not exists required_headcount int not null default 1;
alter table shifts add column if not exists on_call boolean not null default false;
alter table shifts add column if not exists availability boolean not null default false;
alter table shift_templates add column if not exists weekday_pattern text not null default '';
alter table shift_templates add column if not exists worker_type text not null default '';
alter table shift_templates add column if not exists department_id uuid;
alter table shift_templates add column if not exists classification text not null default '';

create table if not exists work_schedules (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid not null references employees (id) on delete cascade,
  name text not null default '',
  weekday_pattern text not null default '',
  weekly_hours_hundredths int not null default 0,
  core_start time,
  core_end time,
  effective_from date,
  effective_to date,
  version int not null default 1,
  published_at timestamptz,
  created_at timestamptz not null default now()
);
create table if not exists schedule_days (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  schedule_id uuid references work_schedules (id) on delete cascade,
  weekday int not null default 0,
  start_time time,
  end_time time,
  hours int not null default 0,
  created_at timestamptz not null default now()
);
create table if not exists schedule_publications (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  schedule_id uuid references work_schedules (id) on delete cascade,
  version int not null default 1,
  published_by uuid,
  published_at timestamptz not null default now()
);
create table if not exists work_calendars (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  name text not null default '',
  entity_id uuid,
  location text not null default '',
  effective_from date,
  effective_to date,
  created_at timestamptz not null default now()
);
create table if not exists operating_calendars (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  name text not null default '',
  created_at timestamptz not null default now()
);
create table if not exists locations (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  name text not null default '',
  code text not null default '',
  created_at timestamptz not null default now()
);
