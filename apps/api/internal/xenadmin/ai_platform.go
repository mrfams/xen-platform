package xenadmin

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

func (s *Server) encryptSecret(plain string) (string, error) {
	block, err := aes.NewCipher(s.secretKey)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	ct := gcm.Seal(nonce, nonce, []byte(plain), nil)
	return base64.StdEncoding.EncodeToString(ct), nil
}

func (s *Server) decryptSecret(enc string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(enc)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(s.secretKey)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if len(raw) < gcm.NonceSize() {
		return "", fmt.Errorf("invalid secret")
	}
	plain, err := gcm.Open(nil, raw[:gcm.NonceSize()], raw[gcm.NonceSize():], nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

func (s *Server) handleAIProviderSecret(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "ai.secrets.manage") {
		return
	}
	id := r.PathValue("id")
	if !isUUID(id) {
		writeErr(w, 400, "invalid provider id")
		return
	}
	var in struct {
		APIKey string `json:"api_key"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, 400, "invalid request")
		return
	}
	in.APIKey = strings.TrimSpace(in.APIKey)
	if len(in.APIKey) < 8 {
		writeErr(w, 400, "api_key is required")
		return
	}
	enc, err := s.encryptSecret(in.APIKey)
	if err != nil {
		writeErr(w, 500, "could not encrypt credential")
		return
	}
	last4 := in.APIKey
	if len(last4) > 4 {
		last4 = last4[len(last4)-4:]
	}
	a := staffFrom(r.Context())
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	defer tx.Rollback(r.Context())
	var name string
	if err := tx.QueryRow(r.Context(), `select name from ai_providers where id=$1 for update`, id).Scan(&name); err != nil {
		writeErr(w, 404, "provider not found")
		return
	}
	if _, err := tx.Exec(r.Context(), `insert into ai_provider_secrets (provider_id, ciphertext, updated_by) values ($1,$2,$3)
		on conflict (provider_id) do update set ciphertext=excluded.ciphertext, updated_by=excluded.updated_by, updated_at=now()`, id, enc, a.Staff.ID); err != nil {
		writeErr(w, 500, "could not save credential")
		return
	}
	if _, err := tx.Exec(r.Context(), `update ai_providers set key_last4=$1, updated_at=now() where id=$2`, last4, id); err != nil {
		writeErr(w, 500, "could not update provider")
		return
	}
	if err := s.logAudit(r.Context(), tx, a, "ai_provider.secret_set", "ai_provider", id, "success", map[string]any{"provider": name, "key_last4": last4}); err != nil {
		writeErr(w, 500, "could not write audit log")
		return
	}
	s.securityEvent(r.Context(), tx, "ai_provider_secret_changed", "high", a.Staff.Email, "Credential changed for AI provider "+name, "ai_provider", id, ipOf(r), r.UserAgent(), a.Staff.ID)
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, 500, "could not save credential")
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "key_last4": last4})
}

func (s *Server) handleAgentDeploy(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "ai.manage") {
		return
	}
	id := r.PathValue("id")
	if !isUUID(id) {
		writeErr(w, 400, "invalid agent id")
		return
	}
	var in struct {
		VersionID string `json:"version_id"`
		Version   int    `json:"version"`
		Note      string `json:"note"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, 400, "invalid request")
		return
	}
	a := staffFrom(r.Context())
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	defer tx.Rollback(r.Context())
	var agentKey string
	var cur int
	if err := tx.QueryRow(r.Context(), `select key, current_version from agents where id=$1 for update`, id).Scan(&agentKey, &cur); err != nil {
		writeErr(w, 404, "agent not found")
		return
	}
	var version int
	if isUUID(in.VersionID) {
		if err := tx.QueryRow(r.Context(), `select version from agent_versions where id=$1 and agent_id=$2`, in.VersionID, id).Scan(&version); err != nil {
			writeErr(w, 404, "agent version not found")
			return
		}
	} else if in.Version > 0 {
		var ok bool
		if err := tx.QueryRow(r.Context(), `select exists(select 1 from agent_versions where agent_id=$1 and version=$2)`, id, in.Version).Scan(&ok); err != nil || !ok {
			writeErr(w, 404, "agent version not found")
			return
		}
		version = in.Version
	} else {
		version = cur
	}
	if _, err := tx.Exec(r.Context(), `update agents set current_version=$1, status='active', updated_at=now() where id=$2`, version, id); err != nil {
		writeErr(w, 500, "could not deploy agent")
		return
	}
	if err := s.logAudit(r.Context(), tx, a, "agent.deploy", "agent", id, "success", map[string]any{"agent_key": agentKey, "from_version": cur, "to_version": version, "note": in.Note}); err != nil {
		writeErr(w, 500, "could not write audit log")
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, 500, "could not deploy agent")
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "current_version": version, "status": "active"})
}

