package agents

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/audit"
	"flow/api/internal/httpx"
)

// LLM is set in main. Nil or disabled = detector-only mode.
var _ = time.Now

// Conversation is one chat thread for a user.
type Conversation struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	CreatedAt string `json:"created_at"`
}

// Message is one chat entry. ToolCalls holds proposed draft action ids.
type Message struct {
	ID        string `json:"id"`
	Role      string `json:"role"`
	Body      string `json:"body"`
	ToolCalls any    `json:"tool_calls,omitempty"`
	CreatedAt string `json:"created_at"`
}

// CreateConversation opens a thread for the current user.
func (s *Service) CreateConversation(ctx context.Context, title string) (Conversation, error) {
	if title == "" {
		title = "New conversation"
	}
	tenantID := httpx.TenantID(ctx)
	var out Conversation
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into agent_conversations (tenant_id, user_id, title)
			values ($1, nullif($2,'')::uuid, $3) returning id, created_at::text`,
			tenantID, httpx.UserID(ctx), title).Scan(&out.ID, &out.CreatedAt)
		if qerr != nil {
			return qerr
		}
		out.Title = title
		return audit.Write(ctx, tx, tenantID, "agent.conversation.create", "agent_conversation", out.ID, nil, nil)
	})
	return out, err
}

// ListConversations returns threads for the current user.
func (s *Service) ListConversations(ctx context.Context, limit int) ([]Conversation, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	tenantID := httpx.TenantID(ctx)
	out := []Conversation{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, title, created_at::text from agent_conversations
			where tenant_id=$1 and user_id=nullif($2,'')::uuid
			order by updated_at desc limit $3`, tenantID, httpx.UserID(ctx), limit)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var c Conversation
			if err := rows.Scan(&c.ID, &c.Title, &c.CreatedAt); err != nil {
				return err
			}
			out = append(out, c)
		}
		return rows.Err()
	})
	return out, err
}

// RenameConversation sets the title of one of the current user's chats.
func (s *Service) RenameConversation(ctx context.Context, convID, title string) (Conversation, error) {
	title = strings.TrimSpace(title)
	if convID == "" || title == "" {
		return Conversation{}, httpx.BadRequest("conversation_id and title required")
	}
	if len(title) > 200 {
		return Conversation{}, httpx.BadRequest("title too long")
	}
	tenantID := httpx.TenantID(ctx)
	var out Conversation
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		ct, qerr := tx.Exec(ctx, `
			update agent_conversations set title=$3, updated_at=now()
			where id=$1 and tenant_id=$2 and user_id=nullif($4,'')::uuid`,
			convID, tenantID, title, httpx.UserID(ctx))
		if qerr != nil {
			return qerr
		}
		if ct.RowsAffected() == 0 {
			return httpx.NotFound("conversation not found")
		}
		out = Conversation{ID: convID, Title: title}
		return audit.Write(ctx, tx, tenantID, "agent.conversation.rename", "agent_conversation", convID, nil, map[string]any{"title": title})
	})
	return out, err
}

// DeleteConversation removes one of the current user's chats. Its
// messages go with it (on delete cascade). Drafts the agent proposed
// from this chat stay in the Approvals queue on purpose: they are
// separate records and the user may still need them.
func (s *Service) DeleteConversation(ctx context.Context, convID string) error {
	if convID == "" {
		return httpx.BadRequest("conversation_id required")
	}
	tenantID := httpx.TenantID(ctx)
	return s.tenant(ctx, func(tx pgx.Tx) error {
		ct, qerr := tx.Exec(ctx, `
			delete from agent_conversations
			where id=$1 and tenant_id=$2 and user_id=nullif($3,'')::uuid`,
			convID, tenantID, httpx.UserID(ctx))
		if qerr != nil {
			return qerr
		}
		if ct.RowsAffected() == 0 {
			return httpx.NotFound("conversation not found")
		}
		return audit.Write(ctx, tx, tenantID, "agent.conversation.delete", "agent_conversation", convID, nil, nil)
	})
}

