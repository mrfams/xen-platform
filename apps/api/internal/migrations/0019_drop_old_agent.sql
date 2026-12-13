-- 0019_drop_old_agent: remove the custom-built agent layer.
-- Replaced by the LangChain Deep Agents service. ERP tables are not touched.
-- Order matters: child tables first.

drop table if exists agent_messages cascade;
drop table if exists agent_conversations cascade;
drop table if exists agent_memories cascade;
drop table if exists knowledge_documents cascade;
drop table if exists agent_actions cascade;
drop table if exists approvals cascade;
drop table if exists agent_runs cascade;
drop table if exists policies cascade;
drop table if exists gap_log cascade;
drop table if exists agent_identities cascade;
