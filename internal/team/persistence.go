package team

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var sanitizeRE = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

func Sanitize(name string) string {
	name = strings.TrimSpace(name)
	name = sanitizeRE.ReplaceAllString(name, "-")
	name = strings.Trim(name, "-")
	return name
}

func atomicWriteJSON(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func readJSON(path string, v any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}

func (t *Team) fillPaths(baseDir string) {
	t.ConfigDir = filepath.Join(baseDir, t.SanitizedName)
	t.ConfigPath = filepath.Join(t.ConfigDir, "config.json")
	t.TasksPath = filepath.Join(t.ConfigDir, "tasks.json")
	t.MailboxDir = filepath.Join(t.ConfigDir, "mailbox")
}

func (t *Team) reloadFromDiskLocked() {
	if t == nil || t.ConfigPath == "" {
		return
	}
	var disk Team
	if err := readJSON(t.ConfigPath, &disk); err != nil {
		return
	}
	t.Members = disk.Members
}

func (t *Team) saveLocked() error {
	return atomicWriteJSON(t.ConfigPath, t)
}
