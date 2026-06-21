package hook

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"tilcode/internal/permission"
)

type fileSchema struct {
	Hooks []hookYAML `yaml:"hooks"`
}

type hookYAML struct {
	Name     string        `yaml:"name"`
	Event    string        `yaml:"event"`
	If       conditionYAML `yaml:"if"`
	Action   actionYAML    `yaml:"action"`
	OnlyOnce bool          `yaml:"only_once"`
	Async    bool          `yaml:"async"`
	Timeout  string        `yaml:"timeout"`
}

type conditionYAML struct {
	AllOf []atomYAML `yaml:"all_of"`
	AnyOf []atomYAML `yaml:"any_of"`
}

type atomYAML struct {
	Field string      `yaml:"field"`
	Match matcherYAML `yaml:"match"`
}

type matcherYAML struct {
	Type  string       `yaml:"type"`
	Value string       `yaml:"value"`
	Inner *matcherYAML `yaml:"inner"`
}

type actionYAML struct {
	Type      string            `yaml:"type"`
	Command   string            `yaml:"command"`
	Text      string            `yaml:"text"`
	URL       string            `yaml:"url"`
	Method    string            `yaml:"method"`
	Headers   map[string]string `yaml:"headers"`
	Body      string            `yaml:"body"`
	AgentName string            `yaml:"agent_name"`
	Prompt    string            `yaml:"prompt"`
}

func Load(projectRoot string) *Engine {
	var paths []string
	if strings.TrimSpace(projectRoot) != "" {
		paths = append(paths, filepath.Join(projectRoot, ".tilcode", "hooks.yaml"))
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		paths = append(paths, filepath.Join(home, ".tilcode", "hooks.yaml"))
	}
	return LoadFiles(paths...)
}

func LoadFiles(paths ...string) *Engine {
	var rules []Rule
	var sources []string
	seen := map[string]bool{}
	for _, path := range paths {
		if strings.TrimSpace(path) == "" {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			if !os.IsNotExist(err) {
				fmt.Fprintf(os.Stderr, "hooks %q load failed: %v\n", path, err)
			}
			continue
		}
		var schema fileSchema
		if err := yaml.Unmarshal(data, &schema); err != nil {
			fmt.Fprintf(os.Stderr, "hooks %q parse failed: %v\n", path, err)
			continue
		}
		sources = append(sources, path)
		for _, raw := range schema.Hooks {
			rule, err := compileRule(raw, path)
			if err != nil {
				name := strings.TrimSpace(raw.Name)
				if name == "" {
					name = "(unnamed)"
				}
				fmt.Fprintf(os.Stderr, "hook %q: %v, skipped\n", name, err)
				continue
			}
			if seen[rule.Name] {
				fmt.Fprintf(os.Stderr, "hook %q: duplicate name, skipped\n", rule.Name)
				continue
			}
			seen[rule.Name] = true
			rules = append(rules, rule)
		}
	}
	return NewEngine(rules, sources)
}

func compileRule(raw hookYAML, source string) (Rule, error) {
	name := strings.TrimSpace(raw.Name)
	if name == "" {
		return Rule{}, fmt.Errorf("missing name")
	}
	event, ok := ParseEvent(strings.TrimSpace(raw.Event))
	if !ok {
		return Rule{}, fmt.Errorf("unknown event %q", raw.Event)
	}
	if raw.Async && IsBlocking(event) {
		return Rule{}, fmt.Errorf("async not allowed for blocking events")
	}
	timeout := defaultTimeout
	if strings.TrimSpace(raw.Timeout) != "" {
		parsed, err := time.ParseDuration(raw.Timeout)
		if err != nil {
			return Rule{}, fmt.Errorf("invalid timeout %q: %w", raw.Timeout, err)
		}
		timeout = parsed
	}
	cond, err := compileCondition(raw.If)
	if err != nil {
		return Rule{}, err
	}
	action, err := compileAction(raw.Action)
	if err != nil {
		return Rule{}, err
	}
	return Rule{
		Name:     name,
		Event:    event,
		If:       cond,
		Action:   action,
		OnlyOnce: raw.OnlyOnce,
		Async:    raw.Async,
		Timeout:  timeout,
		Source:   source,
	}, nil
}

