-- 0071_hr_org_positions_capacity: add incumbent capacity to positions.
alter table positions
  add column if not exists capacity int not null default 1 check (capacity > 0);

create index if not exists positions_capacity_idx on positions (tenant_id, capacity);