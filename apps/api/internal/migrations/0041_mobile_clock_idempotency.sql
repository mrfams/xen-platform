-- Mobile clock-in retries are safe: a client reference identifies one
-- intended punch. Retrying the same reference returns the same row
-- instead of creating a second punch. Existing rows keep null.
alter table clock_punches add column if not exists client_ref text;

create unique index if not exists clock_punches_client_ref_uidx
  on clock_punches (tenant_id, employee_id, client_ref)
  where client_ref is not null;
