package task

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sort"
	"sync"
	"sync/atomic"
	"time"

	"tilcode/internal/agent"
	"tilcode/internal/conversation"
	"tilcode/internal/permission"
	"tilcode/internal/team/registry"
)

type Status string

const (
	StatusRunning   Status = "running"
	StatusCompleted Status = "completed"
	StatusFailed    Status = "failed"
	StatusCancelled Status = "cancelled"
)

var (
	ErrTaskNotFound = errors.New("task not found")
	ErrTaskBusy     = errors.New("task is not completed")
)

type Usage struct {
	Input      int64 `json:"input"`
	Output     int64 `json:"output"`
	CacheWrite int64 `json:"cache_write"`
	CacheRead  int64 `json:"cache_read"`
}

type BackgroundTask struct {
	ID           string                     `json:"id"`
	Name         string                     `json:"name,omitempty"`
	SubAgent     *agent.Agent               `json:"-"`
	Conv         *conversation.Conversation `json:"-"`
	Task         string                     `json:"task"`
	Status       Status                     `json:"status"`
	Result       string                     `json:"result,omitempty"`
	Err          string                     `json:"err,omitempty"`
	StartTime    time.Time                  `json:"start_time"`
	EndTime      time.Time                  `json:"end_time,omitempty"`
	Cancel       context.CancelFunc         `json:"-"`
	Usage        Usage                      `json:"usage"`
	ToolCount    int                        `json:"tool_count"`
	LastActivity string                     `json:"last_activity,omitempty"`
}

type Manager struct {
	mu      sync.Mutex
	tasks   map[string]*BackgroundTask
	byName  map[string]string
	done    chan string
	nameReg *registry.AgentNameRegistry
	onDone  []func(string)
	counter int64
}

func NewManager() *Manager {
	return &Manager{
		tasks:  map[string]*BackgroundTask{},
		byName: map[string]string{},
		done:   make(chan string, 32),
	}
}

func (m *Manager) Launch(parentCtx context.Context, ag *agent.Agent, conv *conversation.Conversation, name, taskText string) string {
	id := m.nextID()
	ctx, cancel := context.WithCancel(parentCtx)
	bt := &BackgroundTask{
		ID:        id,
		Name:      name,
		SubAgent:  ag,
		Conv:      conv,
		Task:      taskText,
		Status:    StatusRunning,
		StartTime: time.Now(),
		Cancel:    cancel,
	}
	m.store(bt)
	if m.nameReg != nil && name != "" {
		m.nameReg.Register(name, id)
	}
	go m.run(ctx, bt, taskText)
	return id
}

func (m *Manager) AdoptRunning(parentCtx context.Context, ag *agent.Agent, conv *conversation.Conversation, name string, ev <-chan agent.Event, cancel context.CancelFunc, partial *agent.PartialState) string {
	id := m.nextID()
	bt := &BackgroundTask{
		ID:        id,
		Name:      name,
		SubAgent:  ag,
		Conv:      conv,
		Status:    StatusRunning,
		StartTime: time.Now(),
		Cancel:    cancel,
	}
	if partial != nil {
		bt.Result = partial.Result
		bt.ToolCount = partial.ToolCount
		bt.LastActivity = partial.LastActivity
	}
	m.store(bt)
	go func() {
		for event := range ev {
			applyEvent(bt, event)
			if event.Err != nil {
				bt.Status = StatusFailed
				bt.Err = event.Err.Error()
			}
			if event.Done && bt.Status == StatusRunning {
				bt.Status = StatusCompleted
			}
		}
		bt.EndTime = time.Now()
		m.notifyDone(id)
	}()
	return id
}

func (m *Manager) SendMessage(parentCtx context.Context, name, message string) (string, error) {
	m.mu.Lock()
	id := m.byName[name]
	if m.nameReg != nil {
		if resolved, ok := m.nameReg.Resolve(name); ok {
			id = resolved
		}
	}
	bt := m.tasks[id]
	if bt == nil {
		m.mu.Unlock()
		return "", ErrTaskNotFound
	}
	if bt.Status != StatusCompleted {
		m.mu.Unlock()
		return "", ErrTaskBusy
	}
	bt.Status = StatusRunning
	bt.Result = ""
	bt.Err = ""
	bt.StartTime = time.Now()
	bt.EndTime = time.Time{}
	ctx, cancel := context.WithCancel(parentCtx)
	bt.Cancel = cancel
	conv := bt.Conv
	m.mu.Unlock()
	if conv != nil {
		conv.AddUser(message)
	}
	go m.run(ctx, bt, "")
	return id, nil
}

