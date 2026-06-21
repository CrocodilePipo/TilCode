package worktree

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSaveLoadSession(t *testing.T) {
	path := filepath.Join(t.TempDir(), "worktree_session.json")
	session := &WorktreeSession{
		OriginalCwd:        "root",
		WorktreePath:       "wt",
		WorktreeName:       "demo",
		OriginalBranch:     "main",
		OriginalHeadCommit: "abc",
		SessionID:          "sid",
	}
	if err := saveSession(path, session); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "original_cwd") || strings.Contains(string(data), "OriginalCwd") {
		t.Fatalf("session json fields are not snake_case: %s", string(data))
	}
	got, err := loadSession(path)
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || got.WorktreeName != "demo" || got.SessionID != "sid" {
		t.Fatalf("loaded session = %#v", got)
	}
	if err := saveSession(path, nil); err != nil {
		t.Fatal(err)
	}
	data, err = os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(data)) != "null" {
		t.Fatalf("saveSession(nil) wrote %q, want null", string(data))
	}
}
