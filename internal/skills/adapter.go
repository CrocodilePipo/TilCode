package skills

import "tilcode/internal/prompt"

func (c *Catalog) ToPromptItems() []prompt.SkillCatalogItem {
	list := c.List()
	out := make([]prompt.SkillCatalogItem, 0, len(list))
	for _, skill := range list {
		out = append(out, prompt.SkillCatalogItem{Name: skill.Meta.Name, Description: skill.Meta.Description})
	}
	return out
}

func (a *ActiveSkills) ToPromptEntries() []prompt.ActiveSkillEntry {
	entries := a.Snapshot()
	out := make([]prompt.ActiveSkillEntry, 0, len(entries))
	for _, entry := range entries {
		out = append(out, prompt.ActiveSkillEntry{Name: entry.Name, Body: entry.Body})
	}
	return out
}
