package protocol

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"loomy-gateway/internal/loomy"
)

func blocksToText(content any) string {
	switch c := content.(type) {
	case string:
		return c
	case []any:
		parts := make([]string, 0, len(c))
		for _, item := range c {
			switch b := item.(type) {
			case string:
				if b != "" {
					parts = append(parts, b)
				}
			case map[string]any:
				typ, _ := b["type"].(string)
				switch typ {
				case "text":
					if t, _ := b["text"].(string); t != "" {
						parts = append(parts, t)
					}
				case "tool_result":
					if t := blocksToText(b["content"]); t != "" {
						parts = append(parts, t)
					}
				}
			}
		}
		return strings.Join(parts, "\n")
	case nil:
		return ""
	default:
		return fmt.Sprint(c)
	}
}

// AnthropicToOpenAI translates an Anthropic /v1/messages request into OpenAI /v1/chat/completions payload.
func AnthropicToOpenAI(req map[string]any) map[string]any {
	messages := make([]map[string]any, 0)

	if sys, ok := req["system"]; ok && sys != nil {
		if txt := blocksToText(sys); txt != "" {
			messages = append(messages, map[string]any{"role": "system", "content": txt})
		}
	}

	rawMsgs, _ := req["messages"].([]any)
	for _, mAny := range rawMsgs {
		msg, ok := mAny.(map[string]any)
		if !ok {
			continue
		}
		role, _ := msg["role"].(string)
		content := msg["content"]
		if s, ok := content.(string); ok {
			messages = append(messages, map[string]any{"role": role, "content": s})
			continue
		}

		blocks, _ := content.([]any)
		var texts []string
		var toolCalls []map[string]any
		var toolMessages []map[string]any

		for _, bAny := range blocks {
			b, ok := bAny.(map[string]any)
			if !ok {
				continue
			}
			kind, _ := b["type"].(string)
			switch kind {
			case "text":
				if t, _ := b["text"].(string); t != "" {
					texts = append(texts, t)
				}
			case "tool_use":
				callID, _ := b["id"].(string)
				if callID == "" {
					callID = "call_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:12]
				}
				name, _ := b["name"].(string)
				inputObj := b["input"]
				if inputObj == nil {
					inputObj = map[string]any{}
				}
				argsBytes, _ := json.Marshal(inputObj)
				toolCalls = append(toolCalls, map[string]any{
					"id":   callID,
					"type": "function",
					"function": map[string]any{
						"name":      name,
						"arguments": string(argsBytes),
					},
				})
			case "tool_result":
				toolUseID, _ := b["tool_use_id"].(string)
				toolMessages = append(toolMessages, map[string]any{
					"role":         "tool",
					"tool_call_id": toolUseID,
					"content":      blocksToText(b["content"]),
				})
			}
		}

		if len(texts) > 0 || len(toolCalls) > 0 {
			outMsg := map[string]any{"role": role}
			joined := strings.Join(texts, "\n")
			if joined != "" {
				outMsg["content"] = joined
			} else {
				outMsg["content"] = nil
			}
			if len(toolCalls) > 0 {
				outMsg["tool_calls"] = toolCalls
			}
			messages = append(messages, outMsg)
		}
		messages = append(messages, toolMessages...)
	}

	stream, _ := req["stream"].(bool)
	out := map[string]any{
		"model":    req["model"],
		"messages": messages,
		"stream":   stream,
	}
	for _, k := range []string{"max_tokens", "temperature", "top_p"} {
		if v, ok := req[k]; ok && v != nil {
			out[k] = v
		}
	}
	if stops, ok := req["stop_sequences"]; ok && stops != nil {
		out["stop"] = stops
	}
	if toolsAny, ok := req["tools"].([]any); ok && len(toolsAny) > 0 {
		tools := make([]map[string]any, 0, len(toolsAny))
		for _, tAny := range toolsAny {
			t, ok := tAny.(map[string]any)
			if !ok {
				continue
			}
			name, _ := t["name"].(string)
			if name == "" {
				continue
			}
			desc, _ := t["description"].(string)
			schema := t["input_schema"]
			if schema == nil {
				schema = map[string]any{"type": "object", "properties": map[string]any{}}
			}
			tools = append(tools, map[string]any{
				"type": "function",
				"function": map[string]any{
					"name":        name,
					"description": desc,
					"parameters":  schema,
				},
			})
		}
		if len(tools) > 0 {
			out["tools"] = tools
		}
	}
	if choice, ok := req["tool_choice"].(map[string]any); ok {
		typ, _ := choice["type"].(string)
		switch typ {
		case "auto":
			out["tool_choice"] = "auto"
		case "any":
			out["tool_choice"] = "required"
		case "tool":
			if name, _ := choice["name"].(string); name != "" {
				out["tool_choice"] = map[string]any{
					"type":     "function",
					"function": map[string]any{"name": name},
				}
			}
		}
	}
	return out
}

