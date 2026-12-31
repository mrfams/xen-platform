-- 0103_device_tokens: mobile push tokens per user. A token belongs to one
-- tenant and one user; the same phone can register again after reinstall.

create table if not exists device_tokens (
  tenant_id    uuid not null references tenants (id) on delete cascade,
  user_id      uuid not null references users (id) on delete cascade,
  token        text not null,
  platform     text not null default 'android' check (platform in ('android','ios')),
  created_at   timestamptz not null default now(),
  last_seen_at timestamptz not null default now(),
  primary key (tenant_id, token)
);

alter table device_tokens enable row level security;
alter table device_tokens force row level security;
drop policy if exists device_tokens_tenant on device_tokens;
create policy device_tokens_tenant on device_tokens
  using (tenant_id = app.current_tenant())
  with check (tenant_id = app.current_tenant());
