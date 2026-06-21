package skills

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

var skillNamePattern = regexp.MustCompile(`^[a-z][a-z0-9-]{0,31}$`)

func ParseSkillDir(dir string, source Source) (*Skill, error) {
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(absDir, "SKILL.md"))
	if err != nil {
		return nil, fmt.Errorf("no SKILL.md in %s: %w", dir, err)
	}
	meta, body, err := parseFrontmatterAndBody(data)
	if err != nil {
		return nil, err
	}
	if !skillNamePattern.MatchString(meta.Name) {
		return nil, fmt.Errorf("invalid skill name %q", meta.Name)
	}
	if strings.TrimSpace(meta.Description) == "" {
		return nil, fmt.Errorf("skill %s missing description", meta.Name)
	}
	meta.Mode = strings.ToLower(strings.TrimSpace(meta.Mode))
	switch meta.Mode {
	case "", "inline":
		meta.Mode = "inline"
	case "fork":
	default:
		fmt.Fprintf(os.Stderr, "skill %s: unknown mode %q, using inline\n", meta.Name, meta.Mode)
		meta.Mode = "inline"
	}
	meta.ForkContext = strings.ToLower(strings.TrimSpace(meta.ForkContext))
	switch meta.ForkContext {
	case "", "none":
		meta.ForkContext = "none"
	case "recent", "full":
	default:
		fmt.Fprintf(os.Stderr, "skill %s: unknown fork_context %q, using none\n", meta.Name, meta.ForkContext)
		meta.ForkContext = "none"
	}
	specs, err := parseToolJSONFile(absDir)
	if err != nil {
		return nil, err
	}
	return &Skill{
		Meta:       meta,
		PromptBody: strings.TrimSpace(body),
		SourceDir:  absDir,
		Source:     source,
		ToolSpecs:  specs,
	}, nil
}

func parseFrontmatterAndBody(data []byte) (SkillMeta, string, error) {
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	if !strings.HasPrefix(text, "---\n") {
		return SkillMeta{}, "", fmt.Errorf("SKILL.md missing YAML frontmatter")
	}
	rest := strings.TrimPrefix(text, "---\n")
	idx := strings.Index(rest, "\n---")
	if idx < 0 {
		return SkillMeta{}, "", fmt.Errorf("SKILL.md frontmatter is not closed")
	}
	front := rest[:idx]
	body := strings.TrimPrefix(rest[idx+len("\n---"):], "\n")
	var meta SkillMeta
	if err := yaml.Unmarshal([]byte(front), &meta); err != nil {
		return SkillMeta{}, "", err
	}
	return meta, body, nil
}

type toolJSON struct {
	Tools []struct {
		Name        string          `json:"name"`
		Description string          `json:"description"`
		InputSchema json.RawMessage `json:"input_schema"`
		Command     []string        `json:"command"`
	} `json:"tools"`
}

func parseToolJSONFile(dir string) ([]ToolSpec, error) {
	data, err := os.ReadFile(filepath.Join(dir, "tool.json"))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var parsed toolJSON
	if err := json.Unmarshal(data, &parsed); err != nil {
		return nil, err
	}
	specs := make([]ToolSpec, 0, len(parsed.Tools))
	for _, item := range parsed.Tools {
		if !skillNamePattern.MatchString(item.Name) {
			return nil, fmt.Errorf("invalid tool name %q", item.Name)
		}
		if len(item.Command) == 0 || strings.TrimSpace(item.Command[0]) == "" {
			return nil, fmt.Errorf("tool %s missing command", item.Name)
		}
		schema := item.InputSchema
		if len(schema) == 0 {
			schema = json.RawMessage(`{"type":"object"}`)
		}
		specs = append(specs, ToolSpec{
			Name:        item.Name,
			Description: strings.TrimSpace(item.Description),
			InputSchema: schema,
			Command:     append([]string(nil), item.Command...),
			BaseDir:     dir,
		})
	}
	return specs, nil
}

func ReadFreshBody(skill *Skill) (string, error) {
	if skill == nil {
		return "", fmt.Errorf("nil skill")
	}
	data, err := os.ReadFile(filepath.Join(skill.SourceDir, "SKILL.md"))
	if err != nil {
		return skill.PromptBody, err
	}
	_, body, err := parseFrontmatterAndBody(data)
	if err != nil {
		return skill.PromptBody, err
	}
	return strings.TrimSpace(body), nil
}
