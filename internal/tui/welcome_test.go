package tui

import (
	"strings"
	"testing"
)

func TestEmptyStateContent(t *testing.T) {
	out := emptyStateContent(100)
	if out == "" {
		t.Fatal("empty content")
	}
	if !strings.Contains(out, "code-agent") {
		t.Fatalf("missing title: %q", out)
	}
}
