package provider_test

import (
	"context"
	"testing"
	"time"

	"codeagent.local/agent/internal/bootstrap"
	"codeagent.local/agent/internal/config"
	"codeagent.local/agent/internal/provider"
	"codeagent.local/agent/internal/session"
)

func TestIntegrationChatStream(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	cfg, err := config.Load(config.LoadOptions{})
	if err != nil {
		t.Skip("config not available:", err)
	}
	p, err := bootstrap.NewProvider(cfg)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	resp, err := p.ChatStream(ctx, &provider.ChatRequest{
		Model:    cfg.Provider.Model,
		Messages: []session.Message{{Role: session.RoleUser, Content: "Reply with exactly: pong"}},
	}, func(chunk provider.StreamChunk) {
		_ = chunk
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Message.Content == "" {
		t.Fatal("empty response")
	}
	t.Logf("model reply: %q", resp.Message.Content)
}