func compileCondition(raw conditionYAML) (*Condition, error) {
	hasAll := len(raw.AllOf) > 0
	hasAny := len(raw.AnyOf) > 0
	if hasAll && hasAny {
		return nil, fmt.Errorf("if cannot contain both all_of and any_of")
	}
	if !hasAll && !hasAny {
		return nil, nil
	}
	mode := CombineAllOf
	atoms := raw.AllOf
	if hasAny {
		mode = CombineAnyOf
		atoms = raw.AnyOf
	}
	cond := &Condition{Mode: mode, Atoms: make([]AtomCondition, 0, len(atoms))}
	for _, atom := range atoms {
		field := strings.TrimSpace(atom.Field)
		if field == "" {
			return nil, fmt.Errorf("condition atom missing field")
		}
		matcher, err := compileYAMLMatcher(atom.Match)
		if err != nil {
			return nil, fmt.Errorf("condition %q matcher: %w", field, err)
		}
		cond.Atoms = append(cond.Atoms, AtomCondition{Field: field, Matcher: matcher})
	}
	return cond, nil
}

func compileYAMLMatcher(raw matcherYAML) (permission.Matcher, error) {
	switch permission.MatcherKind(strings.TrimSpace(raw.Type)) {
	case permission.MatcherExact:
		return permission.CompileMatcherSpec(permission.MatcherExact, raw.Value, nil)
	case permission.MatcherGlob, "":
		return permission.CompileMatcherSpec(permission.MatcherGlob, raw.Value, nil)
	case permission.MatcherRegex:
		return permission.CompileMatcherSpec(permission.MatcherRegex, raw.Value, nil)
	case permission.MatcherNot:
		if raw.Inner == nil {
			return nil, fmt.Errorf("not matcher requires inner")
		}
		inner, err := compileYAMLMatcher(*raw.Inner)
		if err != nil {
			return nil, err
		}
		return permission.CompileMatcherSpec(permission.MatcherNot, "", inner)
	default:
		return nil, fmt.Errorf("unknown matcher type %q", raw.Type)
	}
}

func compileAction(raw actionYAML) (Action, error) {
	switch ActionType(strings.TrimSpace(raw.Type)) {
	case ActionShell:
		if strings.TrimSpace(raw.Command) == "" {
			return Action{}, fmt.Errorf("shell action requires command")
		}
		return Action{Type: ActionShell, Shell: &ShellAction{Command: raw.Command}}, nil
	case ActionPrompt:
		if strings.TrimSpace(raw.Text) == "" {
			return Action{}, fmt.Errorf("prompt action requires text")
		}
		return Action{Type: ActionPrompt, Prompt: &PromptAction{Text: raw.Text}}, nil
	case ActionHTTP:
		if strings.TrimSpace(raw.URL) == "" {
			return Action{}, fmt.Errorf("http action requires url")
		}
		method := strings.TrimSpace(raw.Method)
		if method == "" {
			method = "POST"
		}
		return Action{Type: ActionHTTP, HTTP: &HTTPAction{URL: raw.URL, Method: method, Headers: raw.Headers, Body: raw.Body}}, nil
	case ActionSubagent:
		if strings.TrimSpace(raw.AgentName) == "" || strings.TrimSpace(raw.Prompt) == "" {
			return Action{}, fmt.Errorf("subagent action requires agent_name and prompt")
		}
		return Action{Type: ActionSubagent, Subagent: &SubagentAction{AgentName: raw.AgentName, Prompt: raw.Prompt}}, nil
	default:
		return Action{}, fmt.Errorf("unknown action type %q", raw.Type)
	}
}
