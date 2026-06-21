package agent

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"tilcode/internal/compact"
	"tilcode/internal/conversation"
	"tilcode/internal/hook"
	"tilcode/internal/llm"
	"tilcode/internal/memory"
	"tilcode/internal/permission"
	"tilcode/internal/prompt"
	"tilcode/internal/tool"
)

const (
	maxIterations        = 25
	maxUnknownRun        = 3
	planReminderInterval = 4

	noticeMaxIter      = "（已达最大迭代轮数 25，自动停止；可继续发消息推进。）"
	noticeUnknownTools = "（连续多轮只请求到未注册的工具，自动停止。）"
	noticeStreamErr    = "（请求出错，本轮已中断。）"
	noticeCancelled    = "（已取消。）"
)

type Agent struct {
	provider        llm.Provider
	registry        *tool.Registry
	version         string
	eng             *permission.Engine
	runtime         *SessionRuntime
	memMgr          *memory.Manager
	instructionText string
	memoryText      string
	skillCatalog    func() []prompt.SkillCatalogItem
	activeSkills    func() []prompt.ActiveSkillEntry
	allowedTools    []string
	hookEngine      *hook.Engine
	systemPrompt    string
	maxTurns        int
	permissionMode  permission.Mode
	permissionSet   bool
	dontAsk         bool
	approvalUpgrade ApprovalUpgrader
	currentConv     *conversation.Conversation
	runMu           sync.Mutex
}

func New(p llm.Provider, r *tool.Registry, version string, eng *permission.Engine, opts ...Option) *Agent {
	a := &Agent{provider: p, registry: r, version: version, eng: eng}
	for _, opt := range opts {
		opt(a)
	}
	if a.runtime == nil {
		a.runtime = NewSessionRuntime(nil, compact.DefaultAnthropicContextWindow)
	}
	return a
}

type Phase int

const (
	PhaseStart Phase = iota
	PhaseEnd
)

type Usage struct {
	Input      int64
	Output     int64
	CacheWrite int64
	CacheRead  int64
}

type ToolEvent struct {
	Name    string
	Args    string
	Phase   Phase
	Result  string
	IsError bool
}

type ApprovalRequest struct {
	Name    string
	Args    string
	Reason  string
	Respond chan permission.Outcome
}

type Event struct {
	Text     string
	Tool     *ToolEvent
	Approval *ApprovalRequest
	Usage    *Usage
	Iter     int
	Notice   string
	Compact  *CompactEvent
	Done     bool
	Err      error
}

type CompactPhase int

const (
	CompactPhaseBeforeAuto CompactPhase = iota + 1
	CompactPhaseAfterAuto
	CompactPhaseBeforeEmergency
	CompactPhaseAfterEmergency
)

type CompactEvent struct {
	Phase  CompactPhase
	Before int64
	After  int64
	Err    error
}

