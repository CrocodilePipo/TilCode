package tui

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"tilcode/internal/team"
)

func isTeamSlash(input string) bool {
	text := strings.TrimSpace(input)
	return text == "/team" || strings.HasPrefix(text, "/team ")
}

func (m *Model) handleTeamSlash(input string) {
	if m.teamMgr == nil {
		m.Error("Team 功能未启用。")
		return
	}
	fields := strings.Fields(strings.TrimSpace(input))
	if len(fields) < 2 {
		m.Println("Usage: /team list | info <name> | delete <name> [--force] | kill <member>")
		return
	}
	switch fields[1] {
	case "list":
		items := m.teamMgr.List()
		if len(items) == 0 {
			m.Println("暂无 Team。")
			return
		}
		lines := []string{"Teams"}
		for _, t := range items {
			lines = append(lines, fmt.Sprintf("%s  %s  members=%d  backend=%s", t.SanitizedName, t.ConfigPath, len(t.Members), t.Backend))
		}
		m.Println(strings.Join(lines, "\n"))
	case "info":
		if len(fields) < 3 {
			m.Error("用法: /team info <name>")
			return
		}
		t, ok := m.teamMgr.Get(fields[2])
		if !ok {
			m.Error(team.ErrTeamNotFound.Error())
			return
		}
		lines := []string{fmt.Sprintf("Team %s (%s)", t.Name, t.SanitizedName), "config: " + t.ConfigPath}
		for _, mem := range t.Members {
			if mem == nil {
				continue
			}
			active := "unknown"
			if mem.IsActive != nil {
				active = fmt.Sprint(*mem.IsActive)
			}
			lines = append(lines, fmt.Sprintf("- %s  id=%s  active=%s  worktree=%s", mem.Name, mem.AgentID, active, mem.WorktreePath))
		}
		m.Println(strings.Join(lines, "\n"))
	case "delete":
		if len(fields) < 3 {
			m.Error("用法: /team delete <name> [--force]")
			return
		}
		if err := m.teamMgr.Delete(context.Background(), fields[2], hasFlag(fields[3:], "--force")); err != nil {
			if errors.Is(err, team.ErrTeamHasActiveMembers) {
				m.Error("Team 仍有活跃成员；确认删除请加 --force。")
				return
			}
			m.Error(err.Error())
			return
		}
		m.Println("已删除 Team: " + fields[2])
	case "kill":
		m.Error("/team kill 暂未接入独立 pane 后端；in-process 队员请用 TaskStop。")
	default:
		m.Error("未知 team 子命令: " + fields[1])
	}
}
