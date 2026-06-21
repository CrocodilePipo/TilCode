package inprocess

import (
	"testing"

	"tilcode/internal/team"
)

func TestType(t *testing.T) {
	if got := New(nil).Type(); got != team.BackendInProcess {
		t.Fatalf("Type = %s", got)
	}
}
