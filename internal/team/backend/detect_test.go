package backend

import (
	"testing"

	"tilcode/internal/team"
)

func TestDetectTmuxEnv(t *testing.T) {
	t.Setenv("TMUX", "/tmp/tmux")
	if got := Detect(); got != team.BackendTmux {
		t.Fatalf("Detect = %s, want tmux", got)
	}
}