func (a *Agent) Run(ctx context.Context, conv *conversation.Conversation, mode permission.Mode) <-chan Event {
	out := make(chan Event)
	go func() {
		defer close(out)
		a.runMu.Lock()
		defer a.runMu.Unlock()
		if a == nil || a.provider == nil || a.registry == nil {
			_ = emit(ctx, out, Event{Err: errString("agent 未初始化")})
			return
		}

		if a.permissionSet {
			mode = a.permissionMode
		}
		a.currentConv = conv
		defer func() { a.currentConv = nil }()

		memoryText := a.memoryText
		if a.memMgr != nil {
			memoryText = a.memMgr.LoadIndex()
		}
		skillsCatalog := ""
		if a.skillCatalog != nil {
			skillsCatalog = prompt.RenderSkillsCatalog(a.skillCatalog())
		}
		stableSystem := prompt.BuildSystemPrompt(a.instructionText, memoryText, skillsCatalog)
		if strings.TrimSpace(a.systemPrompt) != "" {
			stableSystem = a.systemPrompt
		}

		unknownRun := 0
		for iter := 1; iter <= maxIterations; iter++ {
			if !emit(ctx, out, Event{Iter: iter}) {
				finishCancelled(conv)
				return
			}

			envText := prompt.GatherEnvironment(a.version, a.provider.Model()).Render()
			if a.activeSkills != nil {
				if active := prompt.RenderActiveSkillsBlock(a.activeSkills()); active != "" {
					envText += "\n\n" + active
				}
			}

			defs := a.toolDefinitions(mode)
			if !a.manageBeforeStream(ctx, conv, defs, mode, out) {
				return
			}
			a.dispatchHook(ctx, hook.EventPreUserMessage, mode, hook.Payload{"prompt": a.lastUserPrompt(conv)})
			a.ingestTeamMailbox(ctx)
			reminder := a.buildReminder(mode, iter)

			text, calls, usage, err := a.streamOnce(ctx, conv, defs, stableSystem, envText, reminder, out)
			if err != nil && errors.Is(err, llm.ErrPromptTooLong) {
				text, calls, usage, err = a.retryAfterEmergencyCompact(ctx, conv, defs, stableSystem, envText, reminder, mode, out)
			}
			ensureToolCallIDs(calls, iter)
			if err != nil {
				if ctx.Err() != nil {
					finishCancelled(conv)
				} else {
					a.dispatchHook(ctx, hook.EventNotification, mode, hook.Payload{"kind": "stream_error", "detail": err.Error()})
					_ = emit(ctx, out, Event{Err: err})
					ensureAssistantTail(conv, noticeStreamErr)
				}
				return
			}
			if usage != nil && !emit(ctx, out, Event{Usage: &Usage{
				Input:      usage.InputTokens,
				Output:     usage.OutputTokens,
				CacheWrite: usage.CacheWrite,
				CacheRead:  usage.CacheRead,
			}}) {
				finishCancelled(conv)
				return
			}
			if usage != nil {
				a.runtime.UpdateUsage(compact.UsageAnchor(*usage), conv.Len())
			}
			if len(calls) == 0 {
				final := ensureFinal(ctx, out, text)
				conv.AddAssistant(final)
				a.afterNaturalStop(conv)
				a.dispatchHook(ctx, hook.EventStop, mode, hook.Payload{"iter": iter})
				_ = emit(ctx, out, Event{Done: true})
				return
			}

			conv.AddAssistantWithToolCalls(text, calls)
			if a.allUnknown(calls) {
				unknownRun++
			} else {
				unknownRun = 0
			}

			results, completed := a.executeBatched(ctx, calls, mode, out)
			if completed {
				a.recordReadFiles(calls, results)
			}
			conv.AddToolResults(results)
			if !completed {
				finishCancelled(conv)
				return
			}
			if unknownRun >= maxUnknownRun {
				_ = emit(ctx, out, Event{Notice: noticeUnknownTools})
				ensureAssistantTail(conv, noticeUnknownTools)
				a.afterNaturalStop(conv)
				a.dispatchHook(ctx, hook.EventStop, mode, hook.Payload{"iter": iter})
				_ = emit(ctx, out, Event{Done: true})
				return
			}
		}

		_ = emit(ctx, out, Event{Notice: noticeMaxIter})
		ensureAssistantTail(conv, noticeMaxIter)
		a.afterNaturalStop(conv)
		a.dispatchHook(ctx, hook.EventStop, mode, hook.Payload{"iter": maxIterations})
		_ = emit(ctx, out, Event{Done: true})
	}()
	return out
}

func (a *Agent) afterNaturalStop(conv *conversation.Conversation) {
	if a == nil || a.memMgr == nil || a.runtime == nil || conv == nil {
		return
	}
	recent := recentTurn(conv.Messages())
	turn := a.runtime.IncrementTurn()
	if turn%5 == 0 || hasMemorySignal(recent) {
		a.memMgr.UpdateAsync(context.Background(), recent)
	}
}

