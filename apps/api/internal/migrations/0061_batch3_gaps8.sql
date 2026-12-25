-- Agent capability schema and workflow support.
create table if not exists agent_responses (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  chat_id uuid,
  prompt text not null default '',
  response text not null default '',
  citations jsonb not null default '[]'::jsonb,
  created_at timestamptz not null default now()
);
create table if not exists case_conflicts (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  case_id uuid not null references hr_cases (id) on delete cascade,
  summary text not null default '',
  status text not null default 'open',
  created_at timestamptz not null default now()
);
alter table hr_case_events add column if not exists verified boolean not null default false;
alter table hr_case_events add column if not exists fact_status text not null default '';
alter table hr_case_events add column if not exists conflict boolean not null default false;
alter table hr_case_events add column if not exists ai_summary text not null default '';

-- Separation and final pay.
alter table employees add column if not exists termination_reason text not null default '';
alter table employees add column if not exists separation_reason text not null default '';
alter table employees add column if not exists leave_reason text not null default '';
alter table employments add column if not exists termination_reason text not null default '';
alter table employments add column if not exists separation_reason text not null default '';
alter table contracts add column if not exists termination_reason text not null default '';
alter table contracts add column if not exists separation_reason text not null default '';
alter table contracts add column if not exists leave_reason text not null default '';
create table if not exists final_pay_calculations (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid not null references employees (id) on delete cascade,
  separation_date date,
  leave_encashment_cents bigint not null default 0,
  final_pay_cents bigint not null default 0,
  status text not null default 'calculated',
  created_at timestamptz not null default now()
);
create table if not exists final_pay (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid not null,
  amount_cents bigint not null default 0,
  created_at timestamptz not null default now()
);
create table if not exists leave_encashments (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid not null,
  days_hundredths bigint not null default 0,
  amount_cents bigint not null default 0,
  created_at timestamptz not null default now()
);
create table if not exists termination_payments (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid not null,
  amount_cents bigint not null default 0,
  created_at timestamptz not null default now()
);
alter table pay_runs add column if not exists final_pay boolean not null default false;
alter table pay_runs add column if not exists is_final boolean not null default false;
alter table pay_runs add column if not exists termination_date date;
alter table pay_runs add column if not exists encash_leave boolean not null default false;
alter table employees add column if not exists termination_date date;
alter table employees add column if not exists encash_leave boolean not null default false;

-- Classification and rehire identity.
create table if not exists classification_reviews (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  contract_id uuid,
  status text not null default 'pending',
  reviewer_id uuid,
  note text not null default '',
  created_at timestamptz not null default now()
);
alter table employees add column if not exists classification_review text not null default '';
alter table employees add column if not exists legal_review text not null default '';
alter table employees add column if not exists review_status text not null default '';
alter table employees add column if not exists reviewer_id uuid;
alter table contracts add column if not exists classification_review text not null default '';
alter table contracts add column if not exists legal_review text not null default '';
alter table contracts add column if not exists review_status text not null default '';
alter table contracts add column if not exists reviewer_id uuid;
alter table employees add column if not exists previous_employee_id uuid;
alter table employees add column if not exists person_id uuid;
alter table employees add column if not exists rehire_of uuid;
alter table employments add column if not exists person_id uuid;
create table if not exists balance_reconciliations (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  old_employee_id uuid,
  new_employee_id uuid,
  status text not null default 'pending',
  created_at timestamptz not null default now()
);
create table if not exists rehire_reconciliations (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  old_employee_id uuid,
  new_employee_id uuid,
  status text not null default 'pending',
  created_at timestamptz not null default now()
);
create table if not exists opening_balances (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  amount_hundredths bigint not null default 0,
  created_at timestamptz not null default now()
);

