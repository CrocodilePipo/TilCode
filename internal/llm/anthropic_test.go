package llm

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestAnthropicSystemCacheBreakpointOnlyOnStableBlock(t *testing.T) {
	blocks := toAnthropicSystem(System{Stable: "stable", Environment: "env"})
	if len(blocks) != 2 {
		t.Fatalf("blocks = %d, want 2", len(blocks))
	}
	data, err := json.Marshal(blocks)
	if err != nil {
		t.Fatal(err)
	}
	got := string(data)
	if !strings.Contains(got, `"cache_control":{"type":"ephemeral"}`) {
		t.Fatalf("stable block missing cache control: %s", got)
	}
	if strings.Count(got, "cache_control") != 1 {
		t.Fatalf("environment block should not include cache control: %s", got)
	}
}
