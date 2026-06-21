package skills

import (
	"strings"
)

func RenderBody(skill *Skill, args string) string {
	if skill == nil {
		return ""
	}
	body := skill.PromptBody
	if strings.Contains(body, "$ARGUMENTS") {
		body = strings.ReplaceAll(body, "$ARGUMENTS", args)
	} else if strings.TrimSpace(args) != "" {
		body += "\n\n## User Request\n\n" + args
	}
	if len(skill.Meta.AllowedTools) > 0 {
		body = "This skill is designed to use only these tools: " + strings.Join(skill.Meta.AllowedTools, ", ") + ". Prefer them over other tools when possible.\n\n---\n\n" + body
	}
	return body
}
