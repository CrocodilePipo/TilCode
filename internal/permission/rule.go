package permission

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
)

type Rule struct {
	Tool    string
	Pattern string
	Matcher Matcher
	Allow   bool
}

type RuleSet struct {
	allow []Rule
	deny  []Rule
}

func parseRule(s string) (Rule, bool) {
	rule, ok, _ := parseRuleDetailed(s)
	return rule, ok
}

func parseRuleDetailed(s string) (Rule, bool, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return Rule{}, false, nil
	}
	if !strings.Contains(s, "(") {
		return Rule{Tool: s}, true, nil
	}
	open := strings.Index(s, "(")
	close := strings.LastIndex(s, ")")
	if open <= 0 || close != len(s)-1 || close < open {
		return Rule{}, false, fmt.Errorf("invalid rule syntax")
	}
	tool := strings.TrimSpace(s[:open])
	if tool == "" {
		return Rule{}, false, fmt.Errorf("missing tool name")
	}
	pattern := s[open+1 : close]
	matcher, err := CompileMatcher(pattern)
	if err != nil {
		return Rule{}, false, err
	}
	return Rule{Tool: tool, Pattern: pattern, Matcher: matcher}, true, nil
}

func (rs RuleSet) match(friendly, target string) (Decision, bool) {
	for _, rule := range rs.deny {
		if rule.Tool == friendly && rule.matches(target) {
			return Deny, true
		}
	}
	for _, rule := range rs.allow {
		if rule.Tool == friendly && rule.matches(target) {
			return Allow, true
		}
	}
	return Ask, false
}

func (r Rule) matches(target string) bool {
	if r.Matcher != nil {
		return r.Matcher.Match(target)
	}
	return matchPattern(r.Pattern, target)
}

func matchPattern(pattern, target string) bool {
	if pattern == "" {
		return true
	}
	if strings.Contains(pattern, "/") || strings.Contains(pattern, `\`) {
		return matchPathPattern(pattern, target)
	}
	return matchCommandPattern(pattern, target)
}

func matchCommandPattern(pattern, target string) bool {
	pattern = strings.ReplaceAll(pattern, "**", "*")
	var b strings.Builder
	b.WriteString("^")
	for _, r := range pattern {
		switch r {
		case '*':
			b.WriteString(".*")
		default:
			b.WriteString(regexp.QuoteMeta(string(r)))
		}
	}
	b.WriteString("$")
	ok, err := regexp.MatchString(b.String(), target)
	return err == nil && ok
}

func matchPathPattern(pattern, target string) bool {
	pattern = filepath.ToSlash(strings.Trim(pattern, "/"))
	target = filepath.ToSlash(strings.Trim(target, "/"))
	return matchPathParts(splitRulePath(pattern), splitRulePath(target))
}

func splitRulePath(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(s, "/")
}

func matchPathParts(pattern, path []string) bool {
	if len(pattern) == 0 {
		return len(path) == 0
	}
	if pattern[0] == "**" {
		if matchPathParts(pattern[1:], path) {
			return true
		}
		return len(path) > 0 && matchPathParts(pattern, path[1:])
	}
	if len(path) == 0 {
		return false
	}
	ok, err := filepath.Match(pattern[0], path[0])
	if err != nil || !ok {
		return false
	}
	return matchPathParts(pattern[1:], path[1:])
}
