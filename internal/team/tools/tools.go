package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"tilcode/internal/agent"
	"tilcode/internal/task"
	"tilcode/internal/team"
	"tilcode/internal/team/mailbox"
	teamtasks "tilcode/internal/team/tasks"
	"tilcode/internal/tool"
)

type Tool struct {
	name        string
	description string
	readOnly    bool
	hidden      bool
	params      map[string]any
	run         func(context.Context, json.RawMessage) tool.Result
}

func (t Tool) Name() string               { return t.name }
func (t Tool) Description() string        { return t.description }
func (t Tool) Parameters() map[string]any { return t.params }
func (t Tool) ReadOnly() bool             { return t.readOnly }
func (t Tool) IsHidden() bool             { return t.hidden }
func (t Tool) Execute(ctx context.Context, args json.RawMessage) tool.Result {
	return t.run(ctx, args)
}

func NewTeamCreateTool(m *team.Manager) tool.Tool {
	return Tool{
		name:        "TeamCreate",
		description: "Create an agent team",
		readOnly:    false,
		params: objectSchema(map[string]any{
			"team_name":   stringSchema("team name"),
			"description": stringSchema("team description"),
		}, []string{"team_name"}),
		run: func(ctx context.Context, args json.RawMessage) tool.Result {
			var in struct {
				TeamName    string `json:"team_name"`
				Description string `json:"description"`
			}
			if err := json.Unmarshal(args, &in); err != nil {
				return tool.Result{Content: err.Error(), IsError: true}
			}
			t, err := m.Create(ctx, in.TeamName, in.Description)
			if err != nil {
				return tool.Result{Content: err.Error(), IsError: true}
			}
			raw, _ := json.Marshal(map[string]any{"team_name": t.SanitizedName, "backend": t.Backend, "config_path": t.ConfigPath})
			return tool.Result{Content: string(raw)}
		},
	}
}

func NewTeamDeleteTool(m *team.Manager) tool.Tool {
	return Tool{
		name:        "TeamDelete",
		description: "Delete an agent team",
		readOnly:    false,
		params: objectSchema(map[string]any{
			"team_name": stringSchema("team name"),
			"force":     map[string]any{"type": "boolean"},
		}, []string{"team_name"}),
		run: func(ctx context.Context, args json.RawMessage) tool.Result {
			var in struct {
				TeamName string `json:"team_name"`
				Force    bool   `json:"force"`
			}
			_ = json.Unmarshal(args, &in)
			if err := m.Delete(ctx, in.TeamName, in.Force); err != nil {
				return tool.Result{Content: err.Error(), IsError: true}
			}
			return tool.Result{Content: `{"status":"deleted"}`}
		},
	}
}

func NewTaskCreateTool(m *team.Manager) tool.Tool {
	return Tool{
		name:        "TaskCreate",
		description: "Create a shared team task",
		readOnly:    false,
		hidden:      true,
		params: objectSchema(map[string]any{
			"title":       stringSchema("task title"),
			"description": stringSchema("task description"),
			"assignee":    stringSchema("assignee"),
			"blocked_by":  arraySchema("blocking task ids"),
		}, []string{"title"}),
		run: func(ctx context.Context, args json.RawMessage) tool.Result {
			tm, err := storeFromCtx(m, ctx)
			if err != nil {
				return tool.Result{Content: err.Error(), IsError: true}
			}
			var in struct {
				Title       string   `json:"title"`
				Description string   `json:"description"`
				Assignee    string   `json:"assignee"`
				BlockedBy   []string `json:"blocked_by"`
			}
			_ = json.Unmarshal(args, &in)
			id, err := tm.Create(teamtasks.Task{Title: in.Title, Description: in.Description, Assignee: in.Assignee, BlockedBy: in.BlockedBy})
			if err != nil {
				return tool.Result{Content: err.Error(), IsError: true}
			}
			return tool.Result{Content: fmt.Sprintf(`{"task_id":"%s"}`, id)}
		},
	}
}

func NewTaskGetTool(m *team.Manager, bg *task.Manager) tool.Tool {
	return Tool{name: "TaskGet", description: "Get a team task or background task", readOnly: true, hidden: true,
		params: objectSchema(map[string]any{"task_id": stringSchema("task id")}, []string{"task_id"}),
		run: func(ctx context.Context, args json.RawMessage) tool.Result {
			var in struct {
				TaskID string `json:"task_id"`
			}
			_ = json.Unmarshal(args, &in)
			if _, ok := agent.TeammateContextFromCtx(ctx); ok {
				store, err := storeFromCtx(m, ctx)
				if err != nil {
					return tool.Result{Content: err.Error(), IsError: true}
				}
				item, err := store.Get(in.TaskID)
				if err != nil {
					return tool.Result{Content: err.Error(), IsError: true}
				}
				raw, _ := json.Marshal(item)
				return tool.Result{Content: string(raw)}
			}
			bt, ok := bg.Get(in.TaskID)
			if !ok {
				return tool.Result{Content: "task not found: " + in.TaskID, IsError: true}
			}
			raw, _ := json.Marshal(bt)
			return tool.Result{Content: string(raw)}
		}}
}

func NewTaskListTool(m *team.Manager, bg *task.Manager) tool.Tool {
	return Tool{name: "TaskList", description: "List team tasks or background tasks", readOnly: true, hidden: true,
		params: objectSchema(map[string]any{"status": stringSchema("status filter")}, nil),
		run: func(ctx context.Context, args json.RawMessage) tool.Result {
			if _, ok := agent.TeammateContextFromCtx(ctx); ok {
				var in struct {
					Status string `json:"status"`
				}
				_ = json.Unmarshal(args, &in)
				store, err := storeFromCtx(m, ctx)
				if err != nil {
					return tool.Result{Content: err.Error(), IsError: true}
				}
				items, err := store.List(teamtasks.Filter{Status: teamtasks.Status(in.Status)})
				if err != nil {
					return tool.Result{Content: err.Error(), IsError: true}
				}
				raw, _ := json.Marshal(items)
				return tool.Result{Content: string(raw)}
			}
			raw, _ := json.Marshal(bg.List())
			return tool.Result{Content: string(raw)}
		}}
}

