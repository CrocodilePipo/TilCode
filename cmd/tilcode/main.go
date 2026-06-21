package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"tilcode/internal/agent"
	"tilcode/internal/compact"
	"tilcode/internal/config"
	"tilcode/internal/coordinator"
	"tilcode/internal/hook"
	"tilcode/internal/instructions"
	"tilcode/internal/mcp"
	"tilcode/internal/memory"
	"tilcode/internal/permission"
	"tilcode/internal/session"
	"tilcode/internal/skills"
	"tilcode/internal/subagent"
	"tilcode/internal/task"
	"tilcode/internal/team"
	teamregistry "tilcode/internal/team/registry"
	teamtools "tilcode/internal/team/tools"
	"tilcode/internal/tool"
	"tilcode/internal/tui"
	"tilcode/internal/worktree"
)

const version = "0.1.0"

func main() {
	memberArgs := parseTeamMemberArgs()
	if memberArgs.Enabled && memberArgs.Worktree != "" {
		if err := os.Chdir(memberArgs.Worktree); err != nil {
			fmt.Fprintf(os.Stderr, "team-member chdir failed: %v\n", err)
			os.Exit(1)
		}
	}
	cfg, err := config.Load(".tilcode/config.yaml")
	if err != nil {
		fmt.Fprintf(os.Stderr, "配置错误: %v\n", err)
		os.Exit(1)
	}

	root, _ := os.Getwd()
	instructionText, _ := instructions.NewLoader(root).Load()
	home, _ := os.UserHomeDir()
	memMgr := memory.NewManager(
		filepath.Join(root, ".tilcode", "memory"),
		filepath.Join(home, ".tilcode", "memory"),
		nil,
		"",
	)
	memoryText := memMgr.LoadIndex()

	registry := tool.NewDefaultRegistry()
	mcpCfg, _ := mcp.LoadConfig(root)
	mcpMgr := mcp.NewManager(context.Background(), mcpCfg, version)
	defer mcpMgr.Close()
	for _, t := range mcpMgr.Tools() {
		registry.Register(t)
	}
	catalog := skills.LoadCatalog(root)
	activeSkills := skills.NewActiveSkills()
	subagentCatalog := subagent.LoadCatalog(root)
	worktreeMgr, err := worktree.NewManager(root)
	if err != nil {
		fmt.Fprintf(os.Stderr, "worktree degraded: %v\n", err)
	}
	if worktreeMgr != nil {
		go worktreeMgr.SweepStale(context.Background(), time.Now().Add(-24*time.Hour))
	}
	taskMgr := task.NewManager()
	nameReg := teamregistry.New()
	taskMgr.SetNameRegistry(nameReg)
	teamMgr, err := team.NewManager(home, root, worktreeMgr, taskMgr, nameReg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "team degraded: %v\n", err)
	}
	if teamMgr != nil {
		taskMgr.OnTaskDone(teamMgr.HandleTaskDone)
	}
	registry.Register(skills.LoadSkillTool{Catalog: catalog, Active: activeSkills, Registry: registry})
	registry.Register(skills.InstallSkillTool{Catalog: catalog, WorkDir: root})
	registry.Register(task.NewTaskStopTool(taskMgr))
	if teamMgr != nil {
		registry.Register(teamtools.NewTeamCreateTool(teamMgr))
		registry.Register(teamtools.NewTeamDeleteTool(teamMgr))
		registry.Register(teamtools.NewTaskCreateTool(teamMgr))
		registry.Register(teamtools.NewTaskGetTool(teamMgr, taskMgr))
		registry.Register(teamtools.NewTaskListTool(teamMgr, taskMgr))
		registry.Register(teamtools.NewTaskUpdateTool(teamMgr))
		registry.Register(teamtools.NewSendMessageTool(teamMgr, taskMgr))
	} else {
		registry.Register(task.NewTaskListTool(taskMgr))
		registry.Register(task.NewTaskGetTool(taskMgr))
		registry.Register(task.NewSendMessageTool(taskMgr))
	}
	agentTool := agent.NewAgentTool(subagentCatalog, taskMgr, nil, cfg.EffectiveEnableSubAgentBackground(), worktreeMgr)
	if teamMgr != nil {
		agentTool.SetTeamHook(teamMgr)
	}
	registry.Register(agentTool)
	for _, issue := range catalog.ValidateTools(registry) {
		fmt.Fprintf(os.Stderr, "skill %s: allowed_tool %q not registered, skipped\n", issue.SkillName, issue.ToolName)
		catalog.Remove(issue.SkillName)
	}

	eng, err := permission.NewEngine(root)
	if err != nil {
		fmt.Fprintf(os.Stderr, "permission engine degraded: %v\n", err)
	}
	hookEngine := hook.Load(root)

	if memberArgs.Enabled {
		err := runTeamMember(context.Background(), memberArgs, teamMemberDeps{
			cfg:             cfg,
			registry:        registry,
			engine:          eng,
			hookEngine:      hookEngine,
			teamMgr:         teamMgr,
			catalog:         subagentCatalog,
			instructionText: instructionText,
			memoryText:      memoryText,
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "team-member failed: %v\n", err)
			os.Exit(1)
		}
		return
	}

	sessionCtx, err := compact.NewSessionContext(root)
	if err != nil {
		fmt.Fprintf(os.Stderr, "session runtime degraded: %v\n", err)
	}
	var writer *session.Writer
	if sessionCtx != nil {
		writer, err = session.NewWriter(sessionCtx.SessionDir)
		if err != nil {
			fmt.Fprintf(os.Stderr, "session writer degraded: %v\n", err)
		}
	}
	recorder := session.NewRecorder(writer, "")
	defer recorder.Close()
	go func() {
		_ = session.CleanExpired(filepath.Join(root, ".tilcode", "sessions"), 30*24*time.Hour)
	}()

	contextWindow := compact.DefaultAnthropicContextWindow
	if len(cfg.Providers) == 1 {
		contextWindow = cfg.Providers[0].EffectiveContextWindow()
	}
	runtime := agent.NewSessionRuntime(sessionCtx, contextWindow)
	executor := skills.NewExecutor(catalog, activeSkills, registry, nil, eng, version, runtime)

	model := tui.New(cfg.Providers, version, registry, eng, runtime)
	model.ConfigurePersistence(root, filepath.Join(root, ".tilcode", "sessions"), writer, recorder, memMgr, instructionText, memoryText)
	model.ConfigureSkills(catalog, activeSkills, executor)
	model.ConfigureHooks(hookEngine)
	model.ConfigureSubAgents(subagentCatalog, taskMgr, agentTool)
	model.ConfigureWorktrees(worktreeMgr)
	model.ConfigureTeams(teamMgr, coordinator.IsEnabled(cfg))
	err = model.Run()
	model.CloseHooks()
	if err != nil {
		fmt.Fprintf(os.Stderr, "运行失败: %v\n", err)
		os.Exit(1)
	}
}
