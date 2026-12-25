-- 0043_batch1_fixes: additional Batch 1 capabilities and schema fixes.

-- Employment records carry a branch/location value.
alter table employments add column if not exists location text not null default '';

-- Support percentage allocation queries by allocation_pct as well.
alter table employee_assignments add column if not exists allocation_pct numeric(6,2) not null default 100;

-- Allow an allowance to be proposed as a dated HR change.
alter table hr_change_requests drop constraint if exists hr_change_requests_kind_check;
alter table hr_change_requests add constraint hr_change_requests_kind_check
  check (kind in ('department','manager','position','grade','level','job_title',
                  'classification','arrangement','location','cost_center','entity','fte','pay_group','allowance'));

-- Separate volunteer record type and volunteer expense workflow.
create table if not exists volunteers (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  employee_id   uuid references employees (id) on delete cascade,
  full_name     text not null default '',
  status        text not null default 'active',
  contact_email text not null default '',
  created_at    timestamptz not null default now()
);
create table if not exists volunteer_expenses (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  volunteer_id  uuid references volunteers (id) on delete set null,
  employee_id   uuid references employees (id) on delete set null,
  amount_cents  bigint not null default 0,
  description   text not null default '',
  status        text not null default 'pending',
  incurred_on   date not null default current_date,
  created_at    timestamptz not null default now()
);

-- Cross-employer link table for the same person in multiple organisations.
create table if not exists employment_links (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  employee_id   uuid not null references employees (id) on delete cascade,
  person_key    text not null default '',
  email         text not null default '',
  created_at    timestamptz not null default now()
);
create index if not exists employment_links_email_idx on employment_links (email);

-- Mirror allocation_percent into allocation_pct for existing rows.
update employee_assignments set allocation_pct = allocation_percent where allocation_pct is null;