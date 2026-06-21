package compact

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"tilcode/internal/conversation"
	"tilcode/internal/llm"
)

func TestNewSessionContextCreatesSpillDir(t *testing.T) {
	session, err := NewSessionContext(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if session.SessionID == "" {
		t.Fatal("empty session id")
	}
	if !regexp.MustCompile(`^\d{8}-\d{6}-[0-9a-f]{4}$`).MatchString(session.SessionID) {
		t.Fatalf("bad session id format: %s", session.SessionID)
	}
	if session.SessionDir == "" || filepath.Base(session.SessionDir) != session.SessionID {
		t.Fatalf("bad session dir: %+v", session)
	}
	if info, err := os.Stat(session.SpillDir); err != nil || !info.IsDir() {
		t.Fatalf("spill dir missing: %v", err)
	}
}

func TestOffloadAndSnipSingleResultIsStable(t *testing.T) {
	session, err := NewSessionContext(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	state := NewContentReplacementState()
	content := strings.Repeat("a", SingleResultLimit+1)
	msgs := []llm.Message{{
		Role: llm.RoleTool,
		ToolResults: []llm.ToolResult{{
			ToolCallID: "tool_1",
			Content:    content,
		}},
	}}

	first, err := OffloadAndSnip(msgs, state, session)
	if err != nil {
		t.Fatal(err)
	}
	got := first[0].ToolResults[0].Content
	for _, want := range []string{"original size:", "[saved to]", "[head preview]", "文件读取工具", "不要凭头部预览猜测"} {
		if !strings.Contains(got, want) {
			t.Fatalf("preview missing %q:\n%s", want, got)
		}
	}
	if stat, err := os.Stat(filepath.Join(session.SpillDir, "tool_1")); err != nil || stat.Size() != int64(len(content)) {
		t.Fatalf("offloaded file stat = %v %v", stat, err)
	}

	second, err := OffloadAndSnip(msgs, state, session)
	if err != nil {
		t.Fatal(err)
	}
	if second[0].ToolResults[0].Content != got {
		t.Fatal("replacement changed across rounds")
	}
}

func TestOffloadAndSnipAggregate(t *testing.T) {
	session, err := NewSessionContext(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	state := NewContentReplacementState()
	results := []llm.ToolResult{
		{ToolCallID: "a", Content: strings.Repeat("a", 80000)},
		{ToolCallID: "b", Content: strings.Repeat("b", 80000)},
		{ToolCallID: "c", Content: strings.Repeat("c", 80000)},
	}
	out, err := OffloadAndSnip([]llm.Message{{Role: llm.RoleTool, ToolResults: results}}, state, session)
	if err != nil {
		t.Fatal(err)
	}
	sum := 0
	offloaded := 0
	for _, result := range out[0].ToolResults {
		sum += len(result.Content)
		if strings.Contains(result.Content, "[content offloaded]") {
			offloaded++
		}
	}
	if sum > MessageAggregateLimit {
		t.Fatalf("aggregate = %d, want <= %d", sum, MessageAggregateLimit)
	}
	if offloaded == 0 {
		t.Fatal("expected at least one aggregate offload")
	}
}

func TestRecoveryAttachmentRendersRecentFilesAndTools(t *testing.T) {
	recovery := NewRecoveryState()
	for i := 0; i < 7; i++ {
		recovery.RecordFile(filepath.Join(t.TempDir(), "f"+intString(i)), strings.Repeat("x", 10))
		time.Sleep(time.Millisecond)
	}
	text := BuildRecoveryAttachment(recovery.Snapshot(), []llm.ToolDefinition{{
		Name:        "read_file",
		Description: "read",
		InputSchema: map[string]any{"type": "object"},
	}})
	for _, want := range []string{"最近读过的文件", "当前可用工具", "边界提示", "read_file", "不要依据摘要内容猜测原文"} {
		if !strings.Contains(text, want) {
			t.Fatalf("recovery missing %q:\n%s", want, text)
		}
	}
	if strings.Count(text, "### ") != RecoveryFileLimit {
		t.Fatalf("file block count = %d", strings.Count(text, "### "))
	}
}

func TestExtractSummary(t *testing.T) {
	got := ExtractSummary("<analysis>drop</analysis><summary>keep</summary>")
	if got != "keep" {
		t.Fatalf("summary = %q", got)
	}
}

func TestManageContextManualCompactsConversation(t *testing.T) {
	conv := conversation.New()
	conv.AddUser("hello")
	provider := &summaryProvider{text: "<summary>## 1 主要请求和意图\nhello\n## 2 关键技术概念\n## 3 文件和代码段\n## 4 错误和修复\n## 5 问题解决过程\n## 6 所有用户消息原文\nhello\n## 7 待办任务\n## 8 当前工作（最详细）\n## 9 可能的下一步</summary>"}
	session, err := NewSessionContext(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	out, err := ManageContext(context.Background(), ManageInput{
		Conv:           conv,
		Provider:       provider,
		ContextWindow:  DefaultAnthropicContextWindow,
		Session:        session,
		Replacement:    NewContentReplacementState(),
		Recovery:       NewRecoveryState(),
		AutoTracking:   NewAutoCompactTrackingState(),
		EstimatedToken: 100,
		Trigger:        TriggerManual,
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.AfterTokens <= 0 {
		t.Fatalf("after tokens = %d", out.AfterTokens)
	}
	msgs := conv.Messages()
	if len(msgs) == 0 || !strings.Contains(msgs[0].Content, "恢复信息") {
		t.Fatalf("conversation not compacted: %+v", msgs)
	}
	if len(provider.requests) != 1 || len(provider.requests[0].Tools) != 0 {
		t.Fatalf("summary request tools = %#v", provider.requests)
	}
}

type summaryProvider struct {
	text     string
	requests []llm.Request
}

func (p *summaryProvider) Name() string  { return "summary" }
func (p *summaryProvider) Model() string { return "summary-model" }

func (p *summaryProvider) Stream(_ context.Context, req llm.Request) <-chan llm.StreamEvent {
	p.requests = append(p.requests, req)
	ch := make(chan llm.StreamEvent, 2)
	ch <- llm.StreamEvent{Text: p.text}
	ch <- llm.StreamEvent{Done: true}
	close(ch)
	return ch
}
