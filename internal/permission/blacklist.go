package permission

import "regexp"

// The blacklist is a fixed heuristic guardrail for obviously dangerous shell
// commands. It is intentionally not configurable and is not a complete shell
// security model.
var blacklist = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\brm\s+-(?:[a-z]*r[a-z]*f|[a-z]*f[a-z]*r)[a-z]*\s+(?:/|~|\$HOME|/\*)\b?`),
	regexp.MustCompile(`(?i)\bdd\b.*\bof=/dev/(?:sd|hd|nvme|disk|rdisk)`),
	regexp.MustCompile(`:\s*\(\s*\)\s*\{\s*:\s*\|\s*:\s*&\s*\}\s*;\s*:`),
	regexp.MustCompile(`(?i)\bmkfs(?:\.[a-z0-9]+)?\b`),
	regexp.MustCompile(`(?i)>\s*/dev/(?:sd|hd|nvme|disk|rdisk)`),
	regexp.MustCompile(`(?i)\bchmod\s+-R\s+0?777\s+/`),
	regexp.MustCompile(`(?i)\bchown\s+-R\b.*\s+/`),
}

func hitsBlacklist(command string) bool {
	for _, re := range blacklist {
		if re.MatchString(command) {
			return true
		}
	}
	return false
}
