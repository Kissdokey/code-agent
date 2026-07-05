package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"codeagent.local/agent/internal/agent"
	"codeagent.local/agent/internal/commands"
	"codeagent.local/agent/internal/config"
	"codeagent.local/agent/internal/permission"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
)

type phase int

const (
	phaseIdle phase = iota
	phaseRunning
	phasePermission
)

type agentEventMsg struct {
	ev agent.Event
}

type agentDoneMsg struct {
	res *agent.RunResult
	err error
}

type tickMsg time.Time

// Model is the bubbletea model for the coding agent TUI.
type Model struct {
	cfg     *config.Config
	agent   *agent.Agent
	pending *permission.PendingApprover

	textarea textarea.Model
	viewport viewport.Model
	log      turnLog

	events chan agent.Event
	done   chan agentDoneMsg

	width  int
	height int

	phase       phase
	turn        int
	activity    string
	spinnerTick int
	followTail  bool // auto-scroll log when true (user at bottom)
	permLines   []string
	agentCancel context.CancelFunc

	lastComposerEdit time.Time // last keystroke/paste in the input box
}

const defaultSystemPrompt = "You are a coding agent. Use tools to inspect and modify the workspace when helpful. Be concise."

// NewModel builds a TUI model wired to an agent instance.
func NewModel(cfg *config.Config, a *agent.Agent, pending *permission.PendingApprover) *Model {
	ta := textarea.New()
	ta.Focus()
	ta.CharLimit = 8000
	ta.SetWidth(80)
	ta.SetHeight(3)
	ta.ShowLineNumbers = false
	ta.KeyMap.InsertNewline = key.NewBinding(key.WithKeys("ctrl+enter", "ctrl+j"))
	ta.Placeholder = "Type a message…"
	ta.Prompt = "❯ "

	vp := viewport.New(80, 20)
	vp.MouseWheelEnabled = true

	m := &Model{
		cfg:        cfg,
		agent:      a,
		pending:    pending,
		textarea:   ta,
		viewport:   vp,
		events:     make(chan agent.Event, 128),
		done:       make(chan agentDoneMsg, 1),
		phase:      phaseIdle,
		followTail: true,
	}
	a.Observer = m.onAgentEvent
	return m
}

func (m *Model) onAgentEvent(ev agent.Event) {
	select {
	case m.events <- ev:
	default:
	}
}

func (m *Model) Init() tea.Cmd {
	return tea.Batch(textarea.Blink, waitAgentEvent(m.events), waitAgentDone(m.done))
}

func tickCmd() tea.Cmd {
	return tea.Tick(120*time.Millisecond, func(t time.Time) tea.Msg { return tickMsg(t) })
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.applyLayout()
		m.refreshViewport(m.followTail)
		return m, nil

	case tickMsg:
		if m.phase == phaseRunning {
			m.spinnerTick++
			return m, tickCmd()
		}
		return m, nil

	case tea.KeyMsg:
		if m.phase == phasePermission {
			return m.handlePermissionKey(msg)
		}
		if isHistoryScrollKey(msg) {
			return m.updateViewport(msg)
		}
		if msg.Type == tea.KeyEnter {
			return m.handleComposerEnter(msg)
		}
		if m.phase == phaseRunning {
			switch msg.String() {
			case "ctrl+c", "q":
				if m.agentCancel != nil {
					m.agentCancel()
				}
				return m, tea.Quit
			case "ctrl+o":
				if m.log.toggleLastToolExpand() {
					m.refreshViewport(false)
				}
				return m, nil
			}
			return m.updateViewport(msg)
		}
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "ctrl+o":
			if m.log.toggleLastToolExpand() {
				m.refreshViewport(false)
			}
			return m, nil
		}

	case tea.MouseMsg:
		if m.phase != phasePermission {
			return m.updateViewport(msg)
		}

	case agentEventMsg:
		m.handleAgentEvent(msg.ev)
		return m, waitAgentEvent(m.events)

	case agentDoneMsg:
		m.phase = phaseIdle
		m.activity = ""
		m.agentCancel = nil
		if msg.err != nil && msg.res == nil {
			m.log.appendError(msg.err.Error())
		} else if msg.res != nil {
			m.turn = msg.res.Turns
			if msg.res.Status == agent.StatusDone {
				m.log.appendSystem(fmt.Sprintf("Done · %d turn(s)", msg.res.Turns))
			} else if msg.res.Err != nil {
				m.log.appendError(msg.res.Err.Error())
			}
		}
		m.refreshViewport(false)
		return m, tea.Batch(waitAgentEvent(m.events), waitAgentDone(m.done))
	}

	if m.phase == phasePermission {
		return m.updateViewport(msg)
	}
	if m.phase == phaseRunning {
		return m.updateViewport(msg)
	}

	var cmd tea.Cmd
	m.textarea, cmd = m.textarea.Update(msg)
	m.markComposerEdited()
	return m, cmd
}

