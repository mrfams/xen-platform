alter table legal_entities add column if not exists region text not null default '';

alter table shifts add column if not exists version int not null default 1;
alter table shifts add column if not exists updated_by uuid;
alter table shifts add column if not exists updated_at timestamptz not null default now();

create table if not exists shift_history (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  shift_id uuid not null,
  employee_id uuid not null,
  work_date date not null,
  kind text not null,
  old_hours numeric(12,2) not null default 0,
  new_hours numeric(12,2) not null default 0,
  old_note text not null default '',
  new_note text not null default '',
  changed_by uuid,
  changed_at timestamptz not null default now()
);
create index if not exists shift_history_shift_idx on shift_history (tenant_id, shift_id);

create table if not exists time_entry_history (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  time_entry_id uuid not null,
  employee_id uuid not null,
  work_date date not null,
  kind text not null,
  old_hours numeric(12,2) not null default 0,
  old_note text not null default '',
  old_status text not null default '',
  old_approved_by uuid,
  new_hours numeric(12,2) not null default 0,
  new_note text not null default '',
  new_status text not null default '',
  changed_by uuid,
  changed_at timestamptz not null default now()
);
create index if not exists time_entry_history_entry_idx on time_entry_history (tenant_id, time_entry_id);

alter table timesheets add column if not exists rule_daily_snapshot int;
alter table timesheets add column if not exists rule_weekly_snapshot int;
