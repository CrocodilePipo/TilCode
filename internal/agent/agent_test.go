package agent

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"tilcode/internal/compact"
	"tilcode/internal/conversation"
	"tilcode/internal/llm"
	"tilcode/internal/permission"
	"tilcode/internal/prompt"
	"tilcode/internal/tool"
)

func TestAgentRunsMultipleToolRoundsAndFinalAnswer(t *testing.T) {
	provider := &fakeProvider{scripts: [][]llm.StreamEvent{
		{
			{Text: "reading "},
			{ToolCalls: []llm.ToolCall{{ID: "call_1", Name: "echo_tool", Input: json.RawMessage(`{"value":"file data"}`)}}},
			{Usage: &llm.Usage{InputTokens: 10, OutputTokens: 2, CacheWrite: 3, CacheRead: 4}},
			{Done: true},
		},
		{
			{Text: "summary: file data"},
			{Usage: &llm.Usage{InputTokens: 20, OutputTokens: 5}},
			{Done: true},
		},
	}}
	reg := tool.NewRegistry()
	reg.Register(echoTool{})
	conv := conversation.New()
	conv.AddUser("read and summarize")

	events := collect(newTestAgent(t, provider, reg).Run(context.Background(), conv, permission.ModeDefault))
	if !hasIter(events, 1) || !hasIter(events, 2) {
		t.Fatalf("expected iter 1 and 2 events, got %+v", events)
	}
	if !hasToolPhase(events, PhaseStart) || !hasToolPhase(events, PhaseEnd) {
		t.Fatalf("expected tool start/end events, got %+v", events)
	}
	if !hasUsage(events, 10, 2) || !hasUsage(events, 20, 5) {
		t.Fatalf("expected usage events, got %+v", events)
	}
	if !hasUsageCache(events, 3, 4) {
		t.Fatalf("expected cache usage to pass through, got %+v", events)
	}
	if !strings.Contains(joinText(events), "summary: file data") {
		t.Fatalf("expected final text event, got %+v", events)
	}

	msgs := conv.Messages()
	if len(msgs) != 4 {
		t.Fatalf("expected user, assistant tool call, tool result, assistant final; got %d", len(msgs))
	}
	if msgs[1].Role != llm.RoleAssistant || len(msgs[1].ToolCalls) != 1 {
		t.Fatalf("missing assistant tool call message: %+v", msgs[1])
	}
	if msgs[2].Role != llm.RoleTool || len(msgs[2].ToolResults) != 1 {
		t.Fatalf("missing tool result message: %+v", msgs[2])
	}
	if msgs[3].Role != llm.RoleAssistant || !strings.Contains(msgs[3].Content, "summary") {
		t.Fatalf("missing final assistant message: %+v", msgs[3])
	}
}

func TestAgentOffloadsLargeToolResultWithGeneratedToolID(t *testing.T) {
	reg := tool.NewRegistry()
	large := strings.Repeat("x", compact.SingleResultLimit+1)
	reg.Register(instrumentedTool{name: "large_tool", readOnly: true, run: func(context.Context, json.RawMessage) tool.Result {
		return tool.Result{Content: large}
	}})
	provider := &fakeProvider{scripts: [][]llm.StreamEvent{
		{{ToolCalls: []llm.ToolCall{{Name: "large_tool", Input: json.RawMessage(`{}`)}}}, {Done: true}},
		{{Text: "done"}, {Done: true}},
	}}
	conv := conversation.New()
	conv.AddUser("run large tool")
	root := tempDir(t)
	session, err := compact.NewSessionContext(root)
	if err != nil {
		t.Fatal(err)
	}
	runtime := NewSessionRuntime(session, compact.DefaultAnthropicContextWindow)
	a := New(provider, reg, "test", newEngineForRoot(t, root), WithRuntime(runtime))

	_ = collect(a.Run(context.Background(), conv, permission.ModeBypass))
	if len(provider.requests) < 2 {
		t.Fatalf("provider requests = %d, want at least 2", len(provider.requests))
	}
	second := provider.requests[1]
	var toolContent string
	for _, msg := range second.Messages {
		for _, result := range msg.ToolResults {
			toolContent = result.Content
		}
	}
	if !strings.Contains(toolContent, "[content offloaded]") {
		t.Fatalf("second request did not contain offloaded preview: %q", toolContent)
	}
	if _, err := os.Stat(filepath.Join(session.SpillDir, "tool_1_1")); err != nil {
		t.Fatalf("generated-id spill file missing: %v", err)
	}
}

