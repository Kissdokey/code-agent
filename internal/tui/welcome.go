package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// emptyStateContent is shown in the chat viewport when there is no history.
func emptyStateContent(width int) string {
	cardW := min(76, max(48, width-6))
	var body strings.Builder
	body.WriteString(styleWelcome.Render("code-agent"))
	body.WriteString("\n\n")
	body.WriteString(styleSys.Render("Terminal coding agent with tools and permissions."))
	body.WriteString("\n\n")
	body.WriteString(styleSys.Render("Enter send · Ctrl+Enter newline · PgUp/PgDn scroll"))
	body.WriteString("\n")
	body.WriteString(styleSys.Render("Ctrl+O expand tool · /help commands · q quit"))
	card := styleTurnBox.Width(cardW).Padding(1, 2).Render(body.String())
	return lipgloss.NewStyle().Padding(1, 2).Render(card)
}
