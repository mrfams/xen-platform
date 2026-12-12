-- 0011_agent_memory_knowledge: agent memory, knowledge documents, chat
-- conversations, gap log access. All tenant tables use forced RLS.

create table agent_memories (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid not null references tenants (id) on delete cascade,
  user_id     uuid references users (id) on delete set null,
  agent_id    uuid references agent_identities (id) on delete set null,
  kind        text not null default 'fact'
              check (kind in ('preference','correction','fact')),
  subject     text not null default '',
  body        text not null,
  source      text not null default 'chat',
  created_at  timestamptz not null default now(),
  updated_at  timestamptz not null default now(),
  check (length(body) > 0 and length(body) <= 4000)
);
create trigger agent_memories_updated_at before update on agent_memories
  for each row execute function app.set_updated_at();
create index agent_memories_tenant_idx on agent_memories (tenant_id, created_at desc);
create index agent_memories_user_idx on agent_memories (tenant_id, user_id, kind);

create table knowledge_documents (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid not null references tenants (id) on delete cascade,
  title       text not null,
  source_kind text not null default 'text' check (source_kind in ('text','url')),
  source_url  text,
  body        text not null default '',
  created_by  uuid references users (id) on delete set null,
  created_at  timestamptz not null default now(),
  updated_at  timestamptz not null default now(),
  check (length(body) <= 200000)
);
create trigger knowledge_documents_updated_at before update on knowledge_documents
  for each row execute function app.set_updated_at();
create index knowledge_documents_tenant_idx on knowledge_documents (tenant_id, created_at desc);

create table agent_conversations (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid not null references tenants (id) on delete cascade,
  user_id     uuid not null references users (id) on delete cascade,
  agent_id    uuid references agent_identities (id) on delete set null,
  title       text not null default 'New conversation',
  created_at  timestamptz not null default now(),
  updated_at  timestamptz not null default now()
);
create trigger agent_conversations_updated_at before update on agent_conversations
  for each row execute function app.set_updated_at();
create index agent_conversations_tenant_idx on agent_conversations (tenant_id, user_id, updated_at desc);

create table agent_messages (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references tenants (id) on delete cascade,
  conversation_id uuid not null references agent_conversations (id) on delete cascade,
  role          text not null check (role in ('user','agent','system')),
  body          text not null,
  tool_calls    jsonb not null default '[]'::jsonb,
  created_at    timestamptz not null default now(),
  check (length(body) <= 20000)
);
create index agent_messages_conv_idx on agent_messages (tenant_id, conversation_id, created_at);

alter table agent_runs add column if not exists transcript_ref text;

-- RLS

alter table agent_memories enable row level security;
alter table agent_memories force row level security;
create policy agent_memories_tenant on agent_memories
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table knowledge_documents enable row level security;
alter table knowledge_documents force row level security;
create policy knowledge_documents_tenant on knowledge_documents
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table agent_conversations enable row level security;
alter table agent_conversations force row level security;
create policy agent_conversations_tenant on agent_conversations
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());

alter table agent_messages enable row level security;
alter table agent_messages force row level security;
create policy agent_messages_tenant on agent_messages
  using (tenant_id = app.current_tenant()) with check (tenant_id = app.current_tenant());
