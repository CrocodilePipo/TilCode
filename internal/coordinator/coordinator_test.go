package coordinator

import (
	"testing"

	"tilcode/internal/config"
)

func TestIsEnabledDoubleLock(t *testing.T) {
	cfg := &config.Config{}
	t.Setenv("TILCODE_COORDINATOR_MODE", "1")
	if IsEnabled(cfg) {
		t.Fatal("feature flag off should disable coordinator")
	}
	cfg.Features.CoordinatorMode = true
	t.Setenv("TILCODE_COORDINATOR_MODE", "")
	if IsEnabled(cfg) {
		t.Fatal("env off should disable coordinator")
	}
	t.Setenv("TILCODE_COORDINATOR_MODE", "true")
	if !IsEnabled(cfg) {
		t.Fatal("both locks on should enable coordinator")
	}
}

func TestAllowedTools(t *testing.T) {
	items := AllowedTools()
	if contains(items, "write_file") || contains(items, "edit_file") || !contains(items, "bash") {
		t.Fatalf("allowed tools = %v", items)
	}
}

func contains(items []string, want string) bool {
	for _, item := range items {
		if item == want {
			return true
		}
	}
	return false
}
