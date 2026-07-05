package openai

import (
	"context"
	"fmt"
	"time"

	"codeagent.local/agent/internal/provider"
)

// Chat implements provider.Provider using a non-streaming request.
func (c *Client) Chat(ctx context.Context, req *provider.ChatRequest) (*provider.ChatResponse, error) {
	if req == nil {
		return nil, fmt.Errorf("openai: nil request")
	}
	model := req.Model
	if model == "" {
		model = c.cfg.Model
	}
	body, err := buildRequest(model, req.Messages, req.Tools, false)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, c.cfg.Timeout)
	defer cancel()
	return c.doNonStream(ctx, body)
}

// ChatStream implements provider.Provider with SSE streaming.
func (c *Client) ChatStream(ctx context.Context, req *provider.ChatRequest, onChunk func(provider.StreamChunk)) (*provider.ChatResponse, error) {
	if req == nil {
		return nil, fmt.Errorf("openai: nil request")
	}
	model := req.Model
	if model == "" {
		model = c.cfg.Model
	}
	body, err := buildRequest(model, req.Messages, req.Tools, true)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, c.cfg.Timeout)
	defer cancel()
	return c.doStream(ctx, body, onChunk)
}

// DefaultTimeout returns the configured timeout.
func (c *Client) DefaultTimeout() time.Duration {
	return c.cfg.Timeout
}