func (s *Server) handleAgentRollback(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "ai.manage") {
		return
	}
	id := r.PathValue("id")
	if !isUUID(id) {
		writeErr(w, 400, "invalid agent id")
		return
	}
	var in struct {
		VersionID string `json:"version_id"`
		Version   int    `json:"version"`
		Note      string `json:"note"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, 400, "invalid request")
		return
	}
	if !isUUID(in.VersionID) && in.Version <= 0 {
		writeErr(w, 400, "version_id or version is required")
		return
	}
	a := staffFrom(r.Context())
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	defer tx.Rollback(r.Context())
	var agentKey string
	var cur int
	if err := tx.QueryRow(r.Context(), `select key, current_version from agents where id=$1 for update`, id).Scan(&agentKey, &cur); err != nil {
		writeErr(w, 404, "agent not found")
		return
	}
	var version int
	if isUUID(in.VersionID) {
		if err := tx.QueryRow(r.Context(), `select version from agent_versions where id=$1 and agent_id=$2`, in.VersionID, id).Scan(&version); err != nil {
			writeErr(w, 404, "agent version not found")
			return
		}
	} else {
		var ok bool
		if err := tx.QueryRow(r.Context(), `select exists(select 1 from agent_versions where agent_id=$1 and version=$2)`, id, in.Version).Scan(&ok); err != nil || !ok {
			writeErr(w, 404, "agent version not found")
			return
		}
		version = in.Version
	}
	if version == cur {
		writeErr(w, 409, "agent already runs that version")
		return
	}
	if _, err := tx.Exec(r.Context(), `update agents set current_version=$1, status='active', updated_at=now() where id=$2`, version, id); err != nil {
		writeErr(w, 500, "could not roll back agent")
		return
	}
	if err := s.logAudit(r.Context(), tx, a, "agent.rollback", "agent", id, "success", map[string]any{"agent_key": agentKey, "from_version": cur, "to_version": version, "note": in.Note}); err != nil {
		writeErr(w, 500, "could not write audit log")
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, 500, "could not roll back agent")
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "current_version": version})
}

func (s *Server) handleAIOverview(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "ai.read") {
		return
	}
	summary, _ := s.queryMaps(r.Context(), `select
		(select count(*) from ai_providers where status='active')::int as active_providers,
		(select count(*) from ai_models where status='available')::int as available_models,
		(select count(*) from agents where status='active')::int as active_agents,
		(select count(*) from agent_executions where created_at >= date_trunc('month', now()))::int as month_executions,
		(select count(*) from agent_executions where status='failed')::int as failed_executions,
		(select coalesce(sum(input_tokens),0)::bigint from ai_usage where recorded_at >= date_trunc('month', now())) as month_input_tokens,
		(select coalesce(sum(output_tokens),0)::bigint from ai_usage where recorded_at >= date_trunc('month', now())) as month_output_tokens,
		(select coalesce(sum(cost_cents),0)::bigint from ai_usage where recorded_at >= date_trunc('month', now())) as month_cost_cents,
		(select coalesce(sum(cost_cents),0)::bigint from ai_usage) as total_cost_cents`)
	byProvider, _ := s.queryMaps(r.Context(), `select coalesce(p.name,'Unassigned') as name, coalesce(sum(u.input_tokens),0)::bigint as input_tokens, coalesce(sum(u.output_tokens),0)::bigint as output_tokens, coalesce(sum(u.cost_cents),0)::bigint as cost_cents
		from ai_usage u left join ai_providers p on p.id=u.provider_id group by p.name order by cost_cents desc`)
	byAgent, _ := s.queryMaps(r.Context(), `select coalesce(nullif(agent_key,''),'unknown') as agent_key, count(*)::int as executions, coalesce(sum(cost_cents),0)::bigint as cost_cents,
		count(*) filter (where status='failed')::int as failed from agent_executions group by agent_key order by executions desc limit 20`)
	byOrg, _ := s.queryMaps(r.Context(), `select coalesce(t.name,'Unassigned') as name, coalesce(sum(u.cost_cents),0)::bigint as cost_cents, coalesce(sum(u.input_tokens + u.output_tokens),0)::bigint as tokens
		from ai_usage u left join public.tenants t on t.id=u.tenant_id group by t.name order by cost_cents desc limit 20`)
	daily, _ := s.queryMaps(r.Context(), `select to_char(d, 'YYYY-MM-DD') as day, coalesce(sum(u.cost_cents),0)::bigint as cost_cents, coalesce(sum(u.input_tokens + u.output_tokens),0)::bigint as tokens
		from generate_series(current_date - interval '29 days', current_date, interval '1 day') d
		left join ai_usage u on u.recorded_at::date = d::date group by d order by d`)
	failedExec, _ := s.queryMaps(r.Context(), `select id, agent_key, tenant_id::text as tenant_id, feature, error, summary, created_at from agent_executions where status='failed' order by created_at desc limit 20`)
	out := map[string]any{"summary": map[string]any{}, "by_provider": byProvider, "by_agent": byAgent, "by_organization": byOrg, "daily": daily, "failed_executions": failedExec}
	if len(summary) > 0 {
		out["summary"] = summary[0]
	}
	writeJSON(w, 200, out)
}

func (s *Server) deliverCommunicationTx(ctx context.Context, tx pgx.Tx, a *authCtx, id, title, body, audience, audienceValue, kind string) (sent int, err error) {
	audience = strings.ToLower(strings.TrimSpace(audience))
	audienceValue = strings.TrimSpace(audienceValue)
	if audience == "" {
		audience = "all"
	}
	staffTarget := false
	customerTarget := false
	switch audience {
	case "all":
		staffTarget, customerTarget = true, true
	case "staff":
		staffTarget = true
	case "customers":
		customerTarget = true
	case "plan", "organization":
		customerTarget = true
	default:
		return 0, fmt.Errorf("invalid audience")
	}
	if staffTarget {
		var cnt int64
		if audienceValue != "" && audience == "staff" {
			// Staff audience value can be a role key.
			ct, e := tx.Exec(ctx, `insert into notifications (staff_id, kind, title, body, link)
				select id, $1, $2, $3, '/notifications' from staff where status='active' and role_key=$4`, kind, title, body, audienceValue)
			if e != nil {
				return sent, e
			}
			cnt = ct.RowsAffected()
		} else {
			ct, e := tx.Exec(ctx, `insert into notifications (staff_id, kind, title, body, link)
				select id, $1, $2, $3, '/notifications' from staff where status='active'`, kind, title, body)
			if e != nil {
				return sent, e
			}
			cnt = ct.RowsAffected()
		}
		sent += int(cnt)
	}
	if customerTarget {
		ct, e := tx.Exec(ctx, `insert into org_announcements (tenant_id, announcement_id)
			select t.id, $1 from public.tenants t
			where coalesce(t.status,'active')='active' and (
				$2 = 'customers' or $2 = 'all'
				or ($2 = 'organization' and t.id::text = $3)
				or ($2 = 'plan' and exists (
					select 1 from subscriptions s join plans pl on pl.id=s.plan_id
					where s.tenant_id=t.id and s.status in ('active','trialing') and (pl.code=$3 or pl.id::text=$3)
					order by s.created_at desc limit 1))
			) on conflict do nothing`, id, audience, audienceValue)
		if e != nil {
			return sent, e
		}
		sent += int(ct.RowsAffected())
	}
	return sent, nil
}

func (s *Server) handleAnnouncementPublish(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "platform.publish") {
		return
	}
	id := r.PathValue("id")
	if !isUUID(id) {
		writeErr(w, 400, "invalid announcement id")
		return
	}
	a := staffFrom(r.Context())
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	defer tx.Rollback(r.Context())
	var title, body, audience, audienceValue, status, channel string
	if err := tx.QueryRow(r.Context(), `select title, body, audience, audience_value, status, channel from announcements where id=$1 for update`, id).Scan(&title, &body, &audience, &audienceValue, &status, &channel); err != nil {
		writeErr(w, 404, "announcement not found")
		return
	}
	if status == "published" {
		writeErr(w, 409, "announcement is already published")
		return
	}
	if status == "archived" {
		writeErr(w, 409, "archived announcements cannot be published")
		return
	}
	if audience == "organization" && !isUUID(audienceValue) {
		writeErr(w, 400, "audience_value must be an organization id")
		return
	}
	if audience == "plan" && audienceValue == "" {
		writeErr(w, 400, "audience_value must be a plan code or id")
		return
	}
	sent, err := s.deliverCommunicationTx(r.Context(), tx, a, id, title, body, audience, audienceValue, "announcement")
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	if _, err := tx.Exec(r.Context(), `update announcements set status='published', published_at=now(), updated_at=now() where id=$1`, id); err != nil {
		writeErr(w, 500, "could not publish announcement")
		return
	}
	commRows, err := queryMapsTx(r.Context(), tx, `with t as (
		insert into communications (kind, subject, body, target_type, target_value, status, sent_count, failed_count, created_by, sent_at)
		values ('announcement',$1,$2,$3,$4,'sent',$5,0,$6,now()) returning *) select to_jsonb(t) from t`, title, body, audience, audienceValue, sent, a.Staff.ID)
	if err != nil || len(commRows) == 0 {
		writeErr(w, 500, "could not record communication")
		return
	}
	if err := s.logAudit(r.Context(), tx, a, "announcement.publish", "announcement", id, "success", map[string]any{"title": title, "audience": audience, "sent": sent, "channel": channel}); err != nil {
		writeErr(w, 500, "could not write audit log")
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, 500, "could not publish announcement")
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "sent": sent, "communication": commRows[0]})
}

func (s *Server) handleIntegrationCheck(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "platform.manage") {
		return
	}
	id := r.PathValue("id")
	if !isUUID(id) {
		writeErr(w, 400, "invalid integration id")
		return
	}
	var name, endpoint string
	if err := s.db.QueryRow(r.Context(), `select name, endpoint from integrations where id=$1`, id).Scan(&name, &endpoint); err != nil {
		writeErr(w, 404, "integration not found")
		return
	}
	if strings.TrimSpace(endpoint) == "" {
		writeErr(w, 400, "integration has no endpoint to check")
		return
	}
	status, errMsg := probeEndpoint(r.Context(), endpoint)
	a := staffFrom(r.Context())
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	defer tx.Rollback(r.Context())
	_, _ = tx.Exec(r.Context(), `update integrations set status=$1, last_checked_at=now(), last_error=$2, updated_at=now() where id=$3`, status, errMsg, id)
	if err := s.logAudit(r.Context(), tx, a, "integration.check", "integration", id, "success", map[string]any{"name": name, "status": status, "error": errMsg}); err != nil {
		writeErr(w, 500, "could not write audit log")
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, 500, "could not save integration check")
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "status": status, "last_error": errMsg})
}

func probeEndpoint(ctx context.Context, endpoint string) (string, string) {
	client := &http.Client{Timeout: 5 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return "error", "invalid endpoint URL"
	}
	resp, err := client.Do(req)
	if err != nil {
		return "error", truncate(err.Error(), 300)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	if resp.StatusCode >= 200 && resp.StatusCode < 400 {
		return "connected", ""
	}
	return "error", fmt.Sprintf("HTTP %d", resp.StatusCode)
}

func (s *Server) handleCommSend(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "comms.manage") {
		return
	}
	var in struct {
		Kind          string `json:"kind"`
		Subject       string `json:"subject"`
		Body          string `json:"body"`
		TargetType    string `json:"target_type"`
		TargetValue   string `json:"target_value"`
		Channel       string `json:"channel"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, 400, "invalid request")
		return
	}
	in.Subject = strings.TrimSpace(in.Subject)
	in.Body = strings.TrimSpace(in.Body)
	if in.Subject == "" || in.Body == "" {
		writeErr(w, 400, "subject and body are required")
		return
	}
	if in.Kind == "" {
		in.Kind = "notification"
	}
	if !oneOf(in.Kind, "announcement", "email", "notification", "maintenance", "service_disruption") {
		writeErr(w, 400, "invalid communication kind")
		return
	}
	if in.TargetType == "" {
		in.TargetType = "all"
	}
	if !oneOf(in.TargetType, "all", "staff", "customers", "plan", "organization") {
		writeErr(w, 400, "invalid target type")
		return
	}
	if in.TargetType == "organization" && !isUUID(in.TargetValue) {
		writeErr(w, 400, "target_value must be an organization id")
		return
	}
	if in.TargetType == "plan" && strings.TrimSpace(in.TargetValue) == "" {
		writeErr(w, 400, "target_value must be a plan code or id")
		return
	}
	a := staffFrom(r.Context())
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	defer tx.Rollback(r.Context())
	// A communication record needs an announcement id for customer delivery.
	// Create a published announcement entry first.
	announcementRows, err := queryMapsTx(r.Context(), tx, `with t as (
		insert into announcements (title, body, audience, audience_value, channel, status, published_at, created_by)
		values ($1,$2,$3,$4,$5,'published',now(),$6) returning *) select to_jsonb(t) from t`, in.Subject, in.Body, in.TargetType, in.TargetValue, firstNonEmpty(in.Channel, "in_app"), a.Staff.ID)
	if err != nil || len(announcementRows) == 0 {
		writeErr(w, 500, "could not create communication")
		return
	}
	annID := fmt.Sprint(announcementRows[0]["id"])
	sent, err := s.deliverCommunicationTx(r.Context(), tx, a, annID, in.Subject, in.Body, in.TargetType, in.TargetValue, in.Kind)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	commRows, err := queryMapsTx(r.Context(), tx, `with t as (
		insert into communications (kind, subject, body, target_type, target_value, status, sent_count, failed_count, created_by, sent_at)
		values ($1,$2,$3,$4,$5,'sent',$6,0,$7,now()) returning *) select to_jsonb(t) from t`, in.Kind, in.Subject, in.Body, in.TargetType, in.TargetValue, sent, a.Staff.ID)
	if err != nil || len(commRows) == 0 {
		writeErr(w, 500, "could not record communication")
		return
	}
	if err := s.logAudit(r.Context(), tx, a, "communication.send", "communication", fmt.Sprint(commRows[0]["id"]), "success", map[string]any{"subject": in.Subject, "kind": in.Kind, "target_type": in.TargetType, "sent": sent}); err != nil {
		writeErr(w, 500, "could not write audit log")
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, 500, "could not send communication")
		return
	}
	writeJSON(w, 201, map[string]any{"ok": true, "sent": sent, "communication": commRows[0]})
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func (s *Server) handleConfigRestore(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "platform.manage") {
		return
	}
	id := r.PathValue("id")
	a := staffFrom(r.Context())
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	defer tx.Rollback(r.Context())
	if err := s.restoreConfigTx(r.Context(), tx, id, a); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, 500, "could not restore configuration")
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) restoreConfigTx(ctx context.Context, tx pgx.Tx, versionID string, a *authCtx) error {
	var resourceType, resourceID string
	var raw []byte
	if err := tx.QueryRow(ctx, `select resource_type, resource_id, snapshot from config_versions where id=$1`, versionID).Scan(&resourceType, &resourceID, &raw); err != nil {
		return fmt.Errorf("config version not found")
	}
	def, ok := resourceByName[resourceType]
	if !ok || !def.Versioned {
		return fmt.Errorf("this configuration cannot be restored")
	}
	snap := map[string]any{}
	if err := json.Unmarshal(raw, &snap); err != nil {
		return fmt.Errorf("invalid snapshot")
	}
	cols, vals, updates, types := []string{}, []any{}, []string{}, []string{}
	for _, f := range def.Fields {
		rawVal, ok := snap[f.Name]
		if !ok {
			continue
		}
		if f.Name == def.PK && resourceID != "" {
			rawVal = resourceID
		}
		v, err := normalizeValue(&f, rawVal)
		if err != nil {
			return err
		}
		if v == nil && f.Required {
			return fmt.Errorf("snapshot is missing required field %s", f.Name)
		}
		if v == nil {
			continue
		}
		cols = append(cols, f.Name)
		vals = append(vals, v)
		types = append(types, f.Type)
		updates = append(updates, fmt.Sprintf("%s=excluded.%s", f.Name, f.Name))
	}
	if len(cols) == 0 {
		return fmt.Errorf("snapshot has no restorable fields")
	}
	phs := make([]string, len(cols))
	for i := range cols {
		cast := ""
		if types[i] == "json" {
			cast = "::jsonb"
		}
		phs[i] = fmt.Sprintf("$%d%s", i+1, cast)
	}
	qs := fmt.Sprintf("insert into %s (%s) values (%s) on conflict (%s) do update set %s", def.Table, strings.Join(cols, ","), strings.Join(phs, ","), def.PK, strings.Join(updates, ","))
	if strings.Contains(def.Table, "features") || strings.Contains(def.Table, "platform_settings") || strings.Contains(def.Table, "announcements") {
		qs += ", updated_at=now()"
	}
	if _, err := tx.Exec(ctx, qs, vals...); err != nil {
		return fmt.Errorf("could not restore configuration: %w", err)
	}
	snapRows, _ := queryMapsTx(ctx, tx, fmt.Sprintf("select to_jsonb(t) from %s t where t.%s=$1", def.Table, def.PK), resourceID)
	note := "restored from version " + versionID
	if len(snapRows) > 0 {
		b, _ := json.Marshal(snapRows[0])
		_, _ = tx.Exec(ctx, `insert into config_versions (resource_type, resource_id, snapshot, changed_by, note) values ($1,$2,$3::jsonb,$4,$5)`, def.Name, resourceID, string(b), a.Staff.ID, note)
	}
	return s.logAudit(ctx, tx, a, def.Name+".restore", def.Name, resourceID, "success", map[string]any{"from_version": versionID})
}
