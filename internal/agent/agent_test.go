package agent

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"codeagent.local/agent/internal/permission"
	"codeagent.local/agent/internal/provider/mock"
	"codeagent.local/agent/internal/session"
	"codeagent.local/agent/internal/tools"
)

func newTestAgent(t *testing.T, turns []mock.Turn, exec Executor, approver permission.Approver) *Agent {
	t.Helper()
	sess, err := session.NewSession()
	if err != nil {
		t.Fatal(err)
	}
	gate := &permission.Gate{Approver: approver}
	return &Agent{
		Session:    sess,
		Provider:   mock.New(turns),
		Executor:   exec,
		Permission: gate,
		Config: Config{
			Model:    "test-model",
			MaxTurns: 10,
		},
	}
}

func TestRunTextOnly(t *testing.T) {
	a := newTestAgent(t, []mock.Turn{{Content: "hello world"}}, &StubExecutor{}, permission.AutoApprove{})

	res, err := a.Run(context.Background(), "hi")
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != StatusDone || res.FinalReply != "hello world" || res.Turns != 1 {
		t.Fatalf("result = %+v", res)
	}
	if a.Session.Len() != 2 {
		t.Fatalf("session len = %d", a.Session.Len())
	}
}

func TestRunToolThenDone(t *testing.T) {
	a := newTestAgent(t, []mock.Turn{
		{ToolCalls: []session.ToolCall{{ID: "1", Name: "read_file", Arguments: `{"path":"a.txt"}`}}},
		{Content: "file has data"},
	}, &StubExecutor{Handlers: map[string]func(session.ToolCall) (string, error){
		"read_file": ReadFileStubHandler("data"),
	}}, permission.AutoApprove{})

	res, err := a.Run(context.Background(), "read a.txt")
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != StatusDone || res.Turns != 2 {
		t.Fatalf("result = %+v", res)
	}
	if a.Session.Len() != 4 {
		t.Fatalf("session len = %d, want 4", a.Session.Len())
	}
}

func TestRunReadFileScenario(t *testing.T) {
	a := newTestAgent(t, []mock.Turn{
		{ToolCalls: []session.ToolCall{{ID: "tc1", Name: "read_file", Arguments: `{"path":"config.toml"}`}}},
		{Content: "The config contains model=qwen"},
	}, &StubExecutor{Handlers: map[string]func(session.ToolCall) (string, error){
		"read_file": ReadFileStubHandler("model=ali/qwen3.7-max"),
	}}, permission.AutoApprove{})

	res, err := a.Run(context.Background(), "read config and summarize")
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != StatusDone {
		t.Fatalf("status = %v", res.Status)
	}
	if !strings.Contains(res.FinalReply, "config") {
		t.Errorf("final reply = %q", res.FinalReply)
	}
}

func TestRunMaxTurns(t *testing.T) {
	turns := make([]mock.Turn, 20)
	for i := range turns {
		turns[i] = mock.Turn{ToolCalls: []session.ToolCall{{ID: "x", Name: "read_file", Arguments: "{}"}}}
	}
	a := newTestAgent(t, turns, &StubExecutor{Default: func(session.ToolCall) (string, error) {
		return "ok", nil
	}}, permission.AutoApprove{})
	a.Config.MaxTurns = 3

	res, err := a.Run(context.Background(), "loop")
	if !errors.Is(err, ErrMaxTurns) {
		t.Fatalf("err = %v, want ErrMaxTurns", err)
	}
	if res.Status != StatusFailed || res.Turns != 3 {
		t.Fatalf("result = %+v", res)
	}
}

func TestRunProviderError(t *testing.T) {
	a := newTestAgent(t, []mock.Turn{{Err: context.DeadlineExceeded}}, &StubExecutor{}, nil)

	res, err := a.Run(context.Background(), "fail")
	if err == nil {
		t.Fatal("expected provider error")
	}
	if res.Status != StatusFailed {
		t.Fatalf("status = %v", res.Status)
	}
	msgs := a.Session.Messages()
	found := false
	for _, m := range msgs {
		if m.Role == session.RoleError {
			found = true
		}
	}
	if !found {
		t.Error("expected error message in session")
	}
}

