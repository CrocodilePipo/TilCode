package tui

import (
	"context"
	"time"

	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/textarea"
	tea "charm.land/bubbletea/v2"
	"charm.land/glamour/v2"

	"tilcode/internal/agent"
	"tilcode/internal/command"
	"tilcode/internal/config"
	"tilcode/internal/conversation"
	"tilcode/internal/coordinator"
	"tilcode/internal/hook"
	"tilcode/internal/llm"
	"tilcode/internal/memory"
	"tilcode/internal/permission"
	"tilcode/internal/prompt"
	"tilcode/internal/session"
	"tilcode/internal/skills"
	"tilcode/internal/subagent"
	"tilcode/internal/task"
	"tilcode/internal/team"
	"tilcode/internal/tool"
	"tilcode/internal/worktree"
)

type sessionState int

const (
	stateSelecting sessionState = iota
	stateIdle
	stateStreaming
	stateCompacting
	stateApproving
	stateResuming
)

type Model struct {
	state         sessionState
	textarea      textarea.Model
	spinner       spinner.Model
	list          list.Model
	resumeList    list.Model
	renderer      *glamour.TermRenderer
	providers     []config.ProviderConfig
	provider      llm.Provider
	registry      *tool.Registry
	cmdRegistry   *command.Registry
	engine        *permission.Engine
	hookEngine    *hook.Engine
	runtime       *agent.SessionRuntime
	agent         *agent.Agent
	conv          *conversation.Conversation
	recorder      *session.Recorder
	writer        *session.Writer
	memMgr        *memory.Manager
	skillCatalog  *skills.Catalog
	activeSkills  *skills.ActiveSkills
	skillExec     *skills.Executor
	subAgents     *subagent.Catalog
	taskMgr       *task.Manager
	agentTool     *agent.AgentTool
	teamMgr       *team.Manager
	worktreeMgr   *worktree.Manager
	activeCwd     string
	coordinator   bool
	instructions  string
	memoryText    string
	root          string
	sessionsDir   string
	events        <-chan agent.Event
	mode          permission.Mode
	pending       *agent.ApprovalRequest
	approveCursor int
	curReply      string
	curTools      []toolDisplay
	iter          int
	usageIn       int64
	usageOut      int64
	turnStart     time.Time
	elapsed       time.Duration
	width         int
	height        int
	version       string
	ctx           context.Context
	cancel        context.CancelFunc
	turnCancel    context.CancelFunc
	initErr       error
	completion    completionMenu
	pendingPrints []pendingPrint
	pendingCmd    tea.Cmd
	sessionEnded  *bool
}

type toolDisplay struct {
	name string
	args string
}

func New(providers []config.ProviderConfig, version string, registry *tool.Registry, engine *permission.Engine, runtimeOpt ...*agent.SessionRuntime) Model {
	var runtime *agent.SessionRuntime
	if len(runtimeOpt) > 0 {
		runtime = runtimeOpt[0]
	}
	ctx, cancel := context.WithCancel(context.Background())
	ta := textarea.New()
	ta.Prompt = "❯ "
	ta.Placeholder = "Send a message..."
	ta.ShowLineNumbers = false
	ta.CharLimit = 0
	ta.SetHeight(3)
	_ = ta.Focus()

	sp := spinner.New()
	sp.Spinner = spinner.Dot

	items := make([]list.Item, 0, len(providers))
	for _, p := range providers {
		items = append(items, providerItem{cfg: p})
	}
	ls := list.New(items, list.NewDefaultDelegate(), 0, 0)
	ls.Title = "Select provider"
	ls.SetShowStatusBar(false)
	ls.SetFilteringEnabled(false)

	renderer, _ := glamour.NewTermRenderer(glamour.WithEnvironmentConfig(), glamour.WithWordWrap(80))
	cmdRegistry := command.New()
	command.RegisterBuiltins(cmdRegistry)

	m := Model{
		state:        stateIdle,
		textarea:     ta,
		spinner:      sp,
		list:         ls,
		renderer:     renderer,
		providers:    providers,
		registry:     registry,
		cmdRegistry:  cmdRegistry,
		engine:       engine,
		runtime:      runtime,
		conv:         conversation.New(),
		mode:         permission.ModeDefault,
		width:        80,
		version:      version,
		ctx:          ctx,
		cancel:       cancel,
		sessionEnded: new(bool),
	}
	if engine != nil {
		m.mode = engine.StartMode()
	}
	if len(providers) > 1 {
		m.state = stateSelecting
	} else if len(providers) == 1 {
		m.provider, m.initErr = llm.New(providers[0])
		if runtime != nil {
			runtime.SetContextWindow(providers[0].EffectiveContextWindow())
		}
		if m.initErr == nil {
			m.configureProviderDependents(m.provider)
		}
	}
	return m
}

