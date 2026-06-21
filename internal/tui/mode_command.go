package tui

import (
	"strings"
	"unicode"

	"tilcode/internal/permission"
)

func parseModeCommand(input string) (permission.Mode, bool) {
	text := normalizeModeText(input)
	if text == "" {
		return permission.ModeDefault, false
	}
	if strings.HasPrefix(text, "/mode ") {
		return parseModeName(strings.TrimSpace(strings.TrimPrefix(text, "/mode ")), false)
	}
	if strings.HasPrefix(text, "/mode=") {
		return parseModeName(strings.TrimSpace(strings.TrimPrefix(text, "/mode=")), false)
	}
	if mode, ok := parseModeName(text, true); ok {
		return mode, true
	}
	if !(strings.Contains(text, "切换") || strings.Contains(text, "进入") || strings.Contains(text, "switch")) {
		return permission.ModeDefault, false
	}
	if !(strings.Contains(text, "模式") || strings.Contains(text, "mode")) {
		return permission.ModeDefault, false
	}
	return parseModeName(text, false)
}

func parseModeName(text string, exact bool) (permission.Mode, bool) {
	compact := strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || r == '-' || r == '_' {
			return -1
		}
		return r
	}, normalizeModeText(text))
	if exact {
		switch compact {
		case "bypasspermissions", "bypass", "/bypass", "/bypasspermissions", "璺宠繃鏉冮檺":
			return permission.ModeBypass, true
		case "acceptedits", "acceptedit", "/acceptedits", "/acceptedit", "鎺ュ彈缂栬緫":
			return permission.ModeAcceptEdits, true
		case "plan", "/plan", "璁″垝":
			return permission.ModePlan, true
		case "default", "/default", "榛樿":
			return permission.ModeDefault, true
		default:
			return permission.ModeDefault, false
		}
	}
	switch {
	case strings.Contains(compact, "bypasspermissions") || strings.Contains(compact, "bypass") || strings.Contains(compact, "跳过权限"):
		return permission.ModeBypass, true
	case strings.Contains(compact, "acceptedits") || strings.Contains(compact, "acceptedit") || strings.Contains(compact, "接受编辑"):
		return permission.ModeAcceptEdits, true
	case strings.Contains(compact, "plan") || strings.Contains(compact, "计划"):
		return permission.ModePlan, true
	case strings.Contains(compact, "default") || strings.Contains(compact, "默认"):
		return permission.ModeDefault, true
	default:
		return permission.ModeDefault, false
	}
}

func normalizeModeText(input string) string {
	text := strings.ToLower(strings.TrimSpace(input))
	replacer := strings.NewReplacer(
		"“", "",
		"”", "",
		"‘", "",
		"’", "",
		"「", "",
		"」", "",
		"『", "",
		"』", "",
		"`", "",
		"。", "",
	)
	return strings.TrimSpace(replacer.Replace(text))
}
