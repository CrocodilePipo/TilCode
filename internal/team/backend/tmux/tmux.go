package tmux

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"tilcode/internal/team"
	"tilcode/internal/team/backend"
)

type Backend struct {
	Binary string
}

func New() *Backend {
	return &Backend{Binary: "tilcode"}
}

func (b *Backend) Type() team.BackendType { return team.BackendTmux }

func (b *Backend) Spawn(ctx context.Context, req backend.SpawnRequest) (string, string, error) {
	cmdline := BuildMemberCommand(b.Binary, req)
	var cmd *exec.Cmd
	if os.Getenv("TMUX") != "" {
		cmd = exec.CommandContext(ctx, "tmux", "split-window", "-h", "-P", "-F", "#{pane_id}", "--", cmdline)
	} else {
		cmd = exec.CommandContext(ctx, "tmux", "new-session", "-d", "-P", "-F", "#{pane_id}", "--", cmdline)
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", req.AgentID, fmt.Errorf("tmux spawn failed: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(stdout.String()), req.AgentID, nil
}

func (b *Backend) Wake(ctx context.Context, paneID, agentID string) error {
	if strings.TrimSpace(paneID) == "" {
		return nil
	}
	return exec.CommandContext(ctx, "tmux", "send-keys", "-t", paneID, "", "Enter").Run()
}

func (b *Backend) Kill(ctx context.Context, paneID, agentID string) error {
	if strings.TrimSpace(paneID) == "" {
		return nil
	}
	_ = exec.CommandContext(ctx, "tmux", "kill-pane", "-t", paneID).Run()
	return nil
}

func BuildMemberCommand(binary string, req backend.SpawnRequest) string {
	if strings.TrimSpace(binary) == "" {
		binary = "tilcode"
	}
	args := []string{
		binary,
		"--team-member",
		"--team", req.TeamName,
		"--member", req.MemberName,
		"--agent-id", req.AgentID,
		"--session-dir", req.SessionDir,
		"--worktree", req.WorktreePath,
	}
	if req.AgentType != "" {
		args = append(args, "--agent-type", req.AgentType)
	}
	if req.Model != "" {
		args = append(args, "--model", req.Model)
	}
	if req.PlanModeRequired {
		args = append(args, "--plan-mode")
	}
	quoted := make([]string, len(args))
	for i, arg := range args {
		quoted[i] = shellQuote(arg)
	}
	return strings.Join(quoted, " ")
}

func shellQuote(s string) string {
	if s == "" {
		return "''"
	}
	if !strings.ContainsAny(s, " \t\n'\"\\") {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'"
}
