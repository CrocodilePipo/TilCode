package session

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"tilcode/internal/llm"
)

func TestWriterAndLoadSession(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "20260601-120000-abcd")
	w, err := NewWriter(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := w.Append(llm.Message{Role: llm.RoleUser, Content: "hello"}, "model-a", true); err != nil {
		t.Fatal(err)
	}
	if err := w.WriteCompactMarker(); err != nil {
		t.Fatal(err)
	}
	if err := w.Append(llm.Message{Role: llm.RoleUser, Content: "after"}, "", false); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(filepath.Join(dir, ConversationFile))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	var first Entry
	if err := json.Unmarshal([]byte(lines[0]), &first); err != nil {
		t.Fatal(err)
	}
	if first.Model != "model-a" {
		t.Fatalf("first model = %q", first.Model)
	}

	msgs, err := LoadSession(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(msgs) != 1 || msgs[0].Content != "after" {
		t.Fatalf("loaded msgs = %#v", msgs)
	}
}

func TestLoadSessionSkipsBadLineAndOrphanedToolCall(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "20260601-120000-abcd")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	content := `{"role":"user","content":"ok","ts":1}` + "\n" +
		"{bad json\n" +
		`{"role":"assistant","tool_calls":[{"id":"x","name":"read_file","input":{}}],"ts":2}` + "\n"
	if err := os.WriteFile(filepath.Join(dir, ConversationFile), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	msgs, err := LoadSession(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(msgs) != 1 || msgs[0].Role != llm.RoleUser {
		t.Fatalf("loaded msgs = %#v", msgs)
	}
}

func TestListAndCleanSessions(t *testing.T) {
	root := t.TempDir()
	newDir := filepath.Join(root, time.Now().Format("20060102-150405")+"-abcd")
	oldDir := filepath.Join(root, time.Now().Add(-31*24*time.Hour).Format("20060102-150405")+"-dead")
	legacyDir := filepath.Join(root, "1717000000-abc12345")
	for _, dir := range []string{newDir, oldDir, legacyDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, ConversationFile), []byte(`{"role":"user","content":"title","ts":1}`+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	list, err := ListSessions(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("list len = %d, want 2", len(list))
	}
	if err := CleanExpired(root, 30*24*time.Hour); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(oldDir); !os.IsNotExist(err) {
		t.Fatalf("old session still exists or stat err = %v", err)
	}
	if _, err := os.Stat(legacyDir); err != nil {
		t.Fatalf("legacy session should remain: %v", err)
	}
}
