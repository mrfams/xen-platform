package agents

import (
	"context"
	"fmt"
	"strings"

	"flow/api/internal/httpx"
)

// ChatContext is everything the agent sees before it answers one message:
// what it learned, what the company documents say, what it found today,
// and what drafts wait. The model reads it when a key exists. Without a
// key, the same context drives plain rule-based answers that still use
// real company data, never canned sentences.
type ChatContext struct {
	Memories  []Memory
	Knowledge []map[string]any
	Findings  []Finding
	Pending   []ActionView
}

// contextWords takes the words of a message that are worth searching
// with: long enough, not stop words. Plain English, no magic phrases.
func contextWords(text string) []string {
	stop := map[string]bool{
		"the": true, "and": true, "for": true, "you": true, "what": true,
		"when": true, "how": true, "about": true, "should": true, "does": true,
		"have": true, "with": true, "this": true, "that": true, "please": true,
		"need": true, "needs": true, "want": true, "tell": true, "show": true,
		"are": true, "our": true,
	}
	seen := map[string]bool{}
	var out []string
	for _, w := range strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-')
	}) {
		if len(w) < 4 || stop[w] || seen[w] {
			continue
		}
		seen[w] = true
		out = append(out, w)
	}
	return out
}

// isInstructionLike reports whether a message sounds like a standing
// instruction a person would teach the agent, in any normal wording:
// rules with always/never/must/only, company facts, set/use/keep verbs.
func isInstructionLike(text string) bool {
	lower := strings.ToLower(text)
	markers := []string{
		"always", "never", "must", "only after", "only when", "only if",
		"should be", "we pay", "we use", "we keep", "we never", "we always",
		"set ", "use ", "keep ", "pay day", "policy is", "rule is",
		"is the", "are the", "needs approval", "need approval",
		"needs sign-off", "need sign-off", "no one", "everyone",
	}
	for _, m := range markers {
		if strings.Contains(lower, m) {
			return true
		}
	}
	// A plain declarative sentence with no question mark usually teaches.
	if !strings.HasSuffix(strings.TrimSpace(text), "?") && !isQuestionLike(text) && len(strings.Fields(text)) >= 6 {
		return true
	}
	return false
}

// isQuestionLike reports whether a message asks for an answer.
func isQuestionLike(text string) bool {
	lower := strings.ToLower(strings.TrimSpace(text))
	for _, p := range []string{"what", "when", "how", "why", "who", "where", "which", "can you", "do we", "is there", "any "} {
		if strings.HasPrefix(lower, p) {
			return true
		}
	}
	return strings.HasSuffix(lower, "?")
}

// memoryKind guesses the kind of a learned sentence.
func memoryKind(text string) string {
	lower := strings.ToLower(text)
	for _, w := range []string{"never", "always", "must", "only", "no longer", "instead", "not "} {
		if strings.Contains(lower, w) {
			return "preference"
		}
	}
	if strings.Contains(lower, "pay") || strings.Contains(lower, "day") || strings.Contains(lower, "is ") {
		return "fact"
	}
	return "fact"
}

// BuildChatContext gathers memories, knowledge excerpts, findings, and
// pending drafts for the current tenant. Word search per topic word.
func (s *Service) BuildChatContext(ctx context.Context, text string) ChatContext {
	words := contextWords(text)
	var cc ChatContext

	seenMem := map[string]bool{}
	for _, w := range words {
		if len(cc.Memories) >= 8 {
			break
		}
		ms, _ := s.SearchMemories(ctx, w, 5)
		for _, m := range ms {
			if !seenMem[m.ID] {
				seenMem[m.ID] = true
				cc.Memories = append(cc.Memories, m)
			}
		}
	}
	if len(cc.Memories) == 0 {
		ms, _ := s.ListMemories(ctx, httpx.UserID(ctx), 5)
		cc.Memories = append(cc.Memories, ms...)
	}

	seenDoc := map[string]bool{}
	for _, w := range words {
		if len(cc.Knowledge) >= 4 {
			break
		}
		ks, _ := s.SearchKnowledge(ctx, w, 3)
		for _, k := range ks {
			id, _ := k["id"].(string)
			if !seenDoc[id] {
				seenDoc[id] = true
				cc.Knowledge = append(cc.Knowledge, k)
			}
		}
	}

	fs, _ := s.RunDetectorsAll(ctx)
	cc.Findings = fs
	ps, _ := s.ListPending(ctx, 10, 0)
	cc.Pending = ps
	return cc
}

// summary renders the context as plain text for the model system prompt.
func (cc ChatContext) summary() string {
	var b strings.Builder
	if len(cc.Memories) > 0 {
		b.WriteString("Learned facts about this company:\n")
		for _, m := range cc.Memories {
			b.WriteString("- " + truncate(m.Body, 300) + "\n")
		}
	}
	if len(cc.Knowledge) > 0 {
		b.WriteString("Company documents (excerpts):\n")
		for _, k := range cc.Knowledge {
			title, _ := k["title"].(string)
			ex, _ := k["excerpt"].(string)
			b.WriteString("- " + title + ": " + truncate(ex, 300) + "\n")
		}
	}
	if len(cc.Findings) > 0 {
		b.WriteString("Found today:\n")
		for _, f := range cc.Findings {
			b.WriteString("- " + f.Detail + "\n")
		}
	}
	if len(cc.Pending) > 0 {
		b.WriteString(fmt.Sprintf("Drafts waiting for approval: %d\n", len(cc.Pending)))
	}
	return b.String()
}

// answerWithoutModel answers from real context when no model key exists.
// It follows the shape of the message: teach, ask, or general check.
func answerWithoutModel(text string, cc ChatContext, learned string) string {
	var b strings.Builder

	if learned != "" {
		fmt.Fprintf(&b, "Got it. I saved that: %s\n", truncate(learned, 300))
	}

	// Recall: a question that matches a memory or document gets it back.
	if isQuestionLike(text) {
		if len(cc.Memories) > 0 {
			b.WriteString("From what I learned about your company:\n")
			for _, m := range cc.Memories {
				b.WriteString("- " + truncate(m.Body, 300) + "\n")
			}
		}
		for _, k := range cc.Knowledge {
			title, _ := k["title"].(string)
			ex, _ := k["excerpt"].(string)
			fmt.Fprintf(&b, "From %s: %s\n", title, truncate(ex, 300))
		}
		if b.Len() > 0 {
			return strings.TrimSpace(b.String())
		}
	}

	// General check: lead with today's real findings and waiting drafts.
	if len(cc.Findings) > 0 {
		b.WriteString("Here is what I found today:\n")
		for _, f := range cc.Findings {
			b.WriteString("- " + f.Detail + "\n")
		}
	} else if learned == "" {
		b.WriteString("I checked. I found nothing that needs fixing today.\n")
	}
	if len(cc.Pending) > 0 {
		fmt.Fprintf(&b, "%d draft(s) wait for your decision in Approvals.\n", len(cc.Pending))
	}
	if learned == "" && !isQuestionLike(text) && len(cc.Findings) == 0 && len(cc.Pending) == 0 {
		b.WriteString("Ask me about pay dates, leave, documents, or rules you taught me. " +
			"Tell me how your company works and I will keep it in memory. " +
			"I never move money without your approval.")
	}
	return strings.TrimSpace(b.String())
}
