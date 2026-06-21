package tool

import (
	"reflect"
	"testing"
)

func TestApplyAgentToolFilter(t *testing.T) {
	all := []string{"read_file", "write_file", "bash", "Agent", "TaskCreate", "TaskList", "SendMessage", "mcp__ctx__docs"}
	got := ApplyAgentToolFilter(FilterParams{All: all})
	if reflect.DeepEqual(got, all) || contains(got, "Agent") || contains(got, "TaskCreate") || contains(got, "SendMessage") {
		t.Fatalf("Agent/team tools should be removed: %v", got)
	}
	got = ApplyAgentToolFilter(FilterParams{All: all, Background: true})
	if contains(got, "TaskList") || contains(got, "Agent") || !contains(got, "mcp__ctx__docs") {
		t.Fatalf("background filter mismatch: %v", got)
	}
	got = ApplyAgentToolFilter(FilterParams{All: all, Allowed: []string{"bash", "read_file"}, Disallowed: []string{"bash"}})
	want := []string{"read_file"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
	got = ApplyAgentToolFilter(FilterParams{All: all, Teammate: true})
	if !contains(got, "TaskCreate") || !contains(got, "TaskList") || !contains(got, "SendMessage") || contains(got, "Agent") {
		t.Fatalf("teammate filter mismatch: %v", got)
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