// OpenAIToAnthropic translates a non-streaming OpenAI Chat Completion into an Anthropic Message.
func OpenAIToAnthropic(obj map[string]any, model string) map[string]any {
	var choice map[string]any
	if choices, ok := obj["choices"].([]any); ok && len(choices) > 0 {
		choice, _ = choices[0].(map[string]any)
	}
	msg, _ := choice["message"].(map[string]any)

	content := make([]map[string]any, 0)
	if reasoning, _ := msg["reasoning_content"].(string); reasoning != "" {
		content = append(content, map[string]any{
			"type":      "thinking",
			"thinking":  reasoning,
			"signature": "",
		})
	}
	if text, _ := msg["content"].(string); text != "" {
		content = append(content, map[string]any{
			"type": "text",
			"text": text,
		})
	}
	if calls, ok := msg["tool_calls"].([]any); ok {
		for _, cAny := range calls {
			call, ok := cAny.(map[string]any)
			if !ok {
				continue
			}
			fn, _ := call["function"].(map[string]any)
			argStr, _ := fn["arguments"].(string)
			var args any = map[string]any{}
			if argStr != "" {
				var parsed any
				if err := json.Unmarshal([]byte(argStr), &parsed); err == nil {
					args = parsed
				}
			}
			callID, _ := call["id"].(string)
			if callID == "" {
				callID = "call_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:12]
			}
			name, _ := fn["name"].(string)
			content = append(content, map[string]any{
				"type":  "tool_use",
				"id":    callID,
				"name":  name,
				"input": args,
			})
		}
	}

	finish, _ := choice["finish_reason"].(string)
	stopReason := mapFinishReason(finish)
	usage := loomy.ExtractUsageFromMap(obj)
	msgID, _ := obj["id"].(string)
	if msgID == "" {
		msgID = "msg_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:24]
	}
	return map[string]any{
		"id":            msgID,
		"type":          "message",
		"role":          "assistant",
		"model":         model,
		"content":       content,
		"stop_reason":   stopReason,
		"stop_sequence": nil,
		"usage": map[string]any{
			"input_tokens":  usage.PromptTokens,
			"output_tokens": usage.CompletionTokens,
		},
	}
}

func mapFinishReason(finish string) string {
	switch finish {
	case "length":
		return "max_tokens"
	case "tool_calls":
		return "tool_use"
	default:
		return "end_turn"
	}
}

type SSEEvent struct {
	Event string
	Data  map[string]any
}

// StreamTranslator converts OpenAI streaming chunks into Anthropic SSE events.
type StreamTranslator struct {
	Model        string
	MessageID    string
	Usage        loomy.UsageStats
	FinishReason string

	nextIndex  int
	thinkOpen  bool
	thinkIndex int
	textOpen   bool
	textIndex  int
}

func NewStreamTranslator(model string) *StreamTranslator {
	return &StreamTranslator{
		Model:     model,
		MessageID: "msg_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:24],
	}
}

func (s *StreamTranslator) Start() []SSEEvent {
	return []SSEEvent{{
		Event: "message_start",
		Data: map[string]any{
			"type": "message_start",
			"message": map[string]any{
				"id":            s.MessageID,
				"type":          "message",
				"role":          "assistant",
				"model":         s.Model,
				"content":       []any{},
				"stop_reason":   nil,
				"stop_sequence": nil,
				"usage":         map[string]any{"input_tokens": 0, "output_tokens": 0},
			},
		},
	}}
}

