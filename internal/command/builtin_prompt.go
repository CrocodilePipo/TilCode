package command

import (
	"tilcode/internal/permission"
	"tilcode/internal/prompt"
)

func registerPrompt(r *Registry) {
	r.Register(&Command{
		Name:        "do",
		Description: "Execute the approved plan",
		Visible:     true,
		Kind:        KindPrompt,
		Handler: func(ui UI) {
			ui.SetMode(permission.ModeDefault)
			ui.InjectAndSend("/do", prompt.ExecuteDirective)
		},
	})
}
