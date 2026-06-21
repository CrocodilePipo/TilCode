package tui

import (
	"context"
	"os"

	tea "charm.land/bubbletea/v2"

	"tilcode/internal/command"
	"tilcode/internal/hook"
)

func (m *Model) baseHookPayload(event hook.Event) hook.Payload {
	cwd := m.Cwd()
	if cwd == "" {
		cwd, _ = os.Getwd()
	}
	return hook.Payload{
		"cwd":        cwd,
		"event":      string(event),
		"mode":       m.mode.String(),
		"session_id": m.SessionID(),
	}
}

func (m *Model) dispatchHook(ctx context.Context, event hook.Event, payload hook.Payload) hook.DispatchResult {
	if m.hookEngine == nil {
		return hook.DispatchResult{}
	}
	if payload == nil {
		payload = hook.Payload{}
	}
	for k, v := range m.baseHookPayload(event) {
		if _, exists := payload[k]; !exists {
			payload[k] = v
		}
	}
	result := m.hookEngine.Dispatch(ctx, event, payload)
	if len(result.InjectedPrompts) > 0 && m.runtime != nil {
		m.runtime.AppendReminders(result.InjectedPrompts...)
	}
	return result
}

func (m *Model) dispatchSessionStartCmd() tea.Cmd {
	return func() tea.Msg {
		m.setSessionEnded(false)
		m.dispatchHook(context.Background(), hook.EventSessionStart, nil)
		return nil
	}
}

func (m *Model) dispatchSessionEndCmd() tea.Cmd {
	return func() tea.Msg {
		m.dispatchSessionEnd()
		return nil
	}
}

func (m *Model) dispatchSessionEnd() {
	if m.isSessionEnded() {
		return
	}
	m.setSessionEnded(true)
	m.dispatchHook(context.Background(), hook.EventSessionEnd, nil)
}

func (m *Model) dispatchSessionResume() {
	m.setSessionEnded(false)
	m.dispatchHook(context.Background(), hook.EventSessionResume, nil)
}

func (m *Model) CloseHooks() {
	m.dispatchSessionEnd()
}

func (m *Model) isSessionEnded() bool {
	return m.sessionEnded != nil && *m.sessionEnded
}

func (m *Model) setSessionEnded(done bool) {
	if m.sessionEnded == nil {
		m.sessionEnded = new(bool)
	}
	*m.sessionEnded = done
}

func (m *Model) dispatchUserPromptSubmit(text string) hook.DispatchResult {
	return m.dispatchHook(m.ctx, hook.EventUserPromptSubmit, hook.Payload{"prompt": text})
}

func (m *Model) HookSummaries() []command.HookSummary {
	if m.hookEngine == nil {
		return nil
	}
	items := m.hookEngine.Summaries()
	out := make([]command.HookSummary, 0, len(items))
	for _, item := range items {
		out = append(out, command.HookSummary{
			Name:   item.Name,
			Event:  item.Event,
			Action: item.Action,
			Flags:  item.Flags,
			Source: item.Source,
		})
	}
	return out
}

func (m *Model) HookSources() []string {
	if m.hookEngine == nil {
		return nil
	}
	return m.hookEngine.Sources()
}
