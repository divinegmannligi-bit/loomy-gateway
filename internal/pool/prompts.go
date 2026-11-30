package pool

import (
	"fmt"
	"path"
	"strings"

	"loomy-gateway/internal/db"
)

// ReloadModelPrompts refreshes the in-memory model prompt rules cache.
func (m *Manager) ReloadModelPrompts() error {
	list, err := m.store.ListModelPrompts()
	if err != nil {
		return err
	}
	m.mu.Lock()
	m.prompts = list
	m.mu.Unlock()
	return nil
}

// MatchModelPrompt finds the highest-priority enabled prompt rule for (requestedModel, actualModel).
// Priority:
//  1. Exact match on requestedModel
//  2. Exact match on actualModel
//  3. Longest glob wildcard match (e.g. "claude-*", "qwen*") on requestedModel or actualModel
//  4. Global catch-all "*"
func (m *Manager) MatchModelPrompt(requestedModel, actualModel string) *db.ModelPrompt {
	m.mu.RLock()
	rules := make([]db.ModelPrompt, len(m.prompts))
	copy(rules, m.prompts)
	m.mu.RUnlock()

	reqLow := strings.ToLower(strings.TrimSpace(requestedModel))
	actLow := strings.ToLower(strings.TrimSpace(actualModel))

	var exactReq, exactAct, bestGlob, catchAll *db.ModelPrompt
	bestGlobLen := -1

	for i := range rules {
		r := rules[i]
		if !r.Enabled || strings.TrimSpace(r.SystemPrompt) == "" {
			continue
		}
		pat := strings.ToLower(strings.TrimSpace(r.ModelPattern))
		if pat == "" {
			continue
		}
		if pat == "*" {
			cp := r
			catchAll = &cp
			continue
		}
		if !strings.ContainsAny(pat, "*?[") {
			if reqLow != "" && pat == reqLow {
				cp := r
				exactReq = &cp
				continue
			}
			if actLow != "" && pat == actLow {
				cp := r
				exactAct = &cp
				continue
			}
			continue
		}
		matched := false
		if reqLow != "" {
			if ok, _ := path.Match(pat, reqLow); ok {
				matched = true
			}
		}
		if !matched && actLow != "" {
			if ok, _ := path.Match(pat, actLow); ok {
				matched = true
			}
		}
		if matched && len(pat) > bestGlobLen {
			cp := r
			bestGlob = &cp
			bestGlobLen = len(pat)
		}
	}

	if exactReq != nil {
		return exactReq
	}
	if exactAct != nil {
		return exactAct
	}
	if bestGlob != nil {
		return bestGlob
	}
	return catchAll
}

// InjectModelPrompt mutates an OpenAI chat completions request map by injecting the matched system prompt.
// Supports string messages as well as structured content arrays.
func (m *Manager) InjectModelPrompt(req map[string]any, requestedModel, actualModel string) *db.ModelPrompt {
	if req == nil {
		return nil
	}
	rule := m.MatchModelPrompt(requestedModel, actualModel)
	if rule == nil {
		return nil
	}

	promptText := strings.TrimSpace(rule.SystemPrompt)
	if promptText == "" {
		return nil
	}

	// Normalize messages to []map[string]any regardless of whether it came from JSON unmarshal ([]any) or internal translator ([]map[string]any)
	var msgs []map[string]any
	switch raw := req["messages"].(type) {
	case []map[string]any:
		msgs = make([]map[string]any, len(raw))
		copy(msgs, raw)
	case []any:
		msgs = make([]map[string]any, 0, len(raw))
		for _, item := range raw {
			if mm, ok := item.(map[string]any); ok {
				msgs = append(msgs, mm)
			}
		}
	default:
		msgs = make([]map[string]any, 0, 1)
	}

	// Locate existing system/developer message(s)
	sysIdx := -1
	for i, msg := range msgs {
		role, _ := msg["role"].(string)
		if strings.EqualFold(role, "system") || strings.EqualFold(role, "developer") {
			sysIdx = i
			break
		}
	}

	switch rule.InjectMode {
	case "replace":
		filtered := make([]map[string]any, 0, len(msgs)+1)
		filtered = append(filtered, map[string]any{
			"role":    "system",
			"content": promptText,
		})
		for _, msg := range msgs {
			role, _ := msg["role"].(string)
			if strings.EqualFold(role, "system") || strings.EqualFold(role, "developer") {
				continue
			}
			filtered = append(filtered, msg)
		}
		msgs = filtered

	case "append":
		if sysIdx >= 0 {
			existing := extractMsgText(msgs[sysIdx]["content"])
			if existing != "" {
				msgs[sysIdx]["content"] = existing + "\n\n" + promptText
			} else {
				msgs[sysIdx]["content"] = promptText
			}
		} else {
			msgs = append([]map[string]any{{"role": "system", "content": promptText}}, msgs...)
		}

	default: // prepend
		if sysIdx >= 0 {
			existing := extractMsgText(msgs[sysIdx]["content"])
			if existing != "" {
				msgs[sysIdx]["content"] = promptText + "\n\n" + existing
			} else {
				msgs[sysIdx]["content"] = promptText
			}
		} else {
			msgs = append([]map[string]any{{"role": "system", "content": promptText}}, msgs...)
		}
	}

	req["messages"] = msgs
	return rule
}

func extractMsgText(content any) string {
	switch c := content.(type) {
	case string:
		return strings.TrimSpace(c)
	case []any:
		var parts []string
		for _, item := range c {
			if b, ok := item.(map[string]any); ok {
				if t, _ := b["text"].(string); strings.TrimSpace(t) != "" {
					parts = append(parts, strings.TrimSpace(t))
				}
			} else if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
				parts = append(parts, strings.TrimSpace(s))
			}
		}
		return strings.Join(parts, "\n")
	case nil:
		return ""
	default:
		return strings.TrimSpace(fmt.Sprint(c))
	}
}
