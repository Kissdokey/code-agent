package config

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const testAPIKey = "sk-test-redacted-key-not-for-production"

func TestDefaultOnly(t *testing.T) {
	dir := t.TempDir()
	isolateUserConfigDir(t)
	t.Setenv(envAPIKey, testAPIKey)

	cfg, err := Load(LoadOptions{WorkDir: dir})
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Provider.Protocol != "openai" {
		t.Errorf("protocol = %q, want openai", cfg.Provider.Protocol)
	}
	if cfg.Provider.Model != "ali/qwen3.7-max" {
		t.Errorf("model = %q, want ali/qwen3.7-max", cfg.Provider.Model)
	}
	if cfg.Agent.MaxTurns != 30 {
		t.Errorf("max_turns = %d, want 30", cfg.Agent.MaxTurns)
	}
	if len(cfg.Models.Available) != 7 {
		t.Errorf("available models = %d, want 7", len(cfg.Models.Available))
	}
	if cfg.APIKey != testAPIKey {
		t.Error("APIKey not loaded from environment")
	}
}

func TestUserOverridesDefault(t *testing.T) {
	dir := t.TempDir()
	userRoot := isolateUserConfig(t)

	writeConfig(t, filepath.Join(userRoot, "code-agent", "config.toml"), `
[provider]
model = "deepseek/deepseek-v4-pro"
`)

	cfg, err := Load(LoadOptions{WorkDir: dir})
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Provider.Model != "deepseek/deepseek-v4-pro" {
		t.Errorf("model = %q, want deepseek/deepseek-v4-pro", cfg.Provider.Model)
	}
	if cfg.Provider.BaseURL != "https://ai-kas.kso.net/codeplan/v1" {
		t.Errorf("base_url changed unexpectedly: %q", cfg.Provider.BaseURL)
	}
}

func TestProjectOverridesUser(t *testing.T) {
	dir := t.TempDir()
	userRoot := isolateUserConfig(t)

	writeConfig(t, filepath.Join(userRoot, "code-agent", "config.toml"), `
[provider]
model = "deepseek/deepseek-v4-pro"
`)
	writeConfig(t, filepath.Join(dir, ".code-agent", "config.toml"), `
[provider]
model = "zhipu/glm-5"
`)

	cfg, err := Load(LoadOptions{WorkDir: dir})
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Provider.Model != "zhipu/glm-5" {
		t.Errorf("model = %q, want zhipu/glm-5 (project should win)", cfg.Provider.Model)
	}
}

func TestPartialOverride(t *testing.T) {
	dir := t.TempDir()
	userRoot := isolateUserConfig(t)

	writeConfig(t, filepath.Join(userRoot, "code-agent", "config.toml"), `
[provider]
model = "deepseek/deepseek-v4-pro"
timeout_secs = 90
`)
	writeConfig(t, filepath.Join(dir, ".code-agent", "config.toml"), `
[agent]
max_turns = 50
`)

	cfg, err := Load(LoadOptions{WorkDir: dir})
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Provider.Model != "deepseek/deepseek-v4-pro" {
		t.Errorf("model = %q, want user-level value", cfg.Provider.Model)
	}
	if cfg.Provider.TimeoutSecs != 90 {
		t.Errorf("timeout_secs = %d, want 90", cfg.Provider.TimeoutSecs)
	}
	if cfg.Agent.MaxTurns != 50 {
		t.Errorf("max_turns = %d, want 50 (project override)", cfg.Agent.MaxTurns)
	}
}

func TestMissingAPIKey(t *testing.T) {
	dir := t.TempDir()
	isolateUserConfigDir(t)
	t.Setenv(envAPIKey, "")

	_, err := Load(LoadOptions{WorkDir: dir})
	if err == nil {
		t.Fatal("Load() expected error for missing API key")
	}
	msg := err.Error()
	if !strings.Contains(msg, envAPIKey) {
		t.Errorf("error %q should mention %s", msg, envAPIKey)
	}
	if strings.Contains(msg, testAPIKey) {
		t.Errorf("error must not contain API key value")
	}
}

func TestInvalidProtocol(t *testing.T) {
	dir := t.TempDir()
	isolateUserConfigDir(t)
	t.Setenv(envAPIKey, testAPIKey)

	writeConfig(t, filepath.Join(dir, ".code-agent", "config.toml"), `
[provider]
protocol = "invalid"
`)

	_, err := Load(LoadOptions{WorkDir: dir})
	if err == nil {
		t.Fatal("Load() expected validation error")
	}
	if !strings.Contains(err.Error(), "provider.protocol") {
		t.Errorf("error = %q, want protocol validation message", err.Error())
	}
}

func TestRedacted(t *testing.T) {
	dir := t.TempDir()
	isolateUserConfigDir(t)
	t.Setenv(envAPIKey, testAPIKey)

	cfg, err := Load(LoadOptions{WorkDir: dir})
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	summary := cfg.Redacted()
	if strings.Contains(summary, testAPIKey) {
		t.Errorf("Redacted() leaked API key: %q", summary)
	}
	if !strings.Contains(summary, "***") {
		t.Errorf("Redacted() should mask key status: %q", summary)
	}
	if strings.Contains(summary, "sk-test") {
		t.Errorf("Redacted() leaked key prefix: %q", summary)
	}
}

func TestModelsListWholeReplace(t *testing.T) {
	dir := t.TempDir()
	isolateUserConfigDir(t)
	t.Setenv(envAPIKey, testAPIKey)

	writeConfig(t, filepath.Join(dir, ".code-agent", "config.toml"), `
[models.available]
list = ["only/one-model"]
`)

	cfg, err := Load(LoadOptions{WorkDir: dir})
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(cfg.Models.Available) != 1 || cfg.Models.Available[0] != "only/one-model" {
		t.Errorf("available = %v, want whole list replaced", cfg.Models.Available)
	}
}

func TestFindProjectConfigFromSubdir(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "pkg", "foo")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	writeConfig(t, filepath.Join(root, ".code-agent", "config.toml"), `
[provider]
model = "zhipu/glm-5.2"
`)
	isolateUserConfigDir(t)
	t.Setenv(envAPIKey, testAPIKey)

	cfg, err := Load(LoadOptions{WorkDir: sub})
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Provider.Model != "zhipu/glm-5.2" {
		t.Errorf("model = %q, want project config from ancestor dir", cfg.Provider.Model)
	}
}

func writeConfig(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func isolateUserConfig(t *testing.T) string {
	t.Helper()
	dir := isolateUserConfigDir(t)
	t.Setenv(envAPIKey, testAPIKey)
	return dir
}

func isolateUserConfigDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if runtime.GOOS == "windows" {
		t.Setenv("APPDATA", dir)
	} else {
		t.Setenv("XDG_CONFIG_HOME", dir)
	}
	return dir
}
