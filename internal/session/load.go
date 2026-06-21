package session

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"tilcode/internal/llm"
)

type LoadedSession struct {
	Messages    []llm.Message
	LastMessage time.Time
}

func LoadSession(sessionDir string) ([]llm.Message, error) {
	loaded, err := LoadSessionWithMeta(sessionDir)
	if err != nil {
		return nil, err
	}
	return loaded.Messages, nil
}

func LoadSessionWithMeta(sessionDir string) (LoadedSession, error) {
	f, err := os.Open(filepath.Join(sessionDir, ConversationFile))
	if err != nil {
		return LoadedSession{}, err
	}
	defer f.Close()

	var all []Entry
	lastCompact := -1
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		var entry Entry
		if err := json.Unmarshal(scanner.Bytes(), &entry); err != nil {
			continue
		}
		if entry.Type == "compact" {
			lastCompact = len(all)
		}
		all = append(all, entry)
	}
	if err := scanner.Err(); err != nil {
		return LoadedSession{}, err
	}

	var msgs []llm.Message
	var last time.Time
	for _, entry := range all[lastCompact+1:] {
		if entry.Type != "" || entry.Role == "" {
			continue
		}
		msgs = append(msgs, llm.Message{
			Role:        entry.Role,
			Content:     entry.Content,
			ToolCalls:   append([]llm.ToolCall(nil), entry.ToolCalls...),
			ToolResults: append([]llm.ToolResult(nil), entry.ToolResults...),
		})
		if entry.Timestamp > 0 {
			last = time.Unix(entry.Timestamp, 0)
		}
	}
	return LoadedSession{Messages: truncateOrphanedToolCalls(msgs), LastMessage: last}, nil
}

func truncateOrphanedToolCalls(msgs []llm.Message) []llm.Message {
	if len(msgs) == 0 {
		return nil
	}
	last := msgs[len(msgs)-1]
	if last.Role == llm.RoleAssistant && len(last.ToolCalls) > 0 {
		return cloneMessages(msgs[:len(msgs)-1])
	}
	return cloneMessages(msgs)
}

func cloneMessages(msgs []llm.Message) []llm.Message {
	out := make([]llm.Message, len(msgs))
	for i, msg := range msgs {
		out[i] = msg
		out[i].ToolCalls = append([]llm.ToolCall(nil), msg.ToolCalls...)
		out[i].ToolResults = append([]llm.ToolResult(nil), msg.ToolResults...)
	}
	return out
}
