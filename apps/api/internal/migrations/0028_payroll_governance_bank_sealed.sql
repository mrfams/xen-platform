-- 0028: second approver on pay runs, sealed bank details,
-- and compensation-structure targets keyed by structure code
-- (structures are keyed by (tenant_id, code) in 0023, so the
-- targets table cannot reference a structures.id).
-- RLS pattern as 0025. Money stays integer cents.

-- Second approver: runs over the approval limit need a second
-- person. Stored at approval time; the service enforces that all
-- three people (preparer, approver, second approver) differ.
alter table pay_runs add column if not exists second_approved_by uuid references users (id) on delete set null;
alter table pay_runs add column if not exists second_approved_at timestamptz;
alter table pay_runs add column if not exists approved_at timestamptz;

-- Sealed bank details: full account/routing numbers encrypted
-- server-side with AES-GCM (XEEM_FIELD_KEY). Last-4 columns stay
-- for display; sealed columns are only read by the payment file
-- builder on the server, never returned to screens.
alter table employee_bank add column if not exists sealed_account text not null default '';
alter table employee_bank add column if not exists sealed_routing text not null default '';

-- Structure targets keyed by structure code (see header).
alter table compensation_structure_targets
  drop column if exists structure_id,
  add column if not exists structure_code text not null default '';
drop index if exists compensation_structure_targets_once;
create unique index compensation_structure_targets_once
  on compensation_structure_targets (tenant_id, structure_code, target_type, target_id, target_code);
