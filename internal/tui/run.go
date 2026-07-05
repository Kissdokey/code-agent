package tui

import (
	"fmt"

	"codeagent.local/agent/internal/agent"
	"codeagent.local/agent/internal/bootstrap"
	"codeagent.local/agent/internal/config"
	"codeagent.local/agent/internal/permission"
	"codeagent.local/agent/internal/session"
	"codeagent.local/agent/internal/tools"
	tea "github.com/charmbracelet/bubbletea"
)

// Run starts the interactive TUI session.
func Run(cfg *config.Config) error {
	if cfg == nil {
		return fmt.Errorf("tui: nil config")
	}
	prov, err := bootstrap.NewProvider(cfg)
	if err != nil {
		return err
	}
	reg := tools.NewRegistry(cfg.Agent.Workspace)
	sess, err := session.NewSession()
	if err != nil {
		return err
	}
	sess.AppendSystem(defaultSystemPrompt)

	pending := permission.NewPendingApprover()
	a := &agent.Agent{
		Session:  sess,
		Provider: prov,
		Executor: reg,
		Permission: &permission.Gate{
			Approver: pending,
		},
		Config: agent.Config{
			Model:    cfg.Provider.Model,
			MaxTurns: cfg.Agent.MaxTurns,
			Tools:    reg.Definitions(),
		},
	}

	m := NewModel(cfg, a, pending)
	p := tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseCellMotion())
	if _, err := p.Run(); err != nil {
		return fmt.Errorf("tui: %w", err)
	}
	return nil
}
