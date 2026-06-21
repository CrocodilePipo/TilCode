package hook

import (
	"time"

	"tilcode/internal/permission"
)

const defaultTimeout = 30 * time.Second

type Payload map[string]any

type Rule struct {
	Name     string
	Event    Event
	If       *Condition
	Action   Action
	OnlyOnce bool
	Async    bool
	Timeout  time.Duration
	Source   string
}

type CombineMode int

const (
	CombineAllOf CombineMode = iota + 1
	CombineAnyOf
)

type Condition struct {
	Mode  CombineMode
	Atoms []AtomCondition
}

type AtomCondition struct {
	Field   string
	Matcher permission.Matcher
}

type ActionType string

const (
	ActionShell    ActionType = "shell"
	ActionPrompt   ActionType = "prompt"
	ActionHTTP     ActionType = "http"
	ActionSubagent ActionType = "subagent"
)

type Action struct {
	Type     ActionType
	Shell    *ShellAction
	Prompt   *PromptAction
	HTTP     *HTTPAction
	Subagent *SubagentAction
}

type ShellAction struct {
	Command string
}

type PromptAction struct {
	Text string
}

type HTTPAction struct {
	URL     string
	Method  string
	Headers map[string]string
	Body    string
}

type SubagentAction struct {
	AgentName string
	Prompt    string
}

type Summary struct {
	Name   string
	Event  string
	Action string
	Flags  string
	Source string
}

func (r Rule) Summary() Summary {
	flags := ""
	if r.OnlyOnce {
		flags += "[once]"
	}
	if r.Async {
		if flags != "" {
			flags += " "
		}
		flags += "[async]"
	}
	return Summary{
		Name:   r.Name,
		Event:  string(r.Event),
		Action: string(r.Action.Type),
		Flags:  flags,
		Source: r.Source,
	}
}
