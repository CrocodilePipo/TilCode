package prompt

import (
	"fmt"
	"strings"
)

type SkillCatalogItem struct {
	Name        string
	Description string
}

type ActiveSkillEntry struct {
	Name string
	Body string
}

func RenderSkillsCatalog(items []SkillCatalogItem) string {
	if len(items) == 0 {
		return ""
	}
	var lines []string
	lines = append(lines, "## Available Skills", "")
	for _, item := range items {
		lines = append(lines, fmt.Sprintf("- %s: %s", item.Name, item.Description))
	}
	lines = append(lines, "", `Call the load_skill tool with {"name": "<skill_name>"} to activate a skill's full SOP and specialized tools before executing it.`)
	return strings.Join(lines, "\n")
}

func RenderActiveSkillsBlock(entries []ActiveSkillEntry) string {
	if len(entries) == 0 {
		return ""
	}
	var blocks []string
	blocks = append(blocks, "## Active Skills")
	for _, entry := range entries {
		body := strings.TrimSpace(entry.Body)
		blocks = append(blocks, fmt.Sprintf("### Skill: %s\n\n%s", entry.Name, body))
	}
	return strings.Join(blocks, "\n\n")
}
