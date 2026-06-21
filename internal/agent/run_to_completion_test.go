package agent

import (
	"context"
	"errors"
	"testing"

	"tilcode/internal/conversation"
	"tilcode/internal/llm"
	"tilcode/internal/permission"
	"tilcode/internal/subagent"
	"tilcode/internal/tool"
)

func TestRunToCompletionReturnsFinalText(t *testing.T) {
	provider := &fakeProvider{scripts: [][]llm.StreamEvent{{{Text: "ok"}, {Done: true}}}}
	reg := tool.NewRegistry()
	conv := conversation.New()
	final, err := newTestAgent(t, provider, reg).RunToCompletion(context.Background(), conv, "task", nil)
	if err != nil || final != "ok" {
		t.Fatalf("final=%q err=%v", final, err)
	}
}

func TestRunToCompletionMaxTurns(t *testing.T) {
	provider := &fakeProvider{repeatTool: true}
	reg := tool.NewRegistry()
	reg.Register(echoTool{})
	conv := conversation.New()
	_, err := New(provider, reg, "test", newEngineForRoot(t, tempDir(t)), WithMaxTurns(2)).RunToCompletion(context.Background(), conv, "task", nil)
	if !errors.Is(err, ErrMaxTurnsReached) {
		t.Fatalf("err=%v want max turns", err)
	}
}

func TestAgentToolBasicAndBackground(t *testing.T) {
	provider := &fakeProvider{scripts: [][]llm.StreamEvent{{{Text: "child done"}, {Done: true}}}}
	reg := tool.NewRegistry()
	parent := New(provider, reg, "test", newEngineForRoot(t, tempDir(t)))
	parent.currentConv = conversation.New()
	catalog := staticCatalog{def: &subagent.Definition{Name: "Explore", Description: "x", SystemPrompt: "child", PermissionMode: permission.ModeDefault}}
	mgr := &fakeTaskMgr{}
	agentTool := NewAgentTool(catalog, mgr, parent, true)
	if agentTool.Name() != "Agent" {
		t.Fatal("bad tool name")
	}
	result := agentTool.Execute(context.Background(), raw(map[string]any{"prompt": "go", "description": "d", "subagent_type": "Explore"}))
	if result.IsError || result.Content != "child done" {
		t.Fatalf("result=%+v", result)
	}
	result = agentTool.Execute(context.Background(), raw(map[string]any{"prompt": "go", "description": "d", "subagent_type": "Explore", "run_in_background": true}))
	if result.IsError || mgr.launched == "" {
		t.Fatalf("background result=%+v launched=%q", result, mgr.launched)
	}
}

type staticCatalog struct {
	def *subagent.Definition
}

func (c staticCatalog) Resolve(name string) (*subagent.Definition, bool) {
	cp := *c.def
	return &cp, true
}
func (c staticCatalog) ForkDefinition() *subagent.Definition {
	return (&subagent.Catalog{}).ForkDefinition()
}
func (c staticCatalog) List() []*subagent.Definition { return []*subagent.Definition{c.def} }

type fakeTaskMgr struct {
	launched string
}

func (m *fakeTaskMgr) Launch(ctx context.Context, ag *Agent, conv *conversation.Conversation, name, task string) string {
	m.launched = "task_test"
	return m.launched
}
func (m *fakeTaskMgr) AdoptRunning(ctx context.Context, ag *Agent, conv *conversation.Conversation, name string, ev <-chan Event, cancel context.CancelFunc, partial *PartialState) string {
	return "task_adopted"
}
func (m *fakeTaskMgr) UpgradeApproval(ctx context.Context, req *ApprovalRequest) (permission.Outcome, bool) {
	return permission.OutcomeDenyOnce, false
}
