-- Per-person tax profile: one worker in a company can be exempt from a
-- tax that other workers pay (e.g. Social Security exempt staff, a
-- Medicare-only earner, a diplomat). Flags only; rates stay in rules.
-- Missing row = no exemptions. Employer FICA follows employee exemption
-- in payroll calcLine (see payroll.go).
create table employee_tax_profiles (
  tenant_id    uuid not null,
  employee_id  uuid not null,
  fed_exempt   boolean not null default false,
  fica_exempt  boolean not null default false,
  state_exempt boolean not null default false,
  futa_exempt  boolean not null default false,
  created_at   timestamptz not null default now(),
  updated_at   timestamptz not null default now(),
  primary key (tenant_id, employee_id)
);

alter table employee_tax_profiles enable row level security;
alter table employee_tax_profiles force row level security;
create policy employee_tax_profiles_tenant on employee_tax_profiles
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

create trigger employee_tax_profiles_updated_at before update on employee_tax_profiles
  for each row execute function app.set_updated_at();
