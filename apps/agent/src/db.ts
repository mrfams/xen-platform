import pg from "pg";
import { config } from "./config.js";

let pool: pg.Pool | null = null;

export function getPool(): pg.Pool {
  if (!pool) {
    if (!config.databaseUrl)
      throw new Error(
        "DATABASE_URL is not set. The agent service needs it to store chats and files.",
      );
    pool = new pg.Pool({ connectionString: config.databaseUrl, max: 10 });
    pool.on("error", (e) => console.error("[agent] pool error", e.message));
  }
  return pool;
}

export async function query<T = any>(sql: string, params: unknown[] = []): Promise<T[]> {
  const res = await getPool().query(sql, params as any[]);
  return res.rows as T[];
}

export async function queryOne<T = any>(sql: string, params: unknown[] = []): Promise<T | null> {
  const rows = await query<T>(sql, params);
  return rows[0] ?? null;
}

export type ChatRow = {
  id: string;
  tenant_id: string;
  user_id: string;
  title: string;
  mode: string;
  plan: boolean;
  model: string;
  created_at: string;
  updated_at: string;
};
export type MessageRow = {
  id: string;
  chat_id: string;
  tenant_id: string;
  user_id: string;
  role: string;
  body: string;
  tool_calls: unknown;
  created_at: string;
};
export type FileRow = {
  id: string;
  tenant_id: string;
  user_id: string;
  chat_id: string | null;
  name: string;
  mime: string;
  size: number;
  storage_key: string;
  storage: string;
  created_at: string;
};
export type MemoryRow = {
  id: string;
  tenant_id: string;
  user_id: string;
  body: string;
  created_at: string;
  updated_at: string;
};
export type KnowledgeRow = {
  id: string;
  tenant_id: string;
  user_id: string;
  title: string;
  body: string;
  created_at: string;
  updated_at: string;
};

export async function listChats(tenantId: string, userId: string): Promise<ChatRow[]> {
  return query<ChatRow>(
    `select id, tenant_id, user_id, title, mode, plan, model, created_at, updated_at
     from agent_chats where tenant_id = $1 and user_id = $2 order by updated_at desc limit 100`,
    [tenantId, userId],
  );
}

export async function getChat(
  tenantId: string,
  userId: string,
  id: string,
): Promise<ChatRow | null> {
  return queryOne<ChatRow>(
    `select id, tenant_id, user_id, title, mode, plan, model, created_at, updated_at
     from agent_chats where id = $1 and tenant_id = $2 and user_id = $3`,
    [id, tenantId, userId],
  );
}

export async function createChat(
  tenantId: string,
  userId: string,
  title: string,
  mode: string,
  plan: boolean,
  model: string,
): Promise<ChatRow> {
  const row = await queryOne<ChatRow>(
    `insert into agent_chats (tenant_id, user_id, title, mode, plan, model) values ($1,$2,$3,$4,$5,$6)
     returning id, tenant_id, user_id, title, mode, plan, model, created_at, updated_at`,
    [tenantId, userId, title, mode, plan, model],
  );
  if (!row) throw new Error("create chat failed");
  return row;
}

export async function updateChat(
  tenantId: string,
  userId: string,
  id: string,
  patch: { title?: string; mode?: string; plan?: boolean; model?: string },
): Promise<ChatRow | null> {
  const sets: string[] = [];
  const vals: unknown[] = [id, tenantId, userId];
  let i = 3;
  if (patch.title !== undefined) {
    i++;
    sets.push(`title = $${i}`);
    vals.push(patch.title);
  }
  if (patch.mode !== undefined) {
    i++;
    sets.push(`mode = $${i}`);
    vals.push(patch.mode);
  }
  if (patch.plan !== undefined) {
    i++;
    sets.push(`plan = $${i}`);
    vals.push(patch.plan);
  }
  if (patch.model !== undefined) {
    i++;
    sets.push(`model = $${i}`);
    vals.push(patch.model);
  }
  if (!sets.length) return getChat(tenantId, userId, id);
  return queryOne<ChatRow>(
    `update agent_chats set ${sets.join(", ")} where id = $1 and tenant_id = $2 and user_id = $3
     returning id, tenant_id, user_id, title, mode, plan, model, created_at, updated_at`,
    vals,
  );
}

export async function deleteChat(tenantId: string, userId: string, id: string): Promise<boolean> {
  const rows = await query(
    `delete from agent_chats where id = $1 and tenant_id = $2 and user_id = $3 returning id`,
    [id, tenantId, userId],
  );
  return rows.length > 0;
}

export async function listMessages(
  chatId: string,
  tenantId: string,
  userId: string,
): Promise<MessageRow[]> {
  return query<MessageRow>(
    `select id, chat_id, tenant_id, user_id, role, body, tool_calls, created_at
     from agent_chat_messages where chat_id = $1 and tenant_id = $2 and user_id = $3 order by created_at asc, id asc`,
    [chatId, tenantId, userId],
  );
}