-- Governance, board and ownership.
create table if not exists board_members (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  role_title text not null default '',
  appointed_on date,
  ends_on date,
  status text not null default 'active',
  created_at timestamptz not null default now()
);
create table if not exists board_appointments (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  role_title text not null default '',
  appointed_on date,
  ends_on date,
  created_at timestamptz not null default now()
);
create table if not exists governance_roles (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  code text not null default '',
  name text not null default '',
  created_at timestamptz not null default now()
);
create table if not exists approval_delegations (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  from_user_id uuid,
  to_user_id uuid,
  scope text not null default '',
  created_at timestamptz not null default now()
);
alter table employees add column if not exists board_member boolean not null default false;
alter table employees add column if not exists governance_role text not null default '';
alter table employees add column if not exists director boolean not null default false;
alter table employees add column if not exists is_board boolean not null default false;
alter table employees add column if not exists director_fee bigint not null default 0;
alter table employees add column if not exists board_fee bigint not null default 0;
alter table employees add column if not exists governance_fee bigint not null default 0;
alter table employments add column if not exists board_member boolean not null default false;
alter table employments add column if not exists governance_role text not null default '';
alter table employments add column if not exists director_fee bigint not null default 0;
create table if not exists shareholders (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  ownership_percent numeric(9,4) not null default 0,
  created_at timestamptz not null default now()
);
create table if not exists ownership_interests (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  ownership_percent numeric(9,4) not null default 0,
  created_at timestamptz not null default now()
);
create table if not exists equity_holders (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  ownership_percent numeric(9,4) not null default 0,
  created_at timestamptz not null default now()
);
create table if not exists employee_relationships (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  related_employee_id uuid,
  relation text not null default '',
  created_at timestamptz not null default now()
);
create table if not exists conflict_declarations (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  detail text not null default '',
  status text not null default 'submitted',
  created_at timestamptz not null default now()
);
create table if not exists related_parties (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  name text not null default '',
  relation text not null default '',
  created_at timestamptz not null default now()
);
alter table employees add column if not exists relationship_type text not null default '';
alter table employees add column if not exists conflict_declared boolean not null default false;
alter table employees add column if not exists family_relation text not null default '';

-- Volunteers, expenses and work authorization.
create table if not exists employee_expenses (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid not null references employees (id) on delete cascade,
  amount_cents bigint not null default 0,
  status text not null default 'submitted',
  created_at timestamptz not null default now()
);
create table if not exists reimbursements (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid not null,
  amount_cents bigint not null default 0,
  created_at timestamptz not null default now()
);
create table if not exists hr_expense_claims (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid not null,
  amount_cents bigint not null default 0,
  created_at timestamptz not null default now()
);
alter table employees add column if not exists work_authorized boolean not null default false;
alter table employees add column if not exists authorization_verified boolean not null default false;
alter table employees add column if not exists verification_status text not null default '';
alter table employees add column if not exists verified_by uuid;
alter table employees add column if not exists verified_at timestamptz;
alter table employee_documents add column if not exists sensitive boolean not null default false;
alter table employee_documents add column if not exists restricted boolean not null default false;
alter table employee_documents add column if not exists confidential boolean not null default false;
alter table employee_documents add column if not exists access_role text not null default '';
alter table employees add column if not exists payroll_eligible boolean not null default true;
alter table employees add column if not exists payroll_eligibility text not null default '';
alter table employees add column if not exists benefits_eligible boolean not null default true;

-- Bulk job model.
create table if not exists bulk_transfers (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  status text not null default 'pending',
  detail jsonb not null default '{}'::jsonb,
  created_at timestamptz not null default now()
);
create table if not exists bulk_terminations (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  status text not null default 'pending',
  detail jsonb not null default '{}'::jsonb,
  created_at timestamptz not null default now()
);
create table if not exists separation_requests (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  status text not null default 'pending',
  created_at timestamptz not null default now()
);
create table if not exists bulk_actions (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  kind text not null default '',
  status text not null default 'pending',
  created_at timestamptz not null default now()
);
create table if not exists bulk_jobs (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  kind text not null default '',
  status text not null default 'pending',
  total_rows int not null default 0,
  processed_rows int not null default 0,
  detail jsonb not null default '{}'::jsonb,
  created_at timestamptz not null default now()
);
create table if not exists job_runs (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  status text not null default 'pending',
  created_at timestamptz not null default now()
);
create table if not exists batch_progress (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  job_id uuid,
  processed int not null default 0,
  failed int not null default 0,
  created_at timestamptz not null default now()
);
create table if not exists import_chunks (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  batch_id uuid,
  rows int not null default 0,
  created_at timestamptz not null default now()
);

