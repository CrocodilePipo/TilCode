package backend

import (
	"context"

	"tilcode/internal/team"
)

type SpawnRequest struct {
	TeamName         string
	MemberName       string
	AgentID          string
	WorktreePath     string
	SessionDir       string
	AgentType        string
	Model            string
	InitialPrompt    string
	PlanModeRequired bool
	SubAgent         any
	Conv             any
}

type Backend interface {
	Type() team.BackendType
	Spawn(ctx context.Context, req SpawnRequest) (paneID, agentID string, err error)
	Wake(ctx context.Context, paneID, agentID string) error
	Kill(ctx context.Context, paneID, agentID string) error
}

func Detect() team.BackendType {
	return team.DetectBackend()
}