export async function insertMessage(
  chatId: string,
  tenantId: string,
  userId: string,
  role: string,
  body: string,
  toolCalls: unknown = [],
): Promise<MessageRow> {
  const row = await queryOne<MessageRow>(
    `insert into agent_chat_messages (chat_id, tenant_id, user_id, role, body, tool_calls) values ($1,$2,$3,$4,$5,$6::jsonb)
     returning id, chat_id, tenant_id, user_id, role, body, tool_calls, created_at`,
    [chatId, tenantId, userId, role, body, JSON.stringify(toolCalls ?? [])],
  );
  if (!row) throw new Error("insert message failed");
  // keep chat ordering fresh
  await query(
    `update agent_chats set updated_at = now() where id = $1 and tenant_id = $2 and user_id = $3`,
    [chatId, tenantId, userId],
  ).catch(() => {});
  return row;
}

export async function insertFile(
  tenantId: string,
  userId: string,
  chatId: string | null,
  name: string,
  mime: string,
  size: number,
  storageKey: string,
  storage: string,
): Promise<FileRow> {
  const row = await queryOne<FileRow>(
    `insert into agent_files (tenant_id, user_id, chat_id, name, mime, size, storage_key, storage) values ($1,$2,$3,$4,$5,$6,$7,$8)
     returning id, tenant_id, user_id, chat_id, name, mime, size, storage_key, storage, created_at`,
    [tenantId, userId, chatId, name, mime, size, storageKey, storage],
  );
  if (!row) throw new Error("insert file failed");
  return row;
}

export async function listFiles(
  tenantId: string,
  userId: string,
  chatId?: string,
): Promise<FileRow[]> {
  if (chatId)
    return query<FileRow>(
      `select id, tenant_id, user_id, chat_id, name, mime, size, storage_key, storage, created_at from agent_files where tenant_id = $1 and user_id = $2 and chat_id = $3 order by created_at asc`,
      [tenantId, userId, chatId],
    );
  return query<FileRow>(
    `select id, tenant_id, user_id, chat_id, name, mime, size, storage_key, storage, created_at from agent_files where tenant_id = $1 and user_id = $2 order by created_at desc limit 100`,
    [tenantId, userId],
  );
}

export async function getFile(
  tenantId: string,
  userId: string,
  id: string,
): Promise<FileRow | null> {
  return queryOne<FileRow>(
    `select id, tenant_id, user_id, chat_id, name, mime, size, storage_key, storage, created_at from agent_files where id = $1 and tenant_id = $2 and user_id = $3`,
    [id, tenantId, userId],
  );
}

// filesOlderThan returns file rows created before the cutoff (upload
// retention sweep).
export async function filesOlderThan(cutoff: Date, limit = 500): Promise<FileRow[]> {
  return query<FileRow>(
    `select id, tenant_id, user_id, chat_id, name, mime, size, storage_key, storage, created_at
     from agent_files where created_at < $1 order by created_at asc limit $2`,
    [cutoff.toISOString(), limit],
  );
}

export async function deleteFileRow(id: string): Promise<void> {
  await query(`delete from agent_files where id = $1`, [id]);
}

export async function listMemories(tenantId: string, userId: string): Promise<MemoryRow[]> {
  return query<MemoryRow>(
    `select id, tenant_id, user_id, body, created_at, updated_at from agent_memory where tenant_id = $1 and user_id = $2 order by updated_at desc limit 200`,
    [tenantId, userId],
  );
}

export async function createMemory(
  tenantId: string,
  userId: string,
  body: string,
): Promise<MemoryRow> {
  const row = await queryOne<MemoryRow>(
    `insert into agent_memory (tenant_id, user_id, body) values ($1,$2,$3) returning id, tenant_id, user_id, body, created_at, updated_at`,
    [tenantId, userId, body],
  );
  if (!row) throw new Error("insert memory failed");
  return row;
}

export async function deleteMemory(tenantId: string, userId: string, id: string): Promise<boolean> {
  const rows = await query(
    `delete from agent_memory where id = $1 and tenant_id = $2 and user_id = $3 returning id`,
    [id, tenantId, userId],
  );
  return rows.length > 0;
}

export async function listKnowledge(tenantId: string, userId: string): Promise<KnowledgeRow[]> {
  return query<KnowledgeRow>(
    `select id, tenant_id, user_id, title, body, created_at, updated_at from agent_knowledge where tenant_id = $1 and user_id = $2 order by updated_at desc limit 200`,
    [tenantId, userId],
  );
}

export async function createKnowledge(
  tenantId: string,
  userId: string,
  title: string,
  body: string,
): Promise<KnowledgeRow> {
  const row = await queryOne<KnowledgeRow>(
    `insert into agent_knowledge (tenant_id, user_id, title, body) values ($1,$2,$3,$4) returning id, tenant_id, user_id, title, body, created_at, updated_at`,
    [tenantId, userId, title, body],
  );
  if (!row) throw new Error("insert knowledge failed");
  return row;
}