func (s *StreamTranslator) Feed(obj map[string]any) []SSEEvent {
	u := loomy.ExtractUsageFromMap(obj)
	if u.PromptTokens > 0 {
		s.Usage.PromptTokens = u.PromptTokens
	}
	if u.CompletionTokens > 0 {
		s.Usage.CompletionTokens = u.CompletionTokens
	}
	if u.ReasoningTokens > 0 {
		s.Usage.ReasoningTokens = u.ReasoningTokens
	}
	if u.PointsConsumed > 0 {
		s.Usage.PointsConsumed = u.PointsConsumed
	}

	choices, _ := obj["choices"].([]any)
	if len(choices) == 0 {
		return nil
	}
	choice, _ := choices[0].(map[string]any)
	delta, _ := choice["delta"].(map[string]any)

	var out []SSEEvent

	if thinking, _ := delta["reasoning_content"].(string); thinking != "" {
		if !s.thinkOpen {
			s.thinkOpen = true
			s.thinkIndex = s.nextIndex
			s.nextIndex++
			out = append(out, SSEEvent{
				Event: "content_block_start",
				Data: map[string]any{
					"type":          "content_block_start",
					"index":         s.thinkIndex,
					"content_block": map[string]any{"type": "thinking", "thinking": ""},
				},
			})
		}
		out = append(out, SSEEvent{
			Event: "content_block_delta",
			Data: map[string]any{
				"type":  "content_block_delta",
				"index": s.thinkIndex,
				"delta": map[string]any{"type": "thinking_delta", "thinking": thinking},
			},
		})
	}

	if text, _ := delta["content"].(string); text != "" {
		if s.thinkOpen {
			s.thinkOpen = false
			out = append(out, SSEEvent{
				Event: "content_block_stop",
				Data:  map[string]any{"type": "content_block_stop", "index": s.thinkIndex},
			})
		}
		if !s.textOpen {
			s.textOpen = true
			s.textIndex = s.nextIndex
			s.nextIndex++
			out = append(out, SSEEvent{
				Event: "content_block_start",
				Data: map[string]any{
					"type":          "content_block_start",
					"index":         s.textIndex,
					"content_block": map[string]any{"type": "text", "text": ""},
				},
			})
		}
		out = append(out, SSEEvent{
			Event: "content_block_delta",
			Data: map[string]any{
				"type":  "content_block_delta",
				"index": s.textIndex,
				"delta": map[string]any{"type": "text_delta", "text": text},
			},
		})
	}

	if calls, ok := delta["tool_calls"].([]any); ok && len(calls) > 0 {
		if s.thinkOpen {
			s.thinkOpen = false
			out = append(out, SSEEvent{
				Event: "content_block_stop",
				Data:  map[string]any{"type": "content_block_stop", "index": s.thinkIndex},
			})
		}
		if s.textOpen {
			s.textOpen = false
			out = append(out, SSEEvent{
				Event: "content_block_stop",
				Data:  map[string]any{"type": "content_block_stop", "index": s.textIndex},
			})
		}
		for _, cAny := range calls {
			call, ok := cAny.(map[string]any)
			if !ok {
				continue
			}
			fn, _ := call["function"].(map[string]any)
			name, _ := fn["name"].(string)
			if name == "" {
				continue
			}
			argStr, _ := fn["arguments"].(string)
			if argStr == "" {
				argStr = "{}"
			}
			callID, _ := call["id"].(string)
			if callID == "" {
				callID = "call_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:12]
			}
			idx := s.nextIndex
			s.nextIndex++
			out = append(out,
				SSEEvent{
					Event: "content_block_start",
					Data: map[string]any{
						"type":  "content_block_start",
						"index": idx,
						"content_block": map[string]any{
							"type":  "tool_use",
							"id":    callID,
							"name":  name,
							"input": map[string]any{},
						},
					},
				},
				SSEEvent{
					Event: "content_block_delta",
					Data: map[string]any{
						"type":  "content_block_delta",
						"index": idx,
						"delta": map[string]any{
							"type":         "input_json_delta",
							"partial_json": argStr,
						},
					},
				},
				SSEEvent{
					Event: "content_block_stop",
					Data:  map[string]any{"type": "content_block_stop", "index": idx},
				},
			)
		}
	}

	if fr, _ := choice["finish_reason"].(string); fr != "" {
		s.FinishReason = fr
	}
	return out
}

func (s *StreamTranslator) Finish() []SSEEvent {
	var out []SSEEvent
	if s.thinkOpen {
		s.thinkOpen = false
		out = append(out, SSEEvent{
			Event: "content_block_stop",
			Data:  map[string]any{"type": "content_block_stop", "index": s.thinkIndex},
		})
	}
	if s.textOpen {
		s.textOpen = false
		out = append(out, SSEEvent{
			Event: "content_block_stop",
			Data:  map[string]any{"type": "content_block_stop", "index": s.textIndex},
		})
	}
	out = append(out,
		SSEEvent{
			Event: "message_delta",
			Data: map[string]any{
				"type": "message_delta",
				"delta": map[string]any{
					"stop_reason":   mapFinishReason(s.FinishReason),
					"stop_sequence": nil,
				},
				"usage": map[string]any{
					"output_tokens": s.Usage.CompletionTokens,
				},
			},
		},
		SSEEvent{
			Event: "message_stop",
			Data:  map[string]any{"type": "message_stop"},
		},
	)
	return out
}
