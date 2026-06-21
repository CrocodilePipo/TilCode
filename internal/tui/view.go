package tui

import (
	"fmt"
	"math"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"tilcode/internal/agent"
	"tilcode/internal/permission"
)

var (
	boxStyle      = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 1)
	statusStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	errorStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("9"))
	dimStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	toolStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("81")).Bold(true)
	resultStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	approvalStyle = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 1).BorderForeground(lipgloss.Color("214"))
)

func (m Model) View() tea.View {
	if m.state == stateSelecting {
		return tea.NewView("\n" + m.list.View())
	}
	if m.state == stateResuming {
		return tea.NewView("\n" + m.resumeList.View())
	}

	var parts []string
	switch m.state {
	case stateApproving:
		parts = append(parts, approvalBlock(m.pending, m.approveCursor, max(20, m.width-4)))
	case stateStreaming:
		text := m.curReply
		if len(m.curTools) > 0 {
			lines := make([]string, 0, len(m.curTools)+1)
			for _, tool := range m.curTools {
				lines = append(lines, toolLine(tool.name, tool.args))
			}
			lines = append(lines, dimStyle.Render(fmt.Sprintf("%s Running... (%ds%s)", m.spinner.View(), int(m.elapsed.Seconds()), iterSuffix(m.iter))))
			text = strings.Join(lines, "\n")
		} else if text == "" {
			text = dimStyle.Render(fmt.Sprintf("%s Imagining... (%ds%s)", m.spinner.View(), int(m.elapsed.Seconds()), iterSuffix(m.iter)))
		} else {
			text = fmt.Sprintf("* %s\n%s", wrap(text, max(20, m.width-4)), dimStyle.Render(fmt.Sprintf("%s Imagining... (%ds%s)", m.spinner.View(), int(m.elapsed.Seconds()), iterSuffix(m.iter))))
		}
		parts = append(parts, text)
	case stateCompacting:
		parts = append(parts, dimStyle.Render(fmt.Sprintf("%s Compacting context... (%ds)", m.spinner.View(), int(m.elapsed.Seconds()))))
	}

	parts = append(parts, boxStyle.Width(max(20, m.width-4)).Render(m.textarea.View()))
	if completion := m.completion.View(max(20, m.width-4)); completion != "" {
		parts = append(parts, completion)
	}
	parts = append(parts, m.statusBar())
	return tea.NewView("\n" + strings.Join(parts, "\n\n"))
}

func (m Model) statusBar() string {
	left := modeLabel(m.mode)
	if m.coordinator {
		left += " [COORDINATOR]"
	}
	right := ""
	if m.provider != nil {
		right = m.provider.Model()
	}
	if m.usageIn > 0 || m.usageOut > 0 {
		right = fmt.Sprintf("%s  in %s out %s tok", right, compactNumber(m.usageIn), compactNumber(m.usageOut))
	}
	gap := max(1, m.width-lipgloss.Width(left)-lipgloss.Width(right)-2)
	return statusStyle.Render(left + strings.Repeat(" ", gap) + right)
}

func modeLabel(mode permission.Mode) string {
	switch mode {
	case permission.ModeAcceptEdits:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("82")).Bold(true).Render("ACCEPT EDITS")
	case permission.ModePlan:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("220")).Bold(true).Render("PLAN")
	case permission.ModeBypass:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true).Render("BYPASS")
	default:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("245")).Bold(true).Render("DEFAULT")
	}
}

func approvalBlock(req *agent.ApprovalRequest, cursor, width int) string {
	if req == nil {
		return ""
	}
	options := []string{
		"1. Allow once",
		"2. Always allow (write local settings)",
		"3. Deny once",
	}
	for i := range options {
		prefix := "  "
		style := dimStyle
		if i == cursor {
			prefix = "> "
			style = lipgloss.NewStyle().Foreground(lipgloss.Color("214")).Bold(true)
		}
		options[i] = style.Render(prefix + options[i])
	}
	body := strings.Join([]string{
		toolStyle.Render("* Approval required: " + req.Name),
		"  args: " + req.Args,
		dimStyle.Render("  reason: " + req.Reason),
		"",
		"Continue?",
		strings.Join(options, "\n"),
		"",
		dimStyle.Render("Up/Down select - Enter confirm - 1/2/3 direct - Esc cancel"),
	}, "\n")
	return approvalStyle.Width(width).Render(body)
}

func userBlock(text string) string {
	return fmt.Sprintf("* %s", text)
}

func (m Model) renderMarkdown(reply string, total time.Duration) string {
	rendered := m.renderMarkdownText(reply)
	return fmt.Sprintf("* %s\n%s", rendered, dimStyle.Render(fmt.Sprintf("Done in %s", formatDuration(total))))
}

func (m Model) renderMarkdownWithoutDone(reply string) string {
	return fmt.Sprintf("* %s", m.renderMarkdownText(reply))
}

func (m Model) renderMarkdownText(reply string) string {
	rendered := reply
	if m.renderer != nil {
		if out, err := m.renderer.Render(reply); err == nil {
			rendered = strings.TrimRight(out, "\n")
		}
	}
	return rendered
}

func toolLine(name, args string) string {
	return toolStyle.Render(fmt.Sprintf("* %s(%s)", name, args))
}

func toolResultSummary(result string, isError bool) string {
	style := resultStyle
	if isError {
		style = errorStyle
	}
	lines := strings.Split(strings.TrimSpace(result), "\n")
	if len(lines) > 8 {
		lines = append(lines[:8], "[truncated]")
	}
	if len(lines) == 0 {
		lines = []string{"(empty)"}
	}
	return style.Render("  -> " + strings.Join(lines, "\n     "))
}

func errorBlock(err error) string {
	return errorBlockText(err.Error())
}

func errorBlockText(text string) string {
	return errorStyle.Render("* Error: " + text)
}

func systemNoticeBlock(text string) string {
	return dimStyle.Render("* " + text)
}

func formatDuration(d time.Duration) string {
	if d < time.Second {
		return d.Round(time.Millisecond).String()
	}
	return d.Round(time.Second).String()
}

func wrap(text string, width int) string {
	if width <= 0 {
		return text
	}
	var out []string
	for _, line := range strings.Split(text, "\n") {
		for lipgloss.Width(line) > width {
			out = append(out, line[:min(len(line), width)])
			line = line[min(len(line), width):]
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

func iterSuffix(iter int) string {
	if iter <= 0 {
		return ""
	}
	return fmt.Sprintf(" - iter %d", iter)
}

func compactNumber(n int64) string {
	abs := math.Abs(float64(n))
	switch {
	case abs >= 1_000_000:
		return fmt.Sprintf("%.1fm", float64(n)/1_000_000)
	case abs >= 1_000:
		return fmt.Sprintf("%.1fk", float64(n)/1_000)
	default:
		return fmt.Sprintf("%d", n)
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
