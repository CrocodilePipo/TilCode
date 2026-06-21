package prompt

import "strings"

const ExecuteDirective = "请按上面的计划开始执行。"

const planReminderFull = `You are in PLAN MODE.
Use only read-only tools: read_file, glob, and grep.
Do not write files, edit files, or run shell commands.
Investigate the codebase as needed, produce a clear step-by-step execution plan, then stop and wait for the user to approve execution with /do.`

const planReminderConcise = `PLAN MODE: use only read-only tools, produce or refine the plan, and wait for /do before making changes.`

func SystemReminder(body string) string {
	body = strings.TrimSpace(body)
	if body == "" {
		return ""
	}
	return "<system-reminder>\n" + body + "\n</system-reminder>"
}

func PlanReminder(full bool) string {
	if full {
		return SystemReminder(planReminderFull)
	}
	return SystemReminder(planReminderConcise)
}
