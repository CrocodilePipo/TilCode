package conversation

import (
	"sync"

	"tilcode/internal/llm"
)

type Conversation struct {
	mu        sync.Mutex
	messages  []llm.Message
	onAppend  func(llm.Message)
	onReplace func([]llm.Message)
}

func New() *Conversation {
	return &Conversation{}
}

func NewWithHooks(onAppend func(llm.Message), onReplace func([]llm.Message)) *Conversation {
	return &Conversation{onAppend: onAppend, onReplace: onReplace}
}

func NewFromMessages(msgs []llm.Message, onAppend func(llm.Message), onReplace func([]llm.Message)) *Conversation {
	return &Conversation{messages: cloneMessages(msgs), onAppend: onAppend, onReplace: onReplace}
}

func (c *Conversation) AddUser(text string) {
	msg := llm.Message{Role: llm.RoleUser, Content: text}
	c.mu.Lock()
	c.messages = append(c.messages, msg)
	c.mu.Unlock()
	c.emitAppend(msg)
}

func (c *Conversation) AddAssistant(text string) {
	msg := llm.Message{Role: llm.RoleAssistant, Content: text}
	c.mu.Lock()
	c.messages = append(c.messages, msg)
	c.mu.Unlock()
	c.emitAppend(msg)
}

func (c *Conversation) AddAssistantWithToolCalls(text string, calls []llm.ToolCall) {
	msg := llm.Message{Role: llm.RoleAssistant, Content: text, ToolCalls: append([]llm.ToolCall(nil), calls...)}
	c.mu.Lock()
	c.messages = append(c.messages, msg)
	c.mu.Unlock()
	c.emitAppend(msg)
}

func (c *Conversation) AddToolResults(results []llm.ToolResult) {
	msg := llm.Message{Role: llm.RoleTool, ToolResults: append([]llm.ToolResult(nil), results...)}
	c.mu.Lock()
	c.messages = append(c.messages, msg)
	c.mu.Unlock()
	c.emitAppend(msg)
}

func (c *Conversation) Messages() []llm.Message {
	c.mu.Lock()
	defer c.mu.Unlock()
	return cloneMessages(c.messages)
}

func (c *Conversation) ReplaceMessages(msgs []llm.Message) {
	cloned := cloneMessages(msgs)
	c.mu.Lock()
	c.messages = cloned
	c.mu.Unlock()
	c.emitReplace(cloned)
}

func (c *Conversation) LastRole() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.messages) == 0 {
		return ""
	}
	return c.messages[len(c.messages)-1].Role
}

func (c *Conversation) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.messages)
}

func cloneMessages(msgs []llm.Message) []llm.Message {
	out := make([]llm.Message, len(msgs))
	for i, msg := range msgs {
		out[i] = msg
		out[i].ToolCalls = append([]llm.ToolCall(nil), msg.ToolCalls...)
		out[i].ToolResults = append([]llm.ToolResult(nil), msg.ToolResults...)
	}
	return out
}

func (c *Conversation) emitAppend(msg llm.Message) {
	if c.onAppend != nil {
		c.onAppend(cloneMessages([]llm.Message{msg})[0])
	}
}

func (c *Conversation) emitReplace(msgs []llm.Message) {
	if c.onReplace != nil {
		c.onReplace(cloneMessages(msgs))
	}
}
