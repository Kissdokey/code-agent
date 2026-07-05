package session

import (
	"regexp"
	"strings"
	"testing"
)

var sessionIDPattern = regexp.MustCompile(`^sess_\d{8}T\d{6}_[0-9a-f]{12}$`)

func TestNewSessionIDFormat(t *testing.T) {
	id, err := NewSessionID()
	if err != nil {
		t.Fatalf("NewSessionID() error = %v", err)
	}
	if !sessionIDPattern.MatchString(id) {
		t.Errorf("id %q does not match S2 pattern", id)
	}
}

func TestSessionAppendOrder(t *testing.T) {
	s, err := NewSession()
	if err != nil {
		t.Fatal(err)
	}
	s.AppendUser("first")
	s.AppendUser("second")
	msgs := s.Messages()
	if len(msgs) != 2 || msgs[0].Content != "first" || msgs[1].Content != "second" {
		t.Fatalf("messages = %+v", msgs)
	}
}

func TestSessionClear(t *testing.T) {
	s, err := NewSession()
	if err != nil {
		t.Fatal(err)
	}
	s.AppendUser("x")
	s.Clear()
	if s.Len() != 0 {
		t.Errorf("Len() = %d, want 0", s.Len())
	}
}

func TestSessionClearNonSystem(t *testing.T) {
	s, err := NewSession()
	if err != nil {
		t.Fatal(err)
	}
	s.AppendSystem("keep")
	s.AppendUser("drop")
	s.AppendAssistant("drop2", nil)
	s.ClearNonSystem()
	msgs := s.Messages()
	if len(msgs) != 1 || msgs[0].Role != RoleSystem || msgs[0].Content != "keep" {
		t.Fatalf("messages = %+v", msgs)
	}
}

func TestMessageRoles(t *testing.T) {
	s, err := NewSession()
	if err != nil {
		t.Fatal(err)
	}
	s.AppendSystem("sys")
	s.AppendUser("usr")
	s.AppendAssistant("asst", []ToolCall{{ID: "1", Name: "t", Arguments: "{}"}})
	s.AppendToolResult("1", "t", "ok")
	s.AppendError("boom")
	s.AppendPermissionDenied("write_file", "denied")
	if s.Len() != 6 {
		t.Fatalf("Len() = %d, want 6", s.Len())
	}
}

func TestSessionMessagesIsCopy(t *testing.T) {
	s, err := NewSession()
	if err != nil {
		t.Fatal(err)
	}
	s.AppendUser("orig")
	msgs := s.Messages()
	msgs[0].Content = "mutated"
	msgs2 := s.Messages()
	if msgs2[0].Content != "orig" {
		t.Errorf("session mutated by copy: %q", msgs2[0].Content)
	}
}

func TestSessionMultiTurnContext(t *testing.T) {
	s, err := NewSession()
	if err != nil {
		t.Fatal(err)
	}
	s.AppendUser("read config")
	s.AppendAssistant("", []ToolCall{{ID: "c1", Name: "read_file", Arguments: `{"path":"a.toml"}`}})
	s.AppendToolResult("c1", "read_file", "content=1")
	s.AppendAssistant("done", nil)

	if s.Len() != 4 {
		t.Fatalf("Len() = %d, want 4", s.Len())
	}
	last, ok := s.Last()
	if !ok || last.Role != RoleAssistant || last.Content != "done" {
		t.Fatalf("Last() = %+v", last)
	}
}

func TestForProviderIncludesDenied(t *testing.T) {
	s, err := NewSession()
	if err != nil {
		t.Fatal(err)
	}
	s.AppendPermissionDenied("run_shell", "user rejected")
	prov := s.ForProvider()
	if len(prov) != 1 {
		t.Fatalf("ForProvider len = %d", len(prov))
	}
	if prov[0].Role != RoleUser {
		t.Errorf("role = %q, want user mapping", prov[0].Role)
	}
	if !strings.Contains(prov[0].Content, "permission_denied") {
		t.Errorf("content = %q", prov[0].Content)
	}
	if !strings.Contains(prov[0].Content, "user rejected") {
		t.Errorf("content = %q", prov[0].Content)
	}
}

func TestForProviderIncludesError(t *testing.T) {
	s, err := NewSession()
	if err != nil {
		t.Fatal(err)
	}
	s.AppendError("file not found")
	prov := s.ForProvider()
	if len(prov) != 1 || prov[0].Role != RoleUser || !strings.HasPrefix(prov[0].Content, "[error]") {
		t.Fatalf("ForProvider = %+v", prov)
	}
}

func TestForProviderPreservesStandardRoles(t *testing.T) {
	s, err := NewSession()
	if err != nil {
		t.Fatal(err)
	}
	s.AppendSystem("sys")
	s.AppendUser("hi")
	s.AppendToolResult("id1", "grep", "matches")
	prov := s.ForProvider()
	if len(prov) != 3 {
		t.Fatalf("len = %d", len(prov))
	}
	if prov[0].Role != RoleSystem || prov[1].Role != RoleUser || prov[2].Role != RoleTool {
		t.Fatalf("roles = %v", []Role{prov[0].Role, prov[1].Role, prov[2].Role})
	}
}
