package command

import (
	"fmt"
	"sort"
	"strings"
)

func RegisterSkillBuiltin(r *Registry) {
	r.Register(&Command{
		Name:        "skill",
		Description: "List loaded Skills",
		Visible:     true,
		Kind:        KindLocal,
		Handler:     handleSkill,
	})
}

func handleSkill(ui UI) {
	items := ui.ListCatalogSkills()
	if len(items) == 0 {
		ui.Println("No skills loaded.")
		return
	}
	sort.SliceStable(items, func(i, j int) bool {
		return items[i].Name < items[j].Name
	})
	lines := []string{fmt.Sprintf("Available skills (%d):", len(items))}
	for _, item := range items {
		lines = append(lines, fmt.Sprintf("  /%-20s %s", item.Name, item.Description))
	}
	lines = append(lines, "Type /<skill-name> to invoke a skill.")
	ui.Println(strings.Join(lines, "\n"))
}
