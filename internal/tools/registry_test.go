package tools_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"codeagent.local/agent/internal/session"
	"codeagent.local/agent/internal/tools"
	"codeagent.local/agent/internal/toolutil"
)

func testWorkspace(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "hello.txt"), []byte("hello world\nline2\nfoo"), 0o644); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(root, "pkg")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "main.go"), []byte("package main\nfunc main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestResolvePathEscape(t *testing.T) {
	ws := t.TempDir()
	_, err := toolutil.Resolve(ws, "../outside")
	if err == nil {
		t.Fatal("expected escape error")
	}
}

func TestRegistryDefinitions(t *testing.T) {
	reg := tools.NewRegistry(t.TempDir())
	defs := reg.Definitions()
	if len(defs) != 7 {
		t.Fatalf("got %d definitions", len(defs))
	}
	names := map[string]bool{}
	for _, d := range defs {
		names[d.Name] = true
	}
	for _, want := range []string{"list_dir", "read_file", "glob", "grep", "write_file", "edit_file", "run_shell"} {
		if !names[want] {
			t.Errorf("missing definition %s", want)
		}
	}
}

func TestRegistryExecuteUnknown(t *testing.T) {
	reg := tools.NewRegistry(t.TempDir())
	_, err := reg.Execute(context.Background(), session.ToolCall{Name: "nope", Arguments: "{}"})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestListDir(t *testing.T) {
	ws := testWorkspace(t)
	reg := tools.NewRegistry(ws)
	out, err := reg.Execute(context.Background(), session.ToolCall{
		Name:      "list_dir",
		Arguments: `{"path":"."}`,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "hello.txt") {
		t.Errorf("out = %s", out)
	}
}

func TestReadFile(t *testing.T) {
	ws := testWorkspace(t)
	reg := tools.NewRegistry(ws)
	out, err := reg.Execute(context.Background(), session.ToolCall{
		Name:      "read_file",
		Arguments: `{"path":"hello.txt","offset":2,"limit":1}`,
	})
	if err != nil {
		t.Fatal(err)
	}
	if out != "line2" {
		t.Errorf("out = %q", out)
	}
}

func TestGlob(t *testing.T) {
	ws := testWorkspace(t)
	reg := tools.NewRegistry(ws)
	out, err := reg.Execute(context.Background(), session.ToolCall{
		Name:      "glob",
		Arguments: `{"pattern":"*.go","path":"pkg"}`,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "main.go") {
		t.Errorf("out = %s", out)
	}
}

func TestGrep(t *testing.T) {
	ws := testWorkspace(t)
	reg := tools.NewRegistry(ws)
	out, err := reg.Execute(context.Background(), session.ToolCall{
		Name:      "grep",
		Arguments: `{"pattern":"hello","path":"."}`,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "hello.txt:1:hello world") {
		t.Errorf("out = %q", out)
	}
}

func TestWriteFile(t *testing.T) {
	ws := testWorkspace(t)
	reg := tools.NewRegistry(ws)
	_, err := reg.Execute(context.Background(), session.ToolCall{
		Name:      "write_file",
		Arguments: `{"path":"new/nested.txt","content":"data"}`,
	})
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(ws, "new", "nested.txt"))
	if err != nil || string(b) != "data" {
		t.Fatalf("read back: %q err=%v", b, err)
	}
}

func TestEditFile(t *testing.T) {
	ws := testWorkspace(t)
	reg := tools.NewRegistry(ws)
	_, err := reg.Execute(context.Background(), session.ToolCall{
		Name:      "edit_file",
		Arguments: `{"path":"hello.txt","old_string":"world","new_string":"there"}`,
	})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(ws, "hello.txt"))
	if !strings.Contains(string(b), "hello there") {
		t.Errorf("content = %s", b)
	}
}

func TestRunShell(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell test covered on windows separately")
	}
	ws := testWorkspace(t)
	reg := tools.NewRegistry(ws)
	out, err := reg.Execute(context.Background(), session.ToolCall{
		Name:      "run_shell",
		Arguments: `{"command":"echo hi"}`,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.TrimSpace(out), "hi") {
		t.Errorf("out = %q", out)
	}
}

func TestRunShellWindows(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("windows only")
	}
	ws := testWorkspace(t)
	reg := tools.NewRegistry(ws)
	out, err := reg.Execute(context.Background(), session.ToolCall{
		Name:      "run_shell",
		Arguments: `{"command":"echo hi"}`,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "hi") {
		t.Errorf("out = %q", out)
	}
}

func TestListDirJSON(t *testing.T) {
	ws := testWorkspace(t)
	reg := tools.NewRegistry(ws)
	out, err := reg.Execute(context.Background(), session.ToolCall{Name: "list_dir", Arguments: `{}`})
	if err != nil {
		t.Fatal(err)
	}
	var entries []map[string]any
	if err := json.Unmarshal([]byte(out), &entries); err != nil {
		t.Fatal(err)
	}
	if len(entries) < 2 {
		t.Fatalf("entries = %v", entries)
	}
}
