package compact

import (
	"encoding/json"
	"strings"

	"tilcode/internal/llm"
)

const summaryInstruction = `You are summarizing a coding agent conversation. Output in two phases.

First write private analysis inside <analysis>...</analysis>.
Then write the final summary inside <summary>...</summary>.

The final summary must contain these nine sections in order:
## 1 主要请求和意图
## 2 关键技术概念
## 3 文件和代码段
## 4 错误和修复
## 5 问题解决过程
## 6 所有用户消息原文
## 7 待办任务
## 8 当前工作（最详细）
## 9 可能的下一步

不要调用任何工具，输出纯文本。`

func BuildSummaryPrompt(msgs []llm.Message) []llm.Message {
	content := summaryInstruction + "\n\n[conversation]\n" + serializeConversation(msgs)
	return []llm.Message{{Role: llm.RoleUser, Content: content}}
}

func serializeConversation(msgs []llm.Message) string {
	var b strings.Builder
	for _, msg := range msgs {
		switch msg.Role {
		case llm.RoleAssistant:
			b.WriteString("assistant: ")
			b.WriteString(msg.Content)
			b.WriteString("\n")
			for _, call := range msg.ToolCalls {
				b.WriteString("[call ")
				b.WriteString(call.Name)
				b.WriteString(" id=")
				b.WriteString(call.ID)
				b.WriteString(" args=")
				if len(call.Input) == 0 {
					b.WriteString("{}")
				} else {
					b.Write(call.Input)
				}
				b.WriteString("]\n")
			}
		case llm.RoleTool:
			b.WriteString("tool:\n")
			for _, result := range msg.ToolResults {
				b.WriteString("[result id=")
				b.WriteString(result.ToolCallID)
				b.WriteString(" isError=")
				if result.IsError {
					b.WriteString("true")
				} else {
					b.WriteString("false")
				}
				b.WriteString("] ")
				b.WriteString(result.Content)
				b.WriteString("\n")
			}
		default:
			b.WriteString("user: ")
			b.WriteString(msg.Content)
			b.WriteString("\n")
		}
	}
	return b.String()
}

func ExtractSummary(raw string) string {
	end := strings.LastIndex(raw, "</summary>")
	if end < 0 {
		return strings.TrimSpace(raw)
	}
	start := strings.LastIndex(raw[:end], "<summary>")
	if start < 0 {
		return strings.TrimSpace(raw)
	}
	start += len("<summary>")
	return strings.TrimSpace(raw[start:end])
}

func compactJSON(v any) string {
	data, err := json.Marshal(v)
	if err != nil {
		return "{}"
	}
	return string(data)
}
