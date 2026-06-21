package tui

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"tilcode/internal/agent"
	"tilcode/internal/command"
	"tilcode/internal/compact"
	"tilcode/internal/conversation"
	"tilcode/internal/llm"
	"tilcode/internal/permission"
	"tilcode/internal/prompt"
	"tilcode/internal/session"
)

type compactCommandMsg struct {
	event *agent.CompactEvent
}

type pendingPrint struct {
	text  string
	error bool
}

func (m *Model) dispatchSlash(input string) (tea.Cmd, bool) {
	if isWorktreeSlash(input) {
		m.pendingPrints = nil
		m.pendingCmd = nil
		m.handleWorktreeSlash(input)
		return m.flushCommandOutput(), true
	}
	if isTeamSlash(input) {
		m.pendingPrints = nil
		m.pendingCmd = nil
		m.handleTeamSlash(input)
		return m.flushCommandOutput(), true
	}
	name, isSlash := command.Parse(input)
	if !isSlash {
		return nil, false
	}
	m.syncSkillCommands()
	m.pendingPrints = nil
	m.pendingCmd = nil

	c, ok := m.cmdRegistry.Lookup(name)
	if !ok {
		if m.skillCatalog != nil {
			if _, exists := m.skillCatalog.Get(name); exists {
				m.RunSkill(name, "")
				return m.flushCommandOutput(), true
			}
		}
		m.Println("Unknown command. Type /help to see available commands.")
		return m.flushCommandOutput(), true
	}
	if c.Kind != command.KindLocal && !m.Idle() {
		m.Println("请等待当前任务完成")
		return m.flushCommandOutput(), true
	}
	c.Handler(m)
	return m.flushCommandOutput(), true
}

func (m *Model) flushCommandOutput() tea.Cmd {
	cmds := make([]tea.Cmd, 0, len(m.pendingPrints)+1)
	if m.pendingCmd != nil {
		cmds = append(cmds, m.pendingCmd)
	}
	for _, item := range m.pendingPrints {
		text := systemNoticeBlock(item.text)
		if item.error {
			text = errorBlockText(item.text)
		}
		cmds = append(cmds, tea.Println(text))
	}
	m.pendingCmd = nil
	m.pendingPrints = nil
	switch len(cmds) {
	case 0:
		return nil
	case 1:
		return cmds[0]
	default:
		return tea.Sequence(cmds...)
	}
}

func (m *Model) Println(text string) {
	m.pendingPrints = append(m.pendingPrints, pendingPrint{text: text})
}

func (m *Model) Error(text string) {
	m.pendingPrints = append(m.pendingPrints, pendingPrint{text: text, error: true})
}

func (m *Model) Mode() permission.Mode {
	return m.mode
}

func (m *Model) SetMode(mode permission.Mode) {
	m.mode = mode
}

func (m *Model) InjectAndSend(label, text string) {
	if m.provider == nil {
		m.Error("no provider selected")
		return
	}
	m.conv.AddUser(text)
	m.startTurn()
	m.pendingCmd = tea.Sequence(tea.Println(userBlock(label)), waitForEvent(m.events), m.spinner.Tick)
}

func (m *Model) ForceCompact() {
	if m.provider == nil {
		m.Error("no provider selected")
		return
	}
	if err := m.ensureAgent(); err != nil {
		m.Error(err.Error())
		return
	}
	defs := m.registry.Definitions()
	if m.mode == permission.ModePlan {
		defs = m.registry.ReadOnlyDefinitions()
	}
	compactCtx, cancel := context.WithCancel(m.ctx)
	m.turnCancel = cancel
	m.curReply = ""
	m.curTools = nil
	m.iter = 0
	m.elapsed = 0
	m.turnStart = time.Now()
	m.state = stateCompacting
	m.pendingCmd = tea.Batch(
		tea.Sequence(
			tea.Println(userBlock("/compact")),
			tea.Println(systemNoticeBlock("Compacting context...")),
		),
		func() tea.Msg {
			before, after, err := m.agent.RunForceCompact(compactCtx, m.conv, defs)
			return compactCommandMsg{event: &agent.CompactEvent{
				Phase:  agent.CompactPhaseAfterAuto,
				Before: before,
				After:  after,
				Err:    err,
			}}
		},
		m.spinner.Tick,
	)
}

func (m *Model) OpenResumeMenu() {
	m.pendingCmd = m.beginResume()
}

func (m *Model) ClearAndNewSession() {
	m.dispatchSessionEnd()
	m.ClearActiveSkills()
	if m.hookEngine != nil {
		m.hookEngine.ResetForNewSession()
	}
	root := m.root
	if root == "" {
		root, _ = os.Getwd()
	}
	sesCtx, err := compact.NewSessionContext(root)
	if err != nil {
		m.Error(err.Error())
		return
	}
	writer, err := session.NewWriter(sesCtx.SessionDir)
	if err != nil {
		m.Error(err.Error())
		return
	}
	if m.writer != nil {
		_ = m.writer.Close()
	}
	m.root = root
	m.sessionsDir = sessionsDir(root)
	m.writer = writer
	if m.recorder != nil {
		m.recorder.SetWriter(writer)
	}
	if m.runtime != nil {
		m.runtime.ResetForNewSession(sesCtx)
	}
	m.conv = conversation.NewWithHooks(m.appendHook(), m.replaceHook())
	m.agent = nil
	m.curReply = ""
	m.curTools = nil
	m.events = nil
	m.pending = nil
	m.iter = 0
	m.usageIn = 0
	m.usageOut = 0
	m.turnCancel = nil
	m.state = stateIdle
	if m.provider != nil {
		m.configureProviderDependents(m.provider)
	}
	m.setSessionEnded(false)
	m.pendingCmd = tea.Sequence(tea.ClearScreen, m.dispatchSessionStartCmd())
}

