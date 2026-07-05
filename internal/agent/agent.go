package agent

import (
	"context"
	"errors"
	"fmt"

	"codeagent.local/agent/internal/provider"
	"codeagent.local/agent/internal/session"
)

// RunStatus is the outcome of a single Agent.Run invocation.
type RunStatus int

const (
	StatusDone RunStatus = iota
	StatusFailed
	StatusCancelled
)

func (s RunStatus) String() string {
	switch s {
	case StatusDone:
		return "done"
	case StatusFailed:
		return "failed"
	case StatusCancelled:
		return "cancelled"
	default:
		return "unknown"
	}
}

// ErrMaxTurns is returned when the loop exceeds Config.MaxTurns provider calls.
var ErrMaxTurns = errors.New("agent: max turns exceeded")

// Agent orchestrates the model-tool loop.
type Agent struct {
	Session    *session.Session
	Provider   provider.Provider
	Executor   Executor
	Permission *Gate
	Config     Config
	Observer   Observer
}

// RunResult summarizes a completed Run.
type RunResult struct {
	Status     RunStatus
	FinalReply string
	Turns      int
	Err        error
}

// Run handles one user turn until the model stops, fails, or hits max turns.
func (a *Agent) Run(ctx context.Context, userInput string) (*RunResult, error) {
	if a.Session == nil {
		return nil, fmt.Errorf("agent: session is nil")
	}
	if a.Provider == nil {
		return nil, fmt.Errorf("agent: provider is nil")
	}
	if a.Executor == nil {
		return nil, fmt.Errorf("agent: executor is nil")
	}
	if a.Config.MaxTurns < 1 {
		return nil, fmt.Errorf("agent: max turns must be >= 1")
	}

	a.Session.AppendUser(userInput)

	turns := 0
	var finalReply string

	for {
		if err := ctx.Err(); err != nil {
			msg := "cancelled: " + err.Error()
			a.Session.AppendError(msg)
			a.emit(Event{Kind: EventFailed, Text: msg, Turn: turns, Err: err})
			return &RunResult{Status: StatusCancelled, Turns: turns, Err: err}, err
		}

		if turns >= a.Config.MaxTurns {
			msg := fmt.Sprintf("max turns (%d) exceeded", a.Config.MaxTurns)
			a.Session.AppendError(msg)
			a.emit(Event{Kind: EventFailed, Text: msg, Turn: turns, Err: ErrMaxTurns})
			return &RunResult{Status: StatusFailed, Turns: turns, Err: ErrMaxTurns}, ErrMaxTurns
		}

		a.emit(Event{Kind: EventTurnStart, Turn: turns + 1})

		resp, err := a.callProvider(ctx)
		turns++

		if err != nil {
			msg := err.Error()
			a.Session.AppendError(msg)
			a.emit(Event{Kind: EventError, Text: msg, Turn: turns, Err: err})
			a.emit(Event{Kind: EventFailed, Text: msg, Turn: turns, Err: err})
			return &RunResult{Status: StatusFailed, Turns: turns, Err: err}, err
		}

		msg := resp.Message
		a.Session.AppendAssistant(msg.Content, msg.ToolCalls)
		finalReply = msg.Content
		a.emit(Event{Kind: EventAssistantMessage, Text: msg.Content, Turn: turns})

		if len(msg.ToolCalls) == 0 {
			a.emit(Event{Kind: EventDone, Text: finalReply, Turn: turns})
			return &RunResult{Status: StatusDone, FinalReply: finalReply, Turns: turns}, nil
		}

		for _, call := range msg.ToolCalls {
			call := call
			a.emit(Event{Kind: EventToolCall, Tool: &call, Turn: turns})

			allowed, permErr := a.checkPermission(ctx, call)
			if permErr != nil {
				a.Session.AppendError(permErr.Error())
				a.emit(Event{Kind: EventError, Text: permErr.Error(), Turn: turns, Err: permErr})
				continue
			}

			if !allowed {
				denyMsg := fmt.Sprintf("user denied %s", call.Name)
				a.Session.AppendPermissionDenied(call.Name, denyMsg)
				a.emit(Event{Kind: EventPermissionDenied, Text: denyMsg, Tool: &call, Turn: turns})
				continue
			}

			if !IsReadOnly(call.Name) {
				a.emit(Event{Kind: EventPermissionGranted, Tool: &call, Turn: turns})
			}

			result, execErr := a.Executor.Execute(ctx, call)
			if execErr != nil {
				result = "[error] " + execErr.Error()
			}
			a.Session.AppendToolResult(call.ID, call.Name, result)
			a.emit(Event{Kind: EventToolResult, Text: result, Tool: &call, Turn: turns})
		}
	}
}

func (a *Agent) callProvider(ctx context.Context) (*provider.ChatResponse, error) {
	req := &provider.ChatRequest{
		Model:    a.Config.Model,
		Messages: a.Session.ForProvider(),
		Tools:    a.Config.Tools,
	}
	return a.Provider.ChatStream(ctx, req, func(chunk provider.StreamChunk) {
		if chunk.ContentDelta != "" {
			a.emit(Event{Kind: EventAssistantDelta, Text: chunk.ContentDelta})
		}
	})
}

func (a *Agent) checkPermission(ctx context.Context, call session.ToolCall) (bool, error) {
	gate := a.Permission
	if gate == nil {
		gate = &Gate{}
	}

	if IsReadOnly(call.Name) {
		return true, nil
	}

	req := PermissionRequest{
		ToolName:  call.Name,
		Arguments: call.Arguments,
		Summary:   fmt.Sprintf("%s(%s)", call.Name, call.Arguments),
	}
	a.emit(Event{Kind: EventPermissionRequest, Tool: &call, Text: req.Summary})
	return gate.Request(ctx, call)
}

func (a *Agent) emit(ev Event) {
	if a.Observer != nil {
		a.Observer(ev)
	}
}
