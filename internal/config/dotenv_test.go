package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadAPIKeyFromDotEnv(t *testing.T) {
	dir := t.TempDir()
	isolateUserConfigDir(t)
	t.Setenv(envAPIKey, "")

	writeDotEnv(t, filepath.Join(dir, ".env"), `
# local secrets
CODE_AGENT_API_KEY=sk-from-dotenv
`)

	cfg, err := Load(LoadOptions{WorkDir: dir})
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.APIKey != "sk-from-dotenv" {
		t.Errorf("APIKey = %q, want sk-from-dotenv", cfg.APIKey)
	}
}

func TestDotEnvFromAncestorDir(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "pkg", "foo")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	isolateUserConfigDir(t)
	t.Setenv(envAPIKey, "")

	writeDotEnv(t, filepath.Join(root, ".env"), "CODE_AGENT_API_KEY=sk-ancestor\n")

	cfg, err := Load(LoadOptions{WorkDir: sub})
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.APIKey != "sk-ancestor" {
		t.Errorf("APIKey = %q, want sk-ancestor", cfg.APIKey)
	}
}

func TestDotEnvDoesNotOverrideExistingEnv(t *testing.T) {
	dir := t.TempDir()
	isolateUserConfigDir(t)
	t.Setenv(envAPIKey, "sk-from-shell")

	writeDotEnv(t, filepath.Join(dir, ".env"), "CODE_AGENT_API_KEY=sk-from-dotenv\n")

	cfg, err := Load(LoadOptions{WorkDir: dir})
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.APIKey != "sk-from-shell" {
		t.Errorf("APIKey = %q, want shell value to win", cfg.APIKey)
	}
}

func TestParseDotEnvLine(t *testing.T) {
	tests := []struct {
		line    string
		key     string
		value   string
		wantOK  bool
	}{
		{"CODE_AGENT_API_KEY=abc", "CODE_AGENT_API_KEY", "abc", true},
		{"export CODE_AGENT_API_KEY=abc", "CODE_AGENT_API_KEY", "abc", true},
		{`CODE_AGENT_API_KEY="quoted value"`, "CODE_AGENT_API_KEY", "quoted value", true},
		{"# comment", "", "", false},
		{"", "", "", false},
		{"invalid", "", "", false},
	}
	for _, tc := range tests {
		key, val, ok := parseDotEnvLine(tc.line)
		if ok != tc.wantOK {
			t.Errorf("parseDotEnvLine(%q) ok = %v, want %v", tc.line, ok, tc.wantOK)
			continue
		}
		if !tc.wantOK {
			continue
		}
		if key != tc.key || val != tc.value {
			t.Errorf("parseDotEnvLine(%q) = (%q, %q), want (%q, %q)", tc.line, key, val, tc.key, tc.value)
		}
	}
}

func TestMissingAPIKeyMentionsDotEnv(t *testing.T) {
	dir := t.TempDir()
	isolateUserConfigDir(t)
	t.Setenv(envAPIKey, "")

	_, err := Load(LoadOptions{WorkDir: dir})
	if err == nil {
		t.Fatal("expected error")
	}
	msg := err.Error()
	if !strings.Contains(msg, ".env") {
		t.Errorf("error %q should mention .env", msg)
	}
}

func writeDotEnv(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}
