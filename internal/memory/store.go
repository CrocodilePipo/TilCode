package memory

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

const indexFile = "MEMORY.md"

var filenameClean = regexp.MustCompile(`[^a-z0-9_]+`)

type Store struct {
	dir string
	mu  sync.Mutex
}

func NewStore(dir string) *Store {
	return &Store{dir: dir}
}

func (s *Store) Dir() string {
	if s == nil {
		return ""
	}
	return s.dir
}

func (s *Store) EnsureDir() error {
	if s == nil || s.dir == "" {
		return nil
	}
	return os.MkdirAll(s.dir, 0o755)
}

func (s *Store) LoadIndex() (string, error) {
	if s == nil || s.dir == "" {
		return "", nil
	}
	data, err := os.ReadFile(filepath.Join(s.dir, indexFile))
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}
	return string(data), nil
}

func (s *Store) Apply(actions []UpdateAction) error {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.EnsureDir(); err != nil {
		return err
	}
	for _, action := range actions {
		switch strings.ToLower(action.Action) {
		case "create":
			if err := s.create(action); err != nil {
				return err
			}
		case "update":
			if err := s.update(action); err != nil {
				return err
			}
		case "delete":
			if err := s.delete(action); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Store) create(action UpdateAction) error {
	filename := noteFilename(action.Type, action.Slug, action.Filename)
	if filename == "" {
		return nil
	}
	now := time.Now()
	if err := os.WriteFile(filepath.Join(s.dir, filename), []byte(renderNote(action.Type, action.Title, action.Content, now, now)), 0o644); err != nil {
		return err
	}
	return s.upsertIndex(filename, action.Type, action.Title, action.Content)
}

func (s *Store) update(action UpdateAction) error {
	filename := safeFilename(action.Filename)
	if filename == "" {
		return nil
	}
	now := time.Now()
	noteType := action.Type
	if noteType == "" {
		noteType = typeFromFilename(filename)
	}
	if err := os.WriteFile(filepath.Join(s.dir, filename), []byte(renderNote(noteType, action.Title, action.Content, now, now)), 0o644); err != nil {
		return err
	}
	return s.upsertIndex(filename, noteType, action.Title, action.Content)
}

func (s *Store) delete(action UpdateAction) error {
	filename := safeFilename(action.Filename)
	if filename == "" {
		return nil
	}
	if err := os.Remove(filepath.Join(s.dir, filename)); err != nil && !os.IsNotExist(err) {
		return err
	}
	return s.removeIndex(filename)
}

func (s *Store) upsertIndex(filename, noteType, title, content string) error {
	lines := s.indexLines()
	prefix := indexPrefix(noteType, title)
	line := prefix + " - " + oneLine(content)
	found := false
	for i, existing := range lines {
		if strings.Contains(existing, filename) || strings.Contains(existing, "] "+title+" ") {
			lines[i] = line + " (" + filename + ")"
			found = true
			break
		}
	}
	if !found {
		lines = append(lines, line+" ("+filename+")")
	}
	return os.WriteFile(filepath.Join(s.dir, indexFile), []byte(strings.Join(trimIndex(lines), "\n")+"\n"), 0o644)
}

func (s *Store) removeIndex(filename string) error {
	lines := s.indexLines()
	var kept []string
	for _, line := range lines {
		if !strings.Contains(line, filename) {
			kept = append(kept, line)
		}
	}
	data := ""
	if len(kept) > 0 {
		data = strings.Join(kept, "\n") + "\n"
	}
	return os.WriteFile(filepath.Join(s.dir, indexFile), []byte(data), 0o644)
}

func (s *Store) indexLines() []string {
	data, err := os.ReadFile(filepath.Join(s.dir, indexFile))
	if err != nil {
		return nil
	}
	var out []string
	for _, line := range strings.Split(string(data), "\n") {
		if strings.TrimSpace(line) != "" {
			out = append(out, line)
		}
	}
	return out
}

func renderNote(noteType, title, content string, created, updated time.Time) string {
	return fmt.Sprintf("---\ntype: %s\ntitle: %s\ncreated: %s\nupdated: %s\n---\n%s\n",
		noteType, title, created.Format(time.RFC3339), updated.Format(time.RFC3339), strings.TrimSpace(content))
}

func noteFilename(noteType, slug, filename string) string {
	if safe := safeFilename(filename); safe != "" {
		return safe
	}
	noteType = strings.ToLower(strings.TrimSpace(noteType))
	slug = strings.ToLower(strings.TrimSpace(slug))
	slug = filenameClean.ReplaceAllString(slug, "_")
	slug = strings.Trim(slug, "_")
	if noteType == "" || slug == "" {
		return ""
	}
	return noteType + "_" + slug + ".md"
}

func safeFilename(filename string) string {
	filename = filepath.Base(strings.TrimSpace(filename))
	if filename == "." || filename == string(filepath.Separator) || filename == "" || strings.Contains(filename, "..") {
		return ""
	}
	if filepath.Ext(filename) != ".md" {
		return ""
	}
	return filename
}

func typeFromFilename(filename string) string {
	parts := strings.Split(filename, "_")
	if len(parts) >= 2 {
		return parts[0] + "_" + parts[1]
	}
	return string(TypeProjectKnowledge)
}

func indexPrefix(noteType, title string) string {
	if noteType == "" {
		noteType = string(TypeProjectKnowledge)
	}
	if strings.TrimSpace(title) == "" {
		title = "Untitled"
	}
	return "- [" + noteType + "] " + strings.TrimSpace(title)
}

func oneLine(content string) string {
	content = strings.Join(strings.Fields(content), " ")
	if len([]rune(content)) > 120 {
		return string([]rune(content)[:117]) + "..."
	}
	return content
}

func trimIndex(lines []string) []string {
	if len(lines) > 200 {
		lines = lines[len(lines)-200:]
	}
	for len(strings.Join(lines, "\n")) > 25*1024 && len(lines) > 0 {
		lines = lines[1:]
	}
	return lines
}
