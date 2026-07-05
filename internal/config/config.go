package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Config is the fully merged runtime configuration.
type Config struct {
	Provider ProviderConfig
	Agent    AgentConfig
	Models   ModelsConfig
	TUI      TUIConfig
	APIKey   string `toml:"-" json:"-"`
}

// ProviderConfig holds LLM provider settings.
type ProviderConfig struct {
	Protocol    string
	BaseURL     string
	Model       string
	TimeoutSecs int
	MaxRetries  int
}

// AgentConfig holds agent loop settings.
type AgentConfig struct {
	MaxTurns  int
	Workspace string
}

// ModelsConfig holds the list of models available for /model switching.
type ModelsConfig struct {
	Available []string
}

// TUIConfig holds terminal UI settings.
type TUIConfig struct {
	ScrollbackLines int
}

// LoadOptions controls config loading.
type LoadOptions struct {
	// WorkDir is the directory used to locate project-level .code-agent/config.toml.
	// If empty, the current working directory is used.
	WorkDir string
}

// Load merges defaults, user-level, and project-level config (project wins).
// APIKey is read from CODE_AGENT_API_KEY and is never loaded from TOML files.
func Load(opts LoadOptions) (*Config, error) {
	workDir := opts.WorkDir
	if workDir == "" {
		wd, err := os.Getwd()
		if err != nil {
			return nil, fmt.Errorf("resolve work dir: %w", err)
		}
		workDir = wd
	}
	workDir, err := filepath.Abs(workDir)
	if err != nil {
		return nil, fmt.Errorf("abs work dir: %w", err)
	}

	if err := loadDotEnv(workDir); err != nil {
		return nil, fmt.Errorf("load .env: %w", err)
	}

	cfg := defaultConfig()
	cfg.Agent.Workspace = workDir

	if userPath, err := userConfigPath(); err != nil {
		return nil, err
	} else if userPath != "" {
		if err := applyFile(userPath, cfg); err != nil {
			return nil, fmt.Errorf("load user config %s: %w", userPath, err)
		}
	}

	projectRoot := workDir
	if projectPath, root, ok := findProjectConfig(workDir); ok {
		projectRoot = root
		if err := applyFile(projectPath, cfg); err != nil {
			return nil, fmt.Errorf("load project config %s: %w", projectPath, err)
		}
	}

	if err := cfg.resolveWorkspace(projectRoot, workDir); err != nil {
		return nil, err
	}
	if err := cfg.validate(); err != nil {
		return nil, err
	}

	apiKey := strings.TrimSpace(os.Getenv(envAPIKey))
	if apiKey == "" {
		return nil, fmt.Errorf("missing API key: set %s in the environment or in a .env file", envAPIKey)
	}
	cfg.APIKey = apiKey

	return cfg, nil
}

func (c *Config) resolveWorkspace(projectRoot, workDir string) error {
	base := projectRoot
	if base == "" {
		base = workDir
	}
	ws := strings.TrimSpace(c.Agent.Workspace)
	if ws == "" {
		c.Agent.Workspace = base
		return nil
	}
	if filepath.IsAbs(ws) {
		c.Agent.Workspace = filepath.Clean(ws)
		return nil
	}
	c.Agent.Workspace = filepath.Clean(filepath.Join(base, ws))
	return nil
}

func (c *Config) validate() error {
	switch c.Provider.Protocol {
	case "openai", "anthropic":
	default:
		return fmt.Errorf("invalid provider.protocol %q: want openai or anthropic", c.Provider.Protocol)
	}
	if strings.TrimSpace(c.Provider.BaseURL) == "" {
		return fmt.Errorf("provider.base_url must not be empty")
	}
	if strings.TrimSpace(c.Provider.Model) == "" {
		return fmt.Errorf("provider.model must not be empty")
	}
	if c.Provider.TimeoutSecs < 1 {
		return fmt.Errorf("provider.timeout_secs must be >= 1")
	}
	if c.Provider.MaxRetries < 0 {
		return fmt.Errorf("provider.max_retries must be >= 0")
	}
	if c.Agent.MaxTurns < 1 {
		return fmt.Errorf("agent.max_turns must be >= 1")
	}
	if c.TUI.ScrollbackLines < 1 {
		return fmt.Errorf("tui.scrollback_lines must be >= 1")
	}
	return nil
}

// Redacted returns a safe summary for logs and TUI. APIKey is never included in plain text.
func (c *Config) Redacted() string {
	keyStatus := "missing"
	if c.APIKey != "" {
		keyStatus = "set (***)"
	}
	return fmt.Sprintf(
		"provider: protocol=%s base_url=%s model=%s timeout_secs=%d max_retries=%d | "+
			"agent: max_turns=%d workspace=%s | models: %d available | tui: scrollback_lines=%d | api_key: %s",
		c.Provider.Protocol,
		c.Provider.BaseURL,
		c.Provider.Model,
		c.Provider.TimeoutSecs,
		c.Provider.MaxRetries,
		c.Agent.MaxTurns,
		c.Agent.Workspace,
		len(c.Models.Available),
		c.TUI.ScrollbackLines,
		keyStatus,
	)
}

// ModelInAvailable reports whether model is in the configured available list.
func (c *Config) ModelInAvailable(model string) bool {
	for _, m := range c.Models.Available {
		if m == model {
			return true
		}
	}
	return false
}
