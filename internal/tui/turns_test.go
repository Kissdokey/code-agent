package tui

import "testing"

func TestTurnLogToolExpand(t *testing.T) {
	var log turnLog
	log.startTurn("hi")
	log.addTool("read_file", `{"path":"README.md"}`)
	if !log.toggleLastToolExpand() {
		t.Fatal("expected toggle")
	}
	if !log.turns[0].tools[0].expanded {
		t.Error("tool should be expanded")
	}
}

func TestToolSummary(t *testing.T) {
	s := toolSummary("read_file", `{"path":"README.md"}`)
	if s == "" || s == `{"path":"README.md"}` {
		t.Errorf("summary = %q", s)
	}
}

func TestTurnRenderContainsUser(t *testing.T) {
	var log turnLog
	log.startTurn("hello")
	out := log.render()
	if out == "" {
		t.Fatal("empty render")
	}
}
