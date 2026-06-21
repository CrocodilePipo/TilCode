package agent

import (
	"context"
	"encoding/json"
	"os"
	"strings"

	"tilcode/internal/compact"
	"tilcode/internal/conversation"
	"tilcode/internal/hook"
	"tilcode/internal/llm"
	"tilcode/internal/permission"
	"tilcode/internal/prompt"
)

func (a *Agent) dispatchHook(ctx context.Context, event hook.Event, mode permission.Mode, payload hook.Payload) hook.DispatchResult {
	if a == nil || a.hookEngine == nil {
		return hook.DispatchResult{}
	}
	if payload == nil {
		payload = hook.Payload{}
	}
	for k, v := range a.baseHookPayload(event, mode) {
		if _, exists := payload[k]; !exists {
			payload[k] = v
		}
	}
	result := a.hookEngine.Dispatch(ctx, event, payload)
	if len(result.InjectedPrompts) > 0 && a.runtime != nil {
		a.runtime.AppendReminders(result.InjectedPrompts...)
	}
	return result
}

func (a *Agent) baseHookPayload(event hook.Event, mode permission.Mode) hook.Payload {
	cwd, _ := os.Getwd()
	sessionID := ""
	if a != nil && a.runtime != nil && a.runtime.Session != nil {
		sessionID = a.runtime.Session.SessionID
	}
	return hook.Payload{
		"cwd":        cwd,
		"event":      string(event),
		"mode":       mode.String(),
		"session_id": sessionID,
	}
}

func (a *Agent) buildReminder(mode permission.Mode, iter int) string {
	var parts []string
	if mode == permission.ModePlan {
		full := iter == 1 || (iter-1)%planReminderInterval == 0
		parts = append(parts, promptPlanReminder(full))
	}
	if a != nil && a.runtime != nil {
		parts = append(parts, a.runtime.TakeReminders()...)
	}
	var kept []string
	for _, part := range parts {
		if strings.TrimSpace(part) != "" {
			kept = append(kept, part)
		}
	}
	return strings.Join(kept, "\n\n")
}

func promptPlanReminder(full bool) string {
	return prompt.PlanReminder(full)
}

func (a *Agent) lastUserPrompt(conv *conversation.Conversation) string {
	if conv == nil {
		return ""
	}
	msgs := conv.Messages()
	for i := len(msgs) - 1; i >= 0; i-- {
		if msgs[i].Role == llm.RoleUser {
			return msgs[i].Content
		}
	}
	return ""
}

func toolInputPayload(input json.RawMessage) any {
	if len(input) == 0 {
		return map[string]any{}
	}
	var obj map[string]any
	if err := json.Unmarshal(input, &obj); err == nil {
		return obj
	}
	return string(input)
}

func hookBlockedResult(call llm.ToolCall, hookName, reason string) llm.ToolResult {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		reason = "blocked by hook"
	}
	if strings.TrimSpace(hookName) == "" {
		hookName = "unknown"
	}
	return llm.ToolResult{ToolCallID: call.ID, Content: "[hook " + hookName + "] " + reason, IsError: true}
}

func (a *Agent) dispatchPreCompact(ctx context.Context, mode permission.Mode, trigger compact.TriggerKind, before int64) {
	a.dispatchHook(ctx, hook.EventPreCompact, mode, hook.Payload{
		"trigger":       compactTriggerName(trigger),
		"before_tokens": before,
	})
}

func (a *Agent) dispatchPostCompact(ctx context.Context, mode permission.Mode, trigger compact.TriggerKind, before, after int64) {
	a.dispatchHook(ctx, hook.EventPostCompact, mode, hook.Payload{
		"trigger":       compactTriggerName(trigger),
		"before_tokens": before,
		"after_tokens":  after,
	})
}

func compactTriggerName(trigger compact.TriggerKind) string {
	switch trigger {
	case compact.TriggerEmergency:
		return "emergency"
	case compact.TriggerManual:
		return "manual"
	default:
		return "auto"
	}
}