func (m *Model) ConfigurePersistence(root, sessionsDir string, writer *session.Writer, recorder *session.Recorder, memMgr *memory.Manager, instructions, memoryText string) {
	m.root = root
	m.sessionsDir = sessionsDir
	m.writer = writer
	m.recorder = recorder
	m.memMgr = memMgr
	m.instructions = instructions
	m.memoryText = memoryText
	if recorder != nil {
		m.conv = conversation.NewWithHooks(recorder.Append, recorder.Replace)
	}
	if m.provider != nil {
		m.configureProviderDependents(m.provider)
	}
}

func (m *Model) ConfigureSkills(catalog *skills.Catalog, active *skills.ActiveSkills, exec *skills.Executor) {
	m.skillCatalog = catalog
	m.activeSkills = active
	m.skillExec = exec
	m.syncSkillCommands()
	if m.provider != nil && exec != nil {
		exec.SetProvider(m.provider)
	}
}

func (m *Model) ConfigureHooks(engine *hook.Engine) {
	m.hookEngine = engine
	if m.provider != nil {
		m.configureProviderDependents(m.provider)
	}
}

func (m *Model) ConfigureSubAgents(catalog *subagent.Catalog, mgr *task.Manager, agentTool *agent.AgentTool) {
	m.subAgents = catalog
	m.taskMgr = mgr
	m.agentTool = agentTool
	if m.agentTool != nil && m.agent != nil {
		m.agentTool.SetParent(m.agent)
	}
}

func (m *Model) ConfigureWorktrees(mgr *worktree.Manager) {
	m.worktreeMgr = mgr
	if mgr == nil {
		return
	}
	if session := mgr.CurrentSession(); session != nil {
		m.activeCwd = session.WorktreePath
	}
}

func (m *Model) ConfigureTeams(mgr *team.Manager, coordinator bool) {
	m.teamMgr = mgr
	m.coordinator = coordinator
	if m.agentTool != nil && mgr != nil {
		m.agentTool.SetTeamHook(mgr)
	}
}

func (m *Model) syncSkillCommands() {
	command.RemoveSkillCommands(m.cmdRegistry)
	if m.skillCatalog != nil {
		command.RegisterSkillsAsCommands(m.cmdRegistry, m.ListCatalogSkills())
	}
}

