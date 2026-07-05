package bootstrap

import (
	"fmt"
	"time"

	"codeagent.local/agent/internal/config"
	"codeagent.local/agent/internal/provider"
	"codeagent.local/agent/internal/provider/openai"
)

// NewProvider creates a Provider from application config.
func NewProvider(cfg *config.Config) (provider.Provider, error) {
	if cfg == nil {
		return nil, fmt.Errorf("bootstrap: nil config")
	}
	switch cfg.Provider.Protocol {
	case "openai":
		return openai.NewClient(openai.Config{
			BaseURL:    cfg.Provider.BaseURL,
			APIKey:     cfg.APIKey,
			Model:      cfg.Provider.Model,
			Timeout:    time.Duration(cfg.Provider.TimeoutSecs) * time.Second,
			MaxRetries: cfg.Provider.MaxRetries,
		}), nil
	case "anthropic":
		return nil, fmt.Errorf("bootstrap: anthropic protocol not implemented yet")
	default:
		return nil, fmt.Errorf("bootstrap: unsupported protocol %q", cfg.Provider.Protocol)
	}
}
