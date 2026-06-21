package tasks

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"tilcode/internal/team/filelock"
)

type Status string

const (
	StatusPending    Status = "pending"
	StatusInProgress Status = "in_progress"
	StatusCompleted  Status = "completed"
	StatusBlocked    Status = "blocked"
)

var ErrTaskNotFound = errors.New("team task not found")

type Task struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Description string   `json:"description,omitempty"`
	Status      Status   `json:"status"`
	Assignee    string   `json:"assignee,omitempty"`
	BlockedBy   []string `json:"blocked_by,omitempty"`
	Blocks      []string `json:"blocks,omitempty"`
	CreatedAt   int64    `json:"created_at"`
	UpdatedAt   int64    `json:"updated_at"`
	IsReady     bool     `json:"is_ready"`
}

type Filter struct {
	Status Status
}

type Patch struct {
	Title           *string
	Description     *string
	Status          *Status
	Assignee        *string
	AddBlocks       []string
	AddBlockedBy    []string
	RemoveBlocks    []string
	RemoveBlockedBy []string
}

type Store struct {
	path string
	mu   sync.Mutex
}

type fileData struct {
	Tasks []Task `json:"tasks"`
}

func New(path string) *Store {
	return &Store{path: path}
}

func (s *Store) Create(t Task) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	release, err := filelock.Acquire(s.path + ".lock")
	if err != nil {
		return "", err
	}
	defer release()
	data, err := s.readUnlocked()
	if err != nil {
		return "", err
	}
	now := time.Now().Unix()
	t.ID = "task_" + randomHex(3)
	t.CreatedAt = now
	t.UpdatedAt = now
	if t.Status == "" {
		t.Status = StatusPending
	}
	data.Tasks = append(data.Tasks, t)
	if err := s.writeUnlocked(data); err != nil {
		return "", err
	}
	return t.ID, nil
}

func (s *Store) Get(id string) (Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, err := s.readUnlocked()
	if err != nil {
		return Task{}, err
	}
	for _, task := range data.Tasks {
		if task.ID == id {
			task.IsReady = isReady(task, data.Tasks)
			return task, nil
		}
	}
	return Task{}, ErrTaskNotFound
}

func (s *Store) List(f Filter) ([]Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, err := s.readUnlocked()
	if err != nil {
		return nil, err
	}
	out := make([]Task, 0, len(data.Tasks))
	for _, task := range data.Tasks {
		if f.Status != "" && task.Status != f.Status {
			continue
		}
		task.IsReady = isReady(task, data.Tasks)
		out = append(out, task)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt < out[j].CreatedAt })
	return out, nil
}

func (s *Store) Update(id string, p Patch) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	release, err := filelock.Acquire(s.path + ".lock")
	if err != nil {
		return err
	}
	defer release()
	data, err := s.readUnlocked()
	if err != nil {
		return err
	}
	idx := indexOf(data.Tasks, id)
	if idx < 0 {
		return ErrTaskNotFound
	}
	task := &data.Tasks[idx]
	if p.Title != nil {
		task.Title = *p.Title
	}
	if p.Description != nil {
		task.Description = *p.Description
	}
	if p.Status != nil {
		task.Status = *p.Status
	}
	if p.Assignee != nil {
		task.Assignee = *p.Assignee
	}
	task.Blocks = removeMany(addMany(task.Blocks, p.AddBlocks), p.RemoveBlocks)
	task.BlockedBy = removeMany(addMany(task.BlockedBy, p.AddBlockedBy), p.RemoveBlockedBy)
	task.UpdatedAt = time.Now().Unix()
	for _, otherID := range p.AddBlockedBy {
		if other := indexOf(data.Tasks, otherID); other >= 0 {
			data.Tasks[other].Blocks = addMany(data.Tasks[other].Blocks, []string{id})
			data.Tasks[other].UpdatedAt = task.UpdatedAt
		}
	}
	for _, otherID := range p.RemoveBlockedBy {
		if other := indexOf(data.Tasks, otherID); other >= 0 {
			data.Tasks[other].Blocks = removeMany(data.Tasks[other].Blocks, []string{id})
			data.Tasks[other].UpdatedAt = task.UpdatedAt
		}
	}
	for _, otherID := range p.AddBlocks {
		if other := indexOf(data.Tasks, otherID); other >= 0 {
			data.Tasks[other].BlockedBy = addMany(data.Tasks[other].BlockedBy, []string{id})
			data.Tasks[other].UpdatedAt = task.UpdatedAt
		}
	}
	for _, otherID := range p.RemoveBlocks {
		if other := indexOf(data.Tasks, otherID); other >= 0 {
			data.Tasks[other].BlockedBy = removeMany(data.Tasks[other].BlockedBy, []string{id})
			data.Tasks[other].UpdatedAt = task.UpdatedAt
		}
	}
	return s.writeUnlocked(data)
}

func (s *Store) readUnlocked() (fileData, error) {
	var data fileData
	raw, err := os.ReadFile(s.path)
	if os.IsNotExist(err) {
		return data, nil
	}
	if err != nil {
		return data, err
	}
	return data, json.Unmarshal(raw, &data)
}

func (s *Store) writeUnlocked(data fileData) error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, raw, 0o644)
}

func indexOf(items []Task, id string) int {
	for i := range items {
		if items[i].ID == id {
			return i
		}
	}
	return -1
}

func isReady(task Task, all []Task) bool {
	for _, blockerID := range task.BlockedBy {
		idx := indexOf(all, blockerID)
		if idx >= 0 && all[idx].Status != StatusCompleted {
			return false
		}
	}
	return true
}

func addMany(base, items []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(base)+len(items))
	for _, item := range append(base, items...) {
		if item == "" || seen[item] {
			continue
		}
		seen[item] = true
		out = append(out, item)
	}
	return out
}

func removeMany(base, items []string) []string {
	remove := map[string]bool{}
	for _, item := range items {
		remove[item] = true
	}
	out := make([]string, 0, len(base))
	for _, item := range base {
		if !remove[item] {
			out = append(out, item)
		}
	}
	return out
}

func randomHex(n int) string {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return "000000"
	}
	return hex.EncodeToString(buf)
}
