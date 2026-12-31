-- Dispute hold on invoices (we are owed) and bills (we owe).
-- A held document keeps its money on the books but is left out of dunning,
-- payment runs and payment promises until a person clears it. Cleared keeps
-- the history: reason and who/when are kept for the audit trail.

alter table invoices
  add column if not exists held_at      timestamptz,
  add column if not exists held_by      uuid references users (id) on delete set null,
  add column if not exists hold_reason  text;

alter table bills
  add column if not exists held_at      timestamptz,
  add column if not exists held_by      uuid references users (id) on delete set null,
  add column if not exists hold_reason  text;

-- No index here on purpose: migrations run in one transaction, so a plain
-- CREATE INDEX would lock the table. Holds are rare; the list filters by
-- held_at is not null. When a table is large, add these with CONCURRENTLY as an
-- ops step (see RUNBOOK, "Company pause and restore"):
--   create index concurrently if not exists invoices_held_idx on invoices (tenant_id) where held_at is not null;
--   create index concurrently if not exists bills_held_idx on bills (tenant_id) where held_at is not null;
