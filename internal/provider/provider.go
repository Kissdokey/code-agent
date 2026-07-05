package provider

import (
	"context"

	"codeagent.local/agent/internal/session"
)

// Provider calls an LLM backend (CodingPlan, Mock, etc.).
type Provider interface {
	Name() string
	Chat(ctx context.Context, req *ChatRequest) (*ChatResponse, error)
	ChatStream(ctx context.Context, req *ChatRequest, onChunk func(StreamChunk)) (*ChatResponse, error)
}

// ToolDefinition describes a tool exposed to the model (skeleton for P4).
type ToolDefinition struct {
	Name        string
	Description string
	Parameters  map[string]any // JSON Schema-like object
}

// ChatRequest is input for a model completion.
type ChatRequest struct {
	Model    string
	Messages []session.Message
	Tools    []ToolDefinition
}

// ChatResponse is a completed model turn.
type ChatResponse struct {
	Message      session.Message
	FinishReason string // stop | tool_calls | length | error
}

// StreamChunk is one streaming delta from the model.
type StreamChunk struct {
	ContentDelta   string
	ToolCallDeltas []ToolCallDelta
}

// ToolCallDelta is incremental tool call data during streaming.
type ToolCallDelta struct {
	Index          int
	ID             string
	Name           string
	ArgumentsDelta string
}
