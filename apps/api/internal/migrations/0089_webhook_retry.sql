-- 0089: webhook retry scheduling (exponential backoff + replay).
alter table webhook_deliveries
  add column if not exists next_attempt_at timestamptz not null default now();