func TestRunPermissionDenied(t *testing.T) {
	a := newTestAgent(t, []mock.Turn{
		{ToolCalls: []session.ToolCall{{ID: "w1", Name: "write_file", Arguments: `{"path":"x"}`}}},
		{Content: "ok, I will try another way"},
	}, &StubExecutor{}, permission.AutoDeny{})

	res, err := a.Run(context.Background(), "write file")
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != StatusDone || res.Turns != 2 {
		t.Fatalf("result = %+v", res)
	}
	found := false
	for _, m := range msgsRole(a.Session, session.RolePermissionDenied) {
		if m.ToolName == "write_file" {
			found = true
		}
	}
	if !found {
		t.Error("expected permission_denied in session")
	}
}

func TestRunGuardedApproved(t *testing.T) {
	a := newTestAgent(t, []mock.Turn{
		{ToolCalls: []session.ToolCall{{ID: "w1", Name: "write_file", Arguments: `{}`}}},
		{Content: "written"},
	}, &StubExecutor{Handlers: map[string]func(session.ToolCall) (string, error){
		"write_file": func(session.ToolCall) (string, error) { return "ok", nil },
	}}, permission.AutoApprove{})

	res, err := a.Run(context.Background(), "write")
	if err != nil || res.Status != StatusDone {
		t.Fatalf("result = %+v err=%v", res, err)
	}
}

func TestRunToolErrorContinuesLoop(t *testing.T) {
	a := newTestAgent(t, []mock.Turn{
		{ToolCalls: []session.ToolCall{{ID: "1", Name: "read_file", Arguments: `{}`}}},
		{Content: "handled tool error"},
	}, &StubExecutor{Handlers: map[string]func(session.ToolCall) (string, error){
		"read_file": func(session.ToolCall) (string, error) { return "", errors.New("disk fail") },
	}}, permission.AutoApprove{})

	res, err := a.Run(context.Background(), "read")
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != StatusDone || res.Turns != 2 {
		t.Fatalf("result = %+v", res)
	}
	msgs := a.Session.Messages()
	for _, m := range msgs {
		if m.Role == session.RoleTool && strings.Contains(m.Content, "[error]") {
			return
		}
	}
	t.Error("expected tool result with [error]")
}

func TestRunPartialDeny(t *testing.T) {
	ws := t.TempDir()
	reg := tools.NewRegistry(ws)

	a := newTestAgent(t, []mock.Turn{
		{ToolCalls: []session.ToolCall{
			{ID: "w1", Name: "write_file", Arguments: `{"path":"x.txt","content":"no"}`},
			{ID: "r1", Name: "read_file", Arguments: `{"path":"hello.txt"}`},
		}},
		{Content: "continued after mixed results"},
	}, reg, permission.Func(func(_ context.Context, req permission.Request) (bool, error) {
		return req.ToolName != "write_file", nil
	}))
	if err := os.WriteFile(filepath.Join(ws, "hello.txt"), []byte("data"), 0o644); err != nil {
		t.Fatal(err)
	}

	res, err := a.Run(context.Background(), "mixed tools")
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != StatusDone || res.Turns != 2 {
		t.Fatalf("result = %+v", res)
	}
	denied, toolOK := false, false
	for _, m := range a.Session.Messages() {
		if m.Role == session.RolePermissionDenied && m.ToolName == "write_file" {
			denied = true
		}
		if m.Role == session.RoleTool && m.ToolName == "read_file" && strings.Contains(m.Content, "data") {
			toolOK = true
		}
	}
	if !denied || !toolOK {
		t.Fatalf("denied=%v toolOK=%v", denied, toolOK)
	}
}

func TestRunContextCancel(t *testing.T) {
	a := newTestAgent(t, []mock.Turn{{Content: "never mind"}}, &StubExecutor{}, nil)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	res, err := a.Run(ctx, "hi")
	if err == nil {
		t.Fatal("expected cancel error")
	}
	if res.Status != StatusCancelled {
		t.Fatalf("status = %v", res.Status)
	}
}

func TestObserverStreamDeltas(t *testing.T) {
	a := newTestAgent(t, []mock.Turn{{Content: "ab"}}, &StubExecutor{}, nil)
	var deltas strings.Builder
	a.Observer = func(ev Event) {
		if ev.Kind == EventAssistantDelta {
			deltas.WriteString(ev.Text)
		}
	}
	_, err := a.Run(context.Background(), "hi")
	if err != nil {
		t.Fatal(err)
	}
	if deltas.String() != "ab" {
		t.Errorf("deltas = %q", deltas.String())
	}
}

func msgsRole(s *session.Session, role session.Role) []session.Message {
	var out []session.Message
	for _, m := range s.Messages() {
		if m.Role == role {
			out = append(out, m)
		}
	}
	return out
}
