package worktree

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

func loadSession(path string) (*WorktreeSession, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if len(data) == 0 || string(data) == "null" {
		return nil, nil
	}
	var s WorktreeSession
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, err
	}
	if s.WorktreePath == "" {
		return nil, nil
	}
	return &s, nil
}

func saveSession(path string, s *WorktreeSession) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data := []byte("null")
	if s != nil {
		var err error
		data, err = json.MarshalIndent(s, "", "  ")
		if err != nil {
			return err
		}
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("保存 worktree session 失败: %w", err)
	}
	return nil
}
