package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"tilcode/internal/command"
)

type completionMenu struct {
	active  bool
	matches []*command.Command
	cursor  int
}

func (c *completionMenu) Update(input string, reg *command.Registry) {
	text := strings.TrimSpace(input)
	if !completionEligible(text) {
		c.Hide()
		return
	}
	c.active = true
	c.matches = reg.PrefixMatch(text)
	if c.cursor >= len(c.matches) {
		c.cursor = max(0, len(c.matches)-1)
	}
}

func (c *completionMenu) Hide() {
	c.active = false
	c.matches = nil
	c.cursor = 0
}

func (c completionMenu) View(width int) string {
	if !c.active {
		return ""
	}
	width = max(20, width)
	if len(c.matches) == 0 {
		return dimStyle.Render("  No command matches")
	}
	lines := make([]string, 0, len(c.matches))
	nameStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("81")).Bold(true)
	selectedStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("232")).Background(lipgloss.Color("81"))
	for i, item := range c.matches {
		name := "/" + item.Name
		line := fmt.Sprintf("%-12s %s", name, item.Description)
		if lipgloss.Width(line) > width {
			line = truncateWidth(line, width)
		}
		if i == c.cursor {
			lines = append(lines, selectedStyle.Render(line))
			continue
		}
		lines = append(lines, nameStyle.Render(name)+dimStyle.Render(strings.Repeat(" ", max(1, 12-lipgloss.Width(name)))+item.Description))
	}
	return strings.Join(lines, "\n")
}

func (c *completionMenu) move(delta int) {
	if !c.active || len(c.matches) == 0 {
		return
	}
	c.cursor = (c.cursor + delta + len(c.matches)) % len(c.matches)
}

func (c completionMenu) selected() (*command.Command, bool) {
	if !c.active || len(c.matches) == 0 || c.cursor < 0 || c.cursor >= len(c.matches) {
		return nil, false
	}
	return c.matches[c.cursor], true
}

func completionEligible(text string) bool {
	if !strings.HasPrefix(text, "/") || strings.ContainsAny(text, "\r\n") {
		return false
	}
	rest := strings.TrimPrefix(text, "/")
	return !strings.ContainsAny(rest, " \t")
}

func (m *Model) handleCompletionKey(key tea.KeyPressMsg) (tea.Cmd, bool) {
	if !m.completion.active {
		return nil, false
	}
	switch key.Code {
	case tea.KeyUp:
		m.completion.move(-1)
		return nil, true
	case tea.KeyDown:
		m.completion.move(1)
		return nil, true
	case tea.KeyEsc:
		m.completion.Hide()
		return nil, true
	case tea.KeyTab:
		if item, ok := m.completion.selected(); ok {
			return m.executeCompletedCommand(item), true
		}
		m.completion.Hide()
		return nil, true
	case tea.KeyEnter:
		if key.Mod == tea.ModAlt {
			return nil, false
		}
		if item, ok := m.completion.selected(); ok {
			return m.executeCompletedCommand(item), true
		}
		return nil, false
	}
	return nil, false
}

func (m *Model) executeCompletedCommand(item *command.Command) tea.Cmd {
	m.textarea.SetValue("/" + item.Name)
	cmd, _ := m.dispatchSlash("/" + item.Name)
	m.textarea.Reset()
	m.completion.Hide()
	return cmd
}

func (m *Model) syncCompletionFromInput() {
	m.syncSkillCommands()
	m.completion.Update(m.textarea.Value(), m.cmdRegistry)
}

func truncateWidth(text string, width int) string {
	if lipgloss.Width(text) <= width {
		return text
	}
	runes := []rune(text)
	for len(runes) > 0 && lipgloss.Width(string(runes)+"...") > width {
		runes = runes[:len(runes)-1]
	}
	return string(runes) + "..."
}
