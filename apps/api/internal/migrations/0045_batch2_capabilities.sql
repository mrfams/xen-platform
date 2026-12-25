-- Batch 2 capability fields: pensionable salary basis configuration and
-- rule-change approval tracking.
alter table pension_schemes add column if not exists pensionable_basis text not null default 'gross';
alter table pension_schemes add column if not exists exclude_components text not null default '';

create table if not exists rule_change_requests (
    id uuid primary key default gen_random_uuid(),
    tenant_id uuid not null references tenants(id) on delete cascade,
    pack_key text not null,
    requested_by uuid,
    status text not null default 'approved',
    reviewed_by uuid,
    reviewed_at timestamptz,
    note text not null default '',
    created_at timestamptz not null default now()
);
