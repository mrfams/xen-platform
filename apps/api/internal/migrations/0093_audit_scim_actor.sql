-- 0093: allow SCIM provisioning as an audit actor type.
-- SCIM requests use a tenant token, not a user session. Keeping a separate
-- actor type makes provisioning actions easy to filter in the audit log.

alter table public.audit_log drop constraint if exists audit_log_actor_type_check;
alter table public.audit_log
  add constraint audit_log_actor_type_check
  check (actor_type in ('user', 'agent', 'system', 'scim'));
