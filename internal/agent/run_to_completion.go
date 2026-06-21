package agent

import (
	"context"
	"errors"
	"strings"

	"tilcode/internal/compact"
	"tilcode/internal/conversation"
	"tilcode/internal/hook"
	"tilcode/internal/llm"
	"tilcode/internal/permission"
	"tilcode/internal/prompt"
)

var ErrMaxTurnsReached = errors.New("subagent reached max turns")

func (a *Agent) RunToCompletion(ctx context.Context, conv *conversation.Conversation, task string, events chan<- Event) (string, error) {
	a.runMu.Lock()
	defer a.runMu.Unlock()
	if a == nil || a.provider == nil || a.registry == nil {
		return "", errString("agent not initialized")
	}
	if strings.TrimSpace(task) != "" {
		conv.AddUser(task)
	}
	a.currentConv = conv
	defer func() { a.currentConv = nil }()
	turns := a.maxTurns
	if turns <= 0 {
		turns = maxIterations
	}
	mode := permission.ModeDefault
	if a.permissionSet {
		mode = a.permissionMode
	}
	stableSystem := a.systemPrompt
	if strings.TrimSpace(stableSystem) == "" {
		stableSystem = prompt.BuildSystemPrompt(a.instructionText, a.memoryText, "")
	}
	envText := prompt.GatherEnvironment(a.version, a.provider.Model()).Render()
	defs := a.toolDefinitions(mode)
	var final string
	for iter := 1; iter <= turns; iter++ {
		forward(ctx, events, Event{Iter: iter})
		a.dispatchHook(ctx, hook.EventPreUserMessage, mode, hook.Payload{"prompt": a.lastUserPrompt(conv)})
		a.ingestTeamMailbox(ctx)
		reminder := a.buildReminder(mode, iter)
		text, calls, _, err := a.streamOnce(ctx, conv, defs, stableSystem, envText, reminder, events)
		ensureToolCallIDs(calls, iter)
		if err != nil && errors.Is(err, llm.ErrPromptTooLong) {
			_, err = compact.ManageContext(ctx, a.manageInput(conv, defs, compact.TriggerEmergency))
			if err == nil {
				text, calls, _, err = a.streamOnce(ctx, conv, defs, stableSystem, envText, reminder, events)
				ensureToolCallIDs(calls, iter)
			}
		}
		if err != nil {
			return final, err
		}
		if strings.TrimSpace(text) != "" {
			final = text
		}
		if len(calls) == 0 {
			final = ensureFinal(ctx, events, text)
			conv.AddAssistant(final)
			a.dispatchHook(ctx, hook.EventStop, mode, hook.Payload{"iter": iter})
			forward(ctx, events, Event{Done: true})
			return final, nil
		}
		conv.AddAssistantWithToolCalls(text, calls)
		results, completed := a.executeBatched(ctx, calls, mode, events)
		conv.AddToolResults(results)
		if !completed {
			return final, ctx.Err()
		}
	}
	a.dispatchHook(ctx, hook.EventStop, mode, hook.Payload{"iter": turns})
	return final, ErrMaxTurnsReached
}

func forward(ctx context.Context, out chan<- Event, event Event) bool {
	if out == nil {
		return true
	}
	return emit(ctx, out, event)
}
