alter table offboarding_cases add column if not exists cancel_reason text not null default '';
alter table offboarding_cases add column if not exists payroll_review boolean not null default false;
alter table offboarding_cases add column if not exists benefits_review boolean not null default false;
alter table offboarding_cases add column if not exists restricted boolean not null default false;
alter table employees add column if not exists previous_employee_id uuid references employees(id) on delete set null;
alter table employees add column if not exists person_id uuid;
alter table employees add column if not exists rehire_of uuid;
alter table memberships add column if not exists active boolean not null default true;
alter table memberships add column if not exists disabled_at timestamptz;
