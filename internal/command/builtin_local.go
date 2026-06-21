package command

import (
	"fmt"
	"sort"
	"strings"

	"tilcode/internal/permission"
)

func RegisterBuiltins(r *Registry) {
	registerLocal(r)
	registerUI(r)
	registerPrompt(r)
	RegisterSkillBuiltin(r)
}

func registerLocal(r *Registry) {
	r.Register(&Command{
		Name:        "help",
		Description: "Show available commands",
		Visible:     true,
		Kind:        KindLocal,
		Handler: func(ui UI) {
			commands := r.Visible()
			lines := []string{"Available commands"}
			for _, c := range commands {
				lines = append(lines, fmt.Sprintf("/%-10s %s", c.Name, c.Description))
			}
			ui.Println(strings.Join(lines, "\n"))
		},
	})
	r.Register(&Command{
		Name:        "memory",
		Description: "List memory files",
		Visible:     true,
		Kind:        KindLocal,
		Handler: func(ui UI) {
			files := ui.MemoryFiles()
			if len(files) == 0 {
				ui.Println("Memory files: (none)")
				return
			}
			sort.Strings(files)
			ui.Println("Memory files:\n" + strings.Join(prefixLines(files), "\n"))
		},
	})
	r.Register(&Command{
		Name:        "permission",
		Description: "Show current permission mode",
		Visible:     true,
		Kind:        KindLocal,
		Handler: func(ui UI) {
			ui.Println("Permission mode: " + ui.Mode().String())
		},
	})
	r.Register(&Command{
		Name:        "session",
		Description: "Show current session",
		Visible:     true,
		Kind:        KindLocal,
		Handler: func(ui UI) {
			ui.Println(strings.Join([]string{
				"Session",
				"id: " + emptyFallback(ui.SessionID(), "(unknown)"),
				"path: " + emptyFallback(ui.SessionPath(), "(none)"),
			}, "\n"))
		},
	})
	r.Register(&Command{
		Name:        "status",
		Description: "Show runtime status",
		Visible:     true,
		Kind:        KindLocal,
		Handler: func(ui UI) {
			ui.Println(strings.Join([]string{
				"Status",
				"cwd: " + ui.Cwd(),
				"mode: " + ui.Mode().String(),
				"model: " + emptyFallback(ui.ModelName(), "(none)"),
				fmt.Sprintf("tokens: in %d out %d", ui.UsageIn(), ui.UsageOut()),
				fmt.Sprintf("tools: %d", ui.ToolCount()),
				"session: " + emptyFallback(ui.SessionID(), "(unknown)"),
			}, "\n"))
		},
	})
	r.Register(&Command{
		Name:        "hooks",
		Description: "List loaded hooks",
		Visible:     true,
		Kind:        KindLocal,
		Handler: func(ui UI) {
			hooks := ui.HookSummaries()
			if len(hooks) == 0 {
				ui.Println("No hooks loaded.")
				return
			}
			sort.SliceStable(hooks, func(i, j int) bool {
				if hooks[i].Event == hooks[j].Event {
					return hooks[i].Name < hooks[j].Name
				}
				return hooks[i].Event < hooks[j].Event
			})
			lines := []string{"Hooks"}
			for _, h := range hooks {
				line := fmt.Sprintf("  %s  %s  %s", h.Name, h.Event, h.Action)
				if strings.TrimSpace(h.Flags) != "" {
					line += "  " + h.Flags
				}
				lines = append(lines, line)
			}
			sources := ui.HookSources()
			if len(sources) > 0 {
				lines = append(lines, "Loaded from:")
				lines = append(lines, prefixLines(sources)...)
			}
			ui.Println(strings.Join(lines, "\n"))
		},
	})
}

func prefixLines(lines []string) []string {
	out := make([]string, len(lines))
	for i, line := range lines {
		out[i] = "- " + line
	}
	return out
}

func emptyFallback(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

func modeNotice(mode permission.Mode) string {
	return "Permission mode: " + mode.String()
}
