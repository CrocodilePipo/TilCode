package memory

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"tilcode/internal/llm"
)

func TestStoreApplyCreateUpdateDelete(t *testing.T) {
	store := NewStore(t.TempDir())
	create := UpdateAction{Action: "create", Level: "project", Type: string(TypeProjectKnowledge), Title: "API rules", Slug: "api_rules", Content: "Use JSON."}
	if err := store.Apply([]UpdateAction{create}); err != nil {
		t.Fatal(err)
	}
	index, _ := store.LoadIndex()
	if !strings.Contains(index, "API rules") || !strings.Contains(index, "project_knowledge_api_rules.md") {
		t.Fatalf("index after create = %q", index)
	}
	update := UpdateAction{Action: "update", Level: "project", Filename: "project_knowledge_api_rules.md", Type: string(TypeProjectKnowledge), Title: "API rules", Content: "Use YAML."}
	if err := store.Apply([]UpdateAction{update}); err != nil {
		t.Fatal(err)
	}
	index, _ = store.LoadIndex()
	if !strings.Contains(index, "Use YAML.") {
		t.Fatalf("index after update = %q", index)
	}
	del := UpdateAction{Action: "delete", Level: "project", Filename: "project_knowledge_api_rules.md"}
	if err := store.Apply([]UpdateAction{del}); err != nil {
		t.Fatal(err)
	}
	index, _ = store.LoadIndex()
	if strings.Contains(index, "API rules") {
		t.Fatalf("index after delete = %q", index)
	}
}

func TestManagerLoadIndexAndUpdate(t *testing.T) {
	project := t.TempDir()
	user := t.TempDir()
	provider := &memoryFakeProvider{reply: `[{"action":"create","level":"user","type":"user_preference","title":"Short replies","slug":"short_replies","content":"Prefer short replies."}]`}
	manager := NewManager(project, user, provider, "fake")
	manager.update(context.Background(), []llm.Message{{Role: llm.RoleUser, Content: "remember short replies"}})

	index := manager.LoadIndex()
	if !strings.Contains(index, "Short replies") {
		t.Fatalf("index = %q", index)
	}
}

func TestManagerExplicitUserRoleFallback(t *testing.T) {
	project := t.TempDir()
	user := t.TempDir()
	provider := &memoryFakeProvider{reply: `[]`}
	manager := NewManager(project, user, provider, "fake")
	manager.update(context.Background(), []llm.Message{{Role: llm.RoleUser, Content: "记住我是 Go 工程师，具备深入 Go 语言专业知识"}})

	index := manager.LoadIndex()
	if !strings.Contains(index, "User role") || !strings.Contains(index, "user_role.md") {
		t.Fatalf("index = %q", index)
	}
	data, err := os.ReadFile(filepath.Join(user, "user_role.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "Go 工程师") {
		t.Fatalf("user_role.md = %q", string(data))
	}
	if provider.calls != 0 {
		t.Fatalf("provider calls = %d, want 0", provider.calls)
	}
}

type memoryFakeProvider struct {
	reply string
	calls int
}

func (f *memoryFakeProvider) Name() string  { return "fake" }
func (f *memoryFakeProvider) Model() string { return "fake" }

func (f *memoryFakeProvider) Stream(ctx context.Context, req llm.Request) <-chan llm.StreamEvent {
	f.calls++
	ch := make(chan llm.StreamEvent, 1)
	go func() {
		defer close(ch)
		ch <- llm.StreamEvent{Text: f.reply, Done: true}
	}()
	return ch
}
