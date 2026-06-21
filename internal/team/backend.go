package team

import (
	"context"
	"os"
	"os/exec"
)

type Backend interface {
	Type() BackendType
	Spawn(ctx context.Context, req SpawnRequest) (paneID, agentID string, err error)
	Wake(ctx context.Context, paneID, agentID string) error
	Kill(ctx context.Context, paneID, agentID string) error
}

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

func DetectBackend() BackendType {
	if os.Getenv("TMUX") != "" {
		return BackendTmux
	}
	if os.Getenv("TERM_PROGRAM") == "iTerm.app" {
		if _, err := exec.LookPath("it2"); err == nil {
			return BackendIterm2
		}
	}
	if _, err := exec.LookPath("tmux"); err == nil {
		return BackendTmux
	}
	return BackendInProcess
}
