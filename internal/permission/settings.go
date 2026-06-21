package permission

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"

	"tilcode/internal/llm"
)

type Settings struct {
	DefaultMode string `yaml:"defaultMode"`
	Permissions struct {
		Allow []string `yaml:"allow"`
		Deny  []string `yaml:"deny"`
	} `yaml:"permissions"`
}

func loadSettings(path string) (Settings, error) {
	var settings Settings
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return settings, nil
		}
		return settings, err
	}
	if err := yaml.Unmarshal(data, &settings); err != nil {
		return Settings{}, err
	}
	return settings, nil
}

func toRuleSet(settings Settings) RuleSet {
	var rs RuleSet
	for _, item := range settings.Permissions.Allow {
		rule, ok, err := parseRuleDetailed(item)
		if !ok {
			if err != nil {
				fmt.Fprintf(os.Stderr, "rule %q parse failed: %v\n", item, err)
			}
			continue
		}
		rule.Allow = true
		rs.allow = append(rs.allow, rule)
	}
	for _, item := range settings.Permissions.Deny {
		rule, ok, err := parseRuleDetailed(item)
		if !ok {
			if err != nil {
				fmt.Fprintf(os.Stderr, "rule %q parse failed: %v\n", item, err)
			}
			continue
		}
		rule.Allow = false
		rs.deny = append(rs.deny, rule)
	}
	return rs
}

func friendlyName(internal string) string {
	switch internal {
	case "bash":
		return "Bash"
	case "read_file":
		return "Read"
	case "write_file":
		return "Write"
	case "edit_file":
		return "Edit"
	case "glob":
		return "Glob"
	case "grep":
		return "Grep"
	default:
		return internal
	}
}

func categorize(internal string, readOnly bool) Category {
	if readOnly {
		return CategoryRead
	}
	switch internal {
	case "read_file", "glob", "grep":
		return CategoryRead
	case "write_file", "edit_file":
		return CategoryWrite
	default:
		return CategoryExec
	}
}

func extractTarget(call llm.ToolCall) (target string, isFile bool, ok bool) {
	var args map[string]any
	if len(call.Input) > 0 {
		if err := json.Unmarshal(call.Input, &args); err != nil {
			return "", isFileTool(call.Name), false
		}
	}
	switch call.Name {
	case "read_file", "write_file", "edit_file":
		path, _ := args["path"].(string)
		if strings.TrimSpace(path) == "" {
			return "", true, false
		}
		return path, true, true
	case "glob", "grep":
		path, _ := args["path"].(string)
		if strings.TrimSpace(path) == "" {
			path = "."
		}
		return path, true, true
	case "bash":
		command, _ := args["command"].(string)
		if strings.TrimSpace(command) == "" {
			return "", false, false
		}
		return command, false, true
	default:
		return "", false, false
	}
}

func isFileTool(name string) bool {
	switch name {
	case "read_file", "write_file", "edit_file", "glob", "grep":
		return true
	default:
		return false
	}
}
