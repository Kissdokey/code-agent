package agent_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"codeagent.local/agent/internal/agent"
	"codeagent.local/agent/internal/permission"
	"codeagent.local/agent/internal/provider/mock"
	"codeagent.local/agent/internal/session"
	"codeagent.local/agent/internal/tools"
)

func TestRunWithRegistryReadFile(t *testing.T) {
	ws := t.TempDir()
	reg := tools.NewRegistry(ws)
	if err := os.WriteFile(filepath.Join(ws, "doc.txt"), []byte("hello from file"), 0o644); err != nil {
		t.Fatal(err)
	}

	sess, err := session.NewSession()
	if err != nil {
		t.Fatal(err)
	}

	a := &agent.Agent{
		Session:    sess,
		Provider: mock.New([]mock.Turn{
			{ToolCalls: []session.ToolCall{{ID: "1", Name: "read_file", Arguments: `{"path":"doc.txt"}`}}},
			{Content: "I read the file successfully"},
		}),
		Executor:   reg,
		Permission: &permission.Gate{Approver: permission.AutoApprove{}},
		Config: agent.Config{
			Model:    "test",
			MaxTurns: 5,
			Tools:    reg.Definitions(),
		},
	}

	res, err := a.Run(context.Background(), "read doc.txt")
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != agent.StatusDone || res.Turns != 2 {
		t.Fatalf("result = %+v", res)
	}
	msgs := sess.Messages()
	foundTool := false
	for _, m := range msgs {
		if m.Role == session.RoleTool && strings.Contains(m.Content, "hello from file") {
			foundTool = true
		}
	}
	if !foundTool {
		t.Fatal("expected tool result with file content")
	}
}