func (m *Model) handleComposerEnter(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	if key == "ctrl+enter" || key == "ctrl+return" {
		return m.insertComposerNewline()
	}
	if enterInsertsNewlineDuringPaste(m.textarea.Value(), m.lastComposerEdit) {
		return m.insertComposerNewline()
	}
	return m.submit()
}

func (m *Model) insertComposerNewline() (tea.Model, tea.Cmd) {
	m.textarea.InsertRune('\n')
	m.markComposerEdited()
	return m, textarea.Blink
}

func (m *Model) markComposerEdited() {
	m.lastComposerEdit = time.Now()
}

func isHistoryScrollKey(msg tea.KeyMsg) bool {
	switch msg.String() {
	case "pgup", "pgdown", "ctrl+u", "ctrl+d":
		return true
	default:
		return false
	}
}

func (m *Model) updateViewport(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	m.viewport, cmd = m.viewport.Update(msg)
	if m.viewport.AtBottom() {
		m.followTail = true
	} else {
		m.followTail = false
	}
	return m, cmd
}

func (m *Model) handlePermissionKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := permissionKey(msg)
	switch key {
	case "y", "enter":
		m.pending.Respond(true)
		m.phase = phaseRunning
		m.activity = "resuming…"
		m.permLines = nil
		m.textarea.Focus()
		m.applyLayout()
		m.refreshViewport(false)
		return m, tea.Batch(tickCmd(), textarea.Blink)
	case "n", "esc":
		m.pending.Respond(false)
		m.phase = phaseRunning
		m.activity = "resuming…"
		m.permLines = nil
		m.textarea.Focus()
		m.applyLayout()
		m.refreshViewport(false)
		return m, tea.Batch(tickCmd(), textarea.Blink)
	case "ctrl+c", "q":
		m.pending.Respond(false)
		if m.agentCancel != nil {
			m.agentCancel()
		}
		return m, tea.Quit
	}
	return m, nil
}

func permissionKey(msg tea.KeyMsg) string {
	if msg.Type == tea.KeyRunes && len(msg.Runes) == 1 {
		return strings.ToLower(string(msg.Runes[0]))
	}
	return strings.ToLower(msg.String())
}

func (m *Model) submit() (tea.Model, tea.Cmd) {
	text := strings.TrimSpace(m.textarea.Value())
	if text == "" || m.phase == phaseRunning {
		return m, nil
	}
	m.textarea.Reset()

	if commands.IsCommand(text) {
		return m.handleCommand(text)
	}

	m.log.startTurn(text)
	m.followTail = true
	m.refreshViewport(true)
	m.phase = phaseRunning
	m.activity = "Thinking…"
	m.spinnerTick = 0

	ctx, cancel := context.WithCancel(context.Background())
	m.agentCancel = cancel

	go func(input string) {
		res, err := m.agent.Run(ctx, input)
		m.done <- agentDoneMsg{res: res, err: err}
	}(text)

	return m, tea.Batch(textarea.Blink, waitAgentDone(m.done), tickCmd())
}

func (m *Model) handleCommand(input string) (tea.Model, tea.Cmd) {
	name, args, ok := commands.Parse(input)
	if !ok {
		return m, textarea.Blink
	}
	res := commands.Execute(commands.Context{
		Config:  m.cfg,
		Agent:   m.agent,
		Session: m.agent.Session,
		Turn:    m.turn,
		Phase:   m.phaseName(),
	}, name, args)

	if res.Quit {
		return m, tea.Quit
	}

	if res.Cleared {
		m.log = turnLog{}
		m.turn = 0
		m.followTail = true
		if res.Output != "" {
			m.log.appendSystem(res.Output)
		}
		m.applyLayout()
		m.refreshViewport(true)
		return m, textarea.Blink
	}

	if res.ModelChanged && res.NewModel != "" {
		m.cfg.Provider.Model = res.NewModel
	}

	m.log.startTurn(input)
	if res.Output != "" {
		m.log.appendSystem(res.Output)
	}
	m.followTail = true
	m.refreshViewport(true)
	return m, textarea.Blink
}