-- Compensation approvals, contract templates and agent workflows.
create table if not exists salary_change_requests (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  status text not null default 'pending',
  created_at timestamptz not null default now()
);
create table if not exists compensation_changes (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  status text not null default 'pending',
  created_at timestamptz not null default now()
);
create table if not exists term_approvals (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  term_id uuid,
  status text not null default 'pending',
  created_at timestamptz not null default now()
);
alter table contracts add column if not exists version int not null default 1;
alter table contracts add column if not exists approved_by uuid;
alter table contracts add column if not exists approved_at timestamptz;
alter table contracts add column if not exists template_id uuid;
create table if not exists contract_templates (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  name text not null default '',
  body text not null default '',
  created_at timestamptz not null default now()
);
create table if not exists agent_recommendations (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  contract_id uuid,
  kind text not null default '',
  recommendation text not null default '',
  missing_fields jsonb not null default '[]'::jsonb,
  created_at timestamptz not null default now()
);
create table if not exists leave_validation_rules (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  rule_name text not null default '',
  created_at timestamptz not null default now()
);
create table if not exists employee_missing_info_tasks (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid not null,
  missing_fields jsonb not null default '[]'::jsonb,
  status text not null default 'open',
  created_at timestamptz not null default now()
);
create table if not exists approval_actions (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  action text not null default '',
  created_at timestamptz not null default now()
);
create table if not exists bulk_approvals (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  status text not null default 'pending',
  created_at timestamptz not null default now()
);
create table if not exists approval_scopes (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  scope text not null default '',
  created_at timestamptz not null default now()
);
alter table agent_chat_messages add column if not exists instruction text not null default '';
alter table agent_chat_messages add column if not exists superseded boolean not null default false;
alter table agent_chat_messages add column if not exists scope text not null default '';
alter table agent_chat_messages add column if not exists approval_id uuid;
alter table agent_chat_messages add column if not exists run_id uuid;
create table if not exists agent_runs (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  status text not null default 'pending',
  detail jsonb not null default '{}'::jsonb,
  created_at timestamptz not null default now()
);
create table if not exists agent_run_steps (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  run_id uuid references agent_runs (id) on delete cascade,
  step_key text not null default '',
  status text not null default 'pending',
  detail jsonb not null default '{}'::jsonb,
  created_at timestamptz not null default now()
);
create table if not exists agent_workflows (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  status text not null default 'pending',
  created_at timestamptz not null default now()
);
create table if not exists workflow_runs (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  status text not null default 'pending',
  created_at timestamptz not null default now()
);
create table if not exists agent_tasks (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  status text not null default 'pending',
  created_at timestamptz not null default now()
);
create table if not exists agent_pending (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  status text not null default 'pending',
  created_at timestamptz not null default now()
);
alter table hr_policies add column if not exists authority text not null default '';
alter table hr_policies add column if not exists precedence int not null default 0;
alter table hr_policies add column if not exists priority int not null default 0;
alter table hr_policies add column if not exists conflict boolean not null default false;
alter table hr_policy_versions add column if not exists authority text not null default '';
alter table hr_policy_versions add column if not exists precedence int not null default 0;
alter table hr_policy_versions add column if not exists priority int not null default 0;
alter table hr_policy_versions add column if not exists conflict boolean not null default false;
create table if not exists agent_proposals (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  kind text not null default '',
  status text not null default 'pending',
  detail jsonb not null default '{}'::jsonb,
  created_at timestamptz not null default now()
);
create table if not exists agent_context_sessions (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  context jsonb not null default '{}'::jsonb,
  refreshed_at timestamptz not null default now(),
  created_at timestamptz not null default now()
);
create table if not exists agent_context (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  employee_id uuid,
  data jsonb not null default '{}'::jsonb,
  created_at timestamptz not null default now()
);
