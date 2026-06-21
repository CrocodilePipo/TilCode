package compact

import (
	"context"
	"errors"
	"math"
	"strings"

	"tilcode/internal/conversation"
	"tilcode/internal/llm"
)

type TriggerKind int

const (
	TriggerAuto TriggerKind = iota
	TriggerManual
	TriggerEmergency
)

type ManageInput struct {
	Conv           *conversation.Conversation
	Provider       llm.Provider
	Model          string
	ContextWindow  int
	ToolDefs       []llm.ToolDefinition
	Replacement    *ContentReplacementState
	Recovery       *RecoveryState
	AutoTracking   *AutoCompactTrackingState
	Session        *SessionContext
	UsageAnchor    int64
	AnchorMsgLen   int
	EstimatedToken int64
	Trigger        TriggerKind
}

type ManageOutput struct {
	BeforeTokens int64
	AfterTokens  int64
}

func AutoCompact(ctx context.Context, in ManageInput) ([]llm.Message, int64, int64, error) {
	msgs, before, after, err := runSummaryWithTokens(ctx, in)
	if in.AutoTracking != nil {
		if err != nil {
			in.AutoTracking.RecordFailure()
		} else {
			in.AutoTracking.RecordSuccess()
		}
	}
	return msgs, before, after, err
}

func ForceCompact(ctx context.Context, in ManageInput) ([]llm.Message, int64, int64, error) {
	return runSummaryWithTokens(ctx, in)
}

func runSummaryWithTokens(ctx context.Context, in ManageInput) ([]llm.Message, int64, int64, error) {
	before := in.EstimatedToken
	msgs, err := runSummary(ctx, in)
	after := EstimateTokens(0, msgs, 0)
	return msgs, before, after, err
}

func runSummary(ctx context.Context, in ManageInput) ([]llm.Message, error) {
	if in.Provider == nil || in.Conv == nil {
		return nil, errors.New("compact: missing provider or conversation")
	}
	msgs := in.Conv.Messages()
	raw, err := summarizeOnce(ctx, in, msgs)
	if err != nil {
		if errors.Is(err, llm.ErrPromptTooLong) {
			raw, err = ptlRetry(ctx, in, msgs, err)
		}
		if err != nil {
			return nil, err
		}
	}
	summary := ExtractSummary(raw)
	snapshot := []FileReadRecord(nil)
	if in.Recovery != nil {
		snapshot = in.Recovery.Snapshot()
	}
	recovery := BuildRecoveryAttachment(snapshot, in.ToolDefs)
	head := "# 会话摘要\n\n" + summary + "\n\n# 恢复信息\n\n" + recovery
	newMsgs := []llm.Message{{Role: llm.RoleUser, Content: head}}
	tail := pickRecentTail(msgs)
	if len(tail) > 0 && tail[0].Role == llm.RoleUser {
		newMsgs = append(newMsgs, llm.Message{Role: llm.RoleAssistant, Content: "继续。"})
	}
	newMsgs = append(newMsgs, tail...)
	return newMsgs, nil
}

func summarizeOnce(ctx context.Context, in ManageInput, msgs []llm.Message) (string, error) {
	req := llm.Request{
		Messages: BuildSummaryPrompt(msgs),
		System:   llm.System{},
		Tools:    nil,
	}
	var text strings.Builder
	for event := range in.Provider.Stream(ctx, req) {
		if event.Err != nil {
			return "", event.Err
		}
		if event.Text != "" {
			text.WriteString(event.Text)
		}
		if event.Done {
			break
		}
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	return text.String(), nil
}

func ptlRetry(ctx context.Context, in ManageInput, msgs []llm.Message, firstErr error) (string, error) {
	groups := groupByUserTurn(msgs)
	if len(groups) == 0 {
		return "", firstErr
	}
	var lastErr error = firstErr
	for attempt := 1; len(groups) > 0; attempt++ {
		drop := 1
		if attempt > PTLRetryLimit {
			drop = int(math.Ceil(float64(len(groups)) * PTLDropPercentage))
			if drop < 1 {
				drop = 1
			}
		}
		if drop >= len(groups) {
			return "", lastErr
		}
		groups = groups[drop:]
		candidate := flattenGroups(groups)
		raw, err := summarizeOnce(ctx, in, candidate)
		if err == nil {
			return raw, nil
		}
		lastErr = err
		if !errors.Is(err, llm.ErrPromptTooLong) {
			return "", err
		}
	}
	return "", lastErr
}

func pickRecentTail(msgs []llm.Message) []llm.Message {
	if len(msgs) == 0 {
		return nil
	}
	tokens := int64(0)
	count := 0
	start := len(msgs)
	for i := len(msgs) - 1; i >= 0; i-- {
		start = i
		count++
		tokens += singleMessageTokens(msgs[i])
		if tokens >= RecentKeepTokens && count >= RecentKeepMessages {
			break
		}
	}
	for start > 0 && msgs[start].Role == llm.RoleTool {
		start--
		if msgs[start].Role == llm.RoleAssistant && len(msgs[start].ToolCalls) > 0 {
			break
		}
	}
	return cloneMessages(msgs[start:])
}

func groupByUserTurn(msgs []llm.Message) [][]llm.Message {
	var groups [][]llm.Message
	var current []llm.Message
	flush := func() {
		if len(current) > 0 {
			groups = append(groups, cloneMessages(current))
			current = nil
		}
	}
	for _, msg := range msgs {
		if msg.Role == llm.RoleUser {
			flush()
		}
		current = append(current, msg)
	}
	flush()
	return groups
}

func flattenGroups(groups [][]llm.Message) []llm.Message {
	var out []llm.Message
	for _, group := range groups {
		out = append(out, group...)
	}
	return cloneMessages(out)
}
