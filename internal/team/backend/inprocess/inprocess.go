package inprocess

import (
	"context"
	"fmt"

	"tilcode/internal/agent"
	"tilcode/internal/conversation"
	"tilcode/internal/task"
	"tilcode/internal/team"
	"tilcode/internal/team/backend"
)

type Backend struct {
	TaskMgr *task.Manager
}

func New(taskMgr *task.Manager) *Backend {
	return &Backend{TaskMgr: taskMgr}
}

func (b *Backend) Type() team.BackendType { return team.BackendInProcess }

func (b *Backend) Spawn(ctx context.Context, req backend.SpawnRequest) (string, string, error) {
	if b == nil || b.TaskMgr == nil {
		return "", "", fmt.Errorf("task manager is not configured")
	}
	ag, ok := req.SubAgent.(*agent.Agent)
	if !ok || ag == nil {
		return "", "", fmt.Errorf("subagent is not configured")
	}
	conv, ok := req.Conv.(*conversation.Conversation)
	if !ok || conv == nil {
		return "", "", fmt.Errorf("conversation is not configured")
	}
	id := b.TaskMgr.Launch(ctx, ag, conv, req.MemberName, req.InitialPrompt)
	return "", id, nil
}

func (b *Backend) Wake(ctx context.Context, paneID, agentID string) error {
	return nil
}

func (b *Backend) Kill(ctx context.Context, paneID, agentID string) error {
	if b == nil || b.TaskMgr == nil {
		return nil
	}
	b.TaskMgr.Stop(agentID)
	return nil
}
