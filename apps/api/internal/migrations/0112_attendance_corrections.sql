-- Attendance corrections: a person asks to fix a day's hours or kind, and a
-- manager approves or rejects it. Approval writes the corrected time entry,
-- which payroll then reads like any approved time.

create table if not exists attendance_corrections (
    id uuid primary key default gen_random_uuid(),
    tenant_id uuid not null references tenants (id) on delete cascade,
    employee_id uuid not null references employees (id) on delete cascade,
    work_date date not null,
    kind text not null default 'regular',
    hours numeric(8,2) not null check (hours > 0),
    reason text not null default '',
    status text not null default 'pending' check (status in ('pending', 'approved', 'rejected')),
    requested_by uuid references users (id) on delete set null,
    decided_by uuid references users (id) on delete set null,
    decided_at timestamptz,
    created_at timestamptz not null default now()
);

alter table attendance_corrections enable row level security;
alter table attendance_corrections force row level security;
drop policy if exists attendance_corrections_tenant on attendance_corrections;
create policy attendance_corrections_tenant on attendance_corrections
    using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