func (a *Agent) streamOnce(ctx context.Context, conv *conversation.Conversation, defs []llm.ToolDefinition, stableSystem, envText, reminder string, out chan<- Event) (string, []llm.ToolCall, *llm.Usage, error) {
	var text strings.Builder
	var calls []llm.ToolCall
	var usage *llm.Usage
	req := llm.Request{
		Messages: conv.Messages(),
		Tools:    defs,
		System: llm.System{
			Stable:      stableSystem,
			Environment: envText,
		},
		Reminder: reminder,
	}
	for event := range a.provider.Stream(ctx, req) {
		if event.Err != nil {
			return "", nil, nil, event.Err
		}
		if event.Text != "" {
			text.WriteString(event.Text)
			if !emit(ctx, out, Event{Text: event.Text}) {
				return text.String(), calls, usage, ctx.Err()
			}
		}
		if len(event.ToolCalls) > 0 {
			calls = append(calls, event.ToolCalls...)
		}
		if event.Usage != nil {
			usage = event.Usage
		}
		if event.Done {
			break
		}
	}
	if ctx.Err() != nil {
		return "", nil, nil, ctx.Err()
	}
	return text.String(), calls, usage, nil
}

func (a *Agent) toolDefinitions(mode permission.Mode) []llm.ToolDefinition {
	if len(a.allowedTools) > 0 {
		return a.registry.DefinitionsFiltered(a.allowedTools)
	}
	if mode == permission.ModePlan {
		return a.registry.ReadOnlyDefinitions()
	}
	return a.registry.Definitions()
}

func (a *Agent) manageBeforeStream(ctx context.Context, conv *conversation.Conversation, defs []llm.ToolDefinition, mode permission.Mode, out chan<- Event) bool {
	in := a.manageInput(conv, defs, compact.TriggerAuto)
	willSummarize := in.ContextWindow > compact.SummaryReserve+compact.AutoSafetyMargin &&
		in.EstimatedToken >= int64(in.ContextWindow-compact.SummaryReserve-compact.AutoSafetyMargin) &&
		(in.AutoTracking == nil || !in.AutoTracking.Tripped())
	if willSummarize && !emit(ctx, out, Event{Compact: &CompactEvent{Phase: CompactPhaseBeforeAuto}}) {
		return false
	}
	if willSummarize {
		a.dispatchPreCompact(ctx, mode, compact.TriggerAuto, in.EstimatedToken)
	}
	result, err := compact.ManageContext(ctx, in)
	if willSummarize {
		a.dispatchPostCompact(ctx, mode, compact.TriggerAuto, result.BeforeTokens, result.AfterTokens)
	}
	if willSummarize && !emit(ctx, out, Event{Compact: &CompactEvent{
		Phase:  CompactPhaseAfterAuto,
		Before: result.BeforeTokens,
		After:  result.AfterTokens,
		Err:    err,
	}}) {
		return false
	}
	if err != nil {
		_ = emit(ctx, out, Event{Err: err})
		return false
	}
	return true
}

func (a *Agent) retryAfterEmergencyCompact(ctx context.Context, conv *conversation.Conversation, defs []llm.ToolDefinition, stableSystem, envText, reminder string, mode permission.Mode, out chan<- Event) (string, []llm.ToolCall, *llm.Usage, error) {
	if !emit(ctx, out, Event{Compact: &CompactEvent{Phase: CompactPhaseBeforeEmergency}}) {
		return "", nil, nil, ctx.Err()
	}
	in := a.manageInput(conv, defs, compact.TriggerEmergency)
	a.dispatchPreCompact(ctx, mode, compact.TriggerEmergency, in.EstimatedToken)
	result, err := compact.ManageContext(ctx, in)
	a.dispatchPostCompact(ctx, mode, compact.TriggerEmergency, result.BeforeTokens, result.AfterTokens)
	_ = emit(ctx, out, Event{Compact: &CompactEvent{
		Phase:  CompactPhaseAfterEmergency,
		Before: result.BeforeTokens,
		After:  result.AfterTokens,
		Err:    err,
	}})
	if err != nil {
		return "", nil, nil, err
	}
	a.runtime.ResetAnchor()
	est := compact.EstimateTokens(0, conv.Messages(), 0)
	_, _, contextWindow := a.runtime.Snapshot()
	if est >= int64(contextWindow-compact.ManualSafetyMargin) {
		return "", nil, nil, llm.ErrPromptTooLong
	}
	if a.runtime != nil {
		extra := strings.Join(a.runtime.TakeReminders(), "\n\n")
		if strings.TrimSpace(extra) != "" {
			if strings.TrimSpace(reminder) != "" {
				reminder += "\n\n" + extra
			} else {
				reminder = extra
			}
		}
	}
	return a.streamOnce(ctx, conv, defs, stableSystem, envText, reminder, out)
}

