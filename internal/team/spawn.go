package team

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"tilcode/internal/agent"
	"tilcode/internal/team/mailbox"
	"tilcode/internal/tool"
)

func (m *Manager) SpawnTeammate(ctx context.Context, req agent.TeamSpawnRequest) (string, error) {
	if m == nil {
		return "", ErrTeamManagerNotInitialized
	}
	if m.IsTeammateContext(ctx) {
		return "", ErrInProcessTeammateNoSpawn
	}
	if m.wtMgr == nil {
		return "", fmt.Errorf("worktree manager is not configured")
	}
	team, ok := m.Get(req.TeamName)
	if !ok {
		return "", ErrTeamNotFound
	}
	if req.SubAgent == nil || req.Conv == nil || m.taskMgr == nil {
		return "", fmt.Errorf("team spawn requires an in-process subagent")
	}
	member := memberNameFallback(req.MemberName)
	wtName := "team-" + team.SanitizedName + "/" + member
	wt, err := m.wtMgr.Create(ctx, wtName, "HEAD", false)
	if err != nil {
		return "", err
	}
	sessionDir := filepath.Join(m.projectRoot, ".tilcode", "sessions", "team-"+team.SanitizedName+"-"+member+"-"+fmt.Sprint(time.Now().UnixNano()))
	if err := os.MkdirAll(sessionDir, 0o755); err != nil {
		return "", err
	}
	box, err := mailbox.New(team.MailboxDir)
	if err != nil {
		return "", err
	}
	tc := &agent.TeammateContext{
		TeamName:   team.SanitizedName,
		MemberName: member,
		MailboxDir: team.MailboxDir,
	}
	tc.ReadUnread = func() ([]int, []agent.IncomingMessage, error) {
		indices, msgs, err := box.ReadUnread(tc.AgentID)
		if err != nil {
			return nil, nil, err
		}
		out := make([]agent.IncomingMessage, 0, len(msgs))
		for _, msg := range msgs {
			out = append(out, agent.IncomingMessage{
				From:    msg.From,
				To:      msg.To,
				Type:    string(msg.Type),
				Summary: msg.Summary,
				Content: msg.Content,
				Payload: msg.Payload,
			})
		}
		return indices, out, nil
	}
	tc.MarkRead = func(indices []int) error {
		return box.MarkRead(tc.AgentID, indices)
	}
	if team.Backend != BackendInProcess {
		agentID := randomAgentID()
		if err := box.Write(agentID, mailbox.Message{
			From:    team.LeadAgentID,
			To:      agentID,
			Type:    mailbox.TypeText,
			Summary: truncateForSummary(req.Prompt),
			Content: req.Prompt,
		}); err != nil {
			return "", err
		}
		paneID, err := spawnPaneBackend(ctx, team.Backend, paneSpawnRequest{
			TeamName:         team.SanitizedName,
			MemberName:       member,
			AgentID:          agentID,
			WorktreePath:     wt.Path,
			SessionDir:       sessionDir,
			AgentType:        req.AgentType,
			Model:            req.Model,
			PlanModeRequired: req.PlanModeRequired,
		})
		if err != nil {
			return "", err
		}
		if m.registry != nil {
			m.registry.Register(member, agentID)
		}
		info := &TeammateInfo{
			Name:             member,
			AgentID:          agentID,
			AgentType:        req.AgentType,
			Model:            req.Model,
			WorktreePath:     wt.Path,
			Branch:           wt.Branch,
			BackendType:      team.Backend,
			PaneID:           paneID,
			IsActive:         activeBool(),
			PlanModeRequired: req.PlanModeRequired,
			SessionDir:       sessionDir,
		}
		if err := team.AddMember(info); err != nil {
			return "", err
		}
		raw, _ := json.Marshal(map[string]any{
			"member_name": member,
			"agent_id":    agentID,
			"worktree":    wt.Path,
			"backend":     team.Backend,
			"pane_id":     paneID,
		})
		return string(raw), nil
	}

	taskText := buildTeamContextReminder(team, member, "") + "\n\n" + req.Prompt
	runCtx := tool.WithCwd(ctx, wt.Path)
	runCtx = agent.WithTeammateContext(runCtx, tc)
	taskID := m.taskMgr.Launch(runCtx, req.SubAgent, req.Conv, member, taskText)
	tc.AgentID = taskID
	if m.registry != nil {
		m.registry.Register(member, taskID)
	}
	info := &TeammateInfo{
		Name:             member,
		AgentID:          taskID,
		AgentType:        req.AgentType,
		Model:            req.Model,
		WorktreePath:     wt.Path,
		Branch:           wt.Branch,
		BackendType:      BackendInProcess,
		IsActive:         activeBool(),
		PlanModeRequired: req.PlanModeRequired,
		SessionDir:       sessionDir,
	}
	if err := team.AddMember(info); err != nil {
		return "", err
	}
	result := map[string]any{
		"member_name": member,
		"agent_id":    taskID,
		"worktree":    wt.Path,
		"backend":     BackendInProcess,
		"pane_id":     "",
	}
	raw, _ := json.Marshal(result)
	return string(raw), nil
}

