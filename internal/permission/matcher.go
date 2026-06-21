package permission

import (
	"fmt"
	"regexp"
	"strings"
)

type Matcher interface {
	Match(string) bool
	String() string
}

type MatcherKind string

const (
	MatcherExact MatcherKind = "exact"
	MatcherGlob  MatcherKind = "glob"
	MatcherRegex MatcherKind = "regex"
	MatcherNot   MatcherKind = "not"
)

func CompileMatcher(pattern string) (Matcher, error) {
	if pattern == "" {
		return nil, fmt.Errorf("empty matcher pattern")
	}
	return compileMatcher(pattern, false)
}

func CompileMatcherSpec(kind MatcherKind, value string, inner Matcher) (Matcher, error) {
	switch kind {
	case MatcherExact:
		return exactMatcher(value), nil
	case MatcherGlob, "":
		return globMatcher(value), nil
	case MatcherRegex:
		re, err := regexp.Compile(value)
		if err != nil {
			return nil, err
		}
		return regexMatcher{raw: value, re: re}, nil
	case MatcherNot:
		if inner == nil {
			return nil, fmt.Errorf("not matcher requires inner matcher")
		}
		return notMatcher{inner: inner}, nil
	default:
		return nil, fmt.Errorf("unknown matcher type %q", kind)
	}
}

func compileMatcher(pattern string, nested bool) (Matcher, error) {
	switch {
	case strings.HasPrefix(pattern, "="):
		return CompileMatcherSpec(MatcherExact, pattern[1:], nil)
	case strings.HasPrefix(pattern, "~"):
		return CompileMatcherSpec(MatcherRegex, pattern[1:], nil)
	case strings.HasPrefix(pattern, "!"):
		inner, err := compileMatcher(pattern[1:], true)
		if err != nil {
			return nil, err
		}
		return CompileMatcherSpec(MatcherNot, "", inner)
	default:
		return CompileMatcherSpec(MatcherGlob, pattern, nil)
	}
}

type exactMatcher string

func (m exactMatcher) Match(s string) bool { return string(m) == s }
func (m exactMatcher) String() string      { return "=" + string(m) }

type globMatcher string

func (m globMatcher) Match(s string) bool {
	pattern := string(m)
	if pattern == "" {
		return true
	}
	return matchPattern(pattern, s)
}
func (m globMatcher) String() string { return string(m) }

type regexMatcher struct {
	raw string
	re  *regexp.Regexp
}

func (m regexMatcher) Match(s string) bool {
	if m.re == nil {
		return false
	}
	return m.re.MatchString(s)
}
func (m regexMatcher) String() string { return "~" + m.raw }

type notMatcher struct {
	inner Matcher
}

func (m notMatcher) Match(s string) bool {
	return m.inner != nil && !m.inner.Match(s)
}
func (m notMatcher) String() string {
	if m.inner == nil {
		return "!"
	}
	return "!" + m.inner.String()
}
