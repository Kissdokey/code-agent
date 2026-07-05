package guarded

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"codeagent.local/agent/internal/toolutil"
)

type writeFileArgs struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

// WriteFile overwrites a file, creating parent dirs if needed.
func WriteFile(workspace, argsJSON string) (string, error) {
	var args writeFileArgs
	if err := toolutil.ParseArgs(argsJSON, &args); err != nil {
		return "", err
	}
	if strings.TrimSpace(args.Path) == "" {
		return "", fmt.Errorf("path is required")
	}
	abs, err := toolutil.Resolve(workspace, args.Path)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(abs, []byte(args.Content), 0o644); err != nil {
		return "", err
	}
	return fmt.Sprintf("wrote %d bytes to %s", len(args.Content), filepath.ToSlash(args.Path)), nil
}

type editFileArgs struct {
	Path        string `json:"path"`
	OldString   string `json:"old_string"`
	NewString   string `json:"new_string"`
	ReplaceAll  bool   `json:"replace_all"`
}

// EditFile replaces old_string with new_string in a file.
func EditFile(workspace, argsJSON string) (string, error) {
	var args editFileArgs
	if err := toolutil.ParseArgs(argsJSON, &args); err != nil {
		return "", err
	}
	if strings.TrimSpace(args.Path) == "" {
		return "", fmt.Errorf("path is required")
	}
	abs, err := toolutil.Resolve(workspace, args.Path)
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(abs)
	if err != nil {
		return "", err
	}
	content := string(data)
	if !strings.Contains(content, args.OldString) {
		return "", fmt.Errorf("old_string not found in %s", args.Path)
	}
	var updated string
	if args.ReplaceAll {
		updated = strings.ReplaceAll(content, args.OldString, args.NewString)
	} else {
		updated = strings.Replace(content, args.OldString, args.NewString, 1)
	}
	if err := os.WriteFile(abs, []byte(updated), 0o644); err != nil {
		return "", err
	}
	return fmt.Sprintf("edited %s", filepath.ToSlash(args.Path)), nil
}

type runShellArgs struct {
	Command string `json:"command"`
	Workdir string `json:"workdir"`
}

// RunShell executes a shell command with timeout and output limits.
func RunShell(ctx context.Context, workspace, argsJSON string) (string, error) {
	var args runShellArgs
	if err := toolutil.ParseArgs(argsJSON, &args); err != nil {
		return "", err
	}
	if strings.TrimSpace(args.Command) == "" {
		return "", fmt.Errorf("command is required")
	}
	workdir, err := toolutil.Resolve(workspace, args.Workdir)
	if err != nil {
		workdir, err = toolutil.Resolve(workspace, ".")
		if err != nil {
			return "", err
		}
	}

	ctx, cancel := context.WithTimeout(ctx, toolutil.ShellTimeout)
	defer cancel()

	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.CommandContext(ctx, "cmd", "/C", args.Command)
	} else {
		cmd = exec.CommandContext(ctx, "sh", "-c", args.Command)
	}
	cmd.Dir = workdir
	out, err := cmd.CombinedOutput()
	result := string(out)
	result = toolutil.TruncateBytes(result, toolutil.MaxShellOutput)
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return result, fmt.Errorf("command timed out after %s", toolutil.ShellTimeout)
		}
		return result, fmt.Errorf("exit error: %w", err)
	}
	return result, nil
}
