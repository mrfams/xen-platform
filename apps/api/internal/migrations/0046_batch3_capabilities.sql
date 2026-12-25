-- Batch 3 capability tables: hiring document requirements, candidate documents,
-- and multi-stage offer approvals.
create table if not exists hiring_document_requirements (
    id uuid primary key default gen_random_uuid(),
    tenant_id uuid not null references tenants(id) on delete cascade,
    doc_type text not null,
    mandatory boolean not null default true,
    created_at timestamptz not null default now()
);

create table if not exists candidate_documents (
    id uuid primary key default gen_random_uuid(),
    tenant_id uuid not null references tenants(id) on delete cascade,
    candidate_id uuid not null references candidates(id) on delete cascade,
    doc_type text not null,
    title text not null default '',
    uploaded_at timestamptz not null default now()
);

create table if not exists offer_approvals (
    id uuid primary key default gen_random_uuid(),
    tenant_id uuid not null references tenants(id) on delete cascade,
    offer_id uuid not null references candidate_offers(id) on delete cascade,
    approver_id uuid,
    created_at timestamptz not null default now(),
    unique (tenant_id, offer_id, approver_id)
);

alter table onboarding_steps add column if not exists owner_role text not null default '';
alter table onboarding_steps add column if not exists kind text not null default '';
