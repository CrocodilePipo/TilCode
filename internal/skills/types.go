package skills

import "encoding/json"

type Source int

const (
	SourceBuiltin Source = iota
	SourceUser
	SourceProject
)

func (s Source) String() string {
	switch s {
	case SourceUser:
		return "user"
	case SourceProject:
		return "project"
	default:
		return "builtin"
	}
}

type SkillMeta struct {
	Name         string   `yaml:"name"`
	Description  string   `yaml:"description"`
	AllowedTools []string `yaml:"allowed_tools,omitempty"`
	Mode         string   `yaml:"mode,omitempty"`
	ForkContext  string   `yaml:"fork_context,omitempty"`
	Model        string   `yaml:"model,omitempty"`
}

func (m SkillMeta) IsFork() bool {
	return m.Mode == "fork"
}

type ToolSpec struct {
	Name        string
	Description string
	InputSchema json.RawMessage
	Command     []string
	BaseDir     string
}

type Skill struct {
	Meta       SkillMeta
	PromptBody string
	SourceDir  string
	Source     Source
	ToolSpecs  []ToolSpec
}

type ActiveEntry struct {
	Name string
	Body string
}

type PromptItem struct {
	Name        string
	Description string
}

type PromptEntry struct {
	Name string
	Body string
}
