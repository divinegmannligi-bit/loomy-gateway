package protocol

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"loomy-gateway/internal/loomy"
)

// ResponsesToOpenAI translates an OpenAI Responses API (/v1/responses) request into /v1/chat/completions.
func ResponsesToOpenAI(req map[string]any) map[string]any {
	messages := make([]map[string]any, 0)

	if inst, _ := req["instructions"].(string); strings.TrimSpace(inst) != "" {
		messages = append(messages, map[string]any{"role": "system", "content": inst})
	}

	switch inp := req["input"].(type) {
	case string:
		if inp != "" {
			messages = append(messages, map[string]any{"role": "user", "content": inp})
		}
	case []any:
		for _, itemAny := range inp {
			item, ok := itemAny.(map[string]any)
			if !ok {
				continue
			}
			itemType, _ := item["type"].(string)
			if itemType == "function_call_output" {
				callID, _ := item["call_id"].(string)
				outStr, _ := item["output"].(string)
				messages = append(messages, map[string]any{
					"role":         "tool",
					"tool_call_id": callID,
					"content":      outStr,
				})
				continue
			}
			role, _ := item["role"].(string)
			if role == "" {
				role = "user"
			}
			if role == "developer" {
				role = "system"
			}
			content := item["content"]
			if s, ok := content.(string); ok {
				messages = append(messages, map[string]any{"role": role, "content": s})
				continue
			}
			if blocks, ok := content.([]any); ok {
				var parts []string
				for _, bAny := range blocks {
					if b, ok := bAny.(map[string]any); ok {
						if txt, _ := b["text"].(string); txt != "" {
							parts = append(parts, txt)
						}
					} else if s, ok := bAny.(string); ok && s != "" {
						parts = append(parts, s)
					}
				}
				if len(parts) > 0 {
					messages = append(messages, map[string]any{"role": role, "content": strings.Join(parts, "\n")})
				}
			}
		}
	}

	stream, _ := req["stream"].(bool)
	out := map[string]any{
		"model":    req["model"],
		"messages": messages,
		"stream":   stream,
	}
	if v, ok := req["max_output_tokens"]; ok && v != nil {
		out["max_tokens"] = v
	}
	for _, k := range []string{"temperature", "top_p"} {
		if v, ok := req[k]; ok && v != nil {
			out[k] = v
		}
	}
	if toolsAny, ok := req["tools"].([]any); ok && len(toolsAny) > 0 {
		var tools []map[string]any
		for _, tAny := range toolsAny {
			t, ok := tAny.(map[string]any)
			if !ok {
				continue
			}
			if t["type"] == "function" {
				if fn, ok := t["function"].(map[string]any); ok {
					tools = append(tools, map[string]any{"type": "function", "function": fn})
				} else if name, _ := t["name"].(string); name != "" {
					desc, _ := t["description"].(string)
					params := t["parameters"]
					if params == nil {
						params = map[string]any{"type": "object", "properties": map[string]any{}}
					}
					tools = append(tools, map[string]any{
						"type": "function",
						"function": map[string]any{
							"name":        name,
							"description": desc,
							"parameters":  params,
						},
					})
				}
			}
		}
		if len(tools) > 0 {
			out["tools"] = tools
		}
	}
	return out
}

// OpenAIToResponses translates a non-streaming Chat Completion into an OpenAI Responses object.
func OpenAIToResponses(obj map[string]any, model string) map[string]any {
	var choice map[string]any
	if choices, ok := obj["choices"].([]any); ok && len(choices) > 0 {
		choice, _ = choices[0].(map[string]any)
	}
	msg, _ := choice["message"].(map[string]any)
	text, _ := msg["content"].(string)
	reasoning, _ := msg["reasoning_content"].(string)
	usage := loomy.ExtractUsageFromMap(obj)

	respID := "resp_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:24]
	msgID := "msg_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:24]

	output := make([]map[string]any, 0)
	if reasoning != "" {
		output = append(output, map[string]any{
			"id":      "rs_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:16],
			"type":    "reasoning",
			"summary": []map[string]any{{"type": "summary_text", "text": reasoning}},
		})
	}
	if text != "" {
		output = append(output, map[string]any{
			"id":     msgID,
			"type":   "message",
			"role":   "assistant",
			"status": "completed",
			"content": []map[string]any{{
				"type":        "output_text",
				"text":        text,
				"annotations": []any{},
			}},
		})
	}
	if calls, ok := msg["tool_calls"].([]any); ok {
		for _, cAny := range calls {
			call, ok := cAny.(map[string]any)
			if !ok {
				continue
			}
			fn, _ := call["function"].(map[string]any)
			callID, _ := call["id"].(string)
			name, _ := fn["name"].(string)
			args, _ := fn["arguments"].(string)
			output = append(output, map[string]any{
				"id":        "fc_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:16],
				"type":      "function_call",
				"call_id":   callID,
				"name":      name,
				"arguments": args,
				"status":    "completed",
			})
		}
	}

	return map[string]any{
		"id":          respID,
		"object":      "response",
		"created_at":  time.Now().Unix(),
		"status":      "completed",
		"model":       model,
		"output":      output,
		"output_text": text,
		"usage": map[string]any{
			"input_tokens":    usage.PromptTokens,
			"output_tokens":   usage.CompletionTokens,
			"total_tokens":    usage.PromptTokens + usage.CompletionTokens,
			"points_consumed": usage.PointsConsumed,
		},
	}
}

