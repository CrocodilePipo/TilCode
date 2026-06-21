package subagent

import "tilcode/internal/permission"

type Source int

const (
	SourceBuiltin Source = iota
	SourceUser
	SourceProject
	SourcePlugin
)

func (s Source) String() string {
	switch s {
	case SourceBuiltin:
		return "builtin"
	case SourceUser:
		return "user"
	case SourceProject:
		return "project"
	case SourcePlugin:
		return "plugin"
	default:
		return "unknown"
	}
}

type Definition struct {
	Name            string
	Description     string
	Tools           []string
	DisallowedTools []string
	Model           string
	MaxTurns        int
	PermissionMode  permission.Mode
	DontAsk         bool
	Background      bool
	Isolation       string
	SystemPrompt    string
	FilePath        string
	Source          Source
}

func (d *Definition) IsFork() bool {
	return d != nil && d.Name == "__fork__"
}
