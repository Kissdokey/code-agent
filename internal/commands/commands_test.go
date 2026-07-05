package commands_test

import (
	"strings"
	"testing"

	"codeagent.local/agent/internal/agent"
	"codeagent.local/agent/internal/commands"
	"codeagent.local/agent/internal/config"
	"codeagent.local/agent/internal/session"
)

func TestParse(t *testing.T) {
	name, args, ok := commands.Parse("/model ali/qwen3.7-max")
	if !ok || name != "model" || args != "ali/qwen3.7-max" {
		t.Fatalf("Parse() = (%q, %q, %v)", name, args, ok)
	}
	name, args, ok = commands.Parse("  /help  ")
	if !ok || name != "help" || args != "" {
		t.Fatalf("Parse help = (%q, %q, %v)", name, args, ok)
	}
	_, _, ok = commands.Parse("hello")
	if ok {
		t.Fatal("expected not a command")
	}
}

func TestHelp(t *testing.T) {
	res := commands.Execute(commands.Context{}, "help", "")
	if !strings.Contains(res.Output, "/clear") {
		t.Fatalf("help output = %q", res.Output)
	}
}

func TestClearKeepsSystem(t *testing.T) {
	s, err := session.NewSession()
	if err != nil {
		t.Fatal(err)
	}
	s.AppendSystem("sys")
	s.AppendUser("hi")
	res := commands.Execute(commands.Context{Session: s}, "clear", "")
	if !res.Cleared {
		t.Fatal("expected cleared")
	}
	msgs := s.Messages()
	if len(msgs) != 1 || msgs[0].Role != session.RoleSystem {
		t.Fatalf("messages = %+v", msgs)
	}
}

func TestModelSwitch(t *testing.T) {
	cfg := &config.Config{
		Provider: config.ProviderConfig{Model: "ali/qwen3.7-max"},
		Models: config.ModelsConfig{Available: []string{"ali/qwen3.7-max", "zhipu/glm-5"}},
	}
	a := &agent.Agent{Config: agent.Config{Model: cfg.Provider.Model}}
	res := commands.Execute(commands.Context{Config: cfg, Agent: a}, "model", "zhipu/glm-5")
	if !res.ModelChanged || res.NewModel != "zhipu/glm-5" {
		t.Fatalf("res = %+v", res)
	}
	if cfg.Provider.Model != "zhipu/glm-5" || a.Config.Model != "zhipu/glm-5" {
		t.Fatal("model not updated")
	}
}

func TestModelUnknown(t *testing.T) {
	cfg := &config.Config{
		Provider: config.ProviderConfig{Model: "a"},
		Models:   config.ModelsConfig{Available: []string{"a"}},
	}
	res := commands.Execute(commands.Context{Config: cfg}, "model", "missing")
	if res.ModelChanged || !strings.Contains(res.Output, "Unknown model") {
		t.Fatalf("res = %+v", res)
	}
}

func TestQuit(t *testing.T) {
	res := commands.Execute(commands.Context{}, "quit", "")
	if !res.Quit {
		t.Fatal("expected quit")
	}
}

func TestStatus(t *testing.T) {
	s, _ := session.NewSession()
	cfg := &config.Config{
		Provider: config.ProviderConfig{Model: "m"},
		Agent:    config.AgentConfig{Workspace: "/tmp", MaxTurns: 10},
	}
	res := commands.Execute(commands.Context{Config: cfg, Session: s, Turn: 2, Phase: "idle"}, "status", "")
	if !strings.Contains(res.Output, s.ID) || !strings.Contains(res.Output, "m") {
		t.Fatalf("status = %q", res.Output)
	}
}