func (m *Model) Quit() {
	m.dispatchSessionEnd()
	m.cancel()
	m.pendingCmd = tea.Quit
}

func (m *Model) Idle() bool {
	return m.state == stateIdle
}

func (m *Model) Cwd() string {
	if strings.TrimSpace(m.activeCwd) != "" {
		return m.activeCwd
	}
	if strings.TrimSpace(m.root) != "" {
		return m.root
	}
	cwd, _ := os.Getwd()
	return cwd
}

func (m *Model) SessionID() string {
	if m.runtime == nil || m.runtime.Session == nil {
		return ""
	}
	return m.runtime.Session.SessionID
}

func (m *Model) SessionPath() string {
	if m.writer != nil {
		return m.writer.Path()
	}
	if m.runtime != nil && m.runtime.Session != nil {
		return m.runtime.Session.SessionDir
	}
	return ""
}

func (m *Model) ModelName() string {
	if m.provider == nil {
		return ""
	}
	return m.provider.Model()
}

func (m *Model) UsageIn() int64 {
	return m.usageIn
}

func (m *Model) UsageOut() int64 {
	return m.usageOut
}

func (m *Model) ToolCount() int {
	return m.registry.Count()
}

func (m *Model) MainAgent() *agent.Agent {
	return m.agent
}

func (m *Model) MemoryFiles() []string {
	if m.memMgr == nil {
		return nil
	}
	project, user := m.memMgr.ListFiles()
	files := make([]string, 0, len(project)+len(user))
	for _, name := range project {
		files = append(files, "project/"+name)
	}
	for _, name := range user {
		files = append(files, "user/"+name)
	}
	return files
}

func (m *Model) ListCatalogSkills() []command.SkillSummary {
	if m.skillCatalog == nil {
		return nil
	}
	list := m.skillCatalog.List()
	out := make([]command.SkillSummary, 0, len(list))
	for _, skill := range list {
		out = append(out, command.SkillSummary{
			Name:        skill.Meta.Name,
			Description: skill.Meta.Description,
			Source:      skill.Source.String(),
			Mode:        skill.Meta.Mode,
		})
	}
	return out
}

func (m *Model) ListActiveSkills() []string {
	if m.activeSkills == nil {
		return nil
	}
	return m.activeSkills.Names()
}

func (m *Model) ClearActiveSkills() {
	if m.activeSkills != nil {
		m.activeSkills.Clear()
	}
}

func (m *Model) AppendAssistantMessage(text string) {
	if m.conv != nil {
		m.conv.AddAssistant(text)
	}
}

func (m *Model) RecentMessages(n int) []llm.Message {
	msgs := m.AllMessages()
	if n <= 0 || len(msgs) <= n {
		return msgs
	}
	return msgs[len(msgs)-n:]
}

func (m *Model) AllMessages() []llm.Message {
	if m.conv == nil {
		return nil
	}
	return m.conv.Messages()
}

func (m *Model) RunSkill(name, args string) {
	if m.skillExec == nil {
		m.Error("skills are not configured")
		return
	}
	if err := m.skillExec.Execute(m.ctx, m, name, args); err != nil {
		m.Error(err.Error())
	}
}

func (m *Model) catalogPromptItems() []prompt.SkillCatalogItem {
	if m.skillCatalog == nil {
		return nil
	}
	return m.skillCatalog.ToPromptItems()
}

func (m *Model) activePromptEntries() []prompt.ActiveSkillEntry {
	if m.activeSkills == nil {
		return nil
	}
	return m.activeSkills.ToPromptEntries()
}

func (m *Model) appendHook() func(llm.Message) {
	if m.recorder == nil {
		return nil
	}
	return m.recorder.Append
}

func (m *Model) replaceHook() func([]llm.Message) {
	if m.recorder == nil {
		return nil
	}
	return m.recorder.Replace
}

func formatCompactNotice(ev *agent.CompactEvent) string {
	if ev == nil {
		return ""
	}
	switch ev.Phase {
	case agent.CompactPhaseBeforeAuto:
		return "Compacting context..."
	case agent.CompactPhaseBeforeEmergency:
		return "Context is near the limit. Compacting automatically..."
	case agent.CompactPhaseAfterAuto, agent.CompactPhaseAfterEmergency:
		if ev.Err != nil {
			return fmt.Sprintf("Compact failed: %v", ev.Err)
		}
		if ev.Before == ev.After {
			return fmt.Sprintf("Context checked: about %d tokens, no extra compact needed", ev.After)
		}
		return fmt.Sprintf("Compacted: tokens %d -> %d", ev.Before, ev.After)
	default:
		return ""
	}
}
