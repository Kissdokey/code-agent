package tui

import (
	"strings"
	"time"

	"github.com/atotto/clipboard"
)

var readClipboard = clipboard.ReadAll

const pasteEnterWindow = 400 * time.Millisecond

func normalizeEOL(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	return s
}

// enterInsertsNewlineDuringPaste reports whether Enter should insert a newline
// instead of sending. Windows coninput emits Enter after each pasted line
// instead of bracketed paste; compare input to the multiline clipboard.
func enterInsertsNewlineDuringPaste(input string, lastEdit time.Time) bool {
	if time.Since(lastEdit) > pasteEnterWindow {
		return false
	}
	clip, err := readClipboard()
	if err != nil || clip == "" {
		return false
	}
	clip = normalizeEOL(clip)
	input = normalizeEOL(input)
	if !strings.Contains(clip, "\n") {
		return false
	}
	if input == clip {
		return false
	}

	lines := strings.Split(clip, "\n")
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	if len(lines) < 2 {
		return false
	}
	for i := 1; i < len(lines); i++ {
		if input == strings.Join(lines[:i], "\n") {
			return true
		}
	}
	return false
}