export async function deleteKnowledge(
  tenantId: string,
  userId: string,
  id: string,
): Promise<boolean> {
  const rows = await query(
    `delete from agent_knowledge where id = $1 and tenant_id = $2 and user_id = $3 returning id`,
    [id, tenantId, userId],
  );
  return rows.length > 0;
}

export async function upsertPending(
  chatId: string,
  tenantId: string,
  userId: string,
  payload: unknown,
): Promise<void> {
  await query(
    `insert into agent_pending (chat_id, tenant_id, user_id, payload, status) values ($1,$2,$3,$4::jsonb,'waiting')
     on conflict (chat_id) do update set payload = excluded.payload, status = 'waiting', updated_at = now()`,
    [chatId, tenantId, userId, JSON.stringify(payload ?? {})],
  );
}

export async function getPending(
  chatId: string,
  tenantId: string,
  userId: string,
): Promise<any | null> {
  return queryOne(
    `select id, chat_id, tenant_id, user_id, payload, status, created_at, updated_at from agent_pending where chat_id = $1 and tenant_id = $2 and user_id = $3`,
    [chatId, tenantId, userId],
  );
}

export async function clearPending(
  chatId: string,
  tenantId?: string,
  userId?: string,
): Promise<void> {
  if (tenantId && userId)
    await query(
      `delete from agent_pending where chat_id = $1 and tenant_id = $2 and user_id = $3`,
      [chatId, tenantId, userId],
    ).catch(() => {});
  else await query(`delete from agent_pending where chat_id = $1`, [chatId]).catch(() => {});
}

export type OnboardingRow = {
  tenant_id: string;
  user_id: string;
  data: any;
  created_at: string;
  updated_at: string;
};

export async function getOnboarding(tenantId: string): Promise<OnboardingRow | null> {
  return queryOne<OnboardingRow>(
    `select tenant_id, user_id, data, created_at, updated_at from agent_onboarding where tenant_id = $1`,
    [tenantId],
  );
}

export async function upsertOnboarding(
  tenantId: string,
  userId: string,
  data: unknown,
): Promise<OnboardingRow> {
  const row = await queryOne<OnboardingRow>(
    `insert into agent_onboarding (tenant_id, user_id, data) values ($1,$2,$3::jsonb)
     on conflict (tenant_id) do update set user_id = excluded.user_id, data = excluded.data, updated_at = now()
     returning tenant_id, user_id, data, created_at, updated_at`,
    [tenantId, userId, JSON.stringify(data ?? {})],
  );
  if (!row) throw new Error("save onboarding failed");
  return row;
}

// agentRunsThisMonth returns the user turns already run in this UTC month
// and the company cap. A missing quota row means the default 2000.
export async function agentRunsThisMonth(tenantId: string): Promise<{ used: number; lim: number }> {
  const rows = await query<{ used: number; lim: number }>(
    `select
       (select count(*)::int from agent_chat_messages
         where tenant_id=$1 and role='user'
           and created_at >= date_trunc('month', now() at time zone 'utc')) as used,
       coalesce((select max_agent_runs_month from tenant_quotas where tenant_id=$1), 2000) as lim`,
    [tenantId],
  );
  return rows[0] ?? { used: 0, lim: 2000 };
}

// agentTokensThisMonth returns tokens used this UTC month and the company
// token budget from FLOW_AGENT_MONTHLY_TOKEN_BUDGET (0 = no cap).
export async function agentTokensThisMonth(
  tenantId: string,
): Promise<{ used: number; lim: number }> {
  const lim = Number(process.env.FLOW_AGENT_MONTHLY_TOKEN_BUDGET ?? "0") || 0;
  const rows = await query<{ used: number }>(
    `select coalesce(sum(tokens_in + tokens_out), 0)::bigint as used
     from agent_usage
     where tenant_id=$1 and month = date_trunc('month', now() at time zone 'utc')::date`,
    [tenantId],
  );
  return { used: Number(rows[0]?.used ?? 0), lim };
}

export async function addAgentUsage(
  tenantId: string,
  tokensIn: number,
  tokensOut: number,
): Promise<void> {
  if (tokensIn <= 0 && tokensOut <= 0) return;
  await query(
    `insert into agent_usage (tenant_id, month, tokens_in, tokens_out, updated_at)
     values ($1, date_trunc('month', now() at time zone 'utc')::date, $2, $3, now())
     on conflict (tenant_id, month) do update set
       tokens_in = agent_usage.tokens_in + excluded.tokens_in,
       tokens_out = agent_usage.tokens_out + excluded.tokens_out,
       updated_at = now()`,
    [tenantId, Math.max(0, Math.round(tokensIn)), Math.max(0, Math.round(tokensOut))],
  );
}

export async function touchChatTitleIfDefault(chatId: string, title: string): Promise<void> {
  await query(
    `update agent_chats set title = $2 where id = $1 and (title = 'New conversation' or title = '')`,
    [chatId, title],
  ).catch(() => {});
}
