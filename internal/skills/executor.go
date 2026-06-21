package skills

import (
	"context"
	"fmt"
	"os"
	"strings"

	"tilcode/internal/agent"
	"tilcode/internal/command"
	"tilcode/internal/conversation"
	"tilcode/internal/llm"
	"tilcode/internal/permission"
	"tilcode/internal/tool"
)

type Executor struct {
	catalog *Catalog
	active  *ActiveSkills
	reg     *tool.Registry
	prov    llm.Provider
	eng     *permission.Engine
	version string
	runtime *agent.SessionRuntime
}

func NewExecutor(catalog *Catalog, active *ActiveSkills, reg *tool.Registry, prov llm.Provider, eng *permission.Engine, version string, runtime *agent.SessionRuntime) *Executor {
	return &Executor{catalog: catalog, active: active, reg: reg, prov: prov, eng: eng, version: version, runtime: runtime}
}

func (e *Executor) SetProvider(provider llm.Provider) {
	if e != nil {
		e.prov = provider
	}
}

func (e *Executor) Execute(ctx context.Context, ui command.UI, name, args string) error {
	if e == nil || e.catalog == nil {
		ui.Error("skills are not configured")
		return nil
	}
	skill, ok := e.catalog.Get(name)
	if !ok {
		ui.Error("skill not found: " + name)
		return nil
	}
	body, err := ReadFreshBody(skill)
	if err != nil {
		fmt.Fprintf(os.Stderr, "skill %s: reread failed: %v; using cached body\n", name, err)
		body = skill.PromptBody
	}
	skill.PromptBody = body
	rendered := RenderBody(skill, args)
	if !skill.Meta.IsFork() {
		ui.InjectAndSend("/"+name, rendered)
		return nil
	}
	final := e.runFork(ctx, ui, skill, rendered)
	ui.AppendAssistantMessage(final)
	return nil
}

func (e *Executor) runFork(ctx context.Context, ui command.UI, skill *Skill, rendered string) string {
	if e.prov == nil {
		return fmt.Sprintf("[skill %s failed: no provider selected]", skill.Meta.Name)
	}
	msgs := initialForkMessages(ui, skill.Meta.ForkContext, rendered)
	forkConv := conversation.NewFromMessages(msgs, nil, nil)
	forkRuntime := agent.NewSessionRuntime(nil, 0)
	forkAgent := agent.New(e.prov, e.reg, e.version, e.eng,
		agent.WithRuntime(forkRuntime),
		agent.WithFilteredRegistry(skill.Meta.AllowedTools),
		agent.WithSkillCatalog(e.catalog.ToPromptItems),
		agent.WithActiveSkills(e.active.ToPromptEntries),
	)
	var b strings.Builder
	var usageIn, usageOut int64
	events := make(chan agent.Event, 32)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for event := range events {
			if event.Text != "" {
				b.WriteString(event.Text)
			}
			if event.Usage != nil {
				usageIn += event.Usage.Input
				usageOut += event.Usage.Output
			}
		}
	}()
	final, err := forkAgent.RunToCompletion(ctx, forkConv, "", events)
	close(events)
	<-done
	if err != nil {
		return fmt.Sprintf("[skill %s failed: %s]", skill.Meta.Name, err.Error())
	}
	if e.runtime != nil {
		e.runtime.AddUsage(usageIn, usageOut)
	}
	if text := strings.TrimSpace(final); text != "" {
		return text
	}
	if text := strings.TrimSpace(b.String()); text != "" {
		return text
	}
	msgs = forkConv.Messages()
	for i := len(msgs) - 1; i >= 0; i-- {
		if msgs[i].Role == llm.RoleAssistant && strings.TrimSpace(msgs[i].Content) != "" {
			return msgs[i].Content
		}
	}
	return fmt.Sprintf("[skill %s failed: no assistant output]", skill.Meta.Name)
}

func initialForkMessages(ui command.UI, forkContext, rendered string) []llm.Message {
	var msgs []llm.Message
	switch forkContext {
	case "recent":
		msgs = append(msgs, ui.RecentMessages(5)...)
	case "full":
		msgs = append(msgs, ui.AllMessages()...)
	}
	msgs = append(msgs, llm.Message{Role: llm.RoleUser, Content: rendered})
	return msgs
}
