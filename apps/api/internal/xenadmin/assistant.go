package xenadmin

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type playbookDef struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	NeedsPrompt bool   `json:"needs_prompt"`
}

var playbooks = []playbookDef{
	{"at_risk_organizations", "Review at-risk organizations", "Lists organizations marked at risk, past due, or with overdue success work.", false},
	{"support_backlog", "Summarize support backlog", "Shows open, escalated, and SLA-breached tickets with the oldest open items.", false},
	{"billing_health", "Check billing health", "Summarizes MRR, past-due subscriptions, failed payments, and overdue invoices.", false},
	{"ops_health", "Review platform operations", "Checks service statuses, open incidents, failed background jobs, and AI failures.", false},
	{"growth_pulse", "Review growth pulse", "Shows new organizations, new users, leads, and active campaigns.", false},
	{"draft_announcement", "Draft a platform announcement", "Builds an announcement draft from current real platform numbers. It does not publish.", true},
	{"ask", "Ask with live platform context", "Sends a question and a live platform snapshot to the configured AI provider.", true},
}

func (s *Server) handlePlaybooks(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "assistant.use") {
		return
	}
	runs, _ := s.queryMaps(r.Context(), `select a.id::text, a.playbook, a.prompt, a.status, a.result, a.input_tokens, a.output_tokens, a.cost_cents, a.created_at, coalesce(st.name,'') as staff_name
		from assistant_runs a left join staff st on st.id=a.staff_id order by a.created_at desc limit 25`)
	writeJSON(w, 200, map[string]any{"playbooks": playbooks, "runs": runs})
}

func (s *Server) assistantSnapshot(ctx context.Context) map[string]any {
	snap := map[string]any{}
	count := func(q string, args ...any) int64 {
		var n int64
		_ = s.db.QueryRow(ctx, q, args...).Scan(&n)
		return n
	}
	snap["organizations_active"] = count(`select count(*) from public.tenants where coalesce(status,'active')='active'`)
	snap["organizations_suspended"] = count(`select count(*) from public.tenants where status='suspended'`)
	snap["users_total"] = count(`select count(*) from public.users`)
	snap["active_subscriptions"] = count(`select count(*) from subscriptions where status in ('active','trialing')`)
	snap["past_due_subscriptions"] = count(`select count(*) from subscriptions where status='past_due'`)
	snap["mrr_cents"] = count(`select coalesce(sum(round(pl.price_cents * s.quantity / case when pl.billing_interval='year' then 12 else 1 end)),0)::bigint from subscriptions s join plans pl on pl.id=s.plan_id where s.status='active'`)
	snap["payments_30d_cents"] = count(`select coalesce(sum(amount_cents),0)::bigint from payments where status in ('succeeded','partially_refunded') and paid_at >= now() - interval '30 days'`)
	snap["refunds_30d_cents"] = count(`select coalesce(sum(amount_cents),0)::bigint from refunds where status='completed' and decided_at >= now() - interval '30 days'`)
	snap["failed_payments_30d"] = count(`select count(*) from payments where status='failed' and created_at >= now() - interval '30 days'`)
	snap["overdue_invoices"] = count(`select count(*) from invoices where status='open' and due_date < current_date`)
	snap["open_tickets"] = count(`select count(*) from tickets where status in ('open','pending','in_progress')`)
	snap["escalated_tickets"] = count(`select count(*) from tickets where escalated and status not in ('resolved','closed')`)
	snap["sla_breached_tickets"] = count(`select count(*) from tickets where sla_due_at < now() and status in ('open','pending','in_progress')`)
	snap["open_incidents"] = count(`select count(*) from incidents where status <> 'resolved'`)
	snap["services_down"] = count(`select count(*) from services where status in ('down','degraded')`)
	snap["failed_jobs"] = count(`select count(*) from public.outbox where status in ('failed','dead')`)
	snap["pending_approvals"] = count(`select count(*) from approvals where status='pending'`)
	snap["ai_month_cost_cents"] = count(`select coalesce(sum(cost_cents),0)::bigint from ai_usage where recorded_at >= date_trunc('month', now())`)
	snap["new_organizations_30d"] = count(`select count(*) from public.tenants where created_at >= now() - interval '30 days'`)
	snap["new_users_30d"] = count(`select count(*) from public.users where created_at >= now() - interval '30 days'`)
	return snap
}

