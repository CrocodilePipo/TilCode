package prompt

import (
	"fmt"
	"sort"
	"strings"

	"charm.land/lipgloss/v2"
)

const CatBanner = "TilCode starfish banner"

func AssembleSystem(mods []Module) string {
	ordered := append([]Module(nil), mods...)
	sort.SliceStable(ordered, func(i, j int) bool {
		return ordered[i].Priority < ordered[j].Priority
	})

	parts := make([]string, 0, len(ordered))
	for _, mod := range ordered {
		content := strings.TrimSpace(mod.Content)
		if content == "" {
			continue
		}
		parts = append(parts, content)
	}
	return strings.Join(parts, "\n\n")
}

func BuildSystemPrompt(instructions, memory, skillsCatalog string) string {
	mods := append(FixedModules(), OptionalModules(instructions, memory, skillsCatalog)...)
	return AssembleSystem(mods)
}

func RenderBanner(version, cwd string) string {
	dim := lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	title := lipgloss.NewStyle().Foreground(lipgloss.Color("81")).Bold(true)

	art := starfishLogo()

	info := []string{
		title.Render(fmt.Sprintf("TilCode %s", version)),
		dim.Render("Terminal AI Coding Agent"),
		"",
		fmt.Sprintf("%s %s", dim.Render("cwd:"), cwd),
		dim.Render("Provider ready. Streaming replies enabled."),
		"",
		dim.Render("Type a message and press Enter."),
		dim.Render("Use Alt+Enter for newline, /help for commands."),
		dim.Render("Use Shift+Tab to cycle permission modes."),
	}

	return joinSideBySide(art, info, 4)
}

func starfishLogo() []string {
	body := lipgloss.NewStyle().Foreground(lipgloss.Color("205")).Bold(true)
	eye := lipgloss.NewStyle().Foreground(lipgloss.Color("255")).Background(lipgloss.Color("232")).Bold(true)
	shorts := lipgloss.NewStyle().Foreground(lipgloss.Color("118")).Bold(true)
	tag := lipgloss.NewStyle().Foreground(lipgloss.Color("244"))

	p := body.Render
	e := eye.Render
	g := shorts.Render
	t := tag.Render

	return []string{
		"       " + p("/\\"),
		"      " + p("/  \\"),
		" " + p("/\\") + t("  ") + p("/ ") + e("o o") + p(" \\") + t("  ") + p("/\\"),
		" " + p("\\ \\") + p("(  ") + t("~") + p("^") + t("~") + p("  )") + p("/ /"),
		"  " + p("\\_\\") + g("  til  ") + p("/_/"),
		"    " + p("/ ") + g("\\___/") + p(" \\"),
		"   " + p("/__/") + t("   ") + p("\\__\\"),
	}
}

func joinSideBySide(left, right []string, gap int) string {
	rows := max(len(left), len(right))
	leftWidth := 0
	for _, line := range left {
		if width := lipgloss.Width(line); width > leftWidth {
			leftWidth = width
		}
	}

	var b strings.Builder
	for i := 0; i < rows; i++ {
		var l, r string
		if i < len(left) {
			l = left[i]
		}
		if i < len(right) {
			r = right[i]
		}
		b.WriteString(l)
		b.WriteString(strings.Repeat(" ", leftWidth-lipgloss.Width(l)+gap))
		b.WriteString(r)
		if i < rows-1 {
			b.WriteByte('\n')
		}
	}
	return b.String()
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
