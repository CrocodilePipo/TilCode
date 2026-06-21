package subagent

import (
	"bytes"
	"fmt"
	"os"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"

	"tilcode/internal/permission"
)

var agentNameRegex = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9-_]{0,31}$`)

var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

type agentFM struct {
	Name            string   `yaml:"name"`
	Description     string   `yaml:"description"`
	Tools           []string `yaml:"tools,omitempty"`
	DisallowedTools []string `yaml:"disallowedTools,omitempty"`
	Model           string   `yaml:"model,omitempty"`
	MaxTurns        int      `yaml:"maxTurns,omitempty"`
	PermissionMode  string   `yaml:"permissionMode,omitempty"`
	Background      bool     `yaml:"background,omitempty"`
	Isolation       string   `yaml:"isolation,omitempty"`
}

func ParseFile(path string, source Source) (*Definition, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ParseDefinition(data, path, source)
}

func ParseDefinition(data []byte, filePath string, source Source) (*Definition, error) {
	fm, body, err := parseFrontmatterAndBody(data)
	if err != nil {
		return nil, err
	}
	var meta agentFM
	if err := yaml.Unmarshal([]byte(fm), &meta); err != nil {
		return nil, err
	}
	meta.Name = strings.TrimSpace(meta.Name)
	if meta.Name == "" {
		return nil, fmt.Errorf("agent name is required")
	}
	if !agentNameRegex.MatchString(meta.Name) {
		return nil, fmt.Errorf("invalid agent name %q", meta.Name)
	}
	if strings.TrimSpace(meta.Description) == "" {
		return nil, fmt.Errorf("agent description is required")
	}
	model := strings.TrimSpace(meta.Model)
	if model == "" {
		model = "inherit"
	}
	switch model {
	case "inherit", "haiku", "sonnet", "opus":
	default:
		fmt.Fprintf(os.Stderr, "subagent %s: unknown model %q, defaulting to inherit\n", meta.Name, model)
		model = "inherit"
	}
	mode := permission.ModeDefault
	dontAsk := false
	switch strings.TrimSpace(meta.PermissionMode) {
	case "", "default":
	case "dontAsk":
		dontAsk = true
	case "acceptEdits", "accept-edits", "accept_edits", "plan", "bypassPermissions", "bypass-permissions", "bypass_permissions", "bypass":
		parsed, ok := permission.ParseMode(meta.PermissionMode)
		if ok {
			mode = parsed
		}
	default:
		fmt.Fprintf(os.Stderr, "subagent %s: unknown permissionMode %q, defaulting to default\n", meta.Name, meta.PermissionMode)
	}
	isolation := strings.TrimSpace(meta.Isolation)
	switch isolation {
	case "", "worktree":
	default:
		fmt.Fprintf(os.Stderr, "subagent %s: unknown isolation %q, defaulting to none\n", meta.Name, isolation)
		isolation = ""
	}
	return &Definition{
		Name:            meta.Name,
		Description:     strings.TrimSpace(meta.Description),
		Tools:           cleanList(meta.Tools),
		DisallowedTools: cleanList(meta.DisallowedTools),
		Model:           model,
		MaxTurns:        meta.MaxTurns,
		PermissionMode:  mode,
		DontAsk:         dontAsk,
		Background:      meta.Background,
		Isolation:       isolation,
		SystemPrompt:    strings.TrimSpace(body),
		FilePath:        filePath,
		Source:          source,
	}, nil
}

func parseFrontmatterAndBody(data []byte) (string, string, error) {
	data = bytes.TrimPrefix(data, utf8BOM)
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	if !strings.HasPrefix(text, "---\n") {
		return "", "", fmt.Errorf("missing frontmatter")
	}
	rest := strings.TrimPrefix(text, "---\n")
	idx := strings.Index(rest, "\n---")
	if idx < 0 {
		return "", "", fmt.Errorf("frontmatter is not closed")
	}
	fm := rest[:idx]
	body := strings.TrimPrefix(rest[idx+len("\n---"):], "\n")
	return fm, body, nil
}

func cleanList(in []string) []string {
	out := make([]string, 0, len(in))
	seen := map[string]bool{}
	for _, item := range in {
		item = strings.TrimSpace(item)
		if item == "" || seen[item] {
			continue
		}
		seen[item] = true
		out = append(out, item)
	}
	return out
}
