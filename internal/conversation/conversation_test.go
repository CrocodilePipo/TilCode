package conversation

import (
	"encoding/json"
	"testing"

	"tilcode/internal/llm"
)

func TestConversationMessages(t *testing.T) {
	c := New()
	c.AddUser("remember apple")
	c.AddAssistant("ok")

	msgs := c.Messages()
	if len(msgs) != 2 {
		t.Fatalf("expected 2 messages, got %d", len(msgs))
	}
	if msgs[0].Role != "user" || msgs[0].Content != "remember apple" {
		t.Fatalf("unexpected first message: %+v", msgs[0])
	}
	if msgs[1].Role != "assistant" || msgs[1].Content != "ok" {
		t.Fatalf("unexpected second message: %+v", msgs[1])
	}

	msgs[0].Content = "mutated"
	if c.Messages()[0].Content == "mutated" {
		t.Fatal("Messages returned mutable backing slice")
	}
}

func TestConversationToolMessages(t *testing.T) {
	c := New()
	call := llm.ToolCall{ID: "call_1", Name: "read_file", Input: json.RawMessage(`{"path":"a.txt"}`)}
	result := llm.ToolResult{ToolCallID: "call_1", Content: "ok"}

	c.AddAssistantWithToolCalls("I'll read it.", []llm.ToolCall{call})
	c.AddToolResults([]llm.ToolResult{result})

	msgs := c.Messages()
	if len(msgs) != 2 {
		t.Fatalf("expected 2 messages, got %d", len(msgs))
	}
	if msgs[0].Role != llm.RoleAssistant || len(msgs[0].ToolCalls) != 1 {
		t.Fatalf("unexpected assistant tool message: %+v", msgs[0])
	}
	if msgs[1].Role != llm.RoleTool || len(msgs[1].ToolResults) != 1 {
		t.Fatalf("unexpected tool result message: %+v", msgs[1])
	}
}

func TestConversationLastRole(t *testing.T) {
	c := New()
	if got := c.LastRole(); got != "" {
		t.Fatalf("empty conversation LastRole = %q", got)
	}

	c.AddUser("hi")
	if got := c.LastRole(); got != llm.RoleUser {
		t.Fatalf("LastRole after user = %q", got)
	}

	c.AddToolResults([]llm.ToolResult{{ToolCallID: "call_1", Content: "ok"}})
	if got := c.LastRole(); got != llm.RoleTool {
		t.Fatalf("LastRole after tool results = %q", got)
	}

	c.AddAssistant("done")
	if got := c.LastRole(); got != llm.RoleAssistant {
		t.Fatalf("LastRole after assistant = %q", got)
	}
}

func TestConversationHooks(t *testing.T) {
	var appended []llm.Message
	var replaced [][]llm.Message
	c := NewWithHooks(
		func(msg llm.Message) { appended = append(appended, msg) },
		func(msgs []llm.Message) { replaced = append(replaced, msgs) },
	)
	c.AddUser("hi")
	c.AddAssistant("hello")
	c.ReplaceMessages([]llm.Message{{Role: llm.RoleUser, Content: "summary"}})

	if len(appended) != 2 {
		t.Fatalf("append hooks = %d, want 2", len(appended))
	}
	if len(replaced) != 1 || len(replaced[0]) != 1 || replaced[0][0].Content != "summary" {
		t.Fatalf("replace hooks = %#v", replaced)
	}
	appended[0].Content = "mutated"
	if c.Messages()[0].Content == "mutated" {
		t.Fatal("hook mutation should not affect conversation")
	}
}

func TestNewFromMessagesCopiesInput(t *testing.T) {
	input := []llm.Message{{Role: llm.RoleUser, Content: "hi"}}
	c := NewFromMessages(input, nil, nil)
	input[0].Content = "mutated"
	if c.Messages()[0].Content != "hi" {
		t.Fatal("NewFromMessages kept input backing storage")
	}
}
