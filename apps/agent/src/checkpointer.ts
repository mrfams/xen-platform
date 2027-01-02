import { PostgresSaver } from "@langchain/langgraph-checkpoint-postgres";
import { MemorySaver } from "@langchain/langgraph-checkpoint";
import { config } from "./config.js";
import { setSharedCheckpointer } from "./agent.js";

export async function initCheckpointer(): Promise<void> {
  if (!config.databaseUrl) {
    setSharedCheckpointer(new MemorySaver());
    console.warn(
      "[xeem-agent] DATABASE_URL not set; using in-memory checkpointer (state lost on restart)",
    );
    return;
  }
  try {
    const cp = PostgresSaver.fromConnString(config.databaseUrl);
    await cp.setup();
    setSharedCheckpointer(cp);
    console.log("[xeem-agent] Postgres checkpointer ready");
  } catch (e: any) {
    console.warn(
      `[xeem-agent] Postgres checkpointer failed (${String(e?.message ?? e).slice(0, 160)}); using in-memory fallback`,
    );
    setSharedCheckpointer(new MemorySaver());
  }
}