func (m *Manager) IsTeammateContext(ctx context.Context) bool {
	_, ok := agent.TeammateContextFromCtx(ctx)
	return ok
}

func (m *Manager) HandleTaskDone(agentID string) {
	if m == nil || strings.TrimSpace(agentID) == "" {
		return
	}
	team, mem, ok := m.TeamForAgent(agentID)
	if !ok || mem == nil || mem.Name == "lead" {
		return
	}
	_ = team.SetMemberActive(mem.Name, false)
	box, err := mailbox.New(team.MailboxDir)
	if err == nil {
		_ = box.Write(team.LeadAgentID, mailbox.Message{
			From:    mem.AgentID,
			To:      team.LeadAgentID,
			Type:    mailbox.TypeText,
			Summary: mem.Name + " idle",
			Content: mem.Name + " finished and is idle.",
		})
	}
}

func buildTeamContextReminder(team *Team, member, agentID string) string {
	return fmt.Sprintf(`<team-context>
team: %s
member: %s
agent_id: %s
Use TaskCreate/TaskList/TaskUpdate for shared work and SendMessage to report progress. Text-only replies are not visible to teammates.
</team-context>`, team.SanitizedName, member, agentID)
}

func teamSystemPromptSuffix() string {
	return `

IMPORTANT: You are running as an agent in a team.
Just writing a response in text is not visible to others on your team - you MUST use the SendMessage tool to report status, blockers, and final results.`
}

type paneSpawnRequest struct {
	TeamName         string
	MemberName       string
	AgentID          string
	WorktreePath     string
	SessionDir       string
	AgentType        string
	Model            string
	PlanModeRequired bool
}

func spawnPaneBackend(ctx context.Context, typ BackendType, req paneSpawnRequest) (string, error) {
	cmdline := buildMemberCommand("tilcode", req)
	var cmd *exec.Cmd
	switch typ {
	case BackendTmux:
		if os.Getenv("TMUX") != "" {
			cmd = exec.CommandContext(ctx, "tmux", "split-window", "-h", "-P", "-F", "#{pane_id}", "--", cmdline)
		} else {
			cmd = exec.CommandContext(ctx, "tmux", "new-session", "-d", "-P", "-F", "#{pane_id}", "--", cmdline)
		}
	case BackendIterm2:
		cmd = exec.CommandContext(ctx, "it2", "split", "--new-pane", "--command", cmdline)
	default:
		return "", fmt.Errorf("unsupported pane backend: %s", typ)
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%s spawn failed: %w: %s", typ, err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(stdout.String()), nil
}

func wakePaneBackend(ctx context.Context, typ BackendType, paneID string) error {
	if strings.TrimSpace(paneID) == "" {
		return nil
	}
	switch typ {
	case BackendTmux:
		return exec.CommandContext(ctx, "tmux", "send-keys", "-t", paneID, "", "Enter").Run()
	case BackendIterm2:
		return exec.CommandContext(ctx, "it2", "send-text", "--pane", paneID, "").Run()
	default:
		return nil
	}
}

func buildMemberCommand(binary string, req paneSpawnRequest) string {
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

func randomAgentID() string {
	var b [7]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("agent-%d", time.Now().UnixNano())
	}
	return "agent-" + hex.EncodeToString(b[:])
}

func truncateForSummary(text string) string {
	fields := strings.Fields(text)
	if len(fields) == 0 {
		return "initial task"
	}
	if len(fields) > 10 {
		fields = fields[:10]
	}
	return strings.Join(fields, " ")
}
