package compact

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	mrand "math/rand"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

type SessionContext struct {
	SessionID  string
	SessionDir string
	SpillDir   string
}

func NewSessionContext(workspace string) (*SessionContext, error) {
	sessionID := newSessionID()
	sessionDir := filepath.Join(workspace, ".tilcode", "sessions", sessionID)
	spillDir := filepath.Join(sessionDir, "tool-results")
	if err := os.MkdirAll(spillDir, 0o755); err != nil {
		return nil, err
	}
	return &SessionContext{SessionID: sessionID, SessionDir: sessionDir, SpillDir: spillDir}, nil
}

func OpenSessionContext(workspace, sessionID string) (*SessionContext, error) {
	sessionDir := filepath.Join(workspace, ".tilcode", "sessions", sessionID)
	if stat, err := os.Stat(sessionDir); err != nil {
		return nil, err
	} else if !stat.IsDir() {
		return nil, fmt.Errorf("session path is not a directory: %s", sessionDir)
	}
	spillDir := filepath.Join(sessionDir, "tool-results")
	if err := os.MkdirAll(spillDir, 0o755); err != nil {
		return nil, err
	}
	return &SessionContext{SessionID: sessionID, SessionDir: sessionDir, SpillDir: spillDir}, nil
}

func ParseSessionTime(sessionID string) (time.Time, error) {
	if len(sessionID) < len("20060102-150405") {
		return time.Time{}, fmt.Errorf("invalid session id: %s", sessionID)
	}
	return time.ParseInLocation("20060102-150405", sessionID[:15], time.Local)
}

func newSessionID() string {
	var b [2]byte
	if _, err := rand.Read(b[:]); err != nil {
		log.Printf("compact: crypto rand unavailable: %v", err)
		r := mrand.New(mrand.NewSource(time.Now().UnixNano()))
		_, _ = r.Read(b[:])
	}
	return fmt.Sprintf("%s-%s", time.Now().Format("20060102-150405"), hex.EncodeToString(b[:]))
}

type Decision string

const (
	DecisionKept     Decision = "kept"
	DecisionReplaced Decision = "replaced"
	DecisionSkip     Decision = "skip"
)

type ContentReplacementState struct {
	mu           sync.Mutex
	seenIDs      map[string]struct{}
	replacements map[string]string
}

func NewContentReplacementState() *ContentReplacementState {
	return &ContentReplacementState{
		seenIDs:      make(map[string]struct{}),
		replacements: make(map[string]string),
	}
}

func (s *ContentReplacementState) DecideOnce(id, original string, decide func() (Decision, string)) string {
	if s == nil {
		if decide == nil {
			return original
		}
		decision, preview := decide()
		if decision == DecisionReplaced && preview != "" {
			return preview
		}
		return original
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.seenIDs == nil {
		s.seenIDs = make(map[string]struct{})
	}
	if s.replacements == nil {
		s.replacements = make(map[string]string)
	}
	if _, ok := s.seenIDs[id]; ok {
		if replacement, ok := s.replacements[id]; ok {
			return replacement
		}
		return original
	}
	if decide == nil {
		s.seenIDs[id] = struct{}{}
		return original
	}
	decision, preview := decide()
	switch decision {
	case DecisionReplaced:
		if preview == "" {
			return original
		}
		s.seenIDs[id] = struct{}{}
		s.replacements[id] = preview
		return preview
	case DecisionKept:
		s.seenIDs[id] = struct{}{}
		return original
	default:
		return original
	}
}

func (s *ContentReplacementState) Seen(id string) bool {
	if s == nil {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.seenIDs[id]
	return ok
}

func (s *ContentReplacementState) Replacement(id string) (string, bool) {
	if s == nil {
		return "", false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	value, ok := s.replacements[id]
	return value, ok
}

type AutoCompactTrackingState struct {
	mu                  sync.Mutex
	ConsecutiveFailures int
}

func NewAutoCompactTrackingState() *AutoCompactTrackingState {
	return &AutoCompactTrackingState{}
}

func (s *AutoCompactTrackingState) RecordSuccess() {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ConsecutiveFailures = 0
}

func (s *AutoCompactTrackingState) RecordFailure() {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ConsecutiveFailures++
}

func (s *AutoCompactTrackingState) Tripped() bool {
	if s == nil {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.ConsecutiveFailures >= MaxConsecutiveAutoCompactFailures
}

type RecoveryState struct {
	mu    sync.Mutex
	files map[string]FileReadRecord
}

type FileReadRecord struct {
	Path      string
	Content   string
	Timestamp time.Time
}

func NewRecoveryState() *RecoveryState {
	return &RecoveryState{files: make(map[string]FileReadRecord)}
}

func (r *RecoveryState) RecordFile(path, content string) {
	if r == nil || path == "" {
		return
	}
	abs := path
	if !filepath.IsAbs(abs) {
		if resolved, err := filepath.Abs(abs); err == nil {
			abs = resolved
		}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.files == nil {
		r.files = make(map[string]FileReadRecord)
	}
	r.files[abs] = FileReadRecord{Path: abs, Content: content, Timestamp: time.Now()}
}

func (r *RecoveryState) Snapshot() []FileReadRecord {
	if r == nil {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]FileReadRecord, 0, len(r.files))
	for _, rec := range r.files {
		out = append(out, rec)
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].Timestamp.After(out[j].Timestamp)
	})
	return out
}
