package permission

import (
	"context"

	"codeagent.local/agent/internal/session"
)

// Read-only tools execute without user approval.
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

// Request describes a guarded tool invocation for approval UI.
type Request struct {
	ToolName  string
	Arguments string
	Summary   string
}

// Approver decides whether a guarded tool may run.
type Approver interface {
	Approve(ctx context.Context, req Request) (allowed bool, err error)
}

// Func adapts a function to Approver.
type Func func(ctx context.Context, req Request) (bool, error)

// Approve implements Approver.
func (f Func) Approve(ctx context.Context, req Request) (bool, error) {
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

// CheckPermission evaluates a tool call against the gate policy.
func (g *Gate) CheckPermission(ctx context.Context, call session.ToolCall) (allowed bool, err error) {
	if IsReadOnly(call.Name) {
		return true, nil
	}
	if g == nil || g.Approver == nil {
		return false, nil
	}
	req := Request{
		ToolName:  call.Name,
		Arguments: call.Arguments,
		Summary:   FormatRequest(call.Name, call.Arguments),
	}
	return g.Approver.Approve(ctx, req)
}

// NewRequest builds a permission request for a tool call.
func NewRequest(call session.ToolCall) Request {
	return Request{
		ToolName:  call.Name,
		Arguments: call.Arguments,
		Summary:   FormatRequest(call.Name, call.Arguments),
	}
}
