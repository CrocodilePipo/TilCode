package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"tilcode/internal/compact"
	"tilcode/internal/conversation"
	"tilcode/internal/llm"
	"tilcode/internal/permission"
	"tilcode/internal/subagent"
	"tilcode/internal/tool"
	"tilcode/internal/worktree"
)

const autoBackgroundDuration = 5 * time.Second

type AgentCatalog interface {
	Resolve(name string) (*subagent.Definition, bool)
	ForkDefinition() *subagent.Definition
	List() []*subagent.Definition
}

type TaskManager interface {
	Launch(ctx context.Context, ag *Agent, conv *conversation.Conversation, name, task string) string
	AdoptRunning(ctx context.Context, ag *Agent, conv *conversation.Conversation, name string, ev <-chan Event, cancel context.CancelFunc, partial *PartialState) string
	UpgradeApproval(ctx context.Context, req *ApprovalRequest) (permission.Outcome, bool)
}

type PartialState struct {
	Result       string
	ToolCount    int
	LastActivity string
}

type AgentTool struct {
	catalog   AgentCatalog
	taskMgr   TaskManager
	parent    *Agent
	bgEnabled bool
	wtMgr     *worktree.Manager
	teamHook  TeamHook
}

func NewAgentTool(catalog AgentCatalog, mgr TaskManager, parent *Agent, bgEnabled bool, wtMgr ...*worktree.Manager) *AgentTool {
	t := &AgentTool{catalog: catalog, taskMgr: mgr, parent: parent, bgEnabled: bgEnabled}
	if len(wtMgr) > 0 {
		t.wtMgr = wtMgr[0]
	}
	return t
}

func (t *AgentTool) SetTeamHook(hook TeamHook) {
	t.teamHook = hook
}

func (t *AgentTool) SetParent(parent *Agent) {
	t.parent = parent
}

func (t *AgentTool) Name() string { return "Agent" }
func (t *AgentTool) Description() string {
	names := t.agentNames()
	if len(names) == 0 {
		return "Run a subagent for an isolated task"
	}
	return "Run a subagent for an isolated task. subagent_type may be: " + strings.Join(names, ", ")
}
func (t *AgentTool) Parameters() map[string]any {
	props := map[string]any{
		"prompt":            map[string]any{"type": "string", "description": "task prompt for the subagent"},
		"description":       map[string]any{"type": "string", "description": "short task description"},
		"subagent_type":     map[string]any{"type": "string", "description": "optional subagent role name"},
		"model":             map[string]any{"type": "string", "description": "optional model override"},
		"run_in_background": map[string]any{"type": "boolean", "description": "launch in background"},
		"name":              map[string]any{"type": "string", "description": "optional task name"},
		"team_name":         map[string]any{"type": "string", "description": "optional team name; when set, spawn a teammate"},
	}
	return map[string]any{"type": "object", "properties": props, "required": []string{"prompt", "description"}}
}
func (t *AgentTool) ReadOnly() bool { return false }

func (t *AgentTool) Execute(ctx context.Context, args json.RawMessage) tool.Result {
	var in struct {
		Prompt          string `json:"prompt"`
		Description     string `json:"description"`
		SubagentType    string `json:"subagent_type"`
		Model           string `json:"model"`
		RunInBackground bool   `json:"run_in_background"`
		Name            string `json:"name"`
		TeamName        string `json:"team_name"`
	}
	if err := json.Unmarshal(args, &in); err != nil {
		return tool.Result{Content: err.Error(), IsError: true}
	}
	if strings.TrimSpace(in.Prompt) == "" {
		return tool.Result{Content: "prompt is required", IsError: true}
	}
	if strings.TrimSpace(in.Description) == "" {
		return tool.Result{Content: "description is required", IsError: true}
	}
	if isSubAgentContext(ctx) {
		return tool.Result{Content: "subagent cannot spawn Agent", IsError: true}
	}
	if t.parent == nil || t.parent.provider == nil || t.parent.registry == nil {
		return tool.Result{Content: "Agent tool is not initialized", IsError: true}
	}
	def, err := t.resolveDefinition(in.SubagentType)
	if err != nil {
		return tool.Result{Content: err.Error(), IsError: true}
	}
	parentMsgs := t.parentMessages()
	if def.IsFork() && IsForkContext(parentMsgs) {
		return tool.Result{Content: "Fork subagent cannot spawn Agent", IsError: true}
	}
	background := def.Background || in.RunInBackground || def.IsFork()
	if def.Isolation == "worktree" {
		background = false
	}
	if background && !t.bgEnabled {
		return tool.Result{Content: "background mode is disabled by config", IsError: true}
	}
	allowed := tool.ApplyAgentToolFilter(tool.FilterParams{
		All:        t.parent.registry.Names(),
		Source:     int(def.Source),
		Background: background,
		Allowed:    def.Tools,
		Disallowed: def.DisallowedTools,
		Teammate:   strings.TrimSpace(in.TeamName) != "",
	})
	subRuntime := NewSessionRuntime(nil, compact.DefaultAnthropicContextWindow)
	systemPrompt := def.SystemPrompt
	if strings.TrimSpace(in.TeamName) != "" {
		systemPrompt += `

IMPORTANT: You are running as an agent in a team. Text-only replies are not visible to teammates; use SendMessage to report progress, blockers, and final results.`
	}
	subAgent := New(t.parent.provider, t.parent.registry, t.parent.version, t.parent.eng,
		WithRuntime(subRuntime),
		WithFilteredRegistry(allowed),
		WithSystemPrompt(systemPrompt),
		WithMaxTurns(def.MaxTurns),
		WithPermissionMode(def.PermissionMode),
		WithDontAsk(def.DontAsk),
		WithHookEngine(t.parent.hookEngine),
	)
	if t.taskMgr != nil {
		subAgent.approvalUpgrade = t.taskMgr.UpgradeApproval
	}
	subConv := conversation.New()
	taskText := in.Prompt
	if def.IsFork() {
		subConv = conversation.NewFromMessages(BuildForkedMessages(parentMsgs, in.Prompt), nil, nil)
		taskText = ""
	}
	if strings.TrimSpace(in.TeamName) != "" {
		if t.teamHook == nil {
			return tool.Result{Content: "team manager is not configured", IsError: true}
		}
		result, err := t.teamHook.SpawnTeammate(ctx, TeamSpawnRequest{
			TeamName:         in.TeamName,
			MemberName:       in.Name,
			Description:      in.Description,
			Prompt:           taskText,
			SubagentType:     in.SubagentType,
			Model:            in.Model,
			PlanModeRequired: false,
			AgentType:        def.Name,
			SubAgent:         subAgent,
			Conv:             subConv,
		})
		if err != nil {
			return tool.Result{Content: err.Error(), IsError: true}
		}
		return tool.Result{Content: result}
	}
	childCtx := withSubAgentContext(ctx)
	if def.Isolation == "worktree" {
		final, err := t.executeWithWorktree(childCtx, def, subAgent, subConv, taskText)
		if err != nil {
			return tool.Result{Content: err.Error(), IsError: true}
		}
		return tool.Result{Content: final}
	}
	if background {
		if t.taskMgr == nil {
			return tool.Result{Content: "task manager is not configured", IsError: true}
		}
		id := t.taskMgr.Launch(context.Background(), subAgent, subConv, in.Name, taskText)
		return tool.Result{Content: fmt.Sprintf(`{"task_id":"%s","status":"async_launched"}`, id)}
	}
	runCtx, cancel := context.WithTimeout(childCtx, autoBackgroundDuration)
	defer cancel()
	final, err := subAgent.RunToCompletion(runCtx, subConv, taskText, nil)
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(runCtx.Err(), context.DeadlineExceeded) {
		if t.taskMgr == nil {
			return tool.Result{Content: "task manager is not configured", IsError: true}
		}
		id := t.taskMgr.Launch(context.Background(), subAgent, subConv, in.Name, "")
		return tool.Result{Content: fmt.Sprintf(`{"task_id":"%s","status":"timed_out_to_background"}`, id)}
	}
	if err != nil {
		return tool.Result{Content: "subagent error: " + err.Error(), IsError: true}
	}
	return tool.Result{Content: final}
}

