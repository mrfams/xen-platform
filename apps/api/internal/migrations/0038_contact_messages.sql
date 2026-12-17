-- Public contact form messages. No tenant: this is before sign-in.
create table if not exists contact_messages (
  id            uuid primary key default gen_random_uuid(),
  name          text not null,
  email         text not null,
  organisation  text not null default '',
  topic         text not null default 'general',
  message       text not null,
  created_at    timestamptz not null default now()
);

create index if not exists contact_messages_created_idx on contact_messages (created_at desc);
