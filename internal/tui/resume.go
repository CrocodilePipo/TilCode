package tui

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"

	"tilcode/internal/agent"
	"tilcode/internal/compact"
	"tilcode/internal/conversation"
	"tilcode/internal/llm"
	"tilcode/internal/session"
)

type sessionItem struct {
	info session.SessionInfo
}

func (i sessionItem) FilterValue() string { return i.info.Title + " " + i.info.Model + " " + i.info.ID }
func (i sessionItem) Title() string       { return i.info.Title }
func (i sessionItem) Description() string {
	model := i.info.Model
	if model == "" {
		model = "unknown model"
	}
	return session.RelativeTime(i.info.ModifiedAt, time.Now()) + " - " + model + " - " + session.FormatSize(i.info.Size)
}

func (m *Model) beginResume() tea.Cmd {
	m.state = stateResuming
	m.resumeList = list.New([]list.Item{}, list.NewDefaultDelegate(), max(20, m.width-4), max(5, m.height-6))
	m.resumeList.Title = "Loading sessions..."
	m.resumeList.SetShowStatusBar(false)
	m.resumeList.SetFilteringEnabled(false)
	return func() tea.Msg {
		infos, err := session.ListSessions(m.sessionsDir)
		if err != nil {
			return resumeListMsg{err: err}
		}
		items := make([]list.Item, 0, len(infos))
		for _, info := range infos {
			items = append(items, sessionItem{info: info})
		}
		return resumeListMsg{items: items}
	}
}

type resumeListMsg struct {
	items []list.Item
	err   error
}

func (m Model) updateResuming(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case resumeListMsg:
		if msg.err != nil {
			m.state = stateIdle
			return m, tea.Println(errorBlock(msg.err))
		}
		m.resumeList = list.New(msg.items, list.NewDefaultDelegate(), max(20, m.width-4), max(5, m.height-6))
		m.resumeList.Title = "Resume session"
		m.resumeList.SetShowStatusBar(true)
		m.resumeList.SetFilteringEnabled(true)
		m.state = stateResuming
		return m, nil
	case tea.KeyPressMsg:
		switch msg.Code {
		case tea.KeyEsc:
			m.state = stateIdle
			return m, nil
		case tea.KeyEnter:
			item, ok := m.resumeList.SelectedItem().(sessionItem)
			if !ok {
				m.state = stateIdle
				return m, tea.Println(systemNoticeBlock("No session selected"))
			}
			m.dispatchSessionEnd()
			if m.hookEngine != nil {
				m.hookEngine.ResetForNewSession()
			}
			count, err := m.applyResume(context.Background(), item.info)
			m.state = stateIdle
			if err != nil {
				return m, tea.Println(errorBlock(err))
			}
			m.dispatchSessionResume()
			return m, tea.Sequence(
				tea.Println(systemNoticeBlock(fmt.Sprintf("Resumed session %s with %d messages", item.info.ID, count))),
				tea.Println(m.renderSessionHistory(m.conv.Messages())),
			)
		}
	}
	var cmd tea.Cmd
	m.resumeList, cmd = m.resumeList.Update(msg)
	return m, cmd
}

func (m *Model) applyResume(ctx context.Context, info session.SessionInfo) (int, error) {
	loaded, err := session.LoadSessionWithMeta(info.Dir)
	if err != nil {
		return 0, err
	}
	msgs := loaded.Messages
	if shouldCompressOnResume(m.runtime, msgs) && m.provider != nil {
		tempConv := conversation.NewFromMessages(msgs, nil, nil)
		tempAgent := agent.New(m.provider, m.registry, m.version, m.engine,
			agent.WithRuntime(m.runtime),
			agent.WithMemoryManager(m.memMgr),
			agent.WithPromptContext(m.instructions, m.memoryText),
		)
		defs := m.registry.Definitions()
		if _, _, err := tempAgent.RunForceCompact(ctx, tempConv, defs); err == nil {
			msgs = tempConv.Messages()
		}
	}
	if !loaded.LastMessage.IsZero() && time.Since(loaded.LastMessage) > 6*time.Hour {
		msgs = append(msgs, llm.Message{Role: llm.RoleUser, Content: "[system] This session was paused for " + time.Since(loaded.LastMessage).Round(time.Minute).String() + ". Some context may be stale; reread relevant files if needed."})
	}
	newCtx, err := compact.OpenSessionContext(m.root, info.ID)
	if err != nil {
		return 0, err
	}
	writer, err := session.OpenWriter(info.Dir)
	if err != nil {
		return 0, err
	}
	if m.writer != nil {
		_ = m.writer.Close()
	}
	m.writer = writer
	if m.recorder != nil {
		m.recorder.SetWriter(writer)
	}
	if m.runtime != nil {
		m.runtime.ResetForNewSession(newCtx)
	}
	var onAppend func(llm.Message)
	var onReplace func([]llm.Message)
	if m.recorder != nil {
		onAppend = m.recorder.Append
		onReplace = m.recorder.Replace
	}
	m.conv = conversation.NewFromMessages(msgs, onAppend, onReplace)
	m.agent = nil
	if m.provider != nil {
		m.configureProviderDependents(m.provider)
	}
	return len(msgs), nil
}

func shouldCompressOnResume(runtime *agent.SessionRuntime, msgs []llm.Message) bool {
	if runtime == nil {
		return false
	}
	_, _, window := runtime.Snapshot()
	if window <= compact.SummaryReserve+compact.AutoSafetyMargin {
		return false
	}
	estimated := compact.EstimateTokens(0, msgs, 0)
	return estimated >= int64(window-compact.SummaryReserve-compact.AutoSafetyMargin)
}

func sessionsDir(root string) string {
	return filepath.Join(root, ".tilcode", "sessions")
}

func (m Model) renderSessionHistory(msgs []llm.Message) string {
	const maxMessages = 40
	total := len(msgs)
	if total == 0 {
		return systemNoticeBlock("Loaded history is empty.")
	}
	start := 0
	if total > maxMessages {
		start = total - maxMessages
	}
	var lines []string
	if start > 0 {
		lines = append(lines, fmt.Sprintf("Loaded history: showing last %d of %d messages", total-start, total))
	} else {
		lines = append(lines, fmt.Sprintf("Loaded history: %d messages", total))
	}
	for _, msg := range msgs[start:] {
		switch msg.Role {
		case llm.RoleUser:
			lines = append(lines, historyLine("user", msg.Content))
		case llm.RoleAssistant:
			if strings.TrimSpace(msg.Content) != "" {
				lines = append(lines, historyLine("assistant", msg.Content))
			}
			if len(msg.ToolCalls) > 0 {
				var names []string
				for _, call := range msg.ToolCalls {
					names = append(names, call.Name)
				}
				lines = append(lines, historyLine("assistant tools", strings.Join(names, ", ")))
			}
		case llm.RoleTool:
			lines = append(lines, historyLine("tool", fmt.Sprintf("%d result(s)", len(msg.ToolResults))))
		default:
			lines = append(lines, historyLine(msg.Role, msg.Content))
		}
	}
	return systemNoticeBlock(strings.Join(lines, "\n"))
}

func historyLine(role, content string) string {
	content = strings.Join(strings.Fields(content), " ")
	if len([]rune(content)) > 500 {
		content = string([]rune(content)[:497]) + "..."
	}
	if strings.TrimSpace(content) == "" {
		content = "(empty)"
	}
	return role + ": " + content
}
