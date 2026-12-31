-- 0106_agent_usage: monthly agent token usage per company (agent service
-- writes it; budget cap reads it). One row per company per UTC month.

create table if not exists agent_usage (
  tenant_id  uuid not null references tenants (id) on delete cascade,
  month      date not null,
  tokens_in  bigint not null default 0,
  tokens_out bigint not null default 0,
  updated_at timestamptz not null default now(),
  primary key (tenant_id, month)
);
