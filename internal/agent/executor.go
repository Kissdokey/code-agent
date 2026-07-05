package agent

import (
	"context"

	"codeagent.local/agent/internal/session"
)

// Executor runs a single tool call and returns a text result for the model.
type Executor interface {
	Execute(ctx context.Context, call session.ToolCall) (result string, err error)
}

// StubExecutor returns scripted tool results for tests and P3 harness.
type StubExecutor struct {
	Handlers map[string]func(session.ToolCall) (string, error)
	Default  func(session.ToolCall) (string, error)
}

// Execute implements Executor.
func (s *StubExecutor) Execute(_ context.Context, call session.ToolCall) (string, error) {
	if s.Handlers != nil {
		if h, ok := s.Handlers[call.Name]; ok && h != nil {
			return h(call)
		}
	}
	if s.Default != nil {
		return s.Default(call)
	}
	return "", nil
}

// ReadFileStubHandler is a common stub for read_file acceptance tests.
func ReadFileStubHandler(content string) func(session.ToolCall) (string, error) {
	return func(call session.ToolCall) (string, error) {
		return content, nil
	}
}
