package tui

import (
	"context"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"tilcode/internal/agent"
	"tilcode/internal/llm"
	"tilcode/internal/memory"
	"tilcode/internal/permission"
	"tilcode/internal/tool"
)

func TestShiftTabCyclesPermissionModes(t *testing.T) {
	m := New(nil, "test", tool.NewDefaultRegistry(), nil)
	msg := tea.KeyPressMsg(tea.Key{Code: tea.KeyTab, Mod: tea.ModShift})

	want := []permission.Mode{
		permission.ModeAcceptEdits,
		permission.ModePlan,
		permission.ModeBypass,
		permission.ModeDefault,
	}
	for _, mode := range want {
		next, _ := m.Update(msg)
		m = next.(Model)
		if m.mode != mode {
			t.Fatalf("mode = %v, want %v", m.mode, mode)
		}
		if m.state != stateIdle {
			t.Fatalf("state = %v, want idle", m.state)
		}
	}
}

func TestWindowSizeBeforeResumeListDoesNotPanic(t *testing.T) {
	m := New(nil, "test", tool.NewDefaultRegistry(), nil)
	next, cmd := m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	m = next.(Model)
	if cmd != nil {
		t.Fatal("window resize should not emit a command")
	}
	if m.width != 120 || m.height != 30 {
		t.Fatalf("size = %dx%d", m.width, m.height)
	}
}

func TestTextCommandsSwitchPermissionModes(t *testing.T) {
	m := New(nil, "test", tool.NewDefaultRegistry(), nil)
	cases := []struct {
		input string
		want  permission.Mode
	}{
		{"切换到Accept Edits模式", permission.ModeAcceptEdits},
		{"切换到bypass permissions模式", permission.ModeBypass},
		{"/mode default", permission.ModeDefault},
		{"进入计划模式", permission.ModePlan},
	}
	for _, tc := range cases {
		m.textarea.SetValue(tc.input)
		next, cmd := m.updateIdle(tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter}))
		m = next.(Model)
		if cmd == nil {
			t.Fatalf("%q should return a notice command", tc.input)
		}
		if m.mode != tc.want {
			t.Fatalf("%q mode = %v, want %v", tc.input, m.mode, tc.want)
		}
		if m.textarea.Value() != "" {
			t.Fatalf("%q should clear textarea", tc.input)
		}
	}
}

func TestNaturalLanguagePlanDoesNotSwitchMode(t *testing.T) {
	if mode, ok := parseModeCommand("开两个子Agent分别给电商系统做个实施计划、给外卖系统做个实施计划"); ok {
		t.Fatalf("natural language should not switch mode, got %v", mode)
	}
	if mode, ok := parseModeCommand("make an implementation plan for ecommerce"); ok {
		t.Fatalf("natural language should not switch mode, got %v", mode)
	}
}

func TestMemoryCommandIsRegistered(t *testing.T) {
	m := New(nil, "test", tool.NewDefaultRegistry(), nil)
	m.memMgr = memory.NewManager(t.TempDir(), t.TempDir(), nil, "")
	m.textarea.SetValue("/memory")
	next, cmd := m.updateIdle(tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter}))
	m = next.(Model)
	if cmd == nil {
		t.Fatal("/memory should return a command")
	}
	if m.textarea.Value() != "" {
		t.Fatalf("textarea should be cleared, got %q", m.textarea.Value())
	}
}

func TestResumeCommandEntersResumingState(t *testing.T) {
	m := New(nil, "test", tool.NewDefaultRegistry(), nil)
	m.sessionsDir = t.TempDir()
	m.textarea.SetValue("/resume")

	next, cmd := m.updateIdle(tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter}))
	m = next.(Model)
	if cmd == nil {
		t.Fatal("/resume should return a load command")
	}
	if m.state != stateResuming {
		t.Fatalf("state = %v, want resuming", m.state)
	}
	msg := cmd()
	next, _ = m.Update(msg)
	m = next.(Model)
	if m.state != stateResuming {
		t.Fatalf("state after list load = %v, want resuming", m.state)
	}
}

