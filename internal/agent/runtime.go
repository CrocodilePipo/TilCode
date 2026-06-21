package agent

import (
	"sync"

	"tilcode/internal/compact"
	"tilcode/internal/hook"
	"tilcode/internal/llm"
	"tilcode/internal/memory"
	"tilcode/internal/permission"
	"tilcode/internal/prompt"
)

type SessionRuntime struct {
	Replacement   *compact.ContentReplacementState
	Recovery      *compact.RecoveryState
	AutoTracking  *compact.AutoCompactTrackingState
	Session       *compact.SessionContext
	ContextWindow int
	UsageAnchor   int64
	AnchorMsgLen  int
	TurnCount     int
	Reminders     []string
	mu            sync.Mutex
}

func NewSessionRuntime(session *compact.SessionContext, contextWindow int) *SessionRuntime {
	return &SessionRuntime{
		Replacement:   compact.NewContentReplacementState(),
		Recovery:      compact.NewRecoveryState(),
		AutoTracking:  compact.NewAutoCompactTrackingState(),
		Session:       session,
		ContextWindow: contextWindow,
	}
}

func (r *SessionRuntime) Snapshot() (usageAnchor int64, anchorMsgLen int, contextWindow int) {
	if r == nil {
		return 0, 0, compact.DefaultAnthropicContextWindow
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.UsageAnchor, r.AnchorMsgLen, r.ContextWindow
}

func (r *SessionRuntime) SetContextWindow(window int) {
	if r == nil || window <= 0 {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.ContextWindow = window
}

func (r *SessionRuntime) UpdateUsage(total int64, msgLen int) {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.UsageAnchor = total
	r.AnchorMsgLen = msgLen
}

func (r *SessionRuntime) ResetAnchor() {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.UsageAnchor = 0
	r.AnchorMsgLen = 0
}

func (r *SessionRuntime) ResetForNewSession(session *compact.SessionContext) {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.Replacement = compact.NewContentReplacementState()
	r.Recovery = compact.NewRecoveryState()
	r.AutoTracking = compact.NewAutoCompactTrackingState()
	r.Session = session
	r.UsageAnchor = 0
	r.AnchorMsgLen = 0
	r.TurnCount = 0
	r.Reminders = nil
}

func (r *SessionRuntime) AddUsage(input, output int64) {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.UsageAnchor += input + output
}

func (r *SessionRuntime) IncrementTurn() int {
	if r == nil {
		return 0
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.TurnCount++
	return r.TurnCount
}

func (r *SessionRuntime) AppendReminders(items ...string) {
	if r == nil || len(items) == 0 {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.Reminders = append(r.Reminders, items...)
}

func (r *SessionRuntime) TakeReminders() []string {
	if r == nil {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	out := append([]string(nil), r.Reminders...)
	r.Reminders = nil
	return out
}

type Option func(*Agent)

func WithRuntime(runtime *SessionRuntime) Option {
	return func(a *Agent) {
		a.runtime = runtime
	}
}

func WithMemoryManager(manager *memory.Manager) Option {
	return func(a *Agent) {
		a.memMgr = manager
	}
}

func WithPromptContext(instructions, memoryText string) Option {
	return func(a *Agent) {
		a.instructionText = instructions
		a.memoryText = memoryText
	}
}

func WithSkillCatalog(fn func() []prompt.SkillCatalogItem) Option {
	return func(a *Agent) {
		a.skillCatalog = fn
	}
}

func WithActiveSkills(fn func() []prompt.ActiveSkillEntry) Option {
	return func(a *Agent) {
		a.activeSkills = fn
	}
}

func WithFilteredRegistry(allowed []string) Option {
	return func(a *Agent) {
		a.allowedTools = append([]string(nil), allowed...)
	}
}

func WithHookEngine(engine *hook.Engine) Option {
	return func(a *Agent) {
		a.hookEngine = engine
	}
}

func WithSystemPrompt(text string) Option {
	return func(a *Agent) {
		a.systemPrompt = text
	}
}

func WithMaxTurns(n int) Option {
	return func(a *Agent) {
		if n > 0 {
			a.maxTurns = n
		}
	}
}

func WithPermissionMode(mode permission.Mode) Option {
	return func(a *Agent) {
		a.permissionMode = mode
		a.permissionSet = true
	}
}

func WithDontAsk(enabled bool) Option {
	return func(a *Agent) {
		a.dontAsk = enabled
	}
}

func WithApprovalUpgrader(fn ApprovalUpgrader) Option {
	return func(a *Agent) {
		a.approvalUpgrade = fn
	}
}

func WithProvider(provider llm.Provider) Option {
	return func(a *Agent) {
		a.provider = provider
	}
}
