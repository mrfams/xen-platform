create table if not exists case_stages (
    id uuid primary key default gen_random_uuid(),
    tenant_id uuid not null references tenants(id) on delete cascade,
    case_id uuid not null references hr_cases(id) on delete cascade,
    name text not null,
    status text not null default 'pending',
    responsible_user_id uuid,
    created_at timestamptz not null default now()
);
