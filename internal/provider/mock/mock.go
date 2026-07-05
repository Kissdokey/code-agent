package mock

import (
	"context"
	"fmt"
	"sync"

	"codeagent.local/agent/internal/provider"
	"codeagent.local/agent/internal/session"
)

// Turn defines one scripted provider response.
type Turn struct {
	Content   string
	ToolCalls []session.ToolCall
	Err       error
}

// Provider returns scripted responses in order for tests and P3 harness.
type Provider struct {
	ProviderName string
	Turns        []Turn

	mu    sync.Mutex
	calls int
}

// New creates a Mock provider with optional display name.
func New(turns []Turn) *Provider {
	return &Provider{ProviderName: "mock", Turns: turns}
}

func (p *Provider) name() string {
	if p.ProviderName != "" {
		return p.ProviderName
	}
	return "mock"
}

// Name implements provider.Provider.
func (p *Provider) Name() string {
	return p.name()
}

// Chat implements provider.Provider.
func (p *Provider) Chat(ctx context.Context, req *provider.ChatRequest) (*provider.ChatResponse, error) {
	return p.respond()
}

// ChatStream implements provider.Provider by emitting rune-sized content deltas.
func (p *Provider) ChatStream(ctx context.Context, req *provider.ChatRequest, onChunk func(provider.StreamChunk)) (*provider.ChatResponse, error) {
	turn, err := p.nextTurn()
	if err != nil {
		return nil, err
	}
	if turn.Err != nil {
		return nil, turn.Err
	}

	finish := "stop"
	if len(turn.ToolCalls) > 0 {
		finish = "tool_calls"
	}

	content := turn.Content
	for _, r := range content {
		if onChunk != nil {
			onChunk(provider.StreamChunk{ContentDelta: string(r)})
		}
	}

	msg := session.Message{
		Role:      session.RoleAssistant,
		Content:   content,
		ToolCalls: append([]session.ToolCall(nil), turn.ToolCalls...),
	}

	return &provider.ChatResponse{Message: msg, FinishReason: finish}, nil
}

func (p *Provider) respond() (*provider.ChatResponse, error) {
	turn, err := p.nextTurn()
	if err != nil {
		return nil, err
	}
	if turn.Err != nil {
		return nil, turn.Err
	}

	finish := "stop"
	if len(turn.ToolCalls) > 0 {
		finish = "tool_calls"
	}

	return &provider.ChatResponse{
		Message: session.Message{
			Role:      session.RoleAssistant,
			Content:   turn.Content,
			ToolCalls: append([]session.ToolCall(nil), turn.ToolCalls...),
		},
		FinishReason: finish,
	}, nil
}

func (p *Provider) nextTurn() (Turn, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if len(p.Turns) == 0 {
		return Turn{Content: "(mock: no turns configured)"}, nil
	}
	if p.calls >= len(p.Turns) {
		return Turn{}, fmt.Errorf("mock provider: no more scripted turns (calls=%d)", p.calls)
	}
	turn := p.Turns[p.calls]
	p.calls++
	return turn, nil
}

// Calls returns how many completions have been consumed.
func (p *Provider) Calls() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.calls
}
