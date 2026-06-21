package coordinator

import (
	"os"
	"strings"

	"tilcode/internal/config"
)

func IsEnabled(cfg *config.Config) bool {
	return cfg != nil && cfg.Features.CoordinatorMode && envTruthy(os.Getenv("TILCODE_COORDINATOR_MODE"))
}

func AllowedTools() []string {
	return []string{"Agent", "TeamCreate", "TeamDelete", "TaskCreate", "TaskGet", "TaskList", "TaskUpdate", "SendMessage", "read_file", "glob", "grep", "bash"}
}

func SystemPromptSuffix() string {
	return `Coordinator Mode is enabled.
Work in four phases: Research, Synthesis, Implementation, Verification.
After spawning teammates or sending them messages, stop and wait for reports. Do not immediately explore with read_file/glob/grep/bash just to keep yourself busy. Use read-only tools only when locating initial context, synthesizing teammate output, or verifying final integration.`
}

func envTruthy(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}
