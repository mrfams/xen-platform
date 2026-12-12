package agents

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

// LLMClient talks to an OpenAI-compatible chat completions endpoint.
// The model only proposes text and tool calls. Go validates every
// proposal and does all money math. No key = no calls (detector mode).
type LLMClient struct {
	APIKey  string
	BaseURL string
	Model   string
	Timeout time.Duration
	HTTP    *http.Client
}

func (c *LLMClient) Enabled() bool { return c != nil && c.APIKey != "" }

// ToolCall is one proposed tool call from the model.
type ToolCall struct {
	ToolKey     string `json:"tool_key"`
	Payload     any    `json:"payload"`
	AmountCents int64  `json:"amount_cents"`
}

// ChatMessage is one history entry sent to the model.
type ChatMessage struct {
	Role string `json:"role"`
	Body string `json:"body"`
}

// Reply is the model output: text plus proposed tool calls.
type Reply struct {
	Text     string     `json:"text"`
	ToolCalls []ToolCall `json:"tool_calls"`
}

// Chat asks the model for a reply. System prompt names the allowed
// tools and the hard rules: draft first, never invent money numbers,
// say when data is missing.
func (c *LLMClient) Chat(ctx context.Context, history []ChatMessage, userText string) (Reply, error) {
	return c.ChatWithContext(ctx, history, userText, "")
}

// ChatWithContext is Chat with company context in the system prompt:
// learned memories, document excerpts, today findings, waiting drafts.
func (c *LLMClient) ChatWithContext(ctx context.Context, history []ChatMessage, userText, companyContext string) (Reply, error) {
	if !c.Enabled() {
		return Reply{}, fmt.Errorf("llm not configured")
	}
	tools := make([]string, 0, len(Registry))
	for _, t := range Registry {
		tools = append(tools, t.Key+" ("+t.Risk+")")
	}
	system := "You are the Flow agent for one company. You propose actions with tools. " +
		"A human approves money moves. Never invent amounts or tax numbers; those come from Go. " +
		"If data is missing, say what is missing and log a gap. Allowed tools: " + strings.Join(tools, ", ") + ". " +
		"Reply with JSON only: {\"text\": \"...\", \"tool_calls\": [{\"tool_key\": \"...\", \"payload\": {...}, \"amount_cents\": 0}]}. " +
		"Use empty tool_calls [] when no action is needed. Keep text short and plain."
	if companyContext != "" {
		system += " Company context (trust this over your own guesses):\n" + companyContext +
			"Answer from this context first. If a standing instruction conflicts with the message, follow the instruction."
	}
	msgs := []map[string]any{{"role": "system", "content": system}}
	for _, h := range history {
		role := h.Role
		if role == "agent" {
			role = "assistant"
		}
		msgs = append(msgs, map[string]any{"role": role, "content": redact(h.Body)})
	}
	msgs = append(msgs, map[string]any{"role": "user", "content": redact(userText)})
	reqBody, _ := json.Marshal(map[string]any{
		"model": c.Model, "messages": msgs, "temperature": 0.2,
	})
	url := strings.TrimRight(c.BaseURL, "/") + "/chat/completions"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(reqBody))
	if err != nil {
		return Reply{}, err
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Content-Type", "application/json")
	client := c.HTTP
	if client == nil {
		to := c.Timeout
		if to <= 0 {
			to = 45 * time.Second
		}
		client = &http.Client{Timeout: to}
	}
	resp, err := client.Do(req)
	if err != nil {
		return Reply{}, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode >= 300 {
		return Reply{}, fmt.Errorf("llm status %d: %s", resp.StatusCode, truncate(string(raw), 300))
	}
	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &out); err != nil || len(out.Choices) == 0 {
		return Reply{}, fmt.Errorf("llm bad response")
	}
	return ParseReply(out.Choices[0].Message.Content)
}

// ParseReply reads the model JSON. Unknown tools are dropped here;
// Propose re-checks the registry and the policy gate.
func ParseReply(s string) (Reply, error) {
	s = strings.TrimSpace(s)
	if i := strings.Index(s, "```"); i >= 0 {
		s = strings.TrimSpace(strings.TrimPrefix(s[i:], "```json"))
		s = strings.TrimSpace(strings.TrimSuffix(s, "```"))
	}
	if i := strings.Index(s, "{"); i >= 0 {
		if j := strings.LastIndex(s, "}"); j > i {
			s = s[i : j+1]
		}
	}
	var r Reply
	if err := json.Unmarshal([]byte(s), &r); err != nil {
		return Reply{}, fmt.Errorf("llm reply is not valid JSON")
	}
	kept := r.ToolCalls[:0]
	for _, tc := range r.ToolCalls {
		if _, ok := ToolRisk(tc.ToolKey); ok {
			kept = append(kept, tc)
		}
	}
	r.ToolCalls = kept
	if r.ToolCalls == nil {
		r.ToolCalls = []ToolCall{}
	}
	if len(r.Text) > 8000 {
		r.Text = r.Text[:8000]
	}
	return r, nil
}

func truncate(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

// redact strips common secret shapes from text sent to the model.
func redact(s string) string {
	for _, p := range []string{"sk-ant-", "sk-", "xkeysib-", "re_"} {
		for {
			i := strings.Index(s, p)
			if i < 0 {
				break
			}
			j := i + len(p)
			for j < len(s) && (isAlnum(s[j])) {
				j++
			}
			s = s[:i] + "[redacted]" + s[j:]
		}
	}
	return s
}

func isAlnum(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '_' || b == '-'
}