func (a *Agent) RunForceCompact(ctx context.Context, conv *conversation.Conversation, defs []llm.ToolDefinition) (int64, int64, error) {
	a.runMu.Lock()
	defer a.runMu.Unlock()
	in := a.manageInput(conv, defs, compact.TriggerManual)
	a.dispatchPreCompact(ctx, permission.ModeDefault, compact.TriggerManual, in.EstimatedToken)
	result, err := compact.ManageContext(ctx, in)
	a.dispatchPostCompact(ctx, permission.ModeDefault, compact.TriggerManual, result.BeforeTokens, result.AfterTokens)
	return result.BeforeTokens, result.AfterTokens, err
}

func (a *Agent) manageInput(conv *conversation.Conversation, defs []llm.ToolDefinition, trigger compact.TriggerKind) compact.ManageInput {
	usageAnchor, anchorMsgLen, contextWindow := a.runtime.Snapshot()
	msgs := conv.Messages()
	estimated := compact.EstimateTokens(usageAnchor, msgs, anchorMsgLen)
	model := ""
	if a.provider != nil {
		model = a.provider.Model()
	}
	return compact.ManageInput{
		Conv:           conv,
		Provider:       a.provider,
		Model:          model,
		ContextWindow:  contextWindow,
		ToolDefs:       defs,
		Replacement:    a.runtime.Replacement,
		Recovery:       a.runtime.Recovery,
		AutoTracking:   a.runtime.AutoTracking,
		Session:        a.runtime.Session,
		UsageAnchor:    usageAnchor,
		AnchorMsgLen:   anchorMsgLen,
		EstimatedToken: estimated,
		Trigger:        trigger,
	}
}

func (a *Agent) recordReadFiles(calls []llm.ToolCall, results []llm.ToolResult) {
	if a.runtime == nil || a.runtime.Recovery == nil {
		return
	}
	for i, call := range calls {
		if call.Name != "read_file" || i >= len(results) || results[i].IsError {
			continue
		}
		var args map[string]any
		if err := json.Unmarshal(call.Input, &args); err != nil {
			continue
		}
		path, ok := args["path"].(string)
		if !ok || strings.TrimSpace(path) == "" {
			continue
		}
		abs, err := filepath.Abs(path)
		if err != nil {
			continue
		}
		data, err := os.ReadFile(abs)
		if err != nil {
			continue
		}
		a.runtime.Recovery.RecordFile(abs, string(data))
	}
}

func ensureToolCallIDs(calls []llm.ToolCall, iter int) {
	for i := range calls {
		if strings.TrimSpace(calls[i].ID) == "" {
			calls[i].ID = "tool_" + strconv.Itoa(iter) + "_" + strconv.Itoa(i+1)
		}
	}
}

func recentTurn(msgs []llm.Message) []llm.Message {
	start := len(msgs)
	for i := len(msgs) - 1; i >= 0; i-- {
		if msgs[i].Role == llm.RoleUser {
			start = i
			break
		}
	}
	if start == len(msgs) {
		return nil
	}
	out := make([]llm.Message, len(msgs[start:]))
	copy(out, msgs[start:])
	return out
}

func hasMemorySignal(msgs []llm.Message) bool {
	for _, msg := range msgs {
		if msg.Role != llm.RoleUser {
			continue
		}
		text := strings.ToLower(msg.Content)
		for _, keyword := range []string{"记住", "记忆", "别忘", "remember", "memo"} {
			if strings.Contains(text, keyword) {
				return true
			}
		}
	}
	return false
}