func TestApprovalStateSendsOutcomes(t *testing.T) {
	m := New(nil, "test", tool.NewDefaultRegistry(), nil)
	m.state = stateStreaming
	events := make(chan agent.Event)
	close(events)
	m.events = events
	respond := make(chan permission.Outcome, 1)
	next, cmd := m.updateStreaming(streamMsg{Approval: &agent.ApprovalRequest{
		Name:    "write_file",
		Args:    "{}",
		Reason:  "default mode requires approval",
		Respond: respond,
	}})
	m = next.(Model)
	if cmd != nil {
		t.Fatal("approval event should pause event pumping")
	}
	if m.state != stateApproving || m.pending == nil || m.approveCursor != 0 {
		t.Fatalf("bad approving state: %+v", m)
	}

	next, _ = m.updateApproving(tea.KeyPressMsg(tea.Key{Code: tea.KeyDown}))
	m = next.(Model)
	if m.approveCursor != 1 {
		t.Fatalf("cursor = %d, want 1", m.approveCursor)
	}
	next, cmd = m.updateApproving(tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter}))
	m = next.(Model)
	if cmd == nil {
		t.Fatal("expected outcome command")
	}
	runCmd(cmd)
	if got := <-respond; got != permission.OutcomeAllowForever {
		t.Fatalf("outcome = %v, want allow forever", got)
	}
	if m.state != stateStreaming || m.pending != nil {
		t.Fatalf("approval should return to streaming, got state=%v pending=%v", m.state, m.pending)
	}
}

func runCmd(cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	msg := cmd()
	if batch, ok := msg.(tea.BatchMsg); ok {
		for _, child := range batch {
			if child != nil {
				_ = child()
			}
		}
	}
}

func TestApprovalEscCancelsTurnWithoutQuit(t *testing.T) {
	m := New(nil, "test", tool.NewDefaultRegistry(), nil)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cancelled := false
	turnCtx, turnCancel := context.WithCancel(ctx)
	m.turnCancel = func() {
		cancelled = true
		turnCancel()
	}
	m.state = stateApproving
	m.pending = &agent.ApprovalRequest{Respond: make(chan permission.Outcome, 1)}

	next, cmd := m.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyEsc}))
	m = next.(Model)
	if cmd != nil {
		t.Fatal("esc in approving state should not quit")
	}
	if !cancelled {
		t.Fatal("turn was not cancelled")
	}
	if got := <-m.pending.Respond; got != permission.OutcomeDenyOnce {
		t.Fatalf("fallback outcome = %v, want deny once", got)
	}
	select {
	case <-turnCtx.Done():
	default:
		t.Fatal("turn context was not cancelled")
	}
}

func TestCompactCommandStartsImmediately(t *testing.T) {
	m := New(nil, "test", tool.NewDefaultRegistry(), nil)
	m.provider = tuiFakeProvider{}
	m.textarea.SetValue("/compact")

	next, cmd := m.updateIdle(tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter}))
	m = next.(Model)
	if cmd == nil {
		t.Fatal("/compact should return a command")
	}
	if m.state != stateCompacting {
		t.Fatalf("state = %v, want compacting", m.state)
	}
	if m.textarea.Value() != "" {
		t.Fatalf("textarea should be cleared, got %q", m.textarea.Value())
	}
	if m.turnCancel == nil {
		t.Fatal("compact command should install a cancel function")
	}

	next, _ = m.updateCompacting(compactCommandMsg{event: &agent.CompactEvent{Before: 10, After: 5}})
	m = next.(Model)
	if m.state != stateIdle || m.turnCancel != nil {
		t.Fatalf("compact completion should return idle, state=%v cancel=%v", m.state, m.turnCancel)
	}
}

func TestCompactEscCancelsWithoutQuit(t *testing.T) {
	m := New(nil, "test", tool.NewDefaultRegistry(), nil)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cancelled := false
	compactCtx, compactCancel := context.WithCancel(ctx)
	m.turnCancel = func() {
		cancelled = true
		compactCancel()
	}
	m.state = stateCompacting

	next, cmd := m.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyEsc}))
	m = next.(Model)
	if cmd != nil {
		t.Fatal("esc in compacting state should not quit")
	}
	if !cancelled {
		t.Fatal("compact was not cancelled")
	}
	select {
	case <-compactCtx.Done():
	default:
		t.Fatal("compact context was not cancelled")
	}
	if m.state != stateCompacting {
		t.Fatalf("state = %v, want compacting until result arrives", m.state)
	}
}

func TestStatusBarShowsModeNotProviderName(t *testing.T) {
	m := New(nil, "test", tool.NewDefaultRegistry(), nil)
	m.width = 80
	m.mode = permission.ModeBypass
	got := m.statusBar()
	if !strings.Contains(got, "BYPASS") {
		t.Fatalf("status bar missing mode: %q", got)
	}
	if strings.Contains(got, "DeepSeek") {
		t.Fatalf("status bar should not show provider name: %q", got)
	}
}

type tuiFakeProvider struct{}

func (tuiFakeProvider) Name() string  { return "fake" }
func (tuiFakeProvider) Model() string { return "fake-model" }

func (tuiFakeProvider) Stream(ctx context.Context, req llm.Request) <-chan llm.StreamEvent {
	ch := make(chan llm.StreamEvent, 1)
	ch <- llm.StreamEvent{Text: "<summary>ok</summary>", Done: true}
	close(ch)
	return ch
}
