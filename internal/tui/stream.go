package tui

import (
	"context"
	"strings"
	"time"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"

	"tilcode/internal/agent"
	"tilcode/internal/permission"
	"tilcode/internal/tool"
)

type streamMsg agent.Event

func waitForEvent(ch <-chan agent.Event) tea.Cmd {
	return func() tea.Msg {
		event, ok := <-ch
		if !ok {
			return streamMsg{Done: true}
		}
		return streamMsg(event)
	}
}

func (m Model) updateIdle(msg tea.Msg) (tea.Model, tea.Cmd) {
	if msg, ok := msg.(compactCommandMsg); ok {
		return m, tea.Println(systemNoticeBlock(formatCompactNotice(msg.event)))
	}
	if key, ok := msg.(tea.KeyPressMsg); ok {
		if cmd, consumed := m.handleCompletionKey(key); consumed {
			return m, cmd
		}
		switch key.Code {
		case tea.KeyEnter:
			if key.Mod == tea.ModAlt {
				break
			}
			text := strings.TrimSpace(m.textarea.Value())
			if text == "" {
				return m, nil
			}
			if mode, ok := parseModeCommand(text); ok {
				m.mode = mode
				m.textarea.Reset()
				m.completion.Hide()
				return m, tea.Println(systemNoticeBlock("Permission mode: " + m.mode.String()))
			}
			if cmd, handled := m.dispatchSlash(text); handled {
				m.textarea.Reset()
				m.completion.Hide()
				return m, cmd
			}
			if result := m.dispatchUserPromptSubmit(text); result.Blocked {
				reason := result.Reason
				if result.BlockingHookName != "" {
					reason = "[hook " + result.BlockingHookName + "] " + reason
				}
				return m, tea.Println(errorBlockText(reason))
			}
			if m.provider == nil {
				return m, tea.Println(errorBlockText("no provider selected"))
			}
			displayText := text
			m.conv.AddUser(text)
			m.startTurn()
			m.textarea.Reset()
			m.completion.Hide()
			return m, tea.Sequence(tea.Println(userBlock(displayText)), waitForEvent(m.events), m.spinner.Tick)
		}
	}
	var cmd tea.Cmd
	m.textarea, cmd = m.textarea.Update(msg)
	m.syncCompletionFromInput()
	return m, cmd
}

func (m Model) updateStreaming(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case streamMsg:
		if msg.Compact != nil {
			return m, tea.Sequence(tea.Println(systemNoticeBlock(formatCompactNotice(msg.Compact))), waitForEvent(m.events))
		}
		if msg.Approval != nil {
			m.pending = msg.Approval
			m.approveCursor = 0
			m.state = stateApproving
			return m, nil
		}
		if msg.Err != nil {
			m.finishTurn()
			return m, tea.Println(errorBlock(msg.Err))
		}
		if msg.Tool != nil {
			switch msg.Tool.Phase {
			case agent.PhaseStart:
				m.curTools = append(m.curTools, toolDisplay{name: msg.Tool.Name, args: msg.Tool.Args})
				if m.curReply != "" {
					reply := m.curReply
					m.curReply = ""
					return m, tea.Sequence(tea.Println(m.renderMarkdownWithoutDone(reply)), waitForEvent(m.events))
				}
				return m, waitForEvent(m.events)
			case agent.PhaseEnd:
				name, args := msg.Tool.Name, msg.Tool.Args
				if len(m.curTools) > 0 {
					name, args = m.curTools[0].name, m.curTools[0].args
					m.curTools = m.curTools[1:]
				}
				return m, tea.Sequence(
					tea.Println(toolLine(name, args)),
					tea.Println(toolResultSummary(msg.Tool.Result, msg.Tool.IsError)),
					waitForEvent(m.events),
				)
			}
		}
		if msg.Usage != nil {
			m.usageIn += msg.Usage.Input
			m.usageOut += msg.Usage.Output
			return m, waitForEvent(m.events)
		}
		if msg.Notice != "" {
			return m, tea.Sequence(tea.Println(systemNoticeBlock(msg.Notice)), waitForEvent(m.events))
		}
		if msg.Iter > 0 {
			m.iter = msg.Iter
			return m, waitForEvent(m.events)
		}
		if msg.Done {
			reply := m.curReply
			total := time.Since(m.turnStart)
			m.finishTurn()
			if strings.TrimSpace(reply) == "" {
				return m, nil
			}
			return m, tea.Println(m.renderMarkdown(reply, total))
		}
		if msg.Text != "" {
			m.curReply += msg.Text
			return m, waitForEvent(m.events)
		}
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		m.elapsed = time.Since(m.turnStart)
		return m, cmd
	}
	return m, nil
}

func (m Model) updateCompacting(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case compactCommandMsg:
		m.finishCompact()
		return m, tea.Println(systemNoticeBlock(formatCompactNotice(msg.event)))
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		m.elapsed = time.Since(m.turnStart)
		return m, cmd
	}
	return m, nil
}

func (m Model) updateApproving(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok || m.pending == nil {
		return m, nil
	}
	switch key.Keystroke() {
	case "up", "k":
		m.approveCursor = (m.approveCursor + 2) % 3
		return m, nil
	case "down", "j":
		m.approveCursor = (m.approveCursor + 1) % 3
		return m, nil
	case "1", "y":
		return m.submitApproval(permission.OutcomeAllowOnce)
	case "2":
		return m.submitApproval(permission.OutcomeAllowForever)
	case "3", "n", "d":
		return m.submitApproval(permission.OutcomeDenyOnce)
	case "enter", " ":
		return m.submitApproval(outcomeForIndex(m.approveCursor))
	}
	return m, nil
}

func (m Model) submitApproval(outcome permission.Outcome) (tea.Model, tea.Cmd) {
	req := m.pending
	m.pending = nil
	m.state = stateStreaming
	return m, tea.Batch(sendOutcome(req, outcome), waitForEvent(m.events))
}

func sendOutcome(req *agent.ApprovalRequest, outcome permission.Outcome) tea.Cmd {
	return func() tea.Msg {
		if req != nil {
			req.Respond <- outcome
		}
		return nil
	}
}

func outcomeForIndex(index int) permission.Outcome {
	switch index {
	case 1:
		return permission.OutcomeAllowForever
	case 2:
		return permission.OutcomeDenyOnce
	default:
		return permission.OutcomeAllowOnce
	}
}

func (m *Model) startTurn() {
	turnCtx, cancel := context.WithCancel(m.ctx)
	m.turnCancel = cancel
	m.curReply = ""
	m.curTools = nil
	m.iter = 0
	m.elapsed = 0
	m.turnStart = time.Now()
	if err := m.ensureAgent(); err != nil {
		m.events = nil
		m.state = stateIdle
		return
	}
	if strings.TrimSpace(m.activeCwd) != "" {
		turnCtx = tool.WithCwd(turnCtx, m.activeCwd)
	}
	m.events = m.agent.Run(turnCtx, m.conv, m.mode)
	m.state = stateStreaming
}

func (m *Model) finishTurn() {
	if m.turnCancel != nil {
		m.turnCancel()
	}
	m.curReply = ""
	m.curTools = nil
	m.events = nil
	m.pending = nil
	m.iter = 0
	m.turnCancel = nil
	m.state = stateIdle
}

func (m *Model) finishCompact() {
	if m.turnCancel != nil {
		m.turnCancel()
	}
	m.curReply = ""
	m.curTools = nil
	m.events = nil
	m.pending = nil
	m.iter = 0
	m.turnCancel = nil
	m.state = stateIdle
}
