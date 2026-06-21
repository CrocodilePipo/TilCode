package tui

import (
	"fmt"
	"strings"

	"tilcode/internal/task"
)

func (m *Model) consumeTaskDone() {
	if m.taskMgr == nil {
		return
	}
	for id := range m.taskMgr.SubscribeDone() {
		bt, ok := m.taskMgr.Get(id)
		if !ok || m.runtime == nil {
			continue
		}
		m.runtime.AppendReminders(buildTaskNotification(bt))
	}
}

func buildTaskNotification(bt *task.BackgroundTask) string {
	if bt == nil {
		return ""
	}
	body := strings.TrimSpace(bt.Result)
	if body == "" && bt.Err != "" {
		body = "Error: " + bt.Err
	}
	if body == "" {
		body = "(no result)"
	}
	return fmt.Sprintf("<task-notification>\nTask %s (name=%q): %s\nResult: %s\n</task-notification>", bt.ID, bt.Name, bt.Status, body)
}