func TestAgentStopsAtMaxIterations(t *testing.T) {
	provider := &fakeProvider{repeatTool: true}
	reg := tool.NewRegistry()
	reg.Register(echoTool{})
	conv := conversation.New()
	conv.AddUser("keep using tools")

	events := collect(newTestAgent(t, provider, reg).Run(context.Background(), conv, permission.ModeDefault))
	if provider.calls != maxIterations {
		t.Fatalf("provider calls = %d, want %d", provider.calls, maxIterations)
	}
	if !hasNotice(events, noticeMaxIter) {
		t.Fatalf("expected max iteration notice, got %+v", events)
	}
	if conv.LastRole() != llm.RoleAssistant {
		t.Fatalf("expected assistant tail, got %q", conv.LastRole())
	}
}

func TestAgentStopsAfterConsecutiveUnknownTools(t *testing.T) {
	provider := &fakeProvider{repeatUnknown: true}
	reg := tool.NewRegistry()
	conv := conversation.New()
	conv.AddUser("call a missing tool")

	events := collect(newTestAgent(t, provider, reg).Run(context.Background(), conv, permission.ModeBypass))
	if provider.calls != maxUnknownRun {
		t.Fatalf("provider calls = %d, want %d", provider.calls, maxUnknownRun)
	}
	if !hasNotice(events, noticeUnknownTools) {
		t.Fatalf("expected unknown tools notice, got %+v", events)
	}
}

func TestAgentUnknownRunResetsWhenKnownToolAppears(t *testing.T) {
	provider := &fakeProvider{scripts: [][]llm.StreamEvent{
		{{ToolCalls: []llm.ToolCall{{ID: "bad_1", Name: "missing", Input: json.RawMessage(`{}`)}}}, {Done: true}},
		{{ToolCalls: []llm.ToolCall{{ID: "good_1", Name: "echo_tool", Input: json.RawMessage(`{"value":"ok"}`)}}}, {Done: true}},
		{{Text: "done"}, {Done: true}},
	}}
	reg := tool.NewRegistry()
	reg.Register(echoTool{})
	conv := conversation.New()
	conv.AddUser("mixed tools")

	events := collect(newTestAgent(t, provider, reg).Run(context.Background(), conv, permission.ModeBypass))
	if hasNotice(events, noticeUnknownTools) {
		t.Fatalf("unknown notice should not fire after known tool progress: %+v", events)
	}
	if provider.calls != 3 {
		t.Fatalf("provider calls = %d, want 3", provider.calls)
	}
}

