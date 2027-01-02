-- 0026: payment batches + confirmations, multiple bank accounts,
-- approval limits for payroll, structure assignment targets,
-- field-encryption keys, and tenant retention settings.
-- RLS pattern as 0025. Money stays integer cents.

-- Work location per person (report dimension + assignment target).
alter table employees add column if not exists location text not null default '';

-- Multiple bank accounts per employee (one row per account). The old
-- unique (tenant_id, employee_id) is dropped; is_default marks the
-- account the payment file uses first.
alter table employee_bank alter column account_holder drop not null;
alter table employee_bank add column if not exists is_default boolean not null default false;
alter table employee_bank add column if not exists account_label text not null default '';
alter table employee_bank add column if not exists active boolean not null default true;
alter table employee_bank drop constraint if exists employee_bank_tenant_id_employee_id_key;
create unique index employee_bank_default_once
  on employee_bank (tenant_id, employee_id) where is_default and active;

-- Payment batches: one stored row per generated file. Total, line
-- count and content hash are saved at generation time so later
-- reconciliation is proof from stored data, not re-arithmetic.
create table payroll_payment_batches (
  tenant_id    uuid not null,
  id           uuid primary key default gen_random_uuid(),
  pay_run_id   uuid not null references pay_runs (id) on delete cascade,
  scheme       text not null check (scheme in ('ach','bacs','sepa','mobile','cash','cheque')),
  line_count   int  not null default 0 check (line_count >= 0),
  total_cents  bigint not null default 0 check (total_cents >= 0),
  failed_cents bigint not null default 0 check (failed_cents >= 0),
  content_hash text not null default '',
  created_at   timestamptz not null default now(),
  updated_at   timestamptz not null default now()
);
create index payroll_payment_batches_idx on payroll_payment_batches (tenant_id, pay_run_id, created_at desc);

alter table payroll_payment_batches enable row level security;
alter table payroll_payment_batches force row level security;
create policy payroll_payment_batches_tenant on payroll_payment_batches
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
create trigger payroll_payment_batches_updated_at before update on payroll_payment_batches
  for each row execute function app.set_updated_at();

-- Payment confirmations: what actually happened at the bank or
-- provider, per employee in a run. Paid in full, part paid, or not
-- paid. The unpaid part stays visible for retry.
create table payroll_payment_confirmations (
  tenant_id    uuid not null,
  id           uuid primary key default gen_random_uuid(),
  pay_run_id   uuid not null references pay_runs (id) on delete cascade,
  employee_id  uuid not null references employees (id) on delete cascade,
  pay_run_line_id uuid references pay_run_lines (id) on delete set null,
  scheme       text not null default '',
  amount_cents bigint not null default 0 check (amount_cents >= 0),
  paid_cents   bigint not null default 0 check (paid_cents >= 0),
  status       text not null check (status in ('paid','partial','failed','pending')),
  reference    text not null default '',
  confirmed_at timestamptz,
  created_at   timestamptz not null default now(),
  updated_at   timestamptz not null default now()
);
create unique index payroll_payment_confirmations_once
  on payroll_payment_confirmations (pay_run_id, employee_id);
create index payroll_payment_confirmations_idx on payroll_payment_confirmations (tenant_id, pay_run_id, status);

alter table payroll_payment_confirmations enable row level security;
alter table payroll_payment_confirmations force row level security;
create policy payroll_payment_confirmations_tenant on payroll_payment_confirmations
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
create trigger payroll_payment_confirmations_updated_at before update on payroll_payment_confirmations
  for each row execute function app.set_updated_at();

-- Approval limits per tenant (section 14): one limit row per tenant.
-- limit_cents = 0 means no money limit. second_approver makes a
-- second person approve runs over the limit. agent_max_cents bounds
-- what the assistant may prepare without a person (prepare only,
-- never approve). Separation of duties is always on in the service.
create table payroll_approval_limits (
  tenant_id    uuid primary key,
  limit_cents  bigint not null default 0 check (limit_cents >= 0),
  second_approver boolean not null default false,
  agent_max_cents bigint not null default 0 check (agent_max_cents >= 0),
  updated_by   uuid,
  created_at   timestamptz not null default now(),
  updated_at   timestamptz not null default now()
);
alter table payroll_approval_limits enable row level security;
alter table payroll_approval_limits force row level security;
create policy payroll_approval_limits_tenant on payroll_approval_limits
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
create trigger payroll_approval_limits_updated_at before update on payroll_approval_limits
  for each row execute function app.set_updated_at();

-- Structure assignments to groups (section 5): one row per target.
-- target_type: employment | department | position | grade | location | category | employee.
-- The service expands these to employments at calculation time.
create table compensation_structure_targets (
  tenant_id    uuid not null,
  id           uuid primary key default gen_random_uuid(),
  structure_code text not null default '',
  target_type  text not null check (target_type in ('employment','department','position','grade','location','category','employee')),
  target_id    text not null default '',
  target_code  text not null default '',
  applied_at   timestamptz not null default now()
);
create index compensation_structure_targets_idx
  on compensation_structure_targets (tenant_id, structure_code, target_type);
create unique index compensation_structure_targets_once
  on compensation_structure_targets (tenant_id, structure_code, target_type, target_id, target_code);

alter table compensation_structure_targets enable row level security;
alter table compensation_structure_targets force row level security;
create policy compensation_structure_targets_tenant on compensation_structure_targets
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

-- Field encryption keys (section 21): key material lives in the
-- environment (XEEM_FIELD_KEY). This table records which key version
-- protects which stored field, per tenant, so rotation and audit are
-- traceable. Key bytes themselves are never stored here.
create table payroll_field_keys (
  tenant_id    uuid not null,
  id           uuid primary key default gen_random_uuid(),
  field_name   text not null,
  key_version  int  not null default 1 check (key_version >= 1),
  created_at   timestamptz not null default now(),
  updated_at   timestamptz not null default now()
);
create unique index payroll_field_keys_once on payroll_field_keys (tenant_id, field_name, key_version);

alter table payroll_field_keys enable row level security;
alter table payroll_field_keys force row level security;
create policy payroll_field_keys_tenant on payroll_field_keys
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
create trigger payroll_field_keys_updated_at before update on payroll_field_keys
  for each row execute function app.set_updated_at();

-- Tenant retention settings (section 21): one row per tenant.
-- Values are policy only. Purge jobs must check this row before any
-- delete; no automatic purge runs from payroll code alone.
create table payroll_retention_policies (
  tenant_id    uuid primary key,
  retention_months int not null default 84 check (retention_months >= 1),
  legal_hold   boolean not null default false,
  note         text not null default '',
  updated_by   uuid,
  created_at   timestamptz not null default now(),
  updated_at   timestamptz not null default now()
);
alter table payroll_retention_policies enable row level security;
alter table payroll_retention_policies force row level security;
create policy payroll_retention_policies_tenant on payroll_retention_policies
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
create trigger payroll_retention_policies_updated_at before update on payroll_retention_policies
  for each row execute function app.set_updated_at();
