package tui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"

	"tilcode/internal/config"
	"tilcode/internal/llm"
)

type providerItem struct {
	cfg config.ProviderConfig
}

func (i providerItem) FilterValue() string { return i.cfg.Name + " " + i.cfg.Model }
func (i providerItem) Title() string       { return i.cfg.Name }
func (i providerItem) Description() string { return i.cfg.Model }

func (m Model) updateSelecting(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok && key.Code == tea.KeyEnter {
		item, ok := m.list.SelectedItem().(providerItem)
		if !ok {
			return m, tea.Println(errorBlockText("provider 选择无效"))
		}
		provider, err := llm.New(item.cfg)
		if err != nil {
			return m, tea.Println(errorBlock(fmt.Errorf("初始化 provider 失败: %w", err)))
		}
		m.provider = provider
		if m.runtime != nil {
			m.runtime.SetContextWindow(item.cfg.EffectiveContextWindow())
		}
		m.configureProviderDependents(m.provider)
		m.state = stateIdle
		return m, m.textarea.Focus()
	}
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}
