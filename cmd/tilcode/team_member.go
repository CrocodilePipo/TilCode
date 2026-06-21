package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"tilcode/internal/agent"
	"tilcode/internal/compact"
	"tilcode/internal/config"
	"tilcode/internal/conversation"
	"tilcode/internal/hook"
	"tilcode/internal/llm"
	"tilcode/internal/permission"
	"tilcode/internal/session"
	"tilcode/internal/subagent"
	"tilcode/internal/team"
	"tilcode/internal/team/mailbox"
	"tilcode/internal/tool"
)

type teamMemberArgs struct {
	Enabled    bool
	Team       string
	Member     string
	AgentID    string
	SessionDir string
	Worktree   string
	AgentType  string
	Model      string
	PlanMode   bool
}

type teamMemberDeps struct {
	cfg             *config.Config
	registry        *tool.Registry
	engine          *permission.Engine
	hookEngine      *hook.Engine
	teamMgr         *team.Manager
	catalog         *subagent.Catalog
	instructionText string
	memoryText      string
}

func parseTeamMemberArgs() teamMemberArgs {
	var args teamMemberArgs
	flag.BoolVar(&args.Enabled, "team-member", false, "run as a team member without TUI")
	flag.StringVar(&args.Team, "team", "", "team name")
	flag.StringVar(&args.Member, "member", "", "member name")
	flag.StringVar(&args.AgentID, "agent-id", "", "agent id")
	flag.StringVar(&args.SessionDir, "session-dir", "", "session directory")
	flag.StringVar(&args.Worktree, "worktree", "", "worktree path")
	flag.StringVar(&args.AgentType, "agent-type", "", "subagent type")
	flag.StringVar(&args.Model, "model", "", "model override")
	flag.BoolVar(&args.PlanMode, "plan-mode", false, "start in plan mode")
	flag.Parse()
	return args
}