func (m *Model) handleAgentEvent(ev agent.Event) {
	switch ev.Kind {
	case agent.EventTurnStart:
		m.activity = "Thinking…"
	case agent.EventAssistantDelta:
		m.activity = "Writing…"
		m.log.appendDelta(ev.Text)
	case agent.EventAssistantMessage:
		m.log.finishAssistant()
		m.turn = ev.Turn
	case agent.EventToolCall:
		if ev.Tool != nil {
			m.activity = fmt.Sprintf("Running %s…", ev.Tool.Name)
			m.log.addTool(ev.Tool.Name, ev.Tool.Arguments)
		}
	case agent.EventToolResult:
		m.log.finishTool(ev.Text)
		m.activity = "Thinking…"
	case agent.EventPermissionRequest:
		req := permission.NewRequest(*ev.Tool)
		lines := permission.PromptLines(req)
		lines = append(lines, "", "  Keyboard only (chat input disabled):")
		lines = append(lines, "  Y / Enter  allow     N / Esc  deny")
		m.permLines = lines
		m.phase = phasePermission
		m.activity = "permission"
		m.textarea.Blur()
		m.applyLayout()
	case agent.EventPermissionDenied:
		m.log.appendSystem(ev.Text)
	case agent.EventError, agent.EventFailed:
		if ev.Text != "" {
			m.log.appendError(ev.Text)
		}
	case agent.EventDone:
		m.turn = ev.Turn
	}
	m.refreshViewport(false)
}

func (m *Model) refreshViewport(forceBottom bool) {
	yOff := m.viewport.YOffset
	atBottom := m.viewport.AtBottom()
	content := m.log.render()
	if content == "" {
		content = emptyStateContent(m.width)
	}
	m.viewport.SetContent(content)
	if len(m.log.turns) == 0 {
		m.viewport.SetYOffset(0)
		return
	}
	if forceBottom || m.followTail || atBottom {
		m.viewport.GotoBottom()
	} else {
		m.viewport.SetYOffset(yOff)
	}
}

func (m *Model) applyLayout() {
	if m.width == 0 {
		m.width = 80
	}
	if m.height == 0 {
		m.height = 24
	}
	headerH := 2 // status line + rule
	inputH := 7  // textarea (5 lines) + padding
	if m.phase == phasePermission {
		inputH = 2
	}
	permH := 0
	if m.phase == phasePermission && len(m.permLines) > 0 {
		permH = len(m.permLines) + 4
		if permH > m.height/2 {
			permH = m.height / 2
		}
	}
	vpH := m.height - headerH - inputH - permH
	if vpH < 5 {
		vpH = 5
	}
	m.viewport.Width = m.width
	m.viewport.Height = vpH
	if m.phase != phasePermission {
		m.textarea.SetWidth(m.width)
		m.textarea.SetHeight(5)
	}
	m.refreshViewport(false)
}

func (m *Model) headerView() string {
	return "  " + statusLine(m.cfg.Provider.Model, m.turn, m.phaseName(), m.activity, m.spinnerTick)
}

func (m *Model) chatView() string {
	return m.viewport.View()
}

func (m *Model) inputView() string {
	if m.phase == phasePermission {
		line := "⚠  Permission — press Y (allow) or N (deny) on keyboard  ·  chat input disabled"
		return styleInputBox.Width(m.width).Render(stylePermAction.Render(line))
	}
	return styleInputBox.Width(m.width).Render(m.textarea.View())
}

func (m *Model) phaseName() string {
	switch m.phase {
	case phaseRunning:
		return "running"
	case phasePermission:
		return "waiting"
	default:
		return "idle"
	}
}

func (m *Model) View() string {
	if m.width == 0 {
		return "Initializing…"
	}
	var b strings.Builder
	b.WriteString(m.headerView())
	b.WriteByte('\n')
	b.WriteString(styleHeaderRule.Width(m.width).Render(strings.Repeat("─", max(1, m.width))))
	b.WriteByte('\n')
	b.WriteString(m.chatView())
	b.WriteByte('\n')
	if m.phase == phasePermission && len(m.permLines) > 0 {
		title := styleUser.Render("Permission required")
		body := strings.Join(m.permLines, "\n")
		b.WriteString(stylePermBox.Width(m.width - 2).Render(title + "\n\n" + body))
		b.WriteByte('\n')
	}
	b.WriteString(m.inputView())
	return b.String()
}

func waitAgentEvent(ch <-chan agent.Event) tea.Cmd {
	return func() tea.Msg {
		ev, ok := <-ch
		if !ok {
			return nil
		}
		return agentEventMsg{ev}
	}
}

func waitAgentDone(ch <-chan agentDoneMsg) tea.Cmd {
	return func() tea.Msg {
		msg, ok := <-ch
		if !ok {
			return nil
		}
		return msg
	}
}
