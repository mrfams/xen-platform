-- 0020_agent_service: chats, messages, files, memory, knowledge and pending approvals for the TS agent service (apps/agent).
-- The agent service filters every row by tenant_id and user_id in code and connects as the DB owner.

create table agent_chats (
  id         uuid primary key default gen_random_uuid(),
  tenant_id  uuid not null references tenants(id) on delete cascade,
  user_id    uuid not null references users(id) on delete cascade,
  title      text not null default 'New conversation',
  mode       text not null default 'ask',
  plan       boolean not null default false,
  model      text not null default '',
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);
create index agent_chats_tenant_user_updated on agent_chats (tenant_id, user_id, updated_at desc);
create trigger agent_chats_updated_at before update on agent_chats for each row execute function app.set_updated_at();

create table agent_chat_messages (
  id         uuid primary key default gen_random_uuid(),
  chat_id    uuid not null references agent_chats(id) on delete cascade,
  tenant_id  uuid not null,
  user_id    uuid not null,
  role       text not null,
  body       text not null default '',
  tool_calls jsonb not null default '[]'::jsonb,
  created_at timestamptz not null default now()
);
create index agent_chat_messages_chat_created on agent_chat_messages (chat_id, created_at);

create table agent_files (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid not null,
  user_id     uuid not null,
  chat_id     uuid references agent_chats(id) on delete set null,
  name        text not null,
  mime        text not null default '',
  size        bigint not null default 0,
  storage_key text not null,
  storage     text not null default 'local',
  created_at  timestamptz not null default now()
);
create index agent_files_tenant_user on agent_files (tenant_id, user_id, created_at desc);

create table agent_memory (
  id         uuid primary key default gen_random_uuid(),
  tenant_id  uuid not null,
  user_id    uuid not null,
  body       text not null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);
create index agent_memory_tenant_user on agent_memory (tenant_id, user_id, created_at desc);

create table agent_knowledge (
  id         uuid primary key default gen_random_uuid(),
  tenant_id  uuid not null,
  user_id    uuid not null,
  title      text not null default '',
  body       text not null default '',
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);
create index agent_knowledge_tenant_user on agent_knowledge (tenant_id, user_id, created_at desc);

create table agent_pending (
  id         uuid primary key default gen_random_uuid(),
  chat_id    uuid not null unique references agent_chats(id) on delete cascade,
  tenant_id  uuid not null,
  user_id    uuid not null,
  payload    jsonb not null default '{}'::jsonb,
  status     text not null default 'waiting',
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);
create trigger agent_pending_updated_at before update on agent_pending for each row execute function app.set_updated_at();
