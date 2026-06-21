package mailbox

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"tilcode/internal/team/filelock"
)

type MessageType string

const (
	TypeText                 MessageType = "text"
	TypeShutdownRequest      MessageType = "shutdown_request"
	TypeShutdownResponse     MessageType = "shutdown_response"
	TypePlanApprovalResponse MessageType = "plan_approval_response"
)

type Message struct {
	From      string         `json:"from"`
	To        string         `json:"to"`
	Type      MessageType    `json:"type"`
	Summary   string         `json:"summary"`
	Content   string         `json:"content"`
	Payload   map[string]any `json:"payload,omitempty"`
	Timestamp int64          `json:"timestamp"`
	Read      bool           `json:"read"`
}

type Box struct {
	dir string
}

type fileData struct {
	Messages []Message `json:"messages"`
}

func New(dir string) (*Box, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	return &Box{dir: dir}, nil
}

func (b *Box) Dir() string { return b.dir }

func (b *Box) Write(agentID string, msg Message) error {
	release, err := filelock.Acquire(b.lockPath(agentID))
	if err != nil {
		return err
	}
	defer release()
	data, err := b.readUnlocked(agentID)
	if err != nil {
		return err
	}
	if msg.Type == "" {
		msg.Type = TypeText
	}
	if msg.Timestamp == 0 {
		msg.Timestamp = time.Now().Unix()
	}
	data.Messages = append(data.Messages, msg)
	return b.writeUnlocked(agentID, data)
}

func (b *Box) Read(agentID string) ([]Message, error) {
	release, err := filelock.Acquire(b.lockPath(agentID))
	if err != nil {
		return nil, err
	}
	defer release()
	data, err := b.readUnlocked(agentID)
	if err != nil {
		return nil, err
	}
	return append([]Message(nil), data.Messages...), nil
}

func (b *Box) ReadUnread(agentID string) ([]int, []Message, error) {
	msgs, err := b.Read(agentID)
	if err != nil {
		return nil, nil, err
	}
	var indices []int
	var unread []Message
	for i, msg := range msgs {
		if !msg.Read {
			indices = append(indices, i)
			unread = append(unread, msg)
		}
	}
	return indices, unread, nil
}

func (b *Box) MarkRead(agentID string, indices []int) error {
	release, err := filelock.Acquire(b.lockPath(agentID))
	if err != nil {
		return err
	}
	defer release()
	data, err := b.readUnlocked(agentID)
	if err != nil {
		return err
	}
	for _, idx := range indices {
		if idx >= 0 && idx < len(data.Messages) {
			data.Messages[idx].Read = true
		}
	}
	return b.writeUnlocked(agentID, data)
}

func (b *Box) path(agentID string) string {
	return filepath.Join(b.dir, agentID+".json")
}

func (b *Box) lockPath(agentID string) string {
	return filepath.Join(b.dir, agentID+".lock")
}

func (b *Box) readUnlocked(agentID string) (fileData, error) {
	var data fileData
	raw, err := os.ReadFile(b.path(agentID))
	if os.IsNotExist(err) {
		return data, nil
	}
	if err != nil {
		return data, err
	}
	if err := json.Unmarshal(raw, &data); err != nil {
		return data, err
	}
	return data, nil
}

func (b *Box) writeUnlocked(agentID string, data fileData) error {
	raw, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(b.path(agentID), raw, 0o644)
}
