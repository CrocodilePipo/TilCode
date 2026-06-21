package team

import (
	"context"
	"errors"
	"fmt"

	"tilcode/internal/agent"
	"tilcode/internal/task"
	"tilcode/internal/team/mailbox"
)

type MessageRequest struct {
	FromAgentID string
	FromName    string
	To          string
	Summary     string
	Content     string
	Type        mailbox.MessageType
	Payload     map[string]any
}

func (m *Manager) SendTeamMessage(ctx context.Context, req MessageRequest) ([]string, error) {
	if m == nil {
		return nil, ErrTeamManagerNotInitialized
	}
	if req.Type == "" {
		req.Type = mailbox.TypeText
	}
	fromID := req.FromAgentID
	fromName := req.FromName
	if tc, ok := agent.TeammateContextFromCtx(ctx); ok {
		fromID = tc.AgentID
		fromName = tc.MemberName
	}
	if fromID == "" {
		fromID = "lead"
	}
	if fromName == "" {
		fromName = fromID
	}
	var delivered []string
	if req.To == "*" {
		team, _, ok := m.TeamForAgent(fromID)
		if !ok {
			return nil, ErrTeamContextRequired
		}
		for _, mem := range team.Members {
			if mem == nil || mem.AgentID == fromID {
				continue
			}
			if err := m.deliverTeamMessage(ctx, team, mem, fromID, fromName, req); err != nil {
				return nil, err
			}
			delivered = append(delivered, mem.AgentID)
		}
		return delivered, nil
	}
	targetID := req.To
	if m.registry != nil {
		if resolved, ok := m.registry.Resolve(req.To); ok {
			targetID = resolved
		}
	}
	team, _, ok := m.TeamForAgent(targetID)
	if !ok {
		return nil, fmt.Errorf("team target not found: %s", req.To)
	}
	mem, ok := team.MemberByAgentID(targetID)
	if !ok {
		return nil, fmt.Errorf("team target not found: %s", req.To)
	}
	if err := m.deliverTeamMessage(ctx, team, mem, fromID, fromName, req); err != nil {
		return nil, err
	}
	return []string{targetID}, nil
}

func (m *Manager) deliverTeamMessage(ctx context.Context, team *Team, mem *TeammateInfo, fromID, fromName string, req MessageRequest) error {
	if mem == nil {
		return fmt.Errorf("team target not found")
	}
	if err := writeTeamMessage(team, mem.AgentID, fromID, fromName, req); err != nil {
		return err
	}
	if mem.BackendType == BackendInProcess && mem.AgentID != "lead" && m.taskMgr != nil {
		_, err := m.taskMgr.SendMessage(ctx, mem.Name, req.Content)
		if err != nil && !errors.Is(err, task.ErrTaskBusy) && !errors.Is(err, task.ErrTaskNotFound) {
			return err
		}
	}
	if mem.BackendType == BackendTmux || mem.BackendType == BackendIterm2 {
		if err := wakePaneBackend(ctx, mem.BackendType, mem.PaneID); err != nil {
			return err
		}
	}
	return nil
}

func writeTeamMessage(team *Team, targetID, fromID, fromName string, req MessageRequest) error {
	box, err := mailbox.New(team.MailboxDir)
	if err != nil {
		return err
	}
	return box.Write(targetID, mailbox.Message{
		From:    fromID,
		To:      targetID,
		Type:    req.Type,
		Summary: req.Summary,
		Content: req.Content,
		Payload: req.Payload,
	})
}