func runTeamMember(ctx context.Context, args teamMemberArgs, deps teamMemberDeps) error {
	if deps.cfg == nil || len(deps.cfg.Providers) == 0 {
		return fmt.Errorf("no provider configured")
	}
	if deps.teamMgr == nil {
		return fmt.Errorf("team manager is not configured")
	}
	tm, ok := deps.teamMgr.Get(args.Team)
	if !ok {
		return team.ErrTeamNotFound
	}
	provider, err := llm.New(deps.cfg.Providers[0])
	if err != nil {
		return err
	}
	def := resolveMemberDefinition(deps.catalog, args.AgentType)
	if def == nil {
		return fmt.Errorf("subagent definition not found: %s", args.AgentType)
	}
	writer, err := session.NewWriter(args.SessionDir)
	if err != nil {
		return err
	}
	defer writer.Close()
	recorder := session.NewRecorder(writer, provider.Model())
	defer recorder.Close()
	conv := conversation.NewWithHooks(recorder.Append, recorder.Replace)
	box, err := mailbox.New(tm.MailboxDir)
	if err != nil {
		return err
	}
	tc := &agent.TeammateContext{
		TeamName:   tm.SanitizedName,
		MemberName: args.Member,
		AgentID:    args.AgentID,
		MailboxDir: tm.MailboxDir,
	}
	tc.ReadUnread = func() ([]int, []agent.IncomingMessage, error) {
		indices, msgs, err := box.ReadUnread(args.AgentID)
		if err != nil {
			return nil, nil, err
		}
		out := make([]agent.IncomingMessage, 0, len(msgs))
		for _, msg := range msgs {
			out = append(out, agent.IncomingMessage{
				From:    msg.From,
				To:      msg.To,
				Type:    string(msg.Type),
				Summary: msg.Summary,
				Content: msg.Content,
				Payload: msg.Payload,
			})
		}
		return indices, out, nil
	}
	tc.MarkRead = func(indices []int) error {
		return box.MarkRead(args.AgentID, indices)
	}
	allowed := tool.ApplyAgentToolFilter(tool.FilterParams{
		All:        deps.registry.Names(),
		Source:     int(def.Source),
		Allowed:    def.Tools,
		Disallowed: def.DisallowedTools,
		Teammate:   true,
	})
	mode := def.PermissionMode
	if args.PlanMode {
		mode = permission.ModePlan
	}
	runtime := agent.NewSessionRuntime(nil, compact.DefaultAnthropicContextWindow)
	ag := agent.New(provider, deps.registry, version, deps.engine,
		agent.WithRuntime(runtime),
		agent.WithSystemPrompt(def.SystemPrompt+"\n\n"+teamMemberSystemPrompt()),
		agent.WithFilteredRegistry(allowed),
		agent.WithMaxTurns(def.MaxTurns),
		agent.WithPermissionMode(mode),
		agent.WithDontAsk(true),
		agent.WithHookEngine(deps.hookEngine),
		agent.WithPromptContext(deps.instructionText, deps.memoryText),
	)
	fmt.Printf("[team-member] %s · team=%s · agent=%s · cwd=%s\n", args.Member, tm.SanitizedName, args.AgentID, args.Worktree)
	wakeCh := make(chan struct{}, 1)
	go scanWake(wakeCh)
	for {
		indices, msgs, err := box.ReadUnread(args.AgentID)
		if err != nil {
			return err
		}
		if len(msgs) == 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-wakeCh:
			case <-time.After(2 * time.Second):
			}
			continue
		}
		var parts []string
		for _, msg := range msgs {
			if msg.Type == mailbox.TypeShutdownRequest {
				_ = tm.SetMemberActive(args.Member, false)
				return nil
			}
			parts = append(parts, fmt.Sprintf("[%s from %s] %s\n%s", msg.Type, msg.From, msg.Summary, msg.Content))
		}
		_ = box.MarkRead(args.AgentID, indices)
		taskText := strings.Join(parts, "\n\n")
		runCtx := tool.WithCwd(ctx, args.Worktree)
		runCtx = agent.WithTeammateContext(runCtx, tc)
		events := make(chan agent.Event, 32)
		go printAgentEvents(events)
		_, err = ag.RunToCompletion(runCtx, conv, taskText, events)
		close(events)
		if err != nil {
			fmt.Fprintf(os.Stderr, "[team-member] run failed: %v\n", err)
		}
		_ = tm.SetMemberActive(args.Member, false)
		_ = box.Write(tm.LeadAgentID, mailbox.Message{
			From:    args.AgentID,
			To:      tm.LeadAgentID,
			Type:    mailbox.TypeText,
			Summary: args.Member + " idle",
			Content: args.Member + " finished and is idle.",
		})
	}
}

func resolveMemberDefinition(catalog *subagent.Catalog, name string) *subagent.Definition {
	if catalog == nil {
		return nil
	}
	if strings.TrimSpace(name) != "" {
		if def, ok := catalog.Resolve(name); ok {
			return def
		}
	}
	if def, ok := catalog.Resolve("general-purpose"); ok {
		return def
	}
	return catalog.ForkDefinition()
}

func scanWake(ch chan<- struct{}) {
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
}

func printAgentEvents(events <-chan agent.Event) {
	for ev := range events {
		if ev.Text != "" {
			fmt.Print(ev.Text)
		}
		if ev.Tool != nil {
			switch ev.Tool.Phase {
			case agent.PhaseStart:
				fmt.Printf("\n● %s(%s)\n", ev.Tool.Name, ev.Tool.Args)
			case agent.PhaseEnd:
				fmt.Printf("  -> %s\n", ev.Tool.Result)
			}
		}
		if ev.Err != nil {
			fmt.Fprintf(os.Stderr, "\n[error] %v\n", ev.Err)
		}
		if ev.Done {
			fmt.Println("\n--- done ---")
		}
	}
}

func teamMemberSystemPrompt() string {
	return "IMPORTANT: You are running as an agent in a team. Use SendMessage to report progress, blockers, and final results."
}
