package iterm2

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"

	"tilcode/internal/team"
	"tilcode/internal/team/backend"
	"tilcode/internal/team/backend/tmux"
)

type Backend struct {
	Binary string
}

func New() *Backend {
	return &Backend{Binary: "tilcode"}
}

func (b *Backend) Type() team.BackendType { return team.BackendIterm2 }

func (b *Backend) Spawn(ctx context.Context, req backend.SpawnRequest) (string, string, error) {
	cmdline := tmux.BuildMemberCommand(b.Binary, req)
	cmd := exec.CommandContext(ctx, "it2", "split", "--new-pane", "--command", cmdline)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", req.AgentID, fmt.Errorf("iterm2 spawn failed: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(stdout.String()), req.AgentID, nil
}

func (b *Backend) Wake(ctx context.Context, paneID, agentID string) error {
	if paneID == "" {
		return nil
	}
	return exec.CommandContext(ctx, "it2", "send-text", "--pane", paneID, "").Run()
}

func (b *Backend) Kill(ctx context.Context, paneID, agentID string) error {
	if paneID == "" {
		return nil
	}
	_ = exec.CommandContext(ctx, "it2", "close-pane", "--pane", paneID).Run()
	return nil
}