func TestAgentExecutesReadOnlyBatchConcurrentlyBeforeSideEffect(t *testing.T) {
	var active int32
	var peak int32
	var readDone int32
	var writeStartedAfterReads int32

	reg := tool.NewRegistry()
	reg.Register(instrumentedTool{name: "ro", readOnly: true, run: func(ctx context.Context, args json.RawMessage) tool.Result {
		now := atomic.AddInt32(&active, 1)
		for {
			old := atomic.LoadInt32(&peak)
			if now <= old || atomic.CompareAndSwapInt32(&peak, old, now) {
				break
			}
		}
		time.Sleep(30 * time.Millisecond)
		atomic.AddInt32(&active, -1)
		atomic.AddInt32(&readDone, 1)
		return tool.Result{Content: string(args)}
	}})
	reg.Register(instrumentedTool{name: "rw", readOnly: false, run: func(ctx context.Context, args json.RawMessage) tool.Result {
		if atomic.LoadInt32(&readDone) == 2 {
			atomic.StoreInt32(&writeStartedAfterReads, 1)
		}
		return tool.Result{Content: "write"}
	}})
	provider := &fakeProvider{scripts: [][]llm.StreamEvent{
		{
			{ToolCalls: []llm.ToolCall{
				{ID: "ro_1", Name: "ro", Input: json.RawMessage(`"one"`)},
				{ID: "ro_2", Name: "ro", Input: json.RawMessage(`"two"`)},
				{ID: "rw_1", Name: "rw", Input: json.RawMessage(`"three"`)},
			}},
			{Done: true},
		},
		{{Text: "done"}, {Done: true}},
	}}
	conv := conversation.New()
	conv.AddUser("batch tools")

	_ = collect(newTestAgent(t, provider, reg).Run(context.Background(), conv, permission.ModeBypass))
	if atomic.LoadInt32(&peak) < 2 {
		t.Fatalf("expected read-only tools to overlap, peak=%d", peak)
	}
	if atomic.LoadInt32(&writeStartedAfterReads) != 1 {
		t.Fatal("side-effect tool started before read-only batch finished")
	}
	results := conv.Messages()[2].ToolResults
	gotIDs := []string{results[0].ToolCallID, results[1].ToolCallID, results[2].ToolCallID}
	wantIDs := []string{"ro_1", "ro_2", "rw_1"}
	for i := range wantIDs {
		if gotIDs[i] != wantIDs[i] {
			t.Fatalf("tool result order = %v, want %v", gotIDs, wantIDs)
		}
	}
}

func TestAgentCancelKeepsHistoryLegal(t *testing.T) {
	started := make(chan struct{})
	reg := tool.NewRegistry()
	reg.Register(instrumentedTool{name: "slow", readOnly: false, run: func(ctx context.Context, args json.RawMessage) tool.Result {
		close(started)
		<-ctx.Done()
		return tool.Result{Content: noticeCancelled, IsError: true}
	}})
	provider := &fakeProvider{scripts: [][]llm.StreamEvent{
		{{ToolCalls: []llm.ToolCall{{ID: "slow_1", Name: "slow", Input: json.RawMessage(`{}`)}}}, {Done: true}},
	}}
	conv := conversation.New()
	conv.AddUser("cancel")
	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan []Event, 1)
	go func() {
		done <- collect(newTestAgent(t, provider, reg).Run(ctx, conv, permission.ModeBypass))
	}()
	<-started
	cancel()
	<-done

	msgs := conv.Messages()
	if len(msgs) < 4 {
		t.Fatalf("expected legal tail messages after cancel, got %+v", msgs)
	}
	if msgs[len(msgs)-2].Role != llm.RoleTool || len(msgs[len(msgs)-2].ToolResults) != 1 {
		t.Fatalf("expected tool result before cancel assistant tail, got %+v", msgs)
	}
	if conv.LastRole() != llm.RoleAssistant {
		t.Fatalf("expected assistant tail after cancel, got %q", conv.LastRole())
	}
}

