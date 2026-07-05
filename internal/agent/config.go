package agent

import (
	"codeagent.local/agent/internal/provider"
)

// Config holds runtime settings for the agent loop.
type Config struct {
	Model    string
	MaxTurns int
	Tools    []provider.ToolDefinition
}
