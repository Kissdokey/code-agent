package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"codeagent.local/agent/internal/agent"
	"codeagent.local/agent/internal/bootstrap"
	"codeagent.local/agent/internal/config"
	"codeagent.local/agent/internal/permission"
	"codeagent.local/agent/internal/session"
	"codeagent.local/agent/internal/tools"
	"codeagent.local/agent/internal/tui"
)

const defaultSystemPrompt = "You are a coding agent. Use tools to inspect and modify the workspace when helpful. Be concise."

func main() {
	if len(os.Args) < 2 {
		if err := runTUI(); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		return
	}
	switch os.Args[1] {
	case "run":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "usage: code-agent run <prompt>")
			os.Exit(1)
		}
		prompt := strings.Join(os.Args[2:], " ")
		if err := runOnce(prompt); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
	case "tui":
		if err := runTUI(); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
	default:
		printUsage()
		os.Exit(1)
	}
}

func runTUI() error {
	cfg, err := config.Load(config.LoadOptions{})
	if err != nil {
		return err
	}
	return tui.Run(cfg)
}

func printUsage() {
	fmt.Fprintf(os.Stderr, "code-agent — TUI coding agent\n\n")
	fmt.Fprintf(os.Stderr, "Usage:\n")
	fmt.Fprintf(os.Stderr, "  code-agent              Interactive TUI (default)\n")
	fmt.Fprintf(os.Stderr, "  code-agent tui          Interactive TUI\n")
	fmt.Fprintf(os.Stderr, "  code-agent run <prompt> Run one agent task (CLI)\n")
	fmt.Fprintf(os.Stderr, "\nSet CODE_AGENT_API_KEY in .env or environment\n")
}

func runOnce(prompt string) error {
	cfg, err := config.Load(config.LoadOptions{})
	if err != nil {
		return err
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

	a := &agent.Agent{
		Session:  sess,
		Provider: prov,
		Executor: reg,
		Permission: &permission.Gate{
			Approver: permission.NewCLIApprover(),
		},
		Config: agent.Config{
			Model:    cfg.Provider.Model,
			MaxTurns: cfg.Agent.MaxTurns,
			Tools:    reg.Definitions(),
		},
		Observer: func(ev agent.Event) {
			switch ev.Kind {
			case agent.EventAssistantDelta:
				fmt.Print(ev.Text)
			case agent.EventAssistantMessage:
				if ev.Text != "" {
					fmt.Println()
				}
			case agent.EventToolCall:
				if ev.Tool != nil {
					fmt.Fprintf(os.Stdout, "\n[tool] %s\n", ev.Tool.Name)
				}
			case agent.EventToolResult:
				fmt.Fprintf(os.Stdout, "[tool result] %s\n", truncate(ev.Text, 500))
			case agent.EventPermissionRequest:
				// CLIApprover prints its own prompt
			case agent.EventDone:
				fmt.Fprintf(os.Stdout, "\n--- done (%d turns) ---\n", ev.Turn)
			case agent.EventFailed, agent.EventError:
				if ev.Text != "" {
					fmt.Fprintf(os.Stdout, "\n[error] %s\n", ev.Text)
				}
			}
		},
	}

	res, err := a.Run(context.Background(), prompt)
	if err != nil && res == nil {
		return err
	}
	if res != nil && res.FinalReply != "" && res.Status == agent.StatusDone {
		fmt.Println(res.FinalReply)
	}
	return err
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}