func (t *AgentTool) executeWithWorktree(ctx context.Context, def *subagent.Definition, subAgent *Agent, subConv *conversation.Conversation, taskText string) (string, error) {
	if t.wtMgr == nil {
		return "", fmt.Errorf("subagent %s requires worktree isolation, but worktree manager is not configured", def.Name)
	}
	name := worktree.RandomAgentName()
	wt, err := t.wtMgr.Create(ctx, name, "HEAD", false)
	if err != nil {
		return "", fmt.Errorf("创建 worktree 失败: %w", err)
	}
	parentCwd, ok := tool.CwdFromCtx(ctx)
	if !ok {
		parentCwd, _ = os.Getwd()
	}
	worktreeCtx := tool.WithCwd(ctx, wt.Path)
	text := buildWorktreeNotice(parentCwd, wt.Path) + "\n\n" + taskText
	final, runErr := subAgent.RunToCompletion(worktreeCtx, subConv, text, nil)
	cleanup, cleanupErr := t.wtMgr.AutoCleanup(context.Background(), name)
	if cleanupErr != nil {
		final += "\n[Worktree 清理失败: " + cleanupErr.Error() + "]"
	}
	if cleanup != nil && cleanup.Kept {
		final += fmt.Sprintf("\n[Worktree 保留在 %s, 分支 %s]", cleanup.Path, cleanup.Branch)
	}
	if runErr != nil {
		return final, fmt.Errorf("subagent error: %w", runErr)
	}
	return final, nil
}

func buildWorktreeNotice(parentCwd, wtPath string) string {
	return fmt.Sprintf(`<worktree-context>
你当前在一个独立的 Git Worktree 副本中工作,与父 Agent 隔离。
- 父目录: %s
- 你的工作目录: %s
- 父 Agent 提到的绝对路径基于父目录,你需要翻译成本地路径(替换前缀)再读写。
- 编辑文件前,必须先在本地 Worktree 重新 read_file 一次,避免使用过时内容。
</worktree-context>`, parentCwd, wtPath)
}

func (t *AgentTool) resolveDefinition(name string) (*subagent.Definition, error) {
	if strings.TrimSpace(name) == "" {
		if t.catalog == nil {
			return nil, fmt.Errorf("subagent catalog is not configured")
		}
		return t.catalog.ForkDefinition(), nil
	}
	def, ok := t.catalog.Resolve(name)
	if !ok {
		return nil, fmt.Errorf("unknown subagent_type: %s", name)
	}
	return def, nil
}

func (t *AgentTool) parentMessages() []llm.Message {
	if t.parent == nil || t.parent.currentConv == nil {
		return nil
	}
	return t.parent.currentConv.Messages()
}

func (t *AgentTool) agentNames() []string {
	if t.catalog == nil {
		return nil
	}
	defs := t.catalog.List()
	names := make([]string, 0, len(defs))
	for _, def := range defs {
		names = append(names, def.Name)
	}
	return names
}

type subAgentContextKey struct{}

func withSubAgentContext(ctx context.Context) context.Context {
	return context.WithValue(ctx, subAgentContextKey{}, true)
}

func isSubAgentContext(ctx context.Context) bool {
	v, _ := ctx.Value(subAgentContextKey{}).(bool)
	return v
}
