package bootstrap_test

import (
	"testing"

	"codeagent.local/agent/internal/bootstrap"
	"codeagent.local/agent/internal/config"
)

func TestNewOpenAIProvider(t *testing.T) {
	cfg := &config.Config{
		Provider: config.ProviderConfig{
			Protocol:    "openai",
			BaseURL:     "https://example.com/v1",
			Model:       "test-model",
			TimeoutSecs: 30,
			MaxRetries:  1,
		},
		APIKey: "secret",
	}
	p, err := bootstrap.NewProvider(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if p.Name() != "codingplan-openai" {
		t.Errorf("name = %q", p.Name())
	}
}

func TestNewUnsupportedProtocol(t *testing.T) {
	cfg := &config.Config{
		Provider: config.ProviderConfig{Protocol: "unknown"},
	}
	_, err := bootstrap.NewProvider(cfg)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestNewAnthropicNotImplemented(t *testing.T) {
	cfg := &config.Config{
		Provider: config.ProviderConfig{Protocol: "anthropic"},
	}
	_, err := bootstrap.NewProvider(cfg)
	if err == nil {
		t.Fatal("expected error")
	}
}