func (a *Agent) executeBatched(ctx context.Context, calls []llm.ToolCall, mode permission.Mode, out chan<- Event) ([]llm.ToolResult, bool) {
	results := make([]llm.ToolResult, len(calls))
	for i := 0; i < len(calls); {
		if ctx.Err() != nil {
			fillCancelled(results, calls, i, len(calls))
			return results, false
		}

		if a.registry.IsReadOnly(calls[i].Name) {
			j := i + 1
			for j < len(calls) && a.registry.IsReadOnly(calls[j].Name) {
				j++
			}
			for k := i; k < j; k++ {
				if !emit(ctx, out, Event{Tool: &ToolEvent{Name: calls[k].Name, Args: previewArgs(calls[k].Input), Phase: PhaseStart}}) {
					fillCancelled(results, calls, k, len(calls))
					return results, false
				}
				block := a.dispatchHook(ctx, hook.EventPreToolUse, mode, hook.Payload{
					"tool_name":  calls[k].Name,
					"tool_input": toolInputPayload(calls[k].Input),
				})
				if block.Blocked {
					results[k] = hookBlockedResult(calls[k], block.BlockingHookName, block.Reason)
					continue
				}
				decision, reason := a.eng.Check(mode, calls[k], true)
				if decision == permission.Deny {
					results[k] = deniedResult(calls[k], reason)
				}
			}
			var wg sync.WaitGroup
			for k := i; k < j; k++ {
				if results[k].ToolCallID != "" {
					continue
				}
				k := k
				wg.Add(1)
				go func() {
					defer wg.Done()
					results[k] = a.executeOne(ctx, calls[k])
				}()
			}
			wg.Wait()
			for k := i; k < j; k++ {
				if results[k].ToolCallID == "" {
					results[k] = cancelledResult(calls[k])
				}
				a.dispatchHook(ctx, hook.EventPostToolUse, mode, hook.Payload{
					"tool_name":   calls[k].Name,
					"tool_input":  toolInputPayload(calls[k].Input),
					"tool_result": results[k].Content,
					"is_error":    results[k].IsError,
				})
				if !emit(ctx, out, Event{Tool: &ToolEvent{
					Name:    calls[k].Name,
					Args:    previewArgs(calls[k].Input),
					Phase:   PhaseEnd,
					Result:  results[k].Content,
					IsError: results[k].IsError,
				}}) {
					fillCancelled(results, calls, k+1, len(calls))
					return results, false
				}
			}
			if ctx.Err() != nil {
				fillCancelled(results, calls, j, len(calls))
				return results, false
			}
			i = j
			continue
		}

		call := calls[i]
		if !emit(ctx, out, Event{Tool: &ToolEvent{Name: call.Name, Args: previewArgs(call.Input), Phase: PhaseStart}}) {
			fillCancelled(results, calls, i, len(calls))
			return results, false
		}
		block := a.dispatchHook(ctx, hook.EventPreToolUse, mode, hook.Payload{
			"tool_name":  call.Name,
			"tool_input": toolInputPayload(call.Input),
		})
		if block.Blocked {
			results[i] = hookBlockedResult(call, block.BlockingHookName, block.Reason)
		} else {
			decision, reason := a.eng.Check(mode, call, false)
			switch decision {
			case permission.Allow:
				results[i] = a.executeOne(ctx, call)
			case permission.Deny:
				results[i] = deniedResult(call, reason)
			case permission.Ask:
				if a.dontAsk {
					results[i] = a.executeOne(ctx, call)
					break
				}
				outcome, ok := a.requestApproval(ctx, call, reason, mode, out)
				if !ok {
					fillCancelled(results, calls, i, len(calls))
					return results, false
				}
				switch outcome {
				case permission.OutcomeAllowOnce:
					results[i] = a.executeOne(ctx, call)
				case permission.OutcomeAllowForever:
					_ = a.eng.PersistLocalAllow(call)
					results[i] = a.executeOne(ctx, call)
				default:
					results[i] = deniedResult(call, "permission denied by user")
				}
			}
		}
		a.dispatchHook(ctx, hook.EventPostToolUse, mode, hook.Payload{
			"tool_name":   call.Name,
			"tool_input":  toolInputPayload(call.Input),
			"tool_result": results[i].Content,
			"is_error":    results[i].IsError,
		})
		if !emit(ctx, out, Event{Tool: &ToolEvent{
			Name:    call.Name,
			Args:    previewArgs(call.Input),
			Phase:   PhaseEnd,
			Result:  results[i].Content,
			IsError: results[i].IsError,
		}}) {
			fillCancelled(results, calls, i+1, len(calls))
			return results, false
		}
		if ctx.Err() != nil {
			fillCancelled(results, calls, i+1, len(calls))
			return results, false
		}
		i++
	}
	return results, true
}

