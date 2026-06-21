package llm

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"github.com/openai/openai-go/v3/packages/param"
	"github.com/openai/openai-go/v3/shared"

	"tilcode/internal/config"
)

type openAIProvider struct {
	cfg    config.ProviderConfig
	client openai.Client
}

func newOpenAIProvider(cfg config.ProviderConfig) Provider {
	opts := []option.RequestOption{option.WithAPIKey(cfg.APIKey)}
	if cfg.BaseURL != "" {
		opts = append(opts, option.WithBaseURL(cfg.BaseURL))
	}
	return &openAIProvider{cfg: cfg, client: openai.NewClient(opts...)}
}

func (p *openAIProvider) Name() string  { return p.cfg.Name }
func (p *openAIProvider) Model() string { return p.cfg.Model }

func (p *openAIProvider) Stream(ctx context.Context, req Request) <-chan StreamEvent {
	out := make(chan StreamEvent)
	go func() {
		defer close(out)

		stream := p.client.Chat.Completions.NewStreaming(ctx, openai.ChatCompletionNewParams{
			Model:         openai.ChatModel(p.cfg.Model),
			Messages:      toOpenAIMessages(req),
			Tools:         toOpenAITools(req.Tools),
			StreamOptions: openai.ChatCompletionStreamOptionsParam{IncludeUsage: param.NewOpt(true)},
		})

		acc := openai.ChatCompletionAccumulator{}
		for stream.Next() {
			select {
			case <-ctx.Done():
				sendErr(out, ctx.Err())
				return
			default:
			}

			chunk := stream.Current()
			acc.AddChunk(chunk)
			for _, choice := range chunk.Choices {
				if choice.Delta.Content != "" {
					if !sendText(out, choice.Delta.Content) {
						return
					}
				}
			}
		}
		if err := stream.Err(); err != nil {
			sendErr(out, err)
			return
		}
		out <- StreamEvent{Usage: &Usage{
			InputTokens:  acc.Usage.PromptTokens,
			OutputTokens: acc.Usage.CompletionTokens,
			CacheRead:    acc.Usage.PromptTokensDetails.CachedTokens,
		}}
		if calls := openAIToolCalls(acc); len(calls) > 0 {
			out <- StreamEvent{ToolCalls: calls}
		}
		sendDone(out)
	}()
	return out
}

func toOpenAITools(tools []ToolDefinition) []openai.ChatCompletionToolUnionParam {
	result := make([]openai.ChatCompletionToolUnionParam, 0, len(tools))
	for _, tool := range tools {
		result = append(result, openai.ChatCompletionFunctionTool(shared.FunctionDefinitionParam{
			Name:        tool.Name,
			Description: param.NewOpt(tool.Description),
			Parameters:  shared.FunctionParameters(tool.InputSchema),
		}))
	}
	return result
}

func toOpenAIMessages(req Request) []openai.ChatCompletionMessageParamUnion {
	systemText := strings.TrimSpace(req.System.Stable)
	envText := strings.TrimSpace(req.System.Environment)
	if envText != "" {
		if systemText != "" {
			systemText += "\n\n"
		}
		systemText += envText
	}
	result := []openai.ChatCompletionMessageParamUnion{
		{
			OfSystem: &openai.ChatCompletionSystemMessageParam{
				Content: openai.ChatCompletionSystemMessageParamContentUnion{
					OfString: param.NewOpt(systemText),
				},
			},
		},
	}
	for _, msg := range req.Messages {
		switch msg.Role {
		case RoleAssistant:
			assistant := openai.ChatCompletionAssistantMessageParam{
				Content: openai.ChatCompletionAssistantMessageParamContentUnion{
					OfString: param.NewOpt(msg.Content),
				},
			}
			if len(msg.ToolCalls) > 0 {
				assistant.ToolCalls = toOpenAIMessageToolCalls(msg.ToolCalls)
			}
			result = append(result, openai.ChatCompletionMessageParamUnion{
				OfAssistant: &assistant,
			})
		case RoleTool:
			for _, r := range msg.ToolResults {
				result = append(result, openai.ToolMessage(r.Content, r.ToolCallID))
			}
		default:
			result = append(result, openai.ChatCompletionMessageParamUnion{
				OfUser: &openai.ChatCompletionUserMessageParam{
					Content: openai.ChatCompletionUserMessageParamContentUnion{
						OfString: param.NewOpt(msg.Content),
					},
				},
			})
		}
	}
	if req.Reminder != "" {
		result = append(result, openai.UserMessage(req.Reminder))
	}
	return result
}

func toOpenAIMessageToolCalls(calls []ToolCall) []openai.ChatCompletionMessageToolCallUnionParam {
	result := make([]openai.ChatCompletionMessageToolCallUnionParam, 0, len(calls))
	for _, call := range calls {
		args := string(call.Input)
		if args == "" {
			args = "{}"
		}
		result = append(result, openai.ChatCompletionMessageToolCallUnionParam{
			OfFunction: &openai.ChatCompletionMessageFunctionToolCallParam{
				ID: call.ID,
				Function: openai.ChatCompletionMessageFunctionToolCallFunctionParam{
					Name:      call.Name,
					Arguments: args,
				},
			},
		})
	}
	return result
}

func openAIToolCalls(acc openai.ChatCompletionAccumulator) []ToolCall {
	if len(acc.Choices) == 0 {
		return nil
	}
	toolCalls := acc.Choices[0].Message.ToolCalls
	result := make([]ToolCall, 0, len(toolCalls))
	for _, call := range toolCalls {
		if call.Function.Name == "" {
			continue
		}
		args := call.Function.Arguments
		if args == "" {
			args = "{}"
		}
		result = append(result, ToolCall{
			ID:    call.ID,
			Name:  call.Function.Name,
			Input: json.RawMessage(args),
		})
	}
	return result
}
