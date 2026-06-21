package worktree

import (
	"errors"
	"time"
)

var ErrWorktreeHasChanges = errors.New("worktree has uncommitted changes or new commits")

type Worktree struct {
	Name       string    `json:"name"`
	Path       string    `json:"path"`
	Branch     string    `json:"branch"`
	BasedOn    string    `json:"based_on"`
	HeadCommit string    `json:"head_commit"`
	Created    time.Time `json:"created"`
	Manual     bool      `json:"manual"`
}

type WorktreeSession struct {
	OriginalCwd        string `json:"original_cwd"`
	WorktreePath       string `json:"worktree_path"`
	WorktreeName       string `json:"worktree_name"`
	OriginalBranch     string `json:"original_branch"`
	OriginalHeadCommit string `json:"original_head_commit"`
	SessionID          string `json:"session_id"`
	HookBased          bool   `json:"hook_based"`
}

type ExitAction string

const (
	ExitKeep   ExitAction = "keep"
	ExitRemove ExitAction = "remove"
)

type ExitOptions struct {
	DiscardChanges bool
}

type ExitReport struct {
	Removed bool
	Path    string
	Branch  string
}

type AutoCleanupReport struct {
	Kept   bool
	Path   string
	Branch string
}
