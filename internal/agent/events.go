package agent

import "codeagent.local/agent/internal/session"

// EventKind categorizes agent loop notifications for TUI and tests.
type EventKind int

const (
	EventTurnStart EventKind = iota
	EventAssistantDelta
	EventAssistantMessage
	EventToolCall
	EventToolResult
	EventPermissionRequest
	EventPermissionGranted
	EventPermissionDenied
	EventError
	EventDone
	EventFailed
)

// Event is passed to Observer during Run.
type Event struct {
	Kind     EventKind
	Text     string
	Tool     *session.ToolCall
	Turn     int
	Err      error
	Allowed  *bool
}

// Observer receives agent loop events. It may be nil.
type Observer func(Event)
