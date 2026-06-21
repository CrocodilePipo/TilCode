package tool

import "strings"

var TEAMMATE_EXTRA_TOOLS = []string{"TaskCreate", "TaskGet", "TaskList", "TaskUpdate", "SendMessage"}
var ALL_AGENT_DISALLOWED_TOOLS = append([]string{"Agent"}, TEAMMATE_EXTRA_TOOLS...)
var CUSTOM_AGENT_DISALLOWED_TOOLS = []string{}
var ASYNC_AGENT_ALLOWED_TOOLS = []string{
	"read_file",
	"write_file",
	"edit_file",
	"glob",
	"grep",
	"bash",
	"load_skill",
	"install_skill",
}

type FilterParams struct {
	All        []string
	Source     int
	Background bool
	Allowed    []string
	Disallowed []string
	Teammate   bool
}

func ApplyAgentToolFilter(p FilterParams) []string {
	current := orderedSet(p.All)
	denied := setOf(ALL_AGENT_DISALLOWED_TOOLS)
	if p.Teammate {
		for _, name := range TEAMMATE_EXTRA_TOOLS {
			delete(denied, name)
		}
	}
	current = removeSet(current, denied)
	if p.Source >= 1 {
		current = removeSet(current, setOf(CUSTOM_AGENT_DISALLOWED_TOOLS))
	}
	if p.Background {
		async := setOf(ASYNC_AGENT_ALLOWED_TOOLS)
		current = filterSet(current, func(name string) bool {
			return async[name] || isMCPOrSkill(name)
		})
	}
	current = removeSet(current, setOf(p.Disallowed))
	if len(p.Allowed) > 0 {
		allowed := setOf(p.Allowed)
		current = filterSet(current, func(name string) bool { return allowed[name] })
	}
	return current
}

func isMCPOrSkill(name string) bool {
	return strings.HasPrefix(name, "mcp__") || strings.HasPrefix(name, "skill_")
}

func orderedSet(items []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, item := range items {
		item = strings.TrimSpace(item)
		if item == "" || seen[item] {
			continue
		}
		seen[item] = true
		out = append(out, item)
	}
	return out
}

func setOf(items []string) map[string]bool {
	out := map[string]bool{}
	for _, item := range items {
		if strings.TrimSpace(item) != "" {
			out[item] = true
		}
	}
	return out
}

func removeSet(items []string, deny map[string]bool) []string {
	return filterSet(items, func(name string) bool { return !deny[name] })
}

func filterSet(items []string, keep func(string) bool) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		if keep(item) {
			out = append(out, item)
		}
	}
	return out
}
