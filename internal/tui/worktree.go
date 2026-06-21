package tui

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"tilcode/internal/command"
	"tilcode/internal/worktree"
)

type worktreeAccessor struct {
	m *Model
}

func (m *Model) WorktreeAccessor() command.WorktreeAccessor {
	if m == nil || m.worktreeMgr == nil {
		return nil
	}
	return worktreeAccessor{m: m}
}

func (a worktreeAccessor) Create(name string) (command.WorktreeSummary, error) {
	wt, err := a.m.worktreeMgr.Create(context.Background(), name, "HEAD", true)
	return summarizeWorktree(wt, false), err
}

func (a worktreeAccessor) List() []command.WorktreeSummary {
	active := ""
	if s := a.m.worktreeMgr.CurrentSession(); s != nil {
		active = s.WorktreeName
	}
	items := a.m.worktreeMgr.List()
	out := make([]command.WorktreeSummary, 0, len(items))
	for _, wt := range items {
		out = append(out, summarizeWorktree(wt, wt.Name == active))
	}
	return out
}

func (a worktreeAccessor) Enter(name string) (command.WorktreeSummary, error) {
	s, err := a.m.worktreeMgr.Enter(context.Background(), name)
	if err != nil {
		return command.WorktreeSummary{}, err
	}
	a.m.activeCwd = s.WorktreePath
	for _, item := range a.m.worktreeMgr.List() {
		if item.Name == name {
			return summarizeWorktree(item, true), nil
		}
	}
	return command.WorktreeSummary{Name: name, Path: s.WorktreePath, Active: true}, nil
}

func (a worktreeAccessor) Exit(remove, discard bool) (command.WorktreeSummary, error) {
	s := a.m.worktreeMgr.CurrentSession()
	if s == nil {
		return command.WorktreeSummary{}, fmt.Errorf("当前没有进入任何 Worktree")
	}
	action := worktree.ExitKeep
	if remove {
		action = worktree.ExitRemove
	}
	report, err := a.m.worktreeMgr.Exit(context.Background(), s.WorktreeName, action, worktree.ExitOptions{DiscardChanges: discard})
	if err != nil {
		return command.WorktreeSummary{}, err
	}
	a.m.activeCwd = ""
	return command.WorktreeSummary{Name: s.WorktreeName, Path: report.Path, Branch: report.Branch}, nil
}

func (a worktreeAccessor) Remove(name string, discard bool) (command.WorktreeSummary, error) {
	report, err := a.m.worktreeMgr.Remove(context.Background(), name, worktree.ExitOptions{DiscardChanges: discard})
	if err != nil {
		return command.WorktreeSummary{}, err
	}
	if a.m.activeCwd == report.Path {
		a.m.activeCwd = ""
	}
	return command.WorktreeSummary{Name: name, Path: report.Path, Branch: report.Branch}, nil
}

func isWorktreeSlash(input string) bool {
	text := strings.TrimSpace(input)
	return text == "/worktree" || strings.HasPrefix(text, "/worktree ")
}

func (m *Model) handleWorktreeSlash(input string) {
	if m.worktreeMgr == nil {
		m.Error("Worktree 功能未启用：当前目录不是 git 仓库或初始化失败。")
		return
	}
	fields := strings.Fields(strings.TrimSpace(input))
	if len(fields) < 2 {
		m.Println("Usage: /worktree create <name> | list | enter <name> | exit [--remove] [--discard] | remove <name> [--discard]")
		return
	}
	ctx := context.Background()
	switch fields[1] {
	case "create":
		if len(fields) < 3 {
			m.Error("用法: /worktree create <name>")
			return
		}
		wt, err := m.worktreeMgr.Create(ctx, fields[2], "HEAD", true)
		if err != nil {
			m.Error(err.Error())
			return
		}
		m.Println(fmt.Sprintf("Worktree 已创建: %s (分支 %s)", wt.Path, wt.Branch))
	case "list":
		items := m.worktreeMgr.List()
		if len(items) == 0 {
			m.Println("暂无 Worktree。")
			return
		}
		active := ""
		if s := m.worktreeMgr.CurrentSession(); s != nil {
			active = s.WorktreeName
		}
		lines := []string{"Worktrees"}
		for _, wt := range items {
			flags := []string{}
			if wt.Name == active {
				flags = append(flags, "active")
			}
			if wt.Manual {
				flags = append(flags, "manual")
			}
			suffix := ""
			if len(flags) > 0 {
				suffix = " [" + strings.Join(flags, ",") + "]"
			}
			lines = append(lines, fmt.Sprintf("%s  %s  %s%s", wt.Name, wt.Path, wt.Branch, suffix))
		}
		m.Println(strings.Join(lines, "\n"))
	case "enter":
		if len(fields) < 3 {
			m.Error("用法: /worktree enter <name>")
			return
		}
		s, err := m.worktreeMgr.Enter(ctx, fields[2])
		if err != nil {
			m.Error(err.Error())
			return
		}
		m.activeCwd = s.WorktreePath
		m.Println("已进入 Worktree: " + s.WorktreePath)
	case "exit":
		s := m.worktreeMgr.CurrentSession()
		if s == nil {
			m.Error("当前没有进入任何 Worktree。")
			return
		}
		action := worktree.ExitKeep
		if hasFlag(fields[2:], "--remove") {
			action = worktree.ExitRemove
		}
		report, err := m.worktreeMgr.Exit(ctx, s.WorktreeName, action, worktree.ExitOptions{DiscardChanges: hasFlag(fields[2:], "--discard")})
		if err != nil {
			if errors.Is(err, worktree.ErrWorktreeHasChanges) {
				m.Error("Worktree 有未提交修改或新增提交；如确认丢弃，请加 --discard。")
				return
			}
			m.Error(err.Error())
			return
		}
		m.activeCwd = ""
		if report != nil && report.Removed {
			m.Println("已退出并删除 Worktree: " + report.Path)
		} else {
			m.Println("已退出 Worktree。")
		}
	case "remove":
		if len(fields) < 3 {
			m.Error("用法: /worktree remove <name> [--discard]")
			return
		}
		report, err := m.worktreeMgr.Remove(ctx, fields[2], worktree.ExitOptions{DiscardChanges: hasFlag(fields[3:], "--discard")})
		if err != nil {
			if errors.Is(err, worktree.ErrWorktreeHasChanges) {
				m.Error("Worktree 有未提交修改或新增提交；如确认丢弃，请加 --discard。")
				return
			}
			m.Error(err.Error())
			return
		}
		if m.activeCwd == report.Path {
			m.activeCwd = ""
		}
		m.Println("已删除 Worktree: " + report.Path)
	default:
		m.Error("未知 worktree 子命令: " + fields[1])
	}
}

func hasFlag(args []string, flag string) bool {
	for _, arg := range args {
		if arg == flag {
			return true
		}
	}
	return false
}

func summarizeWorktree(wt *worktree.Worktree, active bool) command.WorktreeSummary {
	if wt == nil {
		return command.WorktreeSummary{}
	}
	return command.WorktreeSummary{
		Name:   wt.Name,
		Path:   wt.Path,
		Branch: wt.Branch,
		Manual: wt.Manual,
		Active: active,
	}
}
