package command

import (
	"strings"

	"tilcode/internal/llm"
	"tilcode/internal/permission"
)

type Kind int

const (
	KindLocal Kind = iota
	KindUI
	KindPrompt
)

type Handler func(UI)

type Command struct {
	Name        string
	Aliases     []string
	Description string
	Visible     bool
	Kind        Kind
	Handler     Handler
	IsSkill     bool
}

type SkillSummary struct {
	Name        string
	Description string
	Source      string
	Mode        string
}

type HookSummary struct {
	Name   string
	Event  string
	Action string
	Flags  string
	Source string
}

type WorktreeSummary struct {
	Name   string
	Path   string
	Branch string
	Manual bool
	Active bool
}

type WorktreeAccessor interface {
	Create(name string) (WorktreeSummary, error)
	List() []WorktreeSummary
	Enter(name string) (WorktreeSummary, error)
	Exit(remove, discard bool) (WorktreeSummary, error)
	Remove(name string, discard bool) (WorktreeSummary, error)
}

type UI interface {
	Println(string)
	Error(string)
	Mode() permission.Mode
	SetMode(permission.Mode)
	InjectAndSend(label, prompt string)
	ForceCompact()
	OpenResumeMenu()
	ClearAndNewSession()
	Quit()
	Idle() bool
	Cwd() string
	SessionID() string
	SessionPath() string
	ModelName() string
	UsageIn() int64
	UsageOut() int64
	ToolCount() int
	MemoryFiles() []string
	HookSummaries() []HookSummary
	HookSources() []string
	ListCatalogSkills() []SkillSummary
	ListActiveSkills() []string
	ClearActiveSkills()
	AppendAssistantMessage(text string)
	RecentMessages(n int) []llm.Message
	AllMessages() []llm.Message
	RunSkill(name, args string)
	WorktreeAccessor() WorktreeAccessor
}

func Parse(input string) (string, bool) {
	text := strings.TrimSpace(input)
	if !strings.HasPrefix(text, "/") {
		return "", false
	}
	rest := strings.TrimPrefix(text, "/")
	if rest == "" || strings.HasPrefix(rest, " ") || strings.HasPrefix(rest, "\t") {
		return "", true
	}
	fields := strings.Fields(rest)
	if len(fields) != 1 {
		return "", true
	}
	return strings.ToLower(fields[0]), true
}