func TestAgentPlanModeUsesReadOnlyToolsAndReminder(t *testing.T) {
	provider := &fakeProvider{scripts: [][]llm.StreamEvent{
		{
			{ToolCalls: []llm.ToolCall{{ID: "read_1", Name: "read_file", Input: json.RawMessage(`{}`)}}},
			{Done: true},
		},
		{{Text: "plan"}, {Done: true}},
	}}
	reg := tool.NewDefaultRegistry()
	conv := conversation.New()
	conv.AddUser("plan")

	_ = collect(newTestAgentWithVersion(t, provider, reg, "test-version").Run(context.Background(), conv, permission.ModePlan))
	if len(provider.requests) != 2 {
		t.Fatalf("provider requests = %d, want 2", len(provider.requests))
	}
	first := provider.requests[0]
	second := provider.requests[1]
	if first.System.Stable == "" || first.System.Environment == "" {
		t.Fatalf("expected stable and environment system blocks, got %+v", first.System)
	}
	if strings.Contains(first.System.Stable, "PLAN MODE") {
		t.Fatalf("plan reminder leaked into stable system prompt: %q", first.System.Stable)
	}
	if first.System.Stable != prompt.BuildSystemPrompt("", "", "") {
		t.Fatal("stable prompt should be deterministic and shared across modes")
	}
	if !strings.Contains(first.System.Environment, "test-version") || !strings.Contains(first.System.Environment, "fake-model") {
		t.Fatalf("environment did not include version/model: %q", first.System.Environment)
	}
	if !strings.Contains(first.Reminder, "<system-reminder>") || !strings.Contains(first.Reminder, "Do not write files") {
		t.Fatalf("expected full plan reminder, got %q", first.Reminder)
	}
	if !strings.Contains(second.Reminder, "PLAN MODE") || strings.Contains(second.Reminder, "Do not write files") {
		t.Fatalf("expected concise plan reminder on iter 2, got %q", second.Reminder)
	}
	for _, def := range first.Tools {
		if def.Name != "read_file" && def.Name != "glob" && def.Name != "grep" {
			t.Fatalf("plan mode received non-read-only tool: %s", def.Name)
		}
	}
	if len(first.Tools) != 3 {
		t.Fatalf("plan mode tool count = %d, want 3", len(first.Tools))
	}
	for _, msg := range conv.Messages() {
		if strings.Contains(msg.Content, "<system-reminder>") {
			t.Fatalf("reminder leaked into conversation history: %+v", msg)
		}
	}
}

func TestAgentNormalModeUsesFullToolSetWithoutReminder(t *testing.T) {
	provider := &fakeProvider{scripts: [][]llm.StreamEvent{{{Text: "done"}, {Done: true}}}}
	reg := tool.NewDefaultRegistry()
	conv := conversation.New()
	conv.AddUser("do it")

	_ = collect(newTestAgent(t, provider, reg).Run(context.Background(), conv, permission.ModeDefault))
	if len(provider.requests) != 1 {
		t.Fatalf("provider requests = %d, want 1", len(provider.requests))
	}
	req := provider.requests[0]
	if req.Reminder != "" {
		t.Fatalf("normal mode reminder = %q, want empty", req.Reminder)
	}
	if len(req.Tools) <= 3 {
		t.Fatalf("normal mode should receive full tool set, got %d tools", len(req.Tools))
	}
}

func TestAgentApprovalAllowAndDeny(t *testing.T) {
	root := tempDir(t)
	target := filepath.Join(root, "allowed.txt")
	provider := &fakeProvider{scripts: [][]llm.StreamEvent{
		{{ToolCalls: []llm.ToolCall{{ID: "write_1", Name: "write_file", Input: raw(map[string]any{"path": target, "content": "ok"})}}}, {Done: true}},
		{{Text: "done"}, {Done: true}},
	}}
	reg := tool.NewDefaultRegistry()
	conv := conversation.New()
	conv.AddUser("write")
	eng := newEngineForRoot(t, root)

	events := collectWithApprovals(New(provider, reg, "test", eng).Run(context.Background(), conv, permission.ModeDefault), permission.OutcomeAllowOnce)
	if !hasApproval(events) {
		t.Fatalf("expected approval event, got %+v", events)
	}
	data, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "ok" {
		t.Fatalf("written content = %q", data)
	}

	target = filepath.Join(root, "denied.txt")
	provider = &fakeProvider{scripts: [][]llm.StreamEvent{
		{{ToolCalls: []llm.ToolCall{{ID: "write_2", Name: "write_file", Input: raw(map[string]any{"path": target, "content": "no"})}}}, {Done: true}},
		{{Text: "recovered"}, {Done: true}},
	}}
	conv = conversation.New()
	conv.AddUser("write")
	events = collectWithApprovals(New(provider, reg, "test", eng).Run(context.Background(), conv, permission.ModeDefault), permission.OutcomeDenyOnce)
	if !hasApproval(events) {
		t.Fatalf("expected approval event, got %+v", events)
	}
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Fatalf("denied write should not create file, stat err=%v", err)
	}
	results := conv.Messages()[2].ToolResults
	if len(results) != 1 || !results[0].IsError || results[0].ToolCallID != "write_2" {
		t.Fatalf("expected denied tool result, got %+v", results)
	}
}

