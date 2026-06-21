package command

func RegisterSkillsAsCommands(r *Registry, items []SkillSummary) {
	for _, item := range items {
		item := item
		if _, exists := r.Lookup(item.Name); exists {
			continue
		}
		r.Register(&Command{
			Name:        item.Name,
			Description: item.Description + " [skill]",
			Visible:     true,
			Kind:        KindPrompt,
			IsSkill:     true,
			Handler: func(ui UI) {
				ui.RunSkill(item.Name, "")
			},
		})
	}
}

func RemoveSkillCommands(r *Registry) {
	r.RemoveIf(func(c *Command) bool {
		return c.IsSkill
	})
}