// ResponsesStreamTranslator converts OpenAI Chat SSE chunks into OpenAI Responses API SSE events.
type ResponsesStreamTranslator struct {
	Model      string
	ResponseID string
	ItemID     string
	Usage      loomy.UsageStats

	fullText  strings.Builder
	itemAdded bool
}

func NewResponsesStreamTranslator(model string) *ResponsesStreamTranslator {
	return &ResponsesStreamTranslator{
		Model:      model,
		ResponseID: "resp_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:24],
		ItemID:     "msg_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:24],
	}
}

func (r *ResponsesStreamTranslator) Start() []SSEEvent {
	return []SSEEvent{{
		Event: "response.created",
		Data: map[string]any{
			"type": "response.created",
			"response": map[string]any{
				"id":         r.ResponseID,
				"object":     "response",
				"created_at": time.Now().Unix(),
				"status":     "in_progress",
				"model":      r.Model,
				"output":     []any{},
			},
		},
	}}
}

func (r *ResponsesStreamTranslator) Feed(obj map[string]any) ([]SSEEvent, bool) {
	u := loomy.ExtractUsageFromMap(obj)
	if u.PromptTokens > 0 {
		r.Usage.PromptTokens = u.PromptTokens
	}
	if u.CompletionTokens > 0 {
		r.Usage.CompletionTokens = u.CompletionTokens
	}
	if u.ReasoningTokens > 0 {
		r.Usage.ReasoningTokens = u.ReasoningTokens
	}
	if u.PointsConsumed > 0 {
		r.Usage.PointsConsumed = u.PointsConsumed
	}

	choices, _ := obj["choices"].([]any)
	if len(choices) == 0 {
		return nil, false
	}
	ch, _ := choices[0].(map[string]any)
	delta, _ := ch["delta"].(map[string]any)
	text, _ := delta["content"].(string)
	if text == "" {
		return nil, false
	}

	var out []SSEEvent
	if !r.itemAdded {
		r.itemAdded = true
		out = append(out, SSEEvent{
			Event: "response.output_item.added",
			Data: map[string]any{
				"type":         "response.output_item.added",
				"output_index": 0,
				"item": map[string]any{
					"id":      r.ItemID,
					"type":    "message",
					"role":    "assistant",
					"status":  "in_progress",
					"content": []any{},
				},
			},
		})
	}
	r.fullText.WriteString(text)
	out = append(out, SSEEvent{
		Event: "response.output_text.delta",
		Data: map[string]any{
			"type":          "response.output_text.delta",
			"item_id":       r.ItemID,
			"output_index":  0,
			"content_index": 0,
			"delta":         text,
		},
	})
	return out, true
}

func (r *ResponsesStreamTranslator) Finish() []SSEEvent {
	txt := r.fullText.String()
	var out []SSEEvent
	if r.itemAdded {
		out = append(out, SSEEvent{
			Event: "response.output_text.done",
			Data: map[string]any{
				"type":          "response.output_text.done",
				"item_id":       r.ItemID,
				"output_index":  0,
				"content_index": 0,
				"text":          txt,
			},
		})
	}
	out = append(out, SSEEvent{
		Event: "response.completed",
		Data: map[string]any{
			"type": "response.completed",
			"response": map[string]any{
				"id":          r.ResponseID,
				"object":      "response",
				"created_at":  time.Now().Unix(),
				"status":      "completed",
				"model":       r.Model,
				"output_text": txt,
				"output": []map[string]any{{
					"id":     r.ItemID,
					"type":   "message",
					"role":   "assistant",
					"status": "completed",
					"content": []map[string]any{{
						"type":        "output_text",
						"text":        txt,
						"annotations": []any{},
					}},
				}},
				"usage": map[string]any{
					"input_tokens":    r.Usage.PromptTokens,
					"output_tokens":   r.Usage.CompletionTokens,
					"total_tokens":    r.Usage.PromptTokens + r.Usage.CompletionTokens,
					"points_consumed": r.Usage.PointsConsumed,
				},
			},
		},
	})
	return out
}

func FormatJSONEvent(ev SSEEvent) string {
	b, _ := json.Marshal(ev.Data)
	return fmt.Sprintf("event: %s\ndata: %s\n\n", ev.Event, string(b))
}
