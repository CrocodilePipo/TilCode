package iterm2

import (
	"testing"

	"tilcode/internal/team"
)

func TestType(t *testing.T) {
	if got := New().Type(); got != team.BackendIterm2 {
		t.Fatalf("Type = %s", got)
	}
}
