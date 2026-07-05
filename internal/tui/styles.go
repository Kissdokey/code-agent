package tui

import "github.com/charmbracelet/lipgloss"

var (
	styleWelcome = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("86"))
	styleUser    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("86"))
	styleAsst    = lipgloss.NewStyle().Foreground(lipgloss.Color("252"))
	styleSys     = lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	styleErr     = lipgloss.NewStyle().Foreground(lipgloss.Color("203"))
	styleStatus  = lipgloss.NewStyle().Foreground(lipgloss.Color("243"))
	styleHeaderRule = lipgloss.NewStyle().Foreground(lipgloss.Color("238"))

	styleTurnBox = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("238")).
			Padding(0, 1)

	styleToolBox = lipgloss.NewStyle().
			Foreground(lipgloss.Color("214")).
			Border(lipgloss.NormalBorder(), false, false, false, true).
			BorderForeground(lipgloss.Color("238")).
			Padding(0, 0, 0, 1).
			MarginLeft(1)

	stylePermBox = lipgloss.NewStyle().
			Border(lipgloss.DoubleBorder()).
			BorderForeground(lipgloss.Color("214")).
			Foreground(lipgloss.Color("229")).
			Padding(0, 2).
			MarginTop(1)

	// Shown instead of the chat textarea during permission prompts.
	stylePermAction = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("229")).
			Padding(0, 1)

	styleInputBox = lipgloss.NewStyle().
			Border(lipgloss.NormalBorder(), true, false, false, false).
			BorderForeground(lipgloss.Color("238")).
			Padding(0, 1)
)

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "…"
}
