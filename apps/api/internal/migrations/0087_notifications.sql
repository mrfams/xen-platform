-- 0087: in-app notifications center.
create table if not exists notifications (
  id uuid primary key default gen_random_uuid(),
  tenant_id uuid not null references tenants (id) on delete cascade,
  user_id uuid references users (id) on delete cascade,
  kind text not null default 'info',
  title text not null,
  body text not null default '',
  link text not null default '',
  read_at timestamptz,
  created_at timestamptz not null default now()
);
create index if not exists idx_notifications_tenant_user on notifications (tenant_id, user_id, created_at desc);
create index if not exists idx_notifications_unread on notifications (tenant_id, user_id) where read_at is null;