func (m *Manager) Stop(id string) bool {
	bt, ok := m.Get(id)
	if !ok {
		return false
	}
	if bt.Cancel != nil {
		bt.Cancel()
	}
	return true
}

func (m *Manager) UpgradeApproval(ctx context.Context, req *agent.ApprovalRequest) (permission.Outcome, bool) {
	return permission.OutcomeDenyOnce, false
}

func (m *Manager) Get(id string) (*BackgroundTask, bool) {
	if m == nil {
		return nil, false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	bt, ok := m.tasks[id]
	if !ok {
		return nil, false
	}
	return cloneTask(bt), true
}

func (m *Manager) List() []*BackgroundTask {
	if m == nil {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]*BackgroundTask, 0, len(m.tasks))
	for _, bt := range m.tasks {
		out = append(out, cloneTask(bt))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].StartTime.Before(out[j].StartTime) })
	return out
}

func (m *Manager) SubscribeDone() <-chan string {
	if m == nil {
		ch := make(chan string)
		close(ch)
		return ch
	}
	return m.done
}

func (m *Manager) SetNameRegistry(reg *registry.AgentNameRegistry) {
	if m == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nameReg = reg
}

func (m *Manager) OnTaskDone(fn func(string)) {
	if m == nil || fn == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.onDone = append(m.onDone, fn)
}

func (m *Manager) nextID() string {
	n := atomic.AddInt64(&m.counter, 1)
	return fmt.Sprintf("task_%08x", uint32(time.Now().UnixNano()^n))
}

func (m *Manager) store(bt *BackgroundTask) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.tasks[bt.ID] = bt
	if bt.Name != "" {
		m.byName[bt.Name] = bt.ID
	}
}

func (m *Manager) run(ctx context.Context, bt *BackgroundTask, taskText string) {
	defer func() {
		if r := recover(); r != nil {
			bt.Status = StatusFailed
			bt.Err = fmt.Sprintf("subagent panic: %v", r)
			bt.EndTime = time.Now()
		}
		m.notifyDone(bt.ID)
	}()
	events := make(chan agent.Event, 32)
	doneAgg := make(chan struct{})
	go func() {
		defer close(doneAgg)
		for event := range events {
			applyEvent(bt, event)
		}
	}()
	text, err := bt.SubAgent.RunToCompletion(ctx, bt.Conv, taskText, events)
	close(events)
	<-doneAgg
	bt.EndTime = time.Now()
	if err != nil {
		if errors.Is(err, context.Canceled) {
			bt.Status = StatusCancelled
		} else {
			bt.Status = StatusFailed
			bt.Err = err.Error()
			bt.Result = text
		}
		return
	}
	bt.Status = StatusCompleted
	bt.Result = text
}

func applyEvent(bt *BackgroundTask, event agent.Event) {
	if bt == nil {
		return
	}
	if event.Tool != nil && event.Tool.Phase == agent.PhaseStart {
		bt.ToolCount++
		bt.LastActivity = event.Tool.Name
	}
	if event.Text != "" {
		bt.Result += event.Text
	}
	if event.Usage != nil {
		bt.Usage.Input += event.Usage.Input
		bt.Usage.Output += event.Usage.Output
		bt.Usage.CacheWrite += event.Usage.CacheWrite
		bt.Usage.CacheRead += event.Usage.CacheRead
	}
}

func (m *Manager) notifyDone(id string) {
	select {
	case m.done <- id:
	default:
		fmt.Fprintf(os.Stderr, "task manager: done channel full, dropping notification for %s\n", id)
	}
	m.mu.Lock()
	callbacks := append([]func(string){}, m.onDone...)
	m.mu.Unlock()
	for _, fn := range callbacks {
		fn(id)
	}
}

func cloneTask(bt *BackgroundTask) *BackgroundTask {
	if bt == nil {
		return nil
	}
	cp := *bt
	return &cp
}