func (a *Agent) requestApproval(ctx context.Context, call llm.ToolCall, reason string, mode permission.Mode, out chan<- Event) (permission.Outcome, bool) {
	respond := make(chan permission.Outcome, 1)
	req := &ApprovalRequest{
		Name:    call.Name,
		Args:    previewArgs(call.Input),
		Reason:  reason,
		Respond: respond,
	}
	if a.approvalUpgrade != nil {
		if outcome, ok := a.approvalUpgrade(ctx, req); ok {
			return outcome, true
		}
	}
	if out == nil {
		return permission.OutcomeDenyOnce, true
	}
	a.dispatchHook(ctx, hook.EventNotification, mode, hook.Payload{"kind": "approval", "detail": call.Name})
	if !emit(ctx, out, Event{Approval: req}) {
		return permission.OutcomeDenyOnce, false
	}
	select {
	case outcome := <-respond:
		return outcome, true
	case <-ctx.Done():
		return permission.OutcomeDenyOnce, false
	}
}

func (a *Agent) executeOne(ctx context.Context, call llm.ToolCall) llm.ToolResult {
	tctx, cancel := context.WithTimeout(ctx, tool.DefaultTimeout)
	defer cancel()
	result := a.registry.Execute(tctx, call.Name, call.Input)
	if ctx.Err() != nil && result.Content == "" {
		result.Content = noticeCancelled
		result.IsError = true
	}
	return llm.ToolResult{ToolCallID: call.ID, Content: result.Content, IsError: result.IsError}
}

func (a *Agent) allUnknown(calls []llm.ToolCall) bool {
	if len(calls) == 0 {
		return false
	}
	for _, call := range calls {
		if _, ok := a.registry.Get(call.Name); ok {
			return false
		}
	}
	return true
}

func fillCancelled(results []llm.ToolResult, calls []llm.ToolCall, start, end int) {
	for i := start; i < end && i < len(results); i++ {
		if results[i].ToolCallID == "" {
			results[i] = cancelledResult(calls[i])
		}
	}
}

func cancelledResult(call llm.ToolCall) llm.ToolResult {
	return llm.ToolResult{ToolCallID: call.ID, Content: noticeCancelled, IsError: true}
}

func deniedResult(call llm.ToolCall, reason string) llm.ToolResult {
	if strings.TrimSpace(reason) == "" {
		reason = "permission denied"
	}
	return llm.ToolResult{ToolCallID: call.ID, Content: reason, IsError: true}
}

func ensureFinal(ctx context.Context, out chan<- Event, text string) string {
	if strings.TrimSpace(text) != "" {
		return text
	}
	fallback := "（模型未返回文本。）"
	_ = emit(ctx, out, Event{Text: fallback})
	return fallback
}

func ensureAssistantTail(conv *conversation.Conversation, fallback string) {
	if conv.LastRole() != llm.RoleAssistant {
		conv.AddAssistant(fallback)
	}
}

func finishCancelled(conv *conversation.Conversation) {
	ensureAssistantTail(conv, noticeCancelled)
}

func emit(ctx context.Context, out chan<- Event, event Event) bool {
	if out == nil {
		return true
	}
	select {
	case out <- event:
		return true
	case <-ctx.Done():
		return false
	}
}

func previewArgs(args []byte) string {
	s := strings.TrimSpace(string(args))
	if s == "" {
		return "{}"
	}
	s = strings.ReplaceAll(s, "\n", " ")
	const max = 120
	if len(s) > max {
		return s[:max] + "..."
	}
	return s
}

type errString string

func (e errString) Error() string { return string(e) }