func (s *Server) handleAssistantRun(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "assistant.use") {
		return
	}
	var in struct {
		Playbook string `json:"playbook"`
		Prompt   string `json:"prompt"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, 400, "invalid request")
		return
	}
	known := false
	for _, p := range playbooks {
		if p.ID == in.Playbook {
			known = true
			break
		}
	}
	if !known {
		writeErr(w, 400, "unknown playbook")
		return
	}
	in.Prompt = strings.TrimSpace(in.Prompt)
	if in.Prompt != "" && len(in.Prompt) > 4000 {
		writeErr(w, 400, "prompt is too long")
		return
	}
	a := staffFrom(r.Context())
	ctx := r.Context()
	result := map[string]any{}
	inputTokens, outputTokens := 0, 0
	costCents := int64(0)
	status := "completed"
	var failure string
	switch in.Playbook {
	case "at_risk_organizations":
		risky, _ := s.queryMaps(ctx, `select t.id::text as id, t.name, coalesce(p.health,'unknown') as health, coalesce(p.onboarding_stage,'signed_up') as onboarding_stage,
			coalesce((select status from subscriptions ss where ss.tenant_id=t.id order by created_at desc limit 1),'') as subscription_status,
			coalesce((select pl.name from subscriptions ss join plans pl on pl.id=ss.plan_id where ss.tenant_id=t.id order by ss.created_at desc limit 1),'') as plan_name,
			coalesce(pm.name,'') as success_manager,
			(select count(*) from tickets tk where tk.tenant_id=t.id and tk.status in ('open','pending','in_progress'))::int as open_tickets
			from public.tenants t left join organization_profiles p on p.tenant_id=t.id left join staff pm on pm.id=p.success_manager_id
			where coalesce(t.status,'active')='active' and (p.health in ('at_risk','churn_risk') or exists (select 1 from subscriptions ss where ss.tenant_id=t.id and ss.status='past_due'))
			order by t.name limit 50`)
		findings := []string{}
		for _, o := range risky {
			findings = append(findings, fmt.Sprintf("%s — health %v, subscription %v, plan %v, open tickets %v", o["name"], o["health"], o["subscription_status"], o["plan_name"], o["open_tickets"]))
		}
		summary := fmt.Sprintf("%d active organizations need attention (at-risk health or past-due subscription).", len(risky))
		if len(risky) == 0 {
			summary = "No organizations are currently marked at risk or past due."
		}
		result = map[string]any{"summary": summary, "findings": findings, "data": risky}
	case "support_backlog":
		sum, _ := s.queryMaps(ctx, `select
			(select count(*) from tickets where status in ('open','pending','in_progress'))::int as open_tickets,
			(select count(*) from tickets where status='open')::int as new_open,
			(select count(*) from tickets where status='in_progress')::int as in_progress,
			(select count(*) from tickets where escalated and status not in ('resolved','closed'))::int as escalated,
			(select count(*) from tickets where sla_due_at < now() and status in ('open','pending','in_progress'))::int as sla_breached`)
		oldest, _ := s.queryMaps(ctx, `select number, subject, priority, status, escalated, sla_due_at, created_at from tickets where status in ('open','pending','in_progress') order by created_at asc limit 10`)
		findings := []string{}
		for _, t := range oldest {
			findings = append(findings, fmt.Sprintf("%v — %v (%v, %v)", t["number"], t["subject"], t["priority"], t["status"]))
		}
		summary := "No open tickets."
		if len(sum) > 0 {
			summary = fmt.Sprintf("%v open tickets: %v new, %v in progress, %v escalated, %v past SLA.", sum[0]["open_tickets"], sum[0]["new_open"], sum[0]["in_progress"], sum[0]["escalated"], sum[0]["sla_breached"])
		}
		result = map[string]any{"summary": summary, "findings": findings, "data": map[string]any{"summary": sum, "oldest": oldest}}
	case "billing_health":
		data, _ := s.queryMaps(ctx, `select
			(select coalesce(sum(round(pl.price_cents * s.quantity / case when pl.billing_interval='year' then 12 else 1 end)),0)::bigint from subscriptions s join plans pl on pl.id=s.plan_id where s.status='active') as mrr_cents,
			(select count(*) from subscriptions where status='past_due')::int as past_due,
			(select count(*) from subscriptions where status in ('active','trialing'))::int as active_subscriptions,
			(select count(*) from payments where status='failed' and created_at >= now() - interval '30 days')::int as failed_payments_30d,
			(select count(*) from invoices where status='open' and due_date < current_date)::int as overdue_invoices,
			(select coalesce(sum(total_cents - amount_paid_cents),0)::bigint from invoices where status in ('open','past_due')) as open_invoice_balance_cents`)
		findings := []string{}
		summary := "Billing data loaded."
		if len(data) > 0 {
			d := data[0]
			summary = fmt.Sprintf("MRR is %v cents. There are %v past-due subscriptions, %v failed payments in 30 days, and %v overdue invoices.", d["mrr_cents"], d["past_due"], d["failed_payments_30d"], d["overdue_invoices"])
			if d["past_due"].(float64) > 0 {
				findings = append(findings, "Contact past-due customers and confirm payment method details.")
			}
			if d["failed_payments_30d"].(float64) > 0 {
				findings = append(findings, "Review failed payments in Billing and record real retries or refunds.")
			}
		}
		result = map[string]any{"summary": summary, "findings": findings, "data": data}
	case "ops_health":
		services, _ := s.queryMaps(ctx, `select name, status, version, last_checked_at, last_error from services order by name`)
		incs, _ := s.queryMaps(ctx, `select number, title, severity, status from incidents where status <> 'resolved' order by started_at desc limit 10`)
		findings := []string{}
		for _, sv := range services {
			if sv["status"] != "operational" {
				findings = append(findings, fmt.Sprintf("%v — %v %v", sv["name"], sv["status"], sv["last_error"]))
			}
		}
		for _, in := range incs {
			findings = append(findings, fmt.Sprintf("%v — %v (%v, %v)", in["number"], in["title"], in["severity"], in["status"]))
		}
		snap := s.assistantSnapshot(ctx)
		summary := fmt.Sprintf("%v services are down or degraded. %v incidents are open. %v background jobs failed.", snap["services_down"], snap["open_incidents"], snap["failed_jobs"])
		result = map[string]any{"summary": summary, "findings": findings, "data": map[string]any{"services": services, "incidents": incs}}
	case "growth_pulse":
		snap := s.assistantSnapshot(ctx)
		campaigns, _ := s.queryMaps(ctx, `select name, channel, status, budget_cents, spent_cents, starts_on, ends_on from campaigns where status in ('active','planned') order by starts_on nulls last limit 20`)
		leads, _ := s.queryMaps(ctx, `select source, count(*)::int as count from leads group by source order by count desc`)
		findings := []string{}
		for _, c := range campaigns {
			findings = append(findings, fmt.Sprintf("%v — %v, %v, spent %v of %v cents", c["name"], c["channel"], c["status"], c["spent_cents"], c["budget_cents"]))
		}
		summary := fmt.Sprintf("%v new organizations and %v new users in the last 30 days.", snap["new_organizations_30d"], snap["new_users_30d"])
		result = map[string]any{"summary": summary, "findings": findings, "data": map[string]any{"leads_by_source": leads, "campaigns": campaigns}}
	case "draft_announcement":
		snap := s.assistantSnapshot(ctx)
		topic := in.Prompt
		if topic == "" {
			topic = "Platform update"
		}
		title := "Platform update: " + topic
		body := fmt.Sprintf("%s\n\nCurrent platform snapshot: %v active organizations, %v active subscriptions, %v open support tickets, %v open incidents.\n\nReview this draft, edit it, then publish it from Communications.", topic, snap["organizations_active"], snap["active_subscriptions"], snap["open_tickets"], snap["open_incidents"])
		result = map[string]any{
			"summary":  "Draft ready. This has not been published.",
			"draft":    map[string]any{"title": title, "body": body, "audience": "all", "channel": "in_app"},
			"findings": []string{"Open Communications, paste and refine this draft, then publish or send it."},
			"data":     snap,
		}
	case "ask":
		if in.Prompt == "" {
			writeErr(w, 400, "prompt is required for ask")
			return
		}
		snap := s.assistantSnapshot(ctx)
		text, model, providerName, inTok, outTok, cost, err := s.askProvider(ctx, in.Prompt, snap)
		if err != nil {
			status = "failed"
			failure = err.Error()
			result = map[string]any{"summary": failure, "findings": []string{}, "data": map[string]any{"snapshot": snap}}
		} else {
			inputTokens, outputTokens, costCents = inTok, outTok, cost
			result = map[string]any{"summary": text, "provider": providerName, "model": model, "findings": []string{}, "data": map[string]any{"snapshot": snap}}
		}
	}
	rawResult, _ := json.Marshal(result)
	runRows, err := s.queryMaps(ctx, `with t as (
		insert into assistant_runs (staff_id, playbook, prompt, status, result, input_tokens, output_tokens, cost_cents)
		values ($1,$2,$3,$4,$5::jsonb,$6,$7,$8) returning *) select to_jsonb(t) from t`, a.Staff.ID, in.Playbook, in.Prompt, status, string(rawResult), inputTokens, outputTokens, costCents)
	if err != nil {
		writeErr(w, 500, "could not save assistant run")
		return
	}
	s.audit(a, r, "assistant.run", "assistant_run", fmt.Sprint(runRows[0]["id"]), status, map[string]any{"playbook": in.Playbook, "input_tokens": inputTokens, "output_tokens": outputTokens, "cost_cents": costCents})
	if status == "failed" {
		writeJSON(w, 502, map[string]any{"error": failure, "run": runRows[0], "status": "failed"})
		return
	}
	writeJSON(w, 200, map[string]any{"run": runRows[0], "result": result})
}

type providerReply struct {
	Text         string
	InputTokens  int
	OutputTokens int
}

func (s *Server) askProvider(ctx context.Context, prompt string, snapshot map[string]any) (text, modelKey, providerName string, inputTokens, outputTokens int, costCents int64, err error) {
	row := s.db.QueryRow(ctx, `select p.id::text, p.name, p.kind, p.base_url, sec.ciphertext, m.model_key,
		m.input_cost_per_million_cents, m.output_cost_per_million_cents
		from ai_providers p join ai_provider_secrets sec on sec.provider_id=p.id
		join lateral (select * from ai_models where provider_id=p.id and status='available' order by is_default desc, created_at asc limit 1) m on true
		where p.status='active' order by p.priority asc limit 1`)
	var pid, kind, baseURL, cipher, mkey string
	var inCost, outCost int64
	if err := row.Scan(&pid, &providerName, &kind, &baseURL, &cipher, &mkey, &inCost, &outCost); err != nil {
		return "", "", "", 0, 0, 0, fmt.Errorf("no active AI provider with a credential and an available model is configured. Add one in AI Operations first.")
	}
	secret, err := s.decryptSecret(cipher)
	if err != nil {
		return "", "", "", 0, 0, 0, fmt.Errorf("stored provider credential could not be decrypted")
	}
	modelKey = mkey
	snapJSON, _ := json.Marshal(snapshot)
	system := "You are the internal operations assistant for Xen Admin. Use only the supplied live platform snapshot. Do not invent numbers or claim you executed an action. You cannot execute actions directly. Give short, concrete operational advice and name any change that should go through human approval."
	userMsg := "Live platform snapshot JSON:\n" + string(snapJSON) + "\n\nQuestion: " + prompt
	client := &http.Client{Timeout: 35 * time.Second}
	var reply providerReply
	switch kind {
	case "anthropic":
		if baseURL == "" {
			baseURL = "https://api.anthropic.com"
		}
		body, _ := json.Marshal(map[string]any{"model": modelKey, "max_tokens": 700, "system": system, "messages": []map[string]any{{"role": "user", "content": userMsg}}})
		req, _ := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(baseURL, "/")+"/v1/messages", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("x-api-key", secret)
		req.Header.Set("anthropic-version", "2023-06-01")
		resp, e := client.Do(req)
		if e != nil {
			return "", "", "", 0, 0, 0, fmt.Errorf("provider request failed: %v", e)
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return "", "", "", 0, 0, 0, fmt.Errorf("provider returned HTTP %d: %s", resp.StatusCode, truncate(string(raw), 240))
		}
		var out struct {
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
			Usage struct {
				InputTokens  int `json:"input_tokens"`
				OutputTokens int `json:"output_tokens"`
			} `json:"usage"`
		}
		if err := json.Unmarshal(raw, &out); err != nil {
			return "", "", "", 0, 0, 0, fmt.Errorf("provider response was not valid JSON")
		}
		for _, c := range out.Content {
			reply.Text += c.Text
		}
		reply.InputTokens, reply.OutputTokens = out.Usage.InputTokens, out.Usage.OutputTokens
	case "google":
		if baseURL == "" {
			baseURL = "https://generativelanguage.googleapis.com"
		}
		body, _ := json.Marshal(map[string]any{
			"system_instruction": map[string]any{"parts": []map[string]any{{"text": system}}},
			"contents":           []map[string]any{{"role": "user", "parts": []map[string]any{{"text": userMsg}}}},
		})
		req, _ := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(baseURL, "/")+"/v1beta/models/"+modelKey+":generateContent?key="+secret, bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp, e := client.Do(req)
		if e != nil {
			return "", "", "", 0, 0, 0, fmt.Errorf("provider request failed: %v", e)
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return "", "", "", 0, 0, 0, fmt.Errorf("provider returned HTTP %d: %s", resp.StatusCode, truncate(string(raw), 240))
		}
		var out struct {
			Candidates []struct {
				Content struct {
					Parts []struct {
						Text string `json:"text"`
					} `json:"parts"`
				} `json:"content"`
			} `json:"candidates"`
			UsageMetadata struct {
				PromptTokenCount     int `json:"promptTokenCount"`
				CandidatesTokenCount int `json:"candidatesTokenCount"`
			} `json:"usageMetadata"`
		}
		if err := json.Unmarshal(raw, &out); err != nil {
			return "", "", "", 0, 0, 0, fmt.Errorf("provider response was not valid JSON")
		}
		for _, c := range out.Candidates {
			for _, p := range c.Content.Parts {
				reply.Text += p.Text
			}
		}
		reply.InputTokens, reply.OutputTokens = out.UsageMetadata.PromptTokenCount, out.UsageMetadata.CandidatesTokenCount
	default:
		if baseURL == "" {
			if kind == "deepseek" {
				baseURL = "https://api.deepseek.com"
			} else {
				baseURL = "https://api.openai.com"
			}
		}
		body, _ := json.Marshal(map[string]any{"model": modelKey, "messages": []map[string]any{{"role": "system", "content": system}, {"role": "user", "content": userMsg}}})
		req, _ := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(baseURL, "/")+"/v1/chat/completions", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+secret)
		resp, e := client.Do(req)
		if e != nil {
			return "", "", "", 0, 0, 0, fmt.Errorf("provider request failed: %v", e)
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return "", "", "", 0, 0, 0, fmt.Errorf("provider returned HTTP %d: %s", resp.StatusCode, truncate(string(raw), 240))
		}
		var out struct {
			Choices []struct {
				Message struct {
					Content string `json:"content"`
				} `json:"message"`
			} `json:"choices"`
			Usage struct {
				PromptTokens     int `json:"prompt_tokens"`
				CompletionTokens int `json:"completion_tokens"`
			} `json:"usage"`
		}
		if err := json.Unmarshal(raw, &out); err != nil {
			return "", "", "", 0, 0, 0, fmt.Errorf("provider response was not valid JSON")
		}
		if len(out.Choices) > 0 {
			reply.Text = out.Choices[0].Message.Content
		}
		reply.InputTokens, reply.OutputTokens = out.Usage.PromptTokens, out.Usage.CompletionTokens
	}
	if strings.TrimSpace(reply.Text) == "" {
		return "", "", "", 0, 0, 0, fmt.Errorf("provider returned an empty answer")
	}
	inputTokens, outputTokens = reply.InputTokens, reply.OutputTokens
	costCents = (int64(inputTokens)*inCost + int64(outputTokens)*outCost) / 1000000
	_, _ = s.db.Exec(ctx, `insert into ai_usage (provider_id, model_id, feature, agent_key, input_tokens, output_tokens, cost_cents, source)
		select p.id, m.id, 'internal_assistant', 'xen-assistant', $1, $2, $3, 'assistant' from ai_providers p join lateral (select id from ai_models where provider_id=p.id and model_key=$4 limit 1) m on true where p.id=$5`,
		inputTokens, outputTokens, costCents, modelKey, pid)
	_, _ = s.db.Exec(ctx, `insert into agent_executions (agent_key, feature, status, input_tokens, output_tokens, cost_cents, summary)
		values ('xen-assistant','internal_assistant','success',$1,$2,$3,$4)`, inputTokens, outputTokens, costCents, truncate(reply.Text, 300))
	return reply.Text, modelKey, providerName, inputTokens, outputTokens, costCents, nil
}
