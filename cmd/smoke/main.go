package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"tilcode/internal/agent"
	"tilcode/internal/compact"
	"tilcode/internal/config"
	"tilcode/internal/conversation"
	"tilcode/internal/hook"
	"tilcode/internal/llm"
	"tilcode/internal/permission"
	"tilcode/internal/tool"
)

const version = "dev"

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "smoke failed: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load(".tilcode/config.yaml")
	if err != nil {
		return err
	}
	if len(cfg.Providers) == 0 {
		return fmt.Errorf("no providers configured")
	}

	provider, err := llm.New(cfg.Providers[0])
	if err != nil {
		return err
	}

	cwd, _ := os.Getwd()
	eng, err := permission.NewEngine(cwd)
	if err != nil {
		fmt.Fprintf(os.Stderr, "permission engine degraded: %v\n", err)
	}
	hookEngine := hook.Load(cwd)

	message := strings.TrimSpace(strings.Join(os.Args[1:], " "))
	if message == "" {
		message = "Say hello, then tell me the current project entry file if you can determine it."
	}

	conv := conversation.New()
	conv.AddUser(message)

	session, err := compact.NewSessionContext(cwd)
	if err != nil {
		return err
	}
	runtime := agent.NewSessionRuntime(session, cfg.Providers[0].EffectiveContextWindow())
	a := agent.New(provider, tool.NewDefaultRegistry(), version, eng, agent.WithRuntime(runtime), agent.WithHookEngine(hookEngine))
	start := hookEngine.Dispatch(context.Background(), hook.EventSessionStart, hook.Payload{
		"cwd":        cwd,
		"event":      string(hook.EventSessionStart),
		"mode":       permission.ModeBypass.String(),
		"session_id": session.SessionID,
	})
	runtime.AppendReminders(start.InjectedPrompts...)
	for event := range a.Run(context.Background(), conv, permission.ModeBypass) {
		if event.Err != nil {
			return event.Err
		}
		if event.Iter > 0 {
			fmt.Fprintf(os.Stderr, "\n[iter %d]\n", event.Iter)
		}
		if event.Text != "" {
			fmt.Print(event.Text)
		}
		if event.Tool != nil {
			printTool(event.Tool)
		}
		if event.Approval != nil {
			event.Approval.Respond <- permission.OutcomeDenyOnce
			fmt.Fprintf(os.Stderr, "\n[approval denied] %s: %s\n", event.Approval.Name, event.Approval.Reason)
		}
		if event.Usage != nil {
			fmt.Fprintf(os.Stderr, "\n[usage] input=%d output=%d cache_write=%d cache_read=%d\n",
				event.Usage.Input,
				event.Usage.Output,
				event.Usage.CacheWrite,
				event.Usage.CacheRead,
			)
		}
		if event.Notice != "" {
			fmt.Fprintf(os.Stderr, "\n[notice] %s\n", event.Notice)
		}
		if event.Done {
			fmt.Fprintln(os.Stderr, "\n[done]")
		}
	}
	return nil
}

func printTool(event *agent.ToolEvent) {
	switch event.Phase {
	case agent.PhaseStart:
		fmt.Fprintf(os.Stderr, "\n[tool:start] %s(%s)\n", event.Name, event.Args)
	case agent.PhaseEnd:
		status := "ok"
		if event.IsError {
			status = "error"
		}
		result := strings.TrimSpace(event.Result)
		if len(result) > 500 {
			result = result[:500] + "...[truncated]"
		}
		fmt.Fprintf(os.Stderr, "\n[tool:end] %s status=%s\n%s\n", event.Name, status, result)
	}
}
