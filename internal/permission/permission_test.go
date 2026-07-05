package permission

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"codeagent.local/agent/internal/session"
)

func TestFormatWriteFilePrompt(t *testing.T) {
	s := FormatRequest("write_file", `{"path":"a.go","content":"`+strings.Repeat("x", 250)+`"}`)
	if !strings.Contains(s, "path: a.go") {
		t.Fatal(s)
	}
	if !strings.Contains(s, "250 bytes") {
		t.Fatal(s)
	}
	if !strings.Contains(s, "...") {
		t.Fatal("expected truncated preview")
	}
}

func TestFormatRunShellPrompt(t *testing.T) {
	s := FormatRequest("run_shell", `{"command":"go test","workdir":"pkg"}`)
	if !strings.Contains(s, "go test") || !strings.Contains(s, "pkg") {
		t.Fatal(s)
	}
}

func TestCLIApproverDefaultAllow(t *testing.T) {
	c := &CLIApprover{
		In:           strings.NewReader("\n"),
		Out:          &bytes.Buffer{},
		DefaultAllow: true,
	}
	ok, err := c.Approve(context.Background(), Request{ToolName: "write_file", Summary: "x"})
	if err != nil || !ok {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
}

func TestCLIApproverDeny(t *testing.T) {
	c := &CLIApprover{
		In:           strings.NewReader("n\n"),
		Out:          &bytes.Buffer{},
		DefaultAllow: true,
	}
	ok, err := c.Approve(context.Background(), Request{ToolName: "write_file"})
	if err != nil || ok {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
}

func TestCLIApproverDefaultDenyMode(t *testing.T) {
	c := &CLIApprover{
		In:           strings.NewReader("\n"),
		Out:          &bytes.Buffer{},
		DefaultAllow: false,
	}
	ok, _ := c.Approve(context.Background(), Request{ToolName: "write_file"})
	if ok {
		t.Fatal("expected deny on empty when DefaultAllow false")
	}
}

func TestPendingApprover(t *testing.T) {
	p := NewPendingApprover()
	go func() {
		p.Respond(false)
	}()
	ok, err := p.Approve(context.Background(), Request{ToolName: "write_file"})
	if err != nil || ok {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
}

func TestGateReadOnlySkipsApprover(t *testing.T) {
	g := &Gate{Approver: AutoDeny{}}
	ok, err := g.CheckPermission(context.Background(), session.ToolCall{Name: "read_file", Arguments: `{}`})
	if err != nil || !ok {
		t.Fatalf("readonly should auto-allow ok=%v err=%v", ok, err)
	}
}

func TestGateGuardedUsesApprover(t *testing.T) {
	g := &Gate{Approver: AutoDeny{}}
	ok, err := g.CheckPermission(context.Background(), session.ToolCall{Name: "write_file", Arguments: `{}`})
	if err != nil || ok {
		t.Fatalf("expected deny ok=%v", ok)
	}
}

func TestAutoApproveDeny(t *testing.T) {
	if ok, _ := (AutoApprove{}).Approve(context.Background(), Request{}); !ok {
		t.Fatal("auto approve")
	}
	if ok, _ := (AutoDeny{}).Approve(context.Background(), Request{}); ok {
		t.Fatal("auto deny")
	}
}
