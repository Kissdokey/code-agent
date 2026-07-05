package tools

import (
	"context"
	"fmt"

	"codeagent.local/agent/internal/provider"
	"codeagent.local/agent/internal/session"
	"codeagent.local/agent/internal/tools/guarded"
	"codeagent.local/agent/internal/tools/readonly"
)

// Registry dispatches tool calls within a workspace root.
type Registry struct {
	Workspace string
}

// NewRegistry creates a tool registry rooted at workspace.
func NewRegistry(workspace string) *Registry {
	return &Registry{Workspace: workspace}
}

// Execute implements agent.Executor.
func (r *Registry) Execute(ctx context.Context, call session.ToolCall) (string, error) {
	switch call.Name {
	case "list_dir":
		return readonly.ListDir(r.Workspace, call.Arguments)
	case "read_file":
		return readonly.ReadFile(r.Workspace, call.Arguments)
	case "glob":
		return readonly.Glob(r.Workspace, call.Arguments)
	case "grep":
		return readonly.Grep(r.Workspace, call.Arguments)
	case "write_file":
		return guarded.WriteFile(r.Workspace, call.Arguments)
	case "edit_file":
		return guarded.EditFile(r.Workspace, call.Arguments)
	case "run_shell":
		return guarded.RunShell(ctx, r.Workspace, call.Arguments)
	default:
		return "", fmt.Errorf("unknown tool: %s", call.Name)
	}
}

// Definitions returns tool schemas exposed to the model.
func (r *Registry) Definitions() []provider.ToolDefinition {
	return []provider.ToolDefinition{
		listDirDef(),
		readFileDef(),
		globDef(),
		grepDef(),
		writeFileDef(),
		editFileDef(),
		runShellDef(),
	}
}

func listDirDef() provider.ToolDefinition {
	return provider.ToolDefinition{
		Name:        "list_dir",
		Description: "List files and directories under a path within the workspace.",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path":      map[string]any{"type": "string", "description": "Relative path from workspace root (default \".\")"},
				"recursive": map[string]any{"type": "boolean", "description": "List recursively (default false)"},
			},
		},
	}
}

func readFileDef() provider.ToolDefinition {
	return provider.ToolDefinition{
		Name:        "read_file",
		Description: "Read a text file from the workspace.",
		Parameters: map[string]any{
			"type":     "object",
			"required": []any{"path"},
			"properties": map[string]any{
				"path":   map[string]any{"type": "string", "description": "File path relative to workspace"},
				"offset": map[string]any{"type": "integer", "description": "1-based start line (optional)"},
				"limit":  map[string]any{"type": "integer", "description": "Max lines to read (optional)"},
			},
		},
	}
}

func globDef() provider.ToolDefinition {
	return provider.ToolDefinition{
		Name:        "glob",
		Description: "Find files matching a glob pattern (Go filepath.Glob syntax).",
		Parameters: map[string]any{
			"type":     "object",
			"required": []any{"pattern"},
			"properties": map[string]any{
				"pattern": map[string]any{"type": "string", "description": "Glob pattern"},
				"path":    map[string]any{"type": "string", "description": "Base directory (default \".\")"},
			},
		},
	}
}

func grepDef() provider.ToolDefinition {
	return provider.ToolDefinition{
		Name:        "grep",
		Description: "Search file contents with a regular expression under a path.",
		Parameters: map[string]any{
			"type":     "object",
			"required": []any{"pattern"},
			"properties": map[string]any{
				"pattern": map[string]any{"type": "string", "description": "Regular expression"},
				"path":    map[string]any{"type": "string", "description": "Directory or file (default \".\")"},
				"glob":    map[string]any{"type": "string", "description": "Optional filename glob filter"},
			},
		},
	}
}

func writeFileDef() provider.ToolDefinition {
	return provider.ToolDefinition{
		Name:        "write_file",
		Description: "Write content to a file (overwrites). Creates parent directories if needed.",
		Parameters: map[string]any{
			"type":     "object",
			"required": []any{"path", "content"},
			"properties": map[string]any{
				"path":    map[string]any{"type": "string"},
				"content": map[string]any{"type": "string"},
			},
		},
	}
}

func editFileDef() provider.ToolDefinition {
	return provider.ToolDefinition{
		Name:        "edit_file",
		Description: "Edit a file by replacing old_string with new_string.",
		Parameters: map[string]any{
			"type":     "object",
			"required": []any{"path", "old_string", "new_string"},
			"properties": map[string]any{
				"path":         map[string]any{"type": "string"},
				"old_string":   map[string]any{"type": "string"},
				"new_string":   map[string]any{"type": "string"},
				"replace_all":  map[string]any{"type": "boolean", "description": "Replace all occurrences (default false)"},
			},
		},
	}
}

func runShellDef() provider.ToolDefinition {
	return provider.ToolDefinition{
		Name:        "run_shell",
		Description: "Run a shell command within the workspace (requires user approval).",
		Parameters: map[string]any{
			"type":     "object",
			"required": []any{"command"},
			"properties": map[string]any{
				"command": map[string]any{"type": "string", "description": "Shell command"},
				"workdir": map[string]any{"type": "string", "description": "Working directory relative to workspace"},
			},
		},
	}
}
