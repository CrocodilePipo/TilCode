package agent

import (
	"strings"

	"tilcode/internal/llm"
)

const ForkBoilerplateTag = "<fork_boilerplate>"

const ForkBoilerplate = `<fork_boilerplate>
You are a forked worker process, not the main agent.
Rules:
1. Do not start another Agent or fork another worker.
2. Do not ask follow-up questions or request confirmation.
3. Use tools directly when needed.
4. Stay inside the assigned task scope.
5. Final report must start with "Scope:" and stay concise.
</fork_boilerplate>

`

func BuildForkedMessages(parentMsgs []llm.Message, task string) []llm.Message {
	out := cloneLLMMessages(parentMsgs)
	if missing := danglingToolCalls(out); len(missing) > 0 {
		results := make([]llm.ToolResult, 0, len(missing))
		for _, id := range missing {
			results = append(results, llm.ToolResult{ToolCallID: id, Content: "[forked, skipped]", IsError: true})
		}
		out = append(out, llm.Message{Role: llm.RoleTool, ToolResults: results})
	}
	out = append(out, llm.Message{Role: llm.RoleUser, Content: ForkBoilerplate + task})
	return out
}

func IsForkContext(msgs []llm.Message) bool {
	for _, msg := range msgs {
		if strings.Contains(msg.Content, ForkBoilerplateTag) {
			return true
		}
		for _, result := range msg.ToolResults {
			if strings.Contains(result.Content, ForkBoilerplateTag) {
				return true
			}
		}
	}
	return false
}

func cloneLLMMessages(msgs []llm.Message) []llm.Message {
	out := make([]llm.Message, len(msgs))
	for i, msg := range msgs {
		out[i] = msg
		out[i].ToolCalls = append([]llm.ToolCall(nil), msg.ToolCalls...)
		out[i].ToolResults = append([]llm.ToolResult(nil), msg.ToolResults...)
	}
	return out
}

func danglingToolCalls(msgs []llm.Message) []string {
	pending := map[string]bool{}
	var order []string
	for _, msg := range msgs {
		for _, call := range msg.ToolCalls {
			if call.ID != "" && !pending[call.ID] {
				pending[call.ID] = true
				order = append(order, call.ID)
			}
		}
		for _, result := range msg.ToolResults {
			delete(pending, result.ToolCallID)
		}
	}
	var out []string
	for _, id := range order {
		if pending[id] {
			out = append(out, id)
		}
	}
	return out
}
