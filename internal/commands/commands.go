package commands

import (
	"fmt"
	"strings"

	"codeagent.local/agent/internal/agent"
	"codeagent.local/agent/internal/config"
	"codeagent.local/agent/internal/session"
)

// Context holds runtime state for built-in commands.
type Context struct {
	Config  *config.Config
	Agent   *agent.Agent
	Session *session.Session
	Turn    int
	Phase   string
}

// Result is the outcome of executing a command.
type Result struct {
	Output       string
	Quit         bool
	Cleared      bool
	ModelChanged bool
	NewModel     string
}

// IsCommand reports whether input is a slash command.
func IsCommand(input string) bool {
	_, _, ok := Parse(input)
	return ok
}

// Parse splits "/name args" into name and args. Args may contain spaces (e.g. model names).
func Parse(input string) (name, args string, ok bool) {
	input = strings.TrimSpace(input)
	if !strings.HasPrefix(input, "/") {
		return "", "", false
	}
	body := strings.TrimSpace(input[1:])
	if body == "" {
		return "", "", false
	}
	i := strings.IndexByte(body, ' ')
	if i < 0 {
		return strings.ToLower(body), "", true
	}
	return strings.ToLower(body[:i]), strings.TrimSpace(body[i+1:]), true
}

// Execute runs a parsed command.
func Execute(ctx Context, name, args string) Result {
	switch name {
	case "help", "h", "?":
		return Result{Output: HelpText()}
	case "clear":
		if ctx.Session != nil {
			ctx.Session.ClearNonSystem()
		}
		return Result{Output: "Session cleared (system prompt kept).", Cleared: true}
	case "model":
		return execModel(ctx, args)
	case "status":
		return Result{Output: formatStatus(ctx)}
	case "quit", "exit", "q":
		return Result{Quit: true}
	default:
		return Result{Output: fmt.Sprintf("Unknown command /%s. Type /help for commands.", name)}
	}
}

func execModel(ctx Context, args string) Result {
	if ctx.Config == nil {
		return Result{Output: "model: config unavailable"}
	}
	if args == "" {
		var b strings.Builder
		b.WriteString("Current model: " + ctx.Config.Provider.Model + "\n\nAvailable:\n")
		for _, m := range ctx.Config.Models.Available {
			mark := "  "
			if m == ctx.Config.Provider.Model {
				mark = "* "
			}
			b.WriteString(mark + m + "\n")
		}
		b.WriteString("\nUsage: /model <name>")
		return Result{Output: strings.TrimRight(b.String(), "\n")}
	}
	name := strings.TrimSpace(args)
	if !ctx.Config.ModelInAvailable(name) {
		return Result{Output: fmt.Sprintf("Unknown model %q. Use /model to list available models.", name)}
	}
	ctx.Config.Provider.Model = name
	if ctx.Agent != nil {
		ctx.Agent.Config.Model = name
	}
	return Result{
		Output:       "Model switched to " + name + " (this session only).",
		ModelChanged: true,
		NewModel:     name,
	}
}

func formatStatus(ctx Context) string {
	model := "?"
	ws := "?"
	maxTurns := 0
	if ctx.Config != nil {
		model = ctx.Config.Provider.Model
		ws = ctx.Config.Agent.Workspace
		maxTurns = ctx.Config.Agent.MaxTurns
	}
	sid := "?"
	msgs := 0
	if ctx.Session != nil {
		sid = ctx.Session.ID
		msgs = ctx.Session.Len()
	}
	phase := ctx.Phase
	if phase == "" {
		phase = "idle"
	}
	return fmt.Sprintf(
		"status\n  session:   %s\n  model:     %s\n  turn:      %d\n  phase:     %s\n  workspace: %s\n  messages:  %d\n  max_turns: %d",
		sid, model, ctx.Turn, phase, ws, msgs, maxTurns,
	)
}

// HelpText returns /help output.
func HelpText() string {
	return strings.TrimSpace(`Built-in commands:
  /help              Show this help
  /clear             Clear conversation (keep system prompt)
  /model             List available models
  /model <name>      Switch model (current session only)
  /status            Show session and runtime status
  /quit              Exit TUI

Shortcuts:
  Enter              Send message
  Ctrl+J             New line in input
  PgUp / PgDn        Scroll history
  Ctrl+O             Expand/collapse last tool
  Y / N              Approve/deny permission
  q                  Quit`)
}