func TestAgentApprovalForeverPersistsLocalRule(t *testing.T) {
	root := tempDir(t)
	target := filepath.Join(root, "forever.txt")
	provider := &fakeProvider{scripts: [][]llm.StreamEvent{
		{{ToolCalls: []llm.ToolCall{{ID: "write_1", Name: "write_file", Input: raw(map[string]any{"path": target, "content": "ok"})}}}, {Done: true}},
		{{Text: "done"}, {Done: true}},
	}}
	reg := tool.NewDefaultRegistry()
	conv := conversation.New()
	conv.AddUser("write")
	eng := newEngineForRoot(t, root)

	_ = collectWithApprovals(New(provider, reg, "test", eng).Run(context.Background(), conv, permission.ModeDefault), permission.OutcomeAllowForever)
	data, err := os.ReadFile(filepath.Join(root, ".tilcode", "settings.local.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "Write(forever.txt)") {
		t.Fatalf("local settings missing persisted rule: %s", data)
	}
}

func TestAgentDenyResultContinuesLoopAndPreservesOrder(t *testing.T) {
	root := tempDir(t)
	outside := filepath.Join(tempDir(t), "outside.txt")
	provider := &fakeProvider{scripts: [][]llm.StreamEvent{
		{
			{ToolCalls: []llm.ToolCall{
				{ID: "bad_read", Name: "read_file", Input: raw(map[string]any{"path": outside})},
				{ID: "good_read", Name: "echo_tool", Input: raw(map[string]any{"value": "ok"})},
			}},
			{Done: true},
		},
		{{Text: "continued"}, {Done: true}},
	}}
	reg := tool.NewRegistry()
	reg.Register(echoTool{})
	conv := conversation.New()
	conv.AddUser("mixed")

	events := collect(New(provider, reg, "test", newEngineForRoot(t, root)).Run(context.Background(), conv, permission.ModeDefault))
	if !strings.Contains(joinText(events), "continued") {
		t.Fatalf("loop did not continue after deny: %+v", events)
	}
	results := conv.Messages()[2].ToolResults
	if len(results) != 2 {
		t.Fatalf("tool results = %+v", results)
	}
	if results[0].ToolCallID != "bad_read" || !results[0].IsError {
		t.Fatalf("first result should be denied bad_read: %+v", results)
	}
	if results[1].ToolCallID != "good_read" || results[1].IsError || results[1].Content != "ok" {
		t.Fatalf("second result should be allowed good_read: %+v", results)
	}
}

type fakeProvider struct {
	scripts       [][]llm.StreamEvent
	calls         int
	repeatTool    bool
	repeatUnknown bool
	lastTools     []llm.ToolDefinition
	lastRequest   llm.Request
	requests      []llm.Request
}

func (f *fakeProvider) Name() string  { return "fake" }
func (f *fakeProvider) Model() string { return "fake-model" }

func (f *fakeProvider) Stream(ctx context.Context, req llm.Request) <-chan llm.StreamEvent {
	f.lastTools = append([]llm.ToolDefinition(nil), req.Tools...)
	f.lastRequest = req
	f.requests = append(f.requests, req)
	ch := make(chan llm.StreamEvent)
	go func() {
		defer close(ch)
		f.calls++
		var script []llm.StreamEvent
		switch {
		case f.repeatTool:
			script = []llm.StreamEvent{{ToolCalls: []llm.ToolCall{{ID: "call", Name: "echo_tool", Input: json.RawMessage(`{"value":"x"}`)}}}, {Done: true}}
		case f.repeatUnknown:
			script = []llm.StreamEvent{{ToolCalls: []llm.ToolCall{{ID: "bad", Name: "missing_tool", Input: json.RawMessage(`{}`)}}}, {Done: true}}
		case f.calls-1 < len(f.scripts):
			script = f.scripts[f.calls-1]
		default:
			script = []llm.StreamEvent{{Done: true}}
		}
		for _, event := range script {
			select {
			case <-ctx.Done():
				return
			case ch <- event:
			}
		}
	}()
	return ch
}

type echoTool struct{}

func (echoTool) Name() string               { return "echo_tool" }
func (echoTool) Description() string        { return "echoes input" }
func (echoTool) Parameters() map[string]any { return map[string]any{"type": "object"} }
func (echoTool) ReadOnly() bool             { return true }

func (echoTool) Execute(ctx context.Context, args json.RawMessage) tool.Result {
	var payload struct {
		Value string `json:"value"`
	}
	_ = json.Unmarshal(args, &payload)
	return tool.Result{Content: payload.Value}
}

type instrumentedTool struct {
	name     string
	readOnly bool
	run      func(context.Context, json.RawMessage) tool.Result
}

func (t instrumentedTool) Name() string               { return t.name }
func (t instrumentedTool) Description() string        { return t.name }
func (t instrumentedTool) Parameters() map[string]any { return map[string]any{"type": "object"} }
func (t instrumentedTool) ReadOnly() bool             { return t.readOnly }
func (t instrumentedTool) Execute(ctx context.Context, args json.RawMessage) tool.Result {
	return t.run(ctx, args)
}

func collect(ch <-chan Event) []Event {
	var events []Event
	for event := range ch {
		events = append(events, event)
	}
	return events
}

func hasIter(events []Event, iter int) bool {
	for _, event := range events {
		if event.Iter == iter {
			return true
		}
	}
	return false
}

func hasToolPhase(events []Event, phase Phase) bool {
	for _, event := range events {
		if event.Tool != nil && event.Tool.Phase == phase {
			return true
		}
	}
	return false
}

func hasUsage(events []Event, input, output int64) bool {
	for _, event := range events {
		if event.Usage != nil && event.Usage.Input == input && event.Usage.Output == output {
			return true
		}
	}
	return false
}

func hasUsageCache(events []Event, cacheWrite, cacheRead int64) bool {
	for _, event := range events {
		if event.Usage != nil && event.Usage.CacheWrite == cacheWrite && event.Usage.CacheRead == cacheRead {
			return true
		}
	}
	return false
}

func hasNotice(events []Event, notice string) bool {
	for _, event := range events {
		if event.Notice == notice {
			return true
		}
	}
	return false
}

func joinText(events []Event) string {
	var b strings.Builder
	for _, event := range events {
		b.WriteString(event.Text)
	}
	return b.String()
}

func newTestAgent(t *testing.T, provider llm.Provider, reg *tool.Registry) *Agent {
	t.Helper()
	return newTestAgentWithVersion(t, provider, reg, "test")
}

func newTestAgentWithVersion(t *testing.T, provider llm.Provider, reg *tool.Registry, version string) *Agent {
	t.Helper()
	return New(provider, reg, version, newEngineForRoot(t, tempDir(t)))
}

func newEngineForRoot(t *testing.T, root string) *permission.Engine {
	t.Helper()
	eng, err := permission.NewEngine(root)
	if err != nil {
		t.Fatal(err)
	}
	return eng
}

func tempDir(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp(".", "agent-test-")
	if err != nil {
		t.Fatal(err)
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(abs) })
	return abs
}

func raw(v map[string]any) json.RawMessage {
	data, _ := json.Marshal(v)
	return data
}

func collectWithApprovals(ch <-chan Event, outcome permission.Outcome) []Event {
	var events []Event
	for event := range ch {
		events = append(events, event)
		if event.Approval != nil {
			event.Approval.Respond <- outcome
		}
	}
	return events
}

func hasApproval(events []Event) bool {
	for _, event := range events {
		if event.Approval != nil {
			return true
		}
	}
	return false
}
