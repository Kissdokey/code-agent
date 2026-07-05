package openai

import (
	"encoding/json"

	"codeagent.local/agent/internal/provider"
	"codeagent.local/agent/internal/session"
)

type oaiToolCall struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

type oaiMessage struct {
	Role       string        `json:"role"`
	Content    string        `json:"content,omitempty"`
	ToolCalls  []oaiToolCall `json:"tool_calls,omitempty"`
	ToolCallID string        `json:"tool_call_id,omitempty"`
}

func toOAIMessages(msgs []session.Message) ([]oaiMessage, error) {
	out := make([]oaiMessage, 0, len(msgs))
	for _, m := range msgs {
		switch m.Role {
		case session.RoleSystem, session.RoleUser:
			out = append(out, oaiMessage{Role: string(m.Role), Content: m.Content})
		case session.RoleAssistant:
			om := oaiMessage{Role: "assistant", Content: m.Content}
			for _, tc := range m.ToolCalls {
				otc := oaiToolCall{ID: tc.ID, Type: "function"}
				otc.Function.Name = tc.Name
				otc.Function.Arguments = tc.Arguments
				om.ToolCalls = append(om.ToolCalls, otc)
			}
			out = append(out, om)
		case session.RoleTool:
			out = append(out, oaiMessage{
				Role:       "tool",
				ToolCallID: m.ToolCallID,
				Content:    m.Content,
			})
		default:
			out = append(out, oaiMessage{Role: "user", Content: string(m.Role) + ": " + m.Content})
		}
	}
	return out, nil
}

func toOAITools(tools []provider.ToolDefinition) []map[string]any {
	if len(tools) == 0 {
		return nil
	}
	out := make([]map[string]any, 0, len(tools))
	for _, t := range tools {
		out = append(out, map[string]any{
			"type": "function",
			"function": map[string]any{
				"name":        t.Name,
				"description": t.Description,
				"parameters":  t.Parameters,
			},
		})
	}
	return out
}

func fromOAIToolCalls(calls []oaiToolCall) []session.ToolCall {
	out := make([]session.ToolCall, 0, len(calls))
	for _, c := range calls {
		out = append(out, session.ToolCall{
			ID:        c.ID,
			Name:      c.Function.Name,
			Arguments: c.Function.Arguments,
		})
	}
	return out
}

type chatCompletionRequest struct {
	Model    string           `json:"model"`
	Messages []oaiMessage     `json:"messages"`
	Tools    []map[string]any `json:"tools,omitempty"`
	Stream   bool             `json:"stream"`
}

func buildRequest(model string, msgs []session.Message, tools []provider.ToolDefinition, stream bool) ([]byte, error) {
	oaiMsgs, err := toOAIMessages(msgs)
	if err != nil {
		return nil, err
	}
	req := chatCompletionRequest{
		Model:    model,
		Messages: oaiMsgs,
		Tools:    toOAITools(tools),
		Stream:   stream,
	}
	return json.Marshal(req)
}

// chatCompletionChunk is a streaming SSE payload.
type chatCompletionChunk struct {
	Choices []struct {
		Delta struct {
			Content   string `json:"content"`
			ToolCalls []struct {
				Index    int    `json:"index"`
				ID       string `json:"id"`
				Type     string `json:"type"`
				Function struct {
					Name      string `json:"name"`
					Arguments string `json:"arguments"`
				} `json:"function"`
			} `json:"tool_calls"`
		} `json:"delta"`
		FinishReason *string `json:"finish_reason"`
	} `json:"choices"`
}

type chatCompletionResponse struct {
	Choices []struct {
		Message      oaiMessage `json:"message"`
		FinishReason string     `json:"finish_reason"`
	} `json:"choices"`
}
