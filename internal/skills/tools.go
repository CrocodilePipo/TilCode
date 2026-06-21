package skills

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"tilcode/internal/tool"
)

type LoadSkillTool struct {
	Catalog  *Catalog
	Active   *ActiveSkills
	Registry *tool.Registry
}

func (t LoadSkillTool) Name() string { return "load_skill" }
func (t LoadSkillTool) Description() string {
	return "Activate a named Skill so its full SOP and specialized tools are available in the next reasoning step."
}
func (t LoadSkillTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"name": map[string]any{"type": "string", "description": "Skill name to activate"},
		},
		"required": []string{"name"},
	}
}
func (t LoadSkillTool) ReadOnly() bool { return true }
func (t LoadSkillTool) IsSystem() bool { return true }

func (t LoadSkillTool) Execute(ctx context.Context, args json.RawMessage) tool.Result {
	var in struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(args, &in); err != nil {
		return tool.Result{Content: "load_skill argument parse failed: " + err.Error(), IsError: true}
	}
	name := strings.ToLower(strings.TrimSpace(in.Name))
	skill, ok := t.Catalog.Get(name)
	if !ok {
		return tool.Result{Content: "unknown skill: " + name, IsError: true}
	}
	body, err := ReadFreshBody(skill)
	if err != nil {
		fmt.Fprintf(os.Stderr, "skill %s: reread failed: %v; using cached body\n", name, err)
		body = skill.PromptBody
	}
	t.Active.Activate(skill.Meta.Name, body)
	count := 0
	for _, spec := range skill.ToolSpecs {
		t.Registry.RegisterSkillTool(NewSkillTool(spec))
		count++
	}
	return tool.Result{Content: fmt.Sprintf("Skill %s activated. SOP pinned to env context. %d specialized tools registered.", name, count)}
}

type InstallSkillTool struct {
	Catalog *Catalog
	WorkDir string
}

func (t InstallSkillTool) Name() string { return "install_skill" }
func (t InstallSkillTool) Description() string {
	return "Install a Skill from a zip URL into the user Skill directory."
}
func (t InstallSkillTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"source": map[string]any{"type": "string", "description": "URL of a Skill zip file"},
			"skill":  map[string]any{"type": "string", "description": "Optional Skill name when source is a repository archive"},
		},
		"required": []string{"source"},
	}
}
func (t InstallSkillTool) ReadOnly() bool { return false }

func (t InstallSkillTool) Execute(ctx context.Context, args json.RawMessage) tool.Result {
	var in struct {
		Source string `json:"source"`
		Skill  string `json:"skill"`
	}
	if err := json.Unmarshal(args, &in); err != nil {
		return tool.Result{Content: "install_skill argument parse failed: " + err.Error(), IsError: true}
	}
	name, err := InstallFromURLWithSkill(ctx, in.Source, in.Skill, t.Catalog, t.WorkDir)
	if err != nil {
		return tool.Result{Content: err.Error(), IsError: true}
	}
	home, _ := os.UserHomeDir()
	return tool.Result{Content: fmt.Sprintf("Skill %s installed to %s.", name, filepath.Join(home, ".tilcode", "skills", name))}
}
