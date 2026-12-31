-- 0091: let the auth broker see exactly one SCIM token row by its hash,
-- without a tenant in the session yet. The GUC is set per request tx and a
-- non-matching hash sees no rows.
drop policy if exists scim_tokens_hash_lookup on public.scim_tokens;
create policy scim_tokens_hash_lookup on public.scim_tokens
  for select
  using (token_hash = nullif(current_setting('app.scim_token_hash', true), ''));
