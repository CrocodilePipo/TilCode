package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"tilcode/internal/config"
)

const (
	RoleUser      = "user"
	RoleAssistant = "assistant"
	RoleTool      = "tool"
)

type ToolCall struct {
	ID    string
	Name  string
	Input json.RawMessage
}

type ToolResult struct {
	ToolCallID string
	Content    string
	IsError    bool
}

type ToolDefinition struct {
	Name        string
	Description string
	InputSchema map[string]any
}

type Usage struct {
	InputTokens  int64
	OutputTokens int64
	CacheWrite   int64
	CacheRead    int64
}

type Message struct {
	Role        string
	Content     string
	ToolCalls   []ToolCall
	ToolResults []ToolResult
}

type System struct {
	Stable      string
	Environment string
}

type Request struct {
	Messages []Message
	Tools    []ToolDefinition
	System   System
	Reminder string
}

type StreamEvent struct {
	Text      string
	ToolCalls []ToolCall
	Usage     *Usage
	Done      bool
	Err       error
}

var ErrPromptTooLong = errors.New("prompt too long")

type Provider interface {
	Name() string
	Model() string
	Stream(ctx context.Context, req Request) <-chan StreamEvent
}

func New(cfg config.ProviderConfig) (Provider, error) {
	switch cfg.Protocol {
	case config.ProtocolAnthropic:
		return newAnthropicProvider(cfg), nil
	case config.ProtocolOpenAI:
		return newOpenAIProvider(cfg), nil
	default:
		return nil, fmt.Errorf("未知 provider protocol: %s", cfg.Protocol)
	}
}

func wrapPromptTooLong(err error) error {
	if err == nil || errors.Is(err, ErrPromptTooLong) {
		return err
	}
	text := strings.ToLower(err.Error())
	if strings.Contains(text, "prompt_too_long") ||
		strings.Contains(text, "context_length_exceeded") ||
		strings.Contains(text, "context length") ||
		strings.Contains(text, "maximum context") ||
		strings.Contains(text, "context window") {
		return fmt.Errorf("%w: %v", ErrPromptTooLong, err)
	}
	return err
}
