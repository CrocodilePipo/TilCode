package permission

import (
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"

	"tilcode/internal/llm"
)

func (e *Engine) PersistLocalAllow(call llm.ToolCall) error {
	if e == nil {
		return nil
	}
	rule, text, ok := e.ruleFor(call)
	if !ok {
		return nil
	}
	settings, _ := loadSettings(e.localPath)
	for _, item := range settings.Permissions.Allow {
		if item == text {
			e.local.allow = appendRuleOnce(e.local.allow, rule)
			return nil
		}
	}
	settings.Permissions.Allow = append(settings.Permissions.Allow, text)
	data, err := yaml.Marshal(settings)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(e.localPath), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(e.localPath, data, 0o644); err != nil {
		return err
	}
	e.local.allow = appendRuleOnce(e.local.allow, rule)
	return nil
}

func (e *Engine) ruleFor(call llm.ToolCall) (Rule, string, bool) {
	target, isFile, ok := extractTarget(call)
	if !ok {
		return Rule{}, "", false
	}
	friendly := friendlyName(call.Name)
	pattern := target
	if isFile {
		pattern = e.relTarget(target)
	} else {
		pattern = escapeGlob(pattern)
	}
	text := friendly + "(" + pattern + ")"
	matcher, _ := CompileMatcher(pattern)
	return Rule{Tool: friendly, Pattern: pattern, Matcher: matcher, Allow: true}, text, true
}

func appendRuleOnce(rules []Rule, rule Rule) []Rule {
	for _, existing := range rules {
		if existing.Tool == rule.Tool && existing.Pattern == rule.Pattern && existing.Allow == rule.Allow {
			return rules
		}
	}
	return append(rules, rule)
}

func escapeGlob(s string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `*`, `\*`, `?`, `\?`, `[`, `\[`, `]`, `\]`)
	return replacer.Replace(s)
}
