package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestPermissionKeyFromRune(t *testing.T) {
	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'Y'}}
	if permissionKey(msg) != "y" {
		t.Errorf("got %q", permissionKey(msg))
	}
}