func NewTaskUpdateTool(m *team.Manager) tool.Tool {
	return Tool{name: "TaskUpdate", description: "Update a shared team task", readOnly: false, hidden: true,
		params: objectSchema(map[string]any{
			"task_id":           stringSchema("task id"),
			"title":             stringSchema("title"),
			"description":       stringSchema("description"),
			"status":            stringSchema("status"),
			"assignee":          stringSchema("assignee"),
			"addBlocks":         arraySchema("task ids blocked by this task"),
			"addBlockedBy":      arraySchema("task ids blocking this task"),
			"removeBlocks":      arraySchema("task ids to remove from blocks"),
			"removeBlockedBy":   arraySchema("task ids to remove from blocked_by"),
			"add_blocks":        arraySchema("task ids blocked by this task"),
			"add_blocked_by":    arraySchema("task ids blocking this task"),
			"remove_blocks":     arraySchema("task ids to remove from blocks"),
			"remove_blocked_by": arraySchema("task ids to remove from blocked_by"),
		}, []string{"task_id"}),
		run: func(ctx context.Context, args json.RawMessage) tool.Result {
			var in struct {
				TaskID               string   `json:"task_id"`
				Title                *string  `json:"title"`
				Description          *string  `json:"description"`
				Status               *string  `json:"status"`
				Assignee             *string  `json:"assignee"`
				AddBlocks            []string `json:"addBlocks"`
				AddBlockedBy         []string `json:"addBlockedBy"`
				RemoveBlocks         []string `json:"removeBlocks"`
				RemoveBlockedBy      []string `json:"removeBlockedBy"`
				AddBlocksSnake       []string `json:"add_blocks"`
				AddBlockedBySnake    []string `json:"add_blocked_by"`
				RemoveBlocksSnake    []string `json:"remove_blocks"`
				RemoveBlockedBySnake []string `json:"remove_blocked_by"`
			}
			_ = json.Unmarshal(args, &in)
			store, err := storeFromCtx(m, ctx)
			if err != nil {
				return tool.Result{Content: err.Error(), IsError: true}
			}
			var status *teamtasks.Status
			if in.Status != nil {
				s := teamtasks.Status(*in.Status)
				status = &s
			}
			patch := teamtasks.Patch{Title: in.Title, Description: in.Description, Status: status, Assignee: in.Assignee,
				AddBlocks: append(in.AddBlocks, in.AddBlocksSnake...), AddBlockedBy: append(in.AddBlockedBy, in.AddBlockedBySnake...),
				RemoveBlocks: append(in.RemoveBlocks, in.RemoveBlocksSnake...), RemoveBlockedBy: append(in.RemoveBlockedBy, in.RemoveBlockedBySnake...)}
			if err := store.Update(in.TaskID, patch); err != nil {
				return tool.Result{Content: err.Error(), IsError: true}
			}
			return tool.Result{Content: `{"status":"updated"}`}
		}}
}

func NewSendMessageTool(m *team.Manager, bg *task.Manager) tool.Tool {
	return Tool{name: "SendMessage", description: "Send a team message or resume a named background task", readOnly: false, hidden: true,
		params: objectSchema(map[string]any{
			"to":      stringSchema("team member name, agent id, or *"),
			"summary": stringSchema("5-10 word summary"),
			"message": stringSchema("message body"),
			"type":    stringSchema("text, shutdown_request, shutdown_response, plan_approval_response"),
			"payload": map[string]any{"type": "object"},
			"name":    stringSchema("background task name fallback"),
		}, nil),
		run: func(ctx context.Context, args json.RawMessage) tool.Result {
			var in struct {
				To      string         `json:"to"`
				Summary string         `json:"summary"`
				Message string         `json:"message"`
				Type    string         `json:"type"`
				Payload map[string]any `json:"payload"`
				Name    string         `json:"name"`
			}
			_ = json.Unmarshal(args, &in)
			if strings.TrimSpace(in.To) == "" {
				if in.Name == "" {
					return tool.Result{Content: "SendMessage requires to or name", IsError: true}
				}
				id, err := bg.SendMessage(ctx, in.Name, in.Message)
				if err != nil {
					return tool.Result{Content: err.Error(), IsError: true}
				}
				return tool.Result{Content: fmt.Sprintf(`{"task_id":"%s","status":"resumed"}`, id)}
			}
			delivered, err := m.SendTeamMessage(ctx, team.MessageRequest{To: in.To, Summary: in.Summary, Content: in.Message, Type: mailbox.MessageType(in.Type), Payload: in.Payload})
			if err != nil {
				return tool.Result{Content: err.Error(), IsError: true}
			}
			raw, _ := json.Marshal(map[string]any{"delivered_to": delivered})
			return tool.Result{Content: string(raw)}
		}}
}

func storeFromCtx(m *team.Manager, ctx context.Context) (*teamtasks.Store, error) {
	tc, ok := agent.TeammateContextFromCtx(ctx)
	if !ok {
		return nil, team.ErrTeamContextRequired
	}
	tm, ok := m.Get(tc.TeamName)
	if !ok {
		return nil, team.ErrTeamNotFound
	}
	return teamtasks.New(tm.TasksPath), nil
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

func arraySchema(description string) map[string]any {
	return map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": description}
}
