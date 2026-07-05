package tui

import (
	"fmt"
	"strings"

	"codeagent.local/agent/internal/permission"
)

type toolCard struct {
	name     string
	summary  string
	result   string
	expanded bool
	running  bool
}

type turn struct {
	userText      string
	assistantText string
	streaming     bool
	isError       bool
	isSystem      bool
	tools         []toolCard
}

type turnLog struct {
	turns []turn
}

func (tl *turnLog) startTurn(userText string) {
	tl.turns = append(tl.turns, turn{userText: userText})
}

func (tl *turnLog) currentTurn() *turn {
	if len(tl.turns) == 0 {
		return nil
	}
	return &tl.turns[len(tl.turns)-1]
}

func (tl *turnLog) appendDelta(delta string) {
	t := tl.currentTurn()
	if t == nil {
		return
	}
	t.assistantText += delta
	t.streaming = true
}

func (tl *turnLog) finishAssistant() {
	if t := tl.currentTurn(); t != nil {
		t.streaming = false
	}
}

func (tl *turnLog) addTool(name, args string) {
	t := tl.currentTurn()
	if t == nil {
		return
	}
	t.tools = append(t.tools, toolCard{
		name:    name,
		summary: toolSummary(name, args),
		running: true,
	})
}

func (tl *turnLog) finishTool(result string) {
	t := tl.currentTurn()
	if t == nil || len(t.tools) == 0 {
		return
	}
	last := &t.tools[len(t.tools)-1]
	last.result = result
	last.running = false
}

func (tl *turnLog) appendSystem(text string) {
	tl.turns = append(tl.turns, turn{
		assistantText: text,
		isSystem:      true,
	})
}

func (tl *turnLog) appendError(text string) {
	tl.turns = append(tl.turns, turn{
		assistantText: text,
		isError:       true,
	})
}

func (tl *turnLog) toggleLastToolExpand() bool {
	for i := len(tl.turns) - 1; i >= 0; i-- {
		if len(tl.turns[i].tools) == 0 {
			continue
		}
		last := &tl.turns[i].tools[len(tl.turns[i].tools)-1]
		last.expanded = !last.expanded
		return true
	}
	return false
}

func toolSummary(name, args string) string {
	formatted := permission.FormatRequest(name, args)
	for _, line := range strings.Split(formatted, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || line == name {
			continue
		}
		return line
	}
	return truncate(args, 48)
}

func (tl *turnLog) render() string {
	if len(tl.turns) == 0 {
		return ""
	}
	var sb strings.Builder
	for i, t := range tl.turns {
		if i > 0 {
			sb.WriteByte('\n')
		}
		sb.WriteString(renderTurn(t))
	}
	return sb.String()
}

func renderTurn(t turn) string {
	var body strings.Builder

	if t.userText != "" {
		body.WriteString(styleUser.Render("❯ "))
		body.WriteString(t.userText)
		body.WriteByte('\n')
	}
	for _, tool := range t.tools {
		body.WriteString(renderToolCard(tool))
		body.WriteByte('\n')
	}
	if t.assistantText != "" || t.streaming {
		prefix := styleAsst.Render("◆ ")
		textStyle := styleAsst
		if t.isError {
			prefix = styleErr.Render("✕ ")
			textStyle = styleErr
		} else if t.isSystem {
			prefix = styleSys.Render("· ")
			textStyle = styleSys
		}
		body.WriteString(prefix)
		body.WriteString(textStyle.Render(t.assistantText))
		if t.streaming {
			body.WriteString(styleAsst.Render("▌"))
		}
	}
	text := strings.TrimRight(body.String(), "\n")
	if text == "" {
		return ""
	}
	return styleTurnBox.Render(text)
}

func renderToolCard(tc toolCard) string {
	chevron := "▸"
	if tc.expanded {
		chevron = "▾"
	}
	head := fmt.Sprintf("%s %s  %s", chevron, tc.name, tc.summary)
	if tc.running {
		head += styleSys.Render(" · running…")
	}
	if !tc.expanded {
		return styleToolBox.Render(head)
	}
	var b strings.Builder
	b.WriteString(head)
	if tc.result != "" {
		b.WriteByte('\n')
		for _, line := range strings.Split(truncate(tc.result, 1200), "\n") {
			b.WriteString(styleSys.Render("  │ "))
			b.WriteString(line)
			b.WriteByte('\n')
		}
	}
	return styleToolBox.Render(strings.TrimRight(b.String(), "\n"))
}

func spinnerFrame(n int) string {
	frames := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
	if n < 0 {
		n = 0
	}
	return frames[n%len(frames)]
}

func statusLine(model string, turn int, phase string, activity string, tick int) string {
	modelShort := model
	if i := strings.LastIndex(model, "/"); i >= 0 {
		modelShort = model[i+1:]
	}
	base := fmt.Sprintf("%s · turn %d · %s", modelShort, turn, phase)
	switch phase {
	case "running":
		act := activity
		if act == "" {
			act = "working"
		}
		return styleStatus.Render(fmt.Sprintf("%s %s · %s", spinnerFrame(tick), act, base))
	case "waiting":
		return styleStatus.Render(base + " · Y/N on keyboard")
	default:
		return styleStatus.Render(base)
	}
}
