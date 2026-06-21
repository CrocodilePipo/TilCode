package command

import (
	"tilcode/internal/permission"
)

func registerUI(r *Registry) {
	r.Register(&Command{
		Name:        "clear",
		Description: "Clear screen and start a new session",
		Visible:     true,
		Kind:        KindUI,
		Handler: func(ui UI) {
			ui.ClearAndNewSession()
			ui.ClearActiveSkills()
			ui.Println("Started a new session.")
		},
	})
	r.Register(&Command{
		Name:        "compact",
		Description: "Compact current context",
		Visible:     true,
		Kind:        KindUI,
		Handler: func(ui UI) {
			ui.ForceCompact()
		},
	})
	r.Register(&Command{
		Name:        "exit",
		Description: "Exit TilCode",
		Visible:     true,
		Kind:        KindUI,
		Handler: func(ui UI) {
			ui.Quit()
		},
	})
	r.Register(&Command{
		Name:        "plan",
		Description: "Enter plan mode",
		Visible:     true,
		Kind:        KindUI,
		Handler: func(ui UI) {
			ui.SetMode(permission.ModePlan)
			ui.Println("Entered plan mode: only read-only tools are available. Type /do to execute the plan.")
		},
	})
	r.Register(&Command{
		Name:        "resume",
		Description: "Resume a previous session",
		Visible:     true,
		Kind:        KindUI,
		Handler: func(ui UI) {
			ui.OpenResumeMenu()
		},
	})
	r.Register(&Command{
		Name:        "worktree",
		Description: "Manage git worktrees",
		Visible:     true,
		Kind:        KindUI,
		Handler: func(ui UI) {
			ui.Println("Usage: /worktree create|list|enter|exit|remove")
		},
	})
	r.Register(&Command{
		Name:        "team",
		Description: "Manage agent teams",
		Visible:     true,
		Kind:        KindUI,
		Handler: func(ui UI) {
			ui.Println("Usage: /team list|info|delete|kill")
		},
	})
}
