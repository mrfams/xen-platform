-- 0088: RLS for tables added after 0076 (feature_flags, notifications).

alter table public.feature_flags enable row level security;
alter table public.feature_flags force row level security;
drop policy if exists feature_flags_tenant on public.feature_flags;
create policy feature_flags_tenant on public.feature_flags
  using (tenant_id = app.current_tenant() or tenant_id is null)
  with check (tenant_id = app.current_tenant() or tenant_id is null);

alter table public.notifications enable row level security;
alter table public.notifications force row level security;
drop policy if exists notifications_tenant on public.notifications;
create policy notifications_tenant on public.notifications
  using (tenant_id = app.current_tenant())
  with check (tenant_id = app.current_tenant());