// ListMessages returns messages in one conversation.
func (s *Service) ListMessages(ctx context.Context, convID string, limit int) ([]Message, error) {
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	tenantID := httpx.TenantID(ctx)
	out := []Message{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, role, body, tool_calls, created_at::text from agent_messages
			where tenant_id=$1 and conversation_id=$2
			order by created_at limit $3`, tenantID, convID, limit)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var m Message
			var tc []byte
			if err := rows.Scan(&m.ID, &m.Role, &m.Body, &tc, &m.CreatedAt); err != nil {
				return err
			}
			_ = json.Unmarshal(tc, &m.ToolCalls)
			out = append(out, m)
		}
		return rows.Err()
	})
	return out, err
}

func (s *Service) addMessage(ctx context.Context, tx pgx.Tx, convID, role, body string, toolCalls any) (Message, error) {
	tc, _ := json.Marshal(toolCalls)
	var m Message
	err := tx.QueryRow(ctx, `
		insert into agent_messages (tenant_id, conversation_id, role, body, tool_calls)
		values ($1,$2,$3,$4,$5) returning id, created_at::text`,
		httpx.TenantID(ctx), convID, role, body, tc).Scan(&m.ID, &m.CreatedAt)
	m.Role, m.Body, m.ToolCalls = role, body, toolCalls
	if err == nil {
		_, _ = tx.Exec(ctx, `update agent_conversations set updated_at=now() where id=$1 and tenant_id=$2`, convID, httpx.TenantID(ctx))
	}
	return m, err
}

// SendMessage stores the user text, then replies. With an LLM key the
// model proposes tool calls. Without a key the agent answers from
// detectors and memory, and drafts nothing. Proposed writes go to the
// approvals queue as draft actions, never straight to business data.
func (s *Service) SendMessage(ctx context.Context, convID, text string) (Message, []ActionView, error) {
	text = strings.TrimSpace(text)
	if convID == "" || text == "" {
		return Message{}, nil, httpx.BadRequest("conversation_id and text required")
	}
	if len(text) > 20000 {
		return Message{}, nil, httpx.BadRequest("text too long")
	}
	// Verify the conversation belongs to this user and tenant.
	var exists bool
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `
			select exists(select 1 from agent_conversations
			where id=$1 and tenant_id=$2 and user_id=nullif($3,'')::uuid)`,
			convID, httpx.TenantID(ctx), httpx.UserID(ctx)).Scan(&exists)
	})
	if err != nil {
		return Message{}, nil, err
	}
	if !exists {
		return Message{}, nil, httpx.NotFound("conversation not found")
	}
	// History for context.
	hist, _ := s.ListMessages(ctx, convID, 20)
	chatHist := make([]ChatMessage, 0, len(hist))
	for _, h := range hist {
		chatHist = append(chatHist, ChatMessage{Role: h.Role, Body: h.Body})
	}
	// Store user message.
	var userMsg Message
	err = s.tenant(ctx, func(tx pgx.Tx) error {
		m, merr := s.addMessage(ctx, tx, convID, "user", text, []any{})
		userMsg = m
		return merr
	})
	if err != nil {
		return Message{}, nil, err
	}
	_ = userMsg

	runID, _ := s.StartRun(ctx, "", "chat: "+truncate(text, 80))

	cc := s.BuildChatContext(ctx, text)
	learned := ""
	if isInstructionLike(text) && !isQuestionLike(text) {
		body := text
		lowerText := strings.ToLower(body)
		if rest, ok := strings.CutPrefix(lowerText, "remember"); ok {
			rest = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(rest), ":"))
			if rest != "" {
				body = strings.TrimSpace(text[len(text)-len(rest):])
			}
		}
		if _, merr := s.CreateMemory(ctx, Memory{UserID: httpx.UserID(ctx), Kind: memoryKind(body), Body: body, Source: "chat"}); merr == nil {
			learned = body
		}
	}
	replyText := ""
	var calls []ToolCall
	mode := "brain"
	if s.LLM != nil && s.LLM.Enabled() {
		reply, lerr := s.LLM.ChatWithContext(ctx, chatHist, text, cc.summary())
		if lerr == nil {
			replyText = reply.Text
			calls = reply.ToolCalls
			mode = "llm"
		}
	}
	if replyText == "" {
		replyText = answerWithoutModel(text, cc, learned)
	} else if learned != "" {
		replyText = "Got it. I saved that: " + truncate(learned, 300) + "\n" + replyText
	}
	actions := []ActionView{}
	toolRefs := []map[string]any{}
	for _, tc := range calls {
		act, perr := s.Propose(ctx, runID, tc.ToolKey, tc.Payload, tc.AmountCents)
		if perr != nil {
			continue
		}
		actions = append(actions, act)
		toolRefs = append(toolRefs, map[string]any{
			"action_id": act.ID, "tool_key": act.ToolKey, "risk": act.Risk, "status": act.Status,
		})
	}
	if len(actions) > 0 {
		replyText += " I prepared " + itoa(len(actions)) + " draft(s) for your approval in the Approvals queue."
	}
	var replyMsg Message
	err = s.tenant(ctx, func(tx pgx.Tx) error {
		m, merr := s.addMessage(ctx, tx, convID, "agent", replyText, toolRefs)
		replyMsg = m
		if merr != nil {
			return merr
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "agent.chat.send", "agent_conversation", convID, nil,
			map[string]any{"mode": mode, "drafts": len(actions)})
	})
	if err != nil {
		return Message{}, nil, err
	}
	_ = s.FinishRun(ctx, runID, "done", 0, 0)
	return replyMsg, actions, nil
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	d := ""
	for n > 0 {
		d = string(rune('0'+n%10)) + d
		n /= 10
	}
	return d
}
