package permission

import (
	"encoding/json"
	"fmt"
	"strings"
)

const (
	previewWriteContent = 200
	previewEditString   = 100
)

// FormatRequest returns human-readable permission details for UI or CLI.
func FormatRequest(toolName, argsJSON string) string {
	switch toolName {
	case "write_file":
		return formatWriteFile(argsJSON)
	case "edit_file":
		return formatEditFile(argsJSON)
	case "run_shell":
		return formatRunShell(argsJSON)
	default:
		return fmt.Sprintf("tool: %s\nargs: %s", toolName, argsJSON)
	}
}

func formatWriteFile(argsJSON string) string {
	var args struct {
		Path    string `json:"path"`
		Content string `json:"content"`
	}
	if err := json.Unmarshal([]byte(argsJSON), &args); err != nil {
		return fmt.Sprintf("write_file\nargs: %s", argsJSON)
	}
	return fmt.Sprintf("write_file\n  path: %s\n  size: %d bytes\n  preview: %s",
		args.Path, len(args.Content), preview(args.Content, previewWriteContent))
}

func formatEditFile(argsJSON string) string {
	var args struct {
		Path      string `json:"path"`
		OldString string `json:"old_string"`
		NewString string `json:"new_string"`
	}
	if err := json.Unmarshal([]byte(argsJSON), &args); err != nil {
		return fmt.Sprintf("edit_file\nargs: %s", argsJSON)
	}
	return fmt.Sprintf("edit_file\n  path: %s\n  old: %s\n  new: %s",
		args.Path,
		preview(args.OldString, previewEditString),
		preview(args.NewString, previewEditString))
}

func formatRunShell(argsJSON string) string {
	var args struct {
		Command string `json:"command"`
		Workdir string `json:"workdir"`
	}
	if err := json.Unmarshal([]byte(argsJSON), &args); err != nil {
		return fmt.Sprintf("run_shell\nargs: %s", argsJSON)
	}
	wd := args.Workdir
	if strings.TrimSpace(wd) == "" {
		wd = "(workspace root)"
	}
	return fmt.Sprintf("run_shell\n  command: %s\n  workdir: %s", args.Command, wd)
}

func preview(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}

// PromptLines returns lines for a permission dialog (shared by CLI and TUI).
func PromptLines(req Request) []string {
	lines := []string{
		fmt.Sprintf("[permission] %s requires approval", req.ToolName),
	}
	for _, line := range strings.Split(req.Summary, "\n") {
		if line != "" {
			lines = append(lines, "  "+line)
		}
	}
	return lines
}
