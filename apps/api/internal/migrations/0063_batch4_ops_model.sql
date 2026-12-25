alter table shift_templates add column if not exists start_time time;
alter table shift_templates add column if not exists end_time time;
alter table shift_templates add column if not exists required_headcount int not null default 1;
alter table shift_templates add column if not exists rotation_sequence text not null default '';
alter table shifts add column if not exists end_date date;
alter table shifts add column if not exists ends_next_day boolean not null default false;
alter table shifts add column if not exists handover_minutes int not null default 0;
alter table shifts add column if not exists holiday boolean not null default false;
alter table shifts add column if not exists is_holiday boolean not null default false;
alter table shifts add column if not exists conflict_status text not null default '';
alter table shifts add column if not exists published_version int not null default 1;
alter table shifts add column if not exists deleted_at timestamptz;
alter table shifts add column if not exists archived_at timestamptz;
alter table time_entries add column if not exists holiday_segment text not null default '';
alter table time_entries add column if not exists original_entry_id uuid;
alter table time_entries add column if not exists handover_minutes int not null default 0;
alter table clock_punches add column if not exists client_uuid text not null default '';
alter table clock_punches add column if not exists timezone text not null default '';
alter table clock_punches add column if not exists local_time text not null default '';
alter table clock_punches add column if not exists approved_location boolean not null default false;
alter table clock_punches add column if not exists location_discrepancy boolean not null default false;
alter table employees add column if not exists display_timezone text not null default '';
alter table employees add column if not exists remote_arrangement text not null default '';
alter table employees add column if not exists work_location text not null default '';
alter table employees add column if not exists current_country text not null default '';
alter table employees add column if not exists availability_status text not null default '';
alter table employees add column if not exists shift_group_id uuid;
alter table tenants add column if not exists display_timezone text not null default 'UTC';
alter table tenants add column if not exists tzdb_version text not null default '';
alter table hr_time_rules add column if not exists effective_from date;
alter table hr_time_rules add column if not exists effective_to date;
alter table hr_time_rules add column if not exists version int not null default 1;
alter table hr_time_rules add column if not exists max_overtime_minutes int not null default 0;
alter table hr_time_rules add column if not exists midnight_split boolean not null default false;
alter table hr_time_rules add column if not exists core_start time;
alter table hr_time_rules add column if not exists core_end time;
alter table public_holidays add column if not exists holiday_type text not null default 'statutory';
alter table public_holidays add column if not exists department_id uuid;
alter table public_holidays add column if not exists employee_id uuid;
alter table public_holidays add column if not exists calendar_id uuid;
alter table public_holidays add column if not exists substitute_date date;
alter table public_holidays add column if not exists substitute_for date;
create table if not exists shift_groups (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  name text not null default '',
  pattern text not null default '',
  created_at timestamptz not null default now()
);
create table if not exists shift_group_assignments (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  group_id uuid references shift_groups (id) on delete cascade,
  effective_from date,
  effective_to date,
  created_at timestamptz not null default now()
);
create table if not exists rotation_patterns (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  name text not null default '',
  sequence jsonb not null default '[]'::jsonb,
  created_at timestamptz not null default now()
);
create table if not exists rotation_rules (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  rule text not null default '',
  created_at timestamptz not null default now()
);
create table if not exists coverage_requirements (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  department_id uuid,
  location_id uuid,
  work_date date,
  shift_kind text not null default '',
  required_headcount int not null default 1,
  created_at timestamptz not null default now()
);
create table if not exists vacant_shifts (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  shift_id uuid,
  reason text not null default '',
  status text not null default 'open',
  created_at timestamptz not null default now()
);
create table if not exists rest_rules (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  minimum_rest_minutes int not null default 0,
  created_at timestamptz not null default now()
);
create table if not exists leave_shift_conflicts (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  leave_request_id uuid,
  shift_id uuid,
  status text not null default 'open',
  created_at timestamptz not null default now()
);
create table if not exists availability_records (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  available_from date,
  available_to date,
  status text not null default 'available',
  created_at timestamptz not null default now()
);
create table if not exists shift_handovers (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  shift_id uuid,
  from_employee_id uuid,
  to_employee_id uuid,
  minutes int not null default 0,
  created_at timestamptz not null default now()
);
create table if not exists time_exceptions (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  work_date date,
  kind text not null default '',
  status text not null default 'open',
  detail jsonb not null default '{}'::jsonb,
  created_at timestamptz not null default now()
);
create table if not exists attendance_exceptions (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  work_date date,
  kind text not null default '',
  status text not null default 'open',
  detail jsonb not null default '{}'::jsonb,
  created_at timestamptz not null default now()
);
create table if not exists offline_punch_queue (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  client_uuid text not null default '',
  payload jsonb not null default '{}'::jsonb,
  status text not null default 'pending',
  created_at timestamptz not null default now()
);
create table if not exists on_call_assignments (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  starts_at timestamptz,
  ends_at timestamptz,
  status text not null default 'planned',
  created_at timestamptz not null default now()
);
create table if not exists on_call_callouts (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  assignment_id uuid references on_call_assignments (id) on delete cascade,
  employee_id uuid,
  starts_at timestamptz,
  ends_at timestamptz,
  created_at timestamptz not null default now()
);
create table if not exists on_call_escalations (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  assignment_id uuid,
  status text not null default 'open',
  created_at timestamptz not null default now()
);
create table if not exists on_call_transfers (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  assignment_id uuid,
  to_employee_id uuid,
  created_at timestamptz not null default now()
);
create table if not exists emergency_assignments (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  approved_by uuid,
  category text not null default '',
  created_at timestamptz not null default now()
);
create table if not exists remote_work_arrangements (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  effective_from date,
  effective_to date,
  approved_by uuid,
  created_at timestamptz not null default now()
);
create table if not exists travel_time_records (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  travel_date date,
  minutes int not null default 0,
  detail jsonb not null default '{}'::jsonb,
  created_at timestamptz not null default now()
);
create table if not exists approved_locations (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  name text not null default '',
  latitude numeric(10,6),
  longitude numeric(10,6),
  radius_meters int not null default 0,
  created_at timestamptz not null default now()
);
create table if not exists shift_qualifications (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  shift_id uuid,
  skill_name text not null default '',
  created_at timestamptz not null default now()
);
create table if not exists shift_exchange_requests (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  shift_id uuid,
  from_employee_id uuid,
  to_employee_id uuid,
  status text not null default 'pending',
  rest_checked boolean not null default false,
  qualification_checked boolean not null default false,
  coverage_checked boolean not null default false,
  created_at timestamptz not null default now()
);
create table if not exists schedule_notifications (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  shift_id uuid,
  message text not null default '',
  created_at timestamptz not null default now()
);
create table if not exists holiday_work_segments (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  work_date date,
  minutes int not null default 0,
  kind text not null default '',
  created_at timestamptz not null default now()
);
create table if not exists overtime_limits (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  max_minutes int not null default 0,
  created_at timestamptz not null default now()
);
create table if not exists overtime_excess_reviews (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  minutes int not null default 0,
  status text not null default 'open',
  created_at timestamptz not null default now()
);
create table if not exists toil_ledger (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  minutes int not null default 0,
  expires_on date,
  created_at timestamptz not null default now()
);
create table if not exists toil_balances (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  minutes int not null default 0,
  expires_on date,
  created_at timestamptz not null default now()
);
create table if not exists combined_employments (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  other_employee_id uuid,
  combined_hours int not null default 0,
  created_at timestamptz not null default now()
);
create table if not exists time_export_jobs (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  period_start date,
  period_end date,
  status text not null default 'pending',
  detail jsonb not null default '{}'::jsonb,
  created_at timestamptz not null default now()
);
create table if not exists payroll_time_references (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  pay_run_id uuid,
  pay_line_id uuid,
  time_entry_id uuid,
  clock_punch_id uuid,
  created_at timestamptz not null default now()
);
create table if not exists roster_drafts (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  status text not null default 'draft',
  created_at timestamptz not null default now()
);
create table if not exists roster_optimizations (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  status text not null default 'draft',
  explanation text not null default '',
  created_at timestamptz not null default now()
);
create table if not exists schedule_change_requests (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  status text not null default 'pending',
  created_at timestamptz not null default now()
);
create table if not exists agent_anomalies (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  kind text not null default '',
  status text not null default 'open',
  created_at timestamptz not null default now()
);
alter table journal_lines add column if not exists time_entry_id uuid;
alter table journal_lines add column if not exists clock_punch_id uuid;
