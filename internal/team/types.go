package team

import (
	"errors"
	"sync"
	"time"
)

type BackendType string

const (
	BackendTmux      BackendType = "tmux"
	BackendIterm2    BackendType = "iterm2"
	BackendInProcess BackendType = "in-process"
)

var (
	ErrTeamNotFound              = errors.New("team not found")
	ErrTeamHasActiveMembers      = errors.New("team has active members")
	ErrMemberExists              = errors.New("team member already exists")
	ErrMemberNotFound            = errors.New("team member not found")
	ErrInProcessTeammateNoSpawn  = errors.New("in-process teammate cannot spawn teammates")
	ErrTeamContextRequired       = errors.New("team context is required")
	ErrTeamManagerNotInitialized = errors.New("team manager is not initialized")
)

type Team struct {
	mu sync.Mutex

	Name          string          `json:"name"`
	SanitizedName string          `json:"sanitized_name"`
	LeadAgentID   string          `json:"lead_agent_id"`
	Backend       BackendType     `json:"backend"`
	Description   string          `json:"description,omitempty"`
	CreatedAt     time.Time       `json:"created_at"`
	Members       []*TeammateInfo `json:"members"`

	ConfigDir  string `json:"-"`
	ConfigPath string `json:"-"`
	TasksPath  string `json:"-"`
	MailboxDir string `json:"-"`
}

type TeammateInfo struct {
	Name             string      `json:"name"`
	AgentID          string      `json:"agent_id"`
	AgentType        string      `json:"agent_type,omitempty"`
	Model            string      `json:"model,omitempty"`
	WorktreePath     string      `json:"worktree_path,omitempty"`
	Branch           string      `json:"branch,omitempty"`
	BackendType      BackendType `json:"backend_type"`
	PaneID           string      `json:"pane_id,omitempty"`
	IsActive         *bool       `json:"is_active,omitempty"`
	PlanModeRequired bool        `json:"plan_mode_required,omitempty"`
	SessionDir       string      `json:"session_dir,omitempty"`
}
