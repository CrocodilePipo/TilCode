package task

import (
	"context"
	"encoding/json"

	"tilcode/internal/tool"
)

type taskTool struct {
	name        string
	description string
	readOnly    bool
	params      map[string]any
	run         func(context.Context, json.RawMessage) tool.Result
}

func (t taskTool) Name() string               { return t.name }
func (t taskTool) Description() string        { return t.description }
func (t taskTool) Parameters() map[string]any { return t.params }
func (t taskTool) ReadOnly() bool             { return t.readOnly }
func (t taskTool) IsSystem() bool             { return true }
func (t taskTool) Execute(ctx context.Context, args json.RawMessage) tool.Result {
	return t.run(ctx, args)
}

func NewTaskListTool(m *Manager) tool.Tool {
	return taskTool{
		name:        "TaskList",
		description: "List background subagent tasks",
		readOnly:    true,
		params:      objectSchema(nil, nil),
		run: func(context.Context, json.RawMessage) tool.Result {
			data, _ := json.Marshal(m.List())
			return tool.Result{Content: string(data)}
		},
	}
}

func NewTaskGetTool(m *Manager) tool.Tool {
	return taskTool{
		name:        "TaskGet",
		description: "Get a background task by id",
		readOnly:    true,
		params:      objectSchema(map[string]any{"task_id": stringSchema("task id")}, []string{"task_id"}),
		run: func(ctx context.Context, args json.RawMessage) tool.Result {
			var in struct {
				TaskID string `json:"task_id"`
			}
			_ = json.Unmarshal(args, &in)
			bt, ok := m.Get(in.TaskID)
			if !ok {
				return tool.Result{Content: "task not found: " + in.TaskID, IsError: true}
			}
			data, _ := json.Marshal(bt)
			return tool.Result{Content: string(data)}
		},
	}
}

func NewTaskStopTool(m *Manager) tool.Tool {
	return taskTool{
		name:        "TaskStop",
		description: "Stop a background task",
		readOnly:    false,
		params:      objectSchema(map[string]any{"task_id": stringSchema("task id")}, []string{"task_id"}),
		run: func(ctx context.Context, args json.RawMessage) tool.Result {
			var in struct {
				TaskID string `json:"task_id"`
			}
			_ = json.Unmarshal(args, &in)
			if !m.Stop(in.TaskID) {
				return tool.Result{Content: "task not found: " + in.TaskID, IsError: true}
			}
			return tool.Result{Content: `{"status":"cancellation_requested"}`}
		},
	}
}

func NewSendMessageTool(m *Manager) tool.Tool {
	return taskTool{
		name:        "SendMessage",
		description: "Send a new message to a completed named background task",
		readOnly:    false,
		params: objectSchema(map[string]any{
			"name":    stringSchema("task name"),
			"message": stringSchema("message"),
		}, []string{"name", "message"}),
		run: func(ctx context.Context, args json.RawMessage) tool.Result {
			var in struct {
				Name    string `json:"name"`
				Message string `json:"message"`
			}
			_ = json.Unmarshal(args, &in)
			id, err := m.SendMessage(ctx, in.Name, in.Message)
			if err != nil {
				return tool.Result{Content: err.Error(), IsError: true}
			}
			return tool.Result{Content: `{"task_id":"` + id + `","status":"resumed"}`}
		},
	}
}

func objectSchema(properties map[string]any, required []string) map[string]any {
	if properties == nil {
		properties = map[string]any{}
	}
	if required == nil {
		required = []string{}
	}
	return map[string]any{"type": "object", "properties": properties, "required": required}
}

func stringSchema(description string) map[string]any {
	return map[string]any{"type": "string", "description": description}
}
