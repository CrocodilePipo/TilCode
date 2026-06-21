package tool

import (
	"context"
	"encoding/json"
	"strings"
	"unicode/utf8"
)

type Result struct {
	Content string
	IsError bool
}

type Tool interface {
	Name() string
	Description() string
	Parameters() map[string]any
	ReadOnly() bool
	Execute(ctx context.Context, args json.RawMessage) Result
}

func normalizeArgs(args json.RawMessage) json.RawMessage {
	if len(strings.TrimSpace(string(args))) == 0 {
		return json.RawMessage(`{}`)
	}
	return args
}

func truncate(s string, maxLines, maxChars int) string {
	if maxChars > 0 && len(s) > maxChars {
		s = truncateBytes(s, maxChars)
		return strings.TrimRight(s, "\n") + "\n[truncated]"
	}
	if maxLines <= 0 {
		return s
	}
	lines := strings.Split(s, "\n")
	if len(lines) <= maxLines {
		return s
	}
	return strings.Join(lines[:maxLines], "\n") + "\n[truncated]"
}

func truncateBytes(s string, max int) string {
	if len(s) <= max {
		return s
	}
	for max > 0 && !utf8.ValidString(s[:max]) {
		max--
	}
	return s[:max]
}

func schemaString(description string) map[string]any {
	return map[string]any{
		"type":        "string",
		"description": description,
	}
}
