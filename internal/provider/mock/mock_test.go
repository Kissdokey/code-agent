package mock_test

import (
	"context"
	"strings"
	"testing"

	"codeagent.local/agent/internal/provider"
	"codeagent.local/agent/internal/provider/mock"
	"codeagent.local/agent/internal/session"
)

func TestMockSingleReply(t *testing.T) {
	p := mock.New([]mock.Turn{{Content: "hello"}})
	resp, err := p.Chat(context.Background(), &provider.ChatRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Message.Content != "hello" || resp.FinishReason != "stop" {
		t.Fatalf("resp = %+v", resp)
	}
}

func TestMockToolCalls(t *testing.T) {
	p := mock.New([]mock.Turn{{
		ToolCalls: []session.ToolCall{{ID: "1", Name: "read_file", Arguments: `{"path":"."}`}},
	}})
	resp, err := p.Chat(context.Background(), &provider.ChatRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if resp.FinishReason != "tool_calls" || len(resp.Message.ToolCalls) != 1 {
		t.Fatalf("resp = %+v", resp)
	}
}

func TestMockScriptSequence(t *testing.T) {
	p := mock.New([]mock.Turn{
		{Content: "step1"},
		{Content: "step2"},
	})
	r1, err := p.Chat(context.Background(), &provider.ChatRequest{})
	if err != nil || r1.Message.Content != "step1" {
		t.Fatalf("r1 = %+v err=%v", r1, err)
	}
	r2, err := p.Chat(context.Background(), &provider.ChatRequest{})
	if err != nil || r2.Message.Content != "step2" {
		t.Fatalf("r2 = %+v err=%v", r2, err)
	}
	if p.Calls() != 2 {
		t.Errorf("calls = %d", p.Calls())
	}
}

func TestMockStream(t *testing.T) {
	p := mock.New([]mock.Turn{{Content: "abc"}})
	var deltas strings.Builder
	_, err := p.ChatStream(context.Background(), &provider.ChatRequest{}, func(c provider.StreamChunk) {
		deltas.WriteString(c.ContentDelta)
	})
	if err != nil {
		t.Fatal(err)
	}
	if deltas.String() != "abc" {
		t.Errorf("deltas = %q", deltas.String())
	}
}

func TestMockError(t *testing.T) {
	p := mock.New([]mock.Turn{{Err: context.DeadlineExceeded}})
	_, err := p.Chat(context.Background(), &provider.ChatRequest{})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestProviderMessagesInSession(t *testing.T) {
	s, err := session.NewSession()
	if err != nil {
		t.Fatal(err)
	}
	s.AppendUser("list files")

	p := mock.New([]mock.Turn{
		{ToolCalls: []session.ToolCall{{ID: "tc1", Name: "list_dir", Arguments: `{"path":"."}`}}},
		{Content: "found 3 files"},
	})

	ctx := context.Background()

	r1, err := p.Chat(ctx, &provider.ChatRequest{Messages: s.ForProvider()})
	if err != nil {
		t.Fatal(err)
	}
	s.AppendAssistant(r1.Message.Content, r1.Message.ToolCalls)
	s.AppendToolResult("tc1", "list_dir", `["a.go","b.go"]`)

	r2, err := p.Chat(ctx, &provider.ChatRequest{Messages: s.ForProvider()})
	if err != nil {
		t.Fatal(err)
	}
	s.AppendAssistant(r2.Message.Content, nil)

	if s.Len() != 4 {
		t.Fatalf("session len = %d, want 4", s.Len())
	}
	last, _ := s.Last()
	if last.Content != "found 3 files" {
		t.Fatalf("last = %+v", last)
	}
	provMsgs := s.ForProvider()
	if len(provMsgs) < 4 {
		t.Fatalf("ForProvider len = %d", len(provMsgs))
	}
}
