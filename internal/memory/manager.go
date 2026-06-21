package memory

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"

	"tilcode/internal/llm"
)

const maxInjectedIndex = 25 * 1024

type Manager struct {
	projectStore *Store
	userStore    *Store
	provider     llm.Provider
	model        string
	mu           sync.Mutex
}

func NewManager(projectDir, userDir string, provider llm.Provider, model string) *Manager {
	return &Manager{
		projectStore: NewStore(projectDir),
		userStore:    NewStore(userDir),
		provider:     provider,
		model:        model,
	}
}

func (m *Manager) SetProvider(provider llm.Provider, model string) {
	if m == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.provider = provider
	m.model = model
}

func (m *Manager) ProjectDir() string {
	if m == nil || m.projectStore == nil {
		return ""
	}
	return m.projectStore.Dir()
}

func (m *Manager) UserDir() string {
	if m == nil || m.userStore == nil {
		return ""
	}
	return m.userStore.Dir()
}

func (m *Manager) LoadIndex() string {
	if m == nil {
		return ""
	}
	project, _ := m.projectStore.LoadIndex()
	user, _ := m.userStore.LoadIndex()
	var parts []string
	if strings.TrimSpace(project) != "" {
		parts = append(parts, "# Project memory\n"+strings.TrimSpace(project))
	}
	if strings.TrimSpace(user) != "" {
		parts = append(parts, "# User memory\n"+strings.TrimSpace(user))
	}
	text := strings.Join(parts, "\n\n")
	if len(text) > maxInjectedIndex {
		text = text[:maxInjectedIndex] + "\n(index truncated)"
	}
	return text
}

func (m *Manager) ListFiles() (project []string, user []string) {
	if m == nil {
		return nil, nil
	}
	if m.projectStore != nil {
		project = listMemoryFiles(m.projectStore.Dir())
	}
	if m.userStore != nil {
		user = listMemoryFiles(m.userStore.Dir())
	}
	return project, user
}

func listMemoryFiles(dir string) []string {
	if dir == "" {
		return nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.EqualFold(filepath.Ext(entry.Name()), ".md") {
			continue
		}
		names = append(names, entry.Name())
	}
	sort.Strings(names)
	return names
}

func (m *Manager) UpdateAsync(ctx context.Context, recentMsgs []llm.Message) {
	if m == nil {
		return
	}
	msgs := cloneMessages(recentMsgs)
	go m.update(ctx, msgs)
}

func (m *Manager) update(ctx context.Context, recentMsgs []llm.Message) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.applyExplicitFallback(recentMsgs) {
		return
	}
	if m.provider == nil {
		return
	}
	req := llm.Request{
		System: llm.System{Stable: updatePrompt},
		Messages: []llm.Message{
			{Role: llm.RoleUser, Content: "Existing memory index:\n" + m.LoadIndex() + "\n\nRecent conversation JSON:\n" + renderMessagesJSON(recentMsgs)},
		},
	}
	var b strings.Builder
	for event := range m.provider.Stream(ctx, req) {
		if event.Err != nil {
			log.Printf("memory: update failed: %v", event.Err)
			return
		}
		b.WriteString(event.Text)
		if event.Done {
			break
		}
	}
	var actions []UpdateAction
	if err := json.Unmarshal([]byte(extractJSONArray(b.String())), &actions); err != nil {
		log.Printf("memory: parse update response: %v", err)
		return
	}
	var projectActions, userActions []UpdateAction
	for _, action := range actions {
		switch strings.ToLower(action.Level) {
		case "project":
			projectActions = append(projectActions, action)
		case "user":
			userActions = append(userActions, action)
		}
	}
	if err := m.projectStore.Apply(projectActions); err != nil {
		log.Printf("memory: apply project actions: %v", err)
	}
	if err := m.userStore.Apply(userActions); err != nil {
		log.Printf("memory: apply user actions: %v", err)
	}
}

func (m *Manager) applyExplicitFallback(recentMsgs []llm.Message) bool {
	if m == nil || m.userStore == nil {
		return false
	}
	for _, msg := range recentMsgs {
		if msg.Role != llm.RoleUser {
			continue
		}
		role := extractUserRoleMemory(msg.Content)
		if role == "" {
			continue
		}
		err := m.userStore.Apply([]UpdateAction{{
			Action:   "update",
			Level:    "user",
			Type:     string(TypeUserPreference),
			Filename: "user_role.md",
			Title:    "User role",
			Content:  role,
		}})
		if err != nil {
			log.Printf("memory: apply explicit fallback: %v", err)
		}
		return true
	}
	return false
}

func extractUserRoleMemory(text string) string {
	text = strings.TrimSpace(text)
	if text == "" || !containsAny(strings.ToLower(text), []string{"记住", "记忆", "别忘", "remember", "memo"}) {
		return ""
	}
	cleaned := strings.TrimSpace(text)
	for _, prefix := range []string{"记住", "请记住", "帮我记住", "记忆", "别忘了", "别忘", "remember", "memo"} {
		cleaned = strings.TrimSpace(strings.TrimPrefix(cleaned, prefix))
	}
	patterns := []*regexp.Regexp{
		regexp.MustCompile(`我是一名(.+)`),
		regexp.MustCompile(`我的身份是(.+)`),
		regexp.MustCompile(`我是(.+)`),
		regexp.MustCompile(`(?i)i am (.+)`),
	}
	for _, pattern := range patterns {
		match := pattern.FindStringSubmatch(cleaned)
		if len(match) == 2 {
			value := strings.TrimSpace(match[1])
			value = strings.Trim(value, "。.;； ")
			if value != "" {
				return "用户身份：" + value
			}
		}
	}
	return ""
}

func containsAny(text string, keywords []string) bool {
	for _, keyword := range keywords {
		if strings.Contains(text, strings.ToLower(keyword)) {
			return true
		}
	}
	return false
}

func renderMessagesJSON(msgs []llm.Message) string {
	data, err := json.Marshal(msgs)
	if err != nil {
		return "[]"
	}
	return string(data)
}

func extractJSONArray(text string) string {
	text = strings.TrimSpace(text)
	start := strings.Index(text, "[")
	end := strings.LastIndex(text, "]")
	if start >= 0 && end >= start {
		return text[start : end+1]
	}
	return text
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
