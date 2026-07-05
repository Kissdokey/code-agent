package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/pelletier/go-toml/v2"
)

type fileOverlay struct {
	Provider *providerOverlay `toml:"provider"`
	Agent    *agentOverlay    `toml:"agent"`
	Models   *modelsOverlay   `toml:"models"`
	TUI      *tuiOverlay      `toml:"tui"`
}

type providerOverlay struct {
	Protocol    *string `toml:"protocol"`
	BaseURL     *string `toml:"base_url"`
	Model       *string `toml:"model"`
	TimeoutSecs *int    `toml:"timeout_secs"`
	MaxRetries  *int    `toml:"max_retries"`
}

type agentOverlay struct {
	MaxTurns  *int    `toml:"max_turns"`
	Workspace *string `toml:"workspace"`
}

type modelsOverlay struct {
	Available *modelsAvailableOverlay `toml:"available"`
}

type modelsAvailableOverlay struct {
	List *[]string `toml:"list"`
}

type tuiOverlay struct {
	ScrollbackLines *int `toml:"scrollback_lines"`
}

func userConfigPath() (string, error) {
	dir, err := userConfigRoot()
	if err != nil {
		return "", fmt.Errorf("resolve user config dir: %w", err)
	}
	path := filepath.Join(dir, "code-agent", "config.toml")
	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", fmt.Errorf("stat user config: %w", err)
	}
	return path, nil
}

func userConfigRoot() (string, error) {
	return os.UserConfigDir()
}

func findProjectConfig(startDir string) (configPath, projectRoot string, ok bool) {
	dir, err := filepath.Abs(startDir)
	if err != nil {
		return "", "", false
	}
	for {
		candidate := filepath.Join(dir, ".code-agent", "config.toml")
		if _, err := os.Stat(candidate); err == nil {
			return candidate, dir, true
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", "", false
		}
		dir = parent
	}
}

func applyFile(path string, cfg *Config) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var overlay fileOverlay
	if err := toml.Unmarshal(data, &overlay); err != nil {
		return fmt.Errorf("parse toml: %w", err)
	}
	mergeOverlay(cfg, &overlay)
	return nil
}

func mergeOverlay(cfg *Config, overlay *fileOverlay) {
	if overlay == nil {
		return
	}
	if overlay.Provider != nil {
		p := overlay.Provider
		if p.Protocol != nil {
			cfg.Provider.Protocol = *p.Protocol
		}
		if p.BaseURL != nil {
			cfg.Provider.BaseURL = *p.BaseURL
		}
		if p.Model != nil {
			cfg.Provider.Model = *p.Model
		}
		if p.TimeoutSecs != nil {
			cfg.Provider.TimeoutSecs = *p.TimeoutSecs
		}
		if p.MaxRetries != nil {
			cfg.Provider.MaxRetries = *p.MaxRetries
		}
	}
	if overlay.Agent != nil {
		a := overlay.Agent
		if a.MaxTurns != nil {
			cfg.Agent.MaxTurns = *a.MaxTurns
		}
		if a.Workspace != nil {
			cfg.Agent.Workspace = *a.Workspace
		}
	}
	if overlay.Models != nil && overlay.Models.Available != nil && overlay.Models.Available.List != nil {
		cfg.Models.Available = append([]string(nil), (*overlay.Models.Available.List)...)
	}
	if overlay.TUI != nil {
		if overlay.TUI.ScrollbackLines != nil {
			cfg.TUI.ScrollbackLines = *overlay.TUI.ScrollbackLines
		}
	}
}
