package tui

import (
	"testing"
	"time"

	"github.com/atotto/clipboard"
)

func TestEnterInsertsNewlineDuringPaste(t *testing.T) {
	clip := "line one\nline two\nline three"
	orig := readClipboard
	readClipboard = func() (string, error) { return clip, nil }
	t.Cleanup(func() { readClipboard = orig })

	now := time.Now()
	if !enterInsertsNewlineDuringPaste("line one", now) {
		t.Fatal("expected newline after first pasted line")
	}
	if !enterInsertsNewlineDuringPaste("line one\nline two", now) {
		t.Fatal("expected newline after second pasted line")
	}
	if enterInsertsNewlineDuringPaste(clip, now) {
		t.Fatal("full paste should send on enter, not newline")
	}
	if enterInsertsNewlineDuringPaste("line one", now.Add(-pasteEnterWindow-time.Millisecond)) {
		t.Fatal("stale edit should send on enter")
	}
}

func TestEnterInsertsNewlineDuringPasteSingleLineClipboard(t *testing.T) {
	orig := readClipboard
	readClipboard = func() (string, error) { return "only one line", nil }
	t.Cleanup(func() { readClipboard = orig })

	if enterInsertsNewlineDuringPaste("only one line", time.Now()) {
		t.Fatal("single-line clipboard should not force newline")
	}
}

func TestReadClipboardDefault(t *testing.T) {
	if readClipboard == nil {
		t.Fatal("readClipboard unset")
	}
	_ = clipboard.ReadAll // ensure import kept for default wiring
}
