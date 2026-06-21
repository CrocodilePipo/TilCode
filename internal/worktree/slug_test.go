package worktree

import "testing"

func TestValidateSlug(t *testing.T) {
	valid := []string{"feature/a", "normal_one", "team.alice-1"}
	for _, name := range valid {
		if err := ValidateSlug(name); err != nil {
			t.Fatalf("ValidateSlug(%q) returned error: %v", name, err)
		}
	}
	invalid := []string{"", "../etc", "..", "a//b", "a/b ", "/a", "a/", `a\b`}
	for _, name := range invalid {
		if err := ValidateSlug(name); err == nil {
			t.Fatalf("ValidateSlug(%q) succeeded; want error", name)
		}
	}
}

func TestFlatSlug(t *testing.T) {
	if got := FlatSlug("team/alice"); got != "team+alice" {
		t.Fatalf("FlatSlug = %q, want team+alice", got)
	}
}

func TestRandomAgentName(t *testing.T) {
	name := RandomAgentName()
	if err := ValidateSlug(name); err != nil {
		t.Fatalf("RandomAgentName invalid: %v", err)
	}
	if len(name) != len("agent-a0000000") || name[:7] != "agent-a" {
		t.Fatalf("RandomAgentName = %q", name)
	}
}
