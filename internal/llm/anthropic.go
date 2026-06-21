package llm

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"

	"tilcode/internal/config"
)

type anthropicProvider struct {
	cfg    config.ProviderConfig
	client anthropic.Client
}

func newAnthropicProvider(cfg config.ProviderConfig) Provider {
	opts := []option.RequestOption{option.WithAPIKey(cfg.APIKey)}
	if cfg.BaseURL != "" {
		opts = append(opts, option.WithBaseURL(cfg.BaseURL))
	}
	return &anthropicProvider{cfg: cfg, client: anthropic.NewClient(opts...)}
}

func (p *anthropicProvider) Name() string  { return p.cfg.Name }
func (p *anthropicProvider) Model() string { return p.cfg.Model }

func (p *anthropicProvider) Stream(ctx context.Context, req Request) <-chan StreamEvent {
	out := make(chan StreamEvent)
	go func() {
		defer close(out)

		hasToolMessages := messagesContainToolTraffic(req.Messages)
		messages := toAnthropicMessages(req.Messages)
		if req.Reminder != "" {
			messages = appendReminderAnthropic(messages, req.Reminder)
		}
		params := anthropic.MessageNewParams{
			MaxTokens: 4096,
			Model:     anthropic.Model(p.cfg.Model),
			System:    toAnthropicSystem(req.System),
			Messages:  messages,
			Tools:     toAnthropicTools(req.Tools),
		}
		if p.cfg.Thinking && !hasToolMessages {
			params.Thinking = anthropic.ThinkingConfigParamUnion{
				OfEnabled: &anthropic.ThinkingConfigEnabledParam{
					BudgetTokens: 1024,
					Display:      anthropic.ThinkingConfigEnabledDisplayOmitted,
				},
			}
		}

		stream := p.client.Messages.NewStreaming(ctx, params)
		acc := anthropic.Message{}
		for stream.Next() {
			select {
			case <-ctx.Done():
				sendErr(out, ctx.Err())
				return
			default:
			}

			event := stream.Current()
			if err := acc.Accumulate(event); err != nil {
				sendErr(out, err)
				return
			}
			contentDelta, ok := event.AsAny().(anthropic.ContentBlockDeltaEvent)
			if !ok {
				continue
			}
			if delta, ok := contentDelta.Delta.AsAny().(anthropic.TextDelta); ok {
				if delta.Text != "" && !sendText(out, delta.Text) {
					return
				}
			}
		}
		if err := stream.Err(); err != nil {
			sendErr(out, err)
			return
		}
		out <- StreamEvent{Usage: &Usage{
			InputTokens:  acc.Usage.InputTokens,
			OutputTokens: acc.Usage.OutputTokens,
			CacheWrite:   acc.Usage.CacheCreationInputTokens,
			CacheRead:    acc.Usage.CacheReadInputTokens,
		}}
		if acc.StopReason == anthropic.StopReasonToolUse {
			if calls := anthropicToolCalls(acc); len(calls) > 0 {
				out <- StreamEvent{ToolCalls: calls}
			}
		}
		sendDone(out)
	}()
	return out
}

func toAnthropicSystem(system System) []anthropic.TextBlockParam {
	blocks := make([]anthropic.TextBlockParam, 0, 2)
	if system.Stable != "" {
		blocks = append(blocks, anthropic.TextBlockParam{
			Text:         system.Stable,
			CacheControl: anthropic.NewCacheControlEphemeralParam(),
		})
	}
	if system.Environment != "" {
		blocks = append(blocks, anthropic.TextBlockParam{Text: system.Environment})
	}
	return blocks
}

func toAnthropicTools(tools []ToolDefinition) []anthropic.ToolUnionParam {
	result := make([]anthropic.ToolUnionParam, 0, len(tools))
	for _, tool := range tools {
		schema := anthropic.ToolInputSchemaParam{
			Properties: tool.InputSchema["properties"],
			Required:   toStringSlice(tool.InputSchema["required"]),
		}
		param := anthropic.ToolUnionParamOfTool(schema, tool.Name)
		param.OfTool.Description = anthropic.String(tool.Description)
		result = append(result, param)
	}
	return result
}

func toAnthropicMessages(msgs []Message) []anthropic.MessageParam {
	result := make([]anthropic.MessageParam, 0, len(msgs))
	for _, msg := range msgs {
		switch msg.Role {
		case RoleAssistant:
			blocks := make([]anthropic.ContentBlockParamUnion, 0, 1+len(msg.ToolCalls))
			if msg.Content != "" {
				blocks = append(blocks, anthropic.NewTextBlock(msg.Content))
			}
			for _, call := range msg.ToolCalls {
				input := json.RawMessage(call.Input)
				if len(input) == 0 {
					input = json.RawMessage(`{}`)
				}
				blocks = append(blocks, anthropic.NewToolUseBlock(call.ID, input, call.Name))
			}
			if len(blocks) == 0 {
				blocks = append(blocks, anthropic.NewTextBlock(" "))
			}
			result = append(result, anthropic.NewAssistantMessage(blocks...))
		case RoleTool:
			blocks := make([]anthropic.ContentBlockParamUnion, 0, len(msg.ToolResults))
			for _, r := range msg.ToolResults {
				blocks = append(blocks, anthropic.NewToolResultBlock(r.ToolCallID, r.Content, r.IsError))
			}
			if len(blocks) > 0 {
				result = append(result, anthropic.NewUserMessage(blocks...))
			}
		default:
			result = append(result, anthropic.NewUserMessage(anthropic.NewTextBlock(msg.Content)))
		}
	}
	return result
}

func appendReminderAnthropic(msgs []anthropic.MessageParam, reminder string) []anthropic.MessageParam {
	block := anthropic.NewTextBlock(reminder)
	if len(msgs) == 0 || msgs[len(msgs)-1].Role != anthropic.MessageParamRoleUser {
		return append(msgs, anthropic.NewUserMessage(block))
	}
	msgs = append([]anthropic.MessageParam(nil), msgs...)
	last := msgs[len(msgs)-1]
	last.Content = append(last.Content, block)
	msgs[len(msgs)-1] = last
	return msgs
}

func anthropicToolCalls(msg anthropic.Message) []ToolCall {
	calls := make([]ToolCall, 0)
	for _, block := range msg.Content {
		toolUse, ok := block.AsAny().(anthropic.ToolUseBlock)
		if !ok {
			continue
		}
		input := toolUse.Input
		if len(input) == 0 {
			input = json.RawMessage(`{}`)
		}
		calls = append(calls, ToolCall{
			ID:    toolUse.ID,
			Name:  toolUse.Name,
			Input: input,
		})
	}
	return calls
}

func toStringSlice(v any) []string {
	switch x := v.(type) {
	case []string:
		return x
	case []any:
		out := make([]string, 0, len(x))
		for _, item := range x {
			if s, ok := item.(string); ok {
				out = append(out, s)
			}
		}
		return out
	default:
		return nil
	}
}

func messagesContainToolTraffic(msgs []Message) bool {
	for _, msg := range msgs {
		if len(msg.ToolCalls) > 0 || len(msg.ToolResults) > 0 || msg.Role == RoleTool {
			return true
		}
	}
	return false
}

func sendText(out chan<- StreamEvent, text string) bool {
	out <- StreamEvent{Text: text}
	return true
}

func sendDone(out chan<- StreamEvent) {
	out <- StreamEvent{Done: true}
}

func sendErr(out chan<- StreamEvent, err error) {
	if err == nil || errors.Is(err, context.Canceled) {
		return
	}
	out <- StreamEvent{Err: wrapPromptTooLong(err)}
}
