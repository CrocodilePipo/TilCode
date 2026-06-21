package session

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	"tilcode/internal/llm"
)

const ConversationFile = "conversation.jsonl"

type Entry struct {
	Type        string           `json:"type,omitempty"`
	Role        string           `json:"role,omitempty"`
	Content     string           `json:"content,omitempty"`
	ToolCalls   []llm.ToolCall   `json:"tool_calls,omitempty"`
	ToolResults []llm.ToolResult `json:"tool_results,omitempty"`
	Timestamp   int64            `json:"ts"`
	Model       string           `json:"model,omitempty"`
}

type Writer struct {
	mu        sync.Mutex
	file      *os.File
	path      string
	model     string
	wroteMeta bool
}

type Recorder struct {
	mu     sync.Mutex
	writer *Writer
	model  string
	first  bool
}

func NewRecorder(writer *Writer, model string) *Recorder {
	return &Recorder{writer: writer, model: model, first: true}
}

func (r *Recorder) SetWriter(writer *Writer) {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.writer = writer
	r.first = true
	if r.writer != nil {
		r.writer.SetModel(r.model)
	}
}

func (r *Recorder) SetModel(model string) {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.model = model
	if r.writer != nil {
		r.writer.SetModel(model)
	}
}

func (r *Recorder) Append(msg llm.Message) {
	if r == nil {
		return
	}
	r.mu.Lock()
	writer := r.writer
	model := r.model
	isFirst := r.first
	if r.first {
		r.first = false
	}
	r.mu.Unlock()
	_ = writer.Append(msg, model, isFirst)
}

func (r *Recorder) Replace(msgs []llm.Message) {
	if r == nil {
		return
	}
	r.mu.Lock()
	writer := r.writer
	r.mu.Unlock()
	if writer == nil {
		return
	}
	_ = writer.WriteCompactMarker()
	_ = writer.AppendAll(msgs)
}

func (r *Recorder) Close() error {
	if r == nil {
		return nil
	}
	r.mu.Lock()
	writer := r.writer
	r.writer = nil
	r.mu.Unlock()
	return writer.Close()
}

func NewWriter(sessionDir string) (*Writer, error) {
	if err := os.MkdirAll(sessionDir, 0o755); err != nil {
		return nil, err
	}
	return openWriter(sessionDir)
}

func OpenWriter(sessionDir string) (*Writer, error) {
	if _, err := os.Stat(sessionDir); err != nil {
		return nil, err
	}
	return openWriter(sessionDir)
}

func openWriter(sessionDir string) (*Writer, error) {
	path := filepath.Join(sessionDir, ConversationFile)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, err
	}
	return &Writer{file: f, path: path}, nil
}

func (w *Writer) Path() string {
	if w == nil {
		return ""
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.path
}

func (w *Writer) SetModel(model string) {
	if w == nil {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	w.model = model
}

func (w *Writer) Append(msg llm.Message, model string, isFirst bool) error {
	if w == nil {
		return nil
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if model == "" {
		model = w.model
	}
	entry := Entry{
		Role:        msg.Role,
		Content:     msg.Content,
		ToolCalls:   append([]llm.ToolCall(nil), msg.ToolCalls...),
		ToolResults: append([]llm.ToolResult(nil), msg.ToolResults...),
		Timestamp:   time.Now().Unix(),
	}
	if isFirst || (!w.wroteMeta && model != "") {
		entry.Model = model
		w.wroteMeta = true
	}
	if err := json.NewEncoder(w.file).Encode(entry); err != nil {
		return err
	}
	return w.file.Sync()
}

func (w *Writer) WriteCompactMarker() error {
	if w == nil {
		return nil
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if err := json.NewEncoder(w.file).Encode(Entry{Type: "compact", Timestamp: time.Now().Unix()}); err != nil {
		return err
	}
	return w.file.Sync()
}

func (w *Writer) AppendAll(msgs []llm.Message) error {
	for _, msg := range msgs {
		if err := w.Append(msg, "", false); err != nil {
			return err
		}
	}
	return nil
}

func (w *Writer) Close() error {
	if w == nil || w.file == nil {
		return nil
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	err := w.file.Close()
	w.file = nil
	return err
}
