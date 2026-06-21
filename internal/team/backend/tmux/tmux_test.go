package tmux

import (
	"strings"
	"testing"

	"tilcode/internal/team/backend"
)

func TestBuildMemberCommand(t *testing.T) {
	cmd := BuildMemberCommand("tilcode", backend.SpawnRequest{
		TeamName:         "demo",
		MemberName:       "alice",
		AgentID:          "agent-1",
		SessionDir:       "/tmp/session dir",
		WorktreePath:     "/tmp/wt",
		AgentType:        "general-purpose",
		Model:            "model-x",
		PlanModeRequired: true,
	})
	for _, want := range []string{"--team-member", "--team demo", "--member alice", "--agent-id agent-1", "--agent-type general-purpose", "--model model-x", "--plan-mode"} {
		if !strings.Contains(cmd, want) {
			t.Fatalf("command %q missing %q", cmd, want)
		}
	}
	if !strings.Contains(cmd, "'/tmp/session dir'") {
		t.Fatalf("command did not quote session dir: %q", cmd)
	}
}
