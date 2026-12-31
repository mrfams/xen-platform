-- 0101_saml_sso: per-tenant SAML 2.0 settings on the same tenant_sso row.
-- protocol picks the flow; the OIDC columns stay for OIDC tenants and the
-- SAML columns stay empty for them. The IdP certificate is public.

alter table tenant_sso add column if not exists protocol text not null default 'oidc';
alter table tenant_sso add column if not exists saml_idp_entity_id text not null default '';
alter table tenant_sso add column if not exists saml_idp_sso_url text not null default '';
alter table tenant_sso add column if not exists saml_idp_cert_pem text not null default '';

do $$
begin
  if not exists (
    select 1 from pg_constraint where conname = 'tenant_sso_protocol_check'
  ) then
    alter table tenant_sso add constraint tenant_sso_protocol_check check (protocol in ('oidc','saml'));
  end if;
end $$;