func (m Model) Init() tea.Cmd {
	cwd := m.Cwd()
	cmds := []tea.Cmd{
		tea.Println(prompt.RenderBanner(m.version, cwd)),
		m.dispatchSessionStartCmd(),
	}
	if m.taskMgr != nil {
		go m.consumeTaskDone()
	}
	if m.initErr != nil {
		cmds = append(cmds, tea.Println(errorBlock(m.initErr)))
	}
	return tea.Batch(cmds...)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.textarea.SetWidth(max(20, msg.Width-4))
		m.list.SetSize(max(20, msg.Width-4), max(5, msg.Height-6))
		if len(m.resumeList.Items()) > 0 {
			m.resumeList.SetSize(max(20, msg.Width-4), max(5, msg.Height-6))
		}
		renderer, err := glamour.NewTermRenderer(glamour.WithEnvironmentConfig(), glamour.WithWordWrap(max(20, msg.Width-4)))
		if err == nil {
			m.renderer = renderer
		}
	case tea.KeyPressMsg:
		if msg.Keystroke() == "shift+tab" && m.state == stateIdle {
			m.mode = nextMode(m.mode)
			return m, tea.Println(systemNoticeBlock("Permission mode: " + m.mode.String()))
		}
		if msg.Keystroke() == "ctrl+c" {
			if m.state == stateResuming {
				m.state = stateIdle
				return m, nil
			}
			if (m.state == stateStreaming || m.state == stateCompacting || m.state == stateApproving) && m.turnCancel != nil {
				m.cancelPendingApproval()
				m.turnCancel()
				return m, nil
			}
			m.cancel()
			return m, tea.Sequence(m.dispatchSessionEndCmd(), tea.Quit)
		}
		if msg.Keystroke() == "esc" && (m.state == stateStreaming || m.state == stateCompacting || m.state == stateApproving) && m.turnCancel != nil {
			m.cancelPendingApproval()
			m.turnCancel()
			return m, nil
		}
	}

	switch m.state {
	case stateSelecting:
		return m.updateSelecting(msg)
	case stateStreaming:
		return m.updateStreaming(msg)
	case stateCompacting:
		return m.updateCompacting(msg)
	case stateApproving:
		return m.updateApproving(msg)
	case stateResuming:
		return m.updateResuming(msg)
	default:
		return m.updateIdle(msg)
	}
}

func (m *Model) cancelPendingApproval() {
	if m.pending == nil {
		return
	}
	select {
	case m.pending.Respond <- permission.OutcomeDenyOnce:
	default:
	}
}

func nextMode(mode permission.Mode) permission.Mode {
	switch mode {
	case permission.ModeDefault:
		return permission.ModeAcceptEdits
	case permission.ModeAcceptEdits:
		return permission.ModePlan
	case permission.ModePlan:
		return permission.ModeBypass
	default:
		return permission.ModeDefault
	}
}

func (m Model) Run() error {
	_, err := tea.NewProgram(m).Run()
	return err
}

func (m *Model) ensureAgent() error {
	if m.agent != nil {
		return nil
	}
	if m.provider == nil {
		return nil
	}
	m.configureProviderDependents(m.provider)
	return nil
}

func (m *Model) configureProviderDependents(provider llm.Provider) {
	if provider == nil {
		return
	}
	if m.recorder != nil {
		m.recorder.SetModel(provider.Model())
	}
	if m.memMgr != nil {
		m.memMgr.SetProvider(provider, provider.Model())
		m.memoryText = m.memMgr.LoadIndex()
	}
	m.agent = agent.New(provider, m.registry, m.version, m.engine,
		agent.WithRuntime(m.runtime),
		agent.WithMemoryManager(m.memMgr),
		agent.WithPromptContext(m.instructions, m.memoryText),
		agent.WithSkillCatalog(m.catalogPromptItems),
		agent.WithActiveSkills(m.activePromptEntries),
		agent.WithHookEngine(m.hookEngine),
	)
	if m.coordinator {
		m.agent = agent.New(provider, m.registry, m.version, m.engine,
			agent.WithRuntime(m.runtime),
			agent.WithMemoryManager(m.memMgr),
			agent.WithPromptContext(m.instructions+"\n\n"+coordinator.SystemPromptSuffix(), m.memoryText),
			agent.WithSkillCatalog(m.catalogPromptItems),
			agent.WithActiveSkills(m.activePromptEntries),
			agent.WithHookEngine(m.hookEngine),
			agent.WithFilteredRegistry(coordinator.AllowedTools()),
		)
	}
	if m.agentTool != nil {
		m.agentTool.SetParent(m.agent)
		if m.teamMgr != nil {
			m.agentTool.SetTeamHook(m.teamMgr)
		}
	}
	if m.skillExec != nil {
		m.skillExec.SetProvider(provider)
	}
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
