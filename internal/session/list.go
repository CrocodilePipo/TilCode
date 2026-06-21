package session

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"tilcode/internal/compact"
	"tilcode/internal/llm"
)

type SessionInfo struct {
	ID         string
	Title      string
	ModifiedAt time.Time
	Model      string
	Size       int64
	Dir        string
}

func ListSessions(sessionsDir string) ([]SessionInfo, error) {
	entries, err := os.ReadDir(sessionsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var sessions []SessionInfo
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		id := entry.Name()
		if _, err := compact.ParseSessionTime(id); err != nil {
			continue
		}
		dir := filepath.Join(sessionsDir, id)
		path := filepath.Join(dir, ConversationFile)
		stat, err := os.Stat(path)
		if err != nil {
			continue
		}
		title, model := readSessionSummary(path)
		if strings.TrimSpace(title) == "" {
			title = "(empty conversation)"
		}
		sessions = append(sessions, SessionInfo{
			ID:         id,
			Title:      truncateRunes(title, 50),
			ModifiedAt: stat.ModTime(),
			Model:      model,
			Size:       stat.Size(),
			Dir:        dir,
		})
	}
	sort.SliceStable(sessions, func(i, j int) bool {
		return sessions[i].ModifiedAt.After(sessions[j].ModifiedAt)
	})
	return sessions, nil
}

func readSessionSummary(path string) (title, model string) {
	f, err := os.Open(path)
	if err != nil {
		return "", ""
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		var entry Entry
		if err := json.Unmarshal(scanner.Bytes(), &entry); err != nil {
			continue
		}
		if model == "" && entry.Model != "" {
			model = entry.Model
		}
		if entry.Role == llm.RoleUser && title == "" {
			title = entry.Content
		}
		if title != "" && model != "" {
			break
		}
	}
	return title, model
}

func RelativeTime(t time.Time, now time.Time) string {
	if t.IsZero() {
		return "unknown"
	}
	d := now.Sub(t)
	if d < time.Minute {
		return "just now"
	}
	if d < time.Hour {
		return fmt.Sprintf("%d minutes ago", int(d.Minutes()))
	}
	if d < 24*time.Hour {
		return fmt.Sprintf("%d hours ago", int(d.Hours()))
	}
	return fmt.Sprintf("%d days ago", int(d.Hours()/24))
}

func FormatSize(n int64) string {
	switch {
	case n >= 1024*1024:
		return fmt.Sprintf("%.1fMB", float64(n)/(1024*1024))
	case n >= 1024:
		return fmt.Sprintf("%.1fKB", float64(n)/1024)
	default:
		return fmt.Sprintf("%dB", n)
	}
}

func truncateRunes(s string, max int) string {
	if max <= 0 || utf8.RuneCountInString(s) <= max {
		return s
	}
	runes := []rune(s)
	if max <= 3 {
		return string(runes[:max])
	}
	return string(runes[:max-3]) + "..."
}
