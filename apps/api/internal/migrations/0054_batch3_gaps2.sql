alter table leave_requests add column if not exists cancelled_at timestamptz;
alter table leave_requests add column if not exists cancelled_by uuid;
alter table leave_requests add column if not exists cancel_reason text not null default '';
alter table leave_requests add column if not exists updated_by uuid;
alter table leave_requests add column if not exists change_reason text not null default '';
alter table leave_requests add column if not exists previous_id uuid references leave_requests (id) on delete set null;
alter table leave_requests add column if not exists superseded_by uuid references leave_requests (id) on delete set null;
alter table leave_requests add column if not exists document_required boolean not null default false;
alter table leave_requests add column if not exists document_id uuid;
alter table leave_requests add column if not exists evidence text not null default '';
alter table leave_requests add column if not exists verified boolean not null default false;
alter table leave_requests add column if not exists return_to_work boolean not null default false;
alter table leave_requests add column if not exists rtw_date date;
alter table leave_requests add column if not exists fit_for_work boolean;

create table if not exists leave_documents (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  leave_request_id uuid not null references leave_requests (id) on delete cascade,
  document_id uuid,
  note text not null default '',
  verified boolean not null default false,
  created_at timestamptz not null default now()
);
