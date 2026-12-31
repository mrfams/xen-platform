-- 0085: tamper-evident audit log (hash chain) on main API.
alter table audit_log add column if not exists prev_hash text not null default '';
alter table audit_log add column if not exists entry_hash text not null default '';

create index if not exists idx_audit_log_tenant_id_id on audit_log (tenant_id, id);
