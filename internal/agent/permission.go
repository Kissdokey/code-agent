package agent

import (
	"context"
	"fmt"

	"codeagent.local/agent/internal/session"
)

// Read-only tools execute without user approval (matches P4 tool set).
var ReadOnlyTools = map[string]struct{}{
	"list_dir":  {},
	"read_file": {},
	"glob":      {},
	"grep":      {},
}

// GuardedTools require user approval before execution.
var GuardedTools = map[string]struct{}{
	"write_file": {},
	"edit_file":  {},
	"run_shell":  {},
}

// PermissionRequest describes a guarded tool invocation for approval UI.
type PermissionRequest struct {
	ToolName  string
	Arguments string
	Summary   string
}

// Approver decides whether a guarded tool may run.
type Approver interface {
	Approve(ctx context.Context, req PermissionRequest) (allowed bool, err error)
}

// FuncApprover adapts a function to Approver.
type FuncApprover func(ctx context.Context, req PermissionRequest) (bool, error)

// Approve implements Approver.
func (f FuncApprover) Approve(ctx context.Context, req PermissionRequest) (bool, error) {
	return f(ctx, req)
}

// Gate applies read-only auto-approve and guarded-tool approval policy.
type Gate struct {
	Approver Approver
}

// IsReadOnly reports whether the tool runs without approval.
func IsReadOnly(toolName string) bool {
	_, ok := ReadOnlyTools[toolName]
	return ok
}

// IsGuarded reports whether the tool requires approval.
func IsGuarded(toolName string) bool {
	_, ok := GuardedTools[toolName]
	return ok
}

// Request checks permission for a tool call.
func (g *Gate) Request(ctx context.Context, call session.ToolCall) (allowed bool, err error) {
	if IsReadOnly(call.Name) {
		return true, nil
	}
	if g == nil || g.Approver == nil {
		return false, nil
	}
	req := PermissionRequest{
		ToolName:  call.Name,
		Arguments: call.Arguments,
		Summary:   fmt.Sprintf("%s(%s)", call.Name, call.Arguments),
	}
	return g.Approver.Approve(ctx, req)
}
