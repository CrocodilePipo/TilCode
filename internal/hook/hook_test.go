package hook

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestEventBlocking(t *testing.T) {
	if !IsBlocking(EventPreToolUse) || !IsBlocking(EventUserPromptSubmit) {
		t.Fatal("blocking events not recognized")
	}
	if IsBlocking(EventPostToolUse) || IsBlocking(EventSessionStart) {
		t.Fatal("non-blocking events should not block")
	}
}

func TestLoaderSkipsBadHooks(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "hooks.yaml")
	data := []byte(`
hooks:
  - name: bad
    event: PreToolUse
    async: true
    action:
      type: shell
      command: "echo bad"
  - name: good
    event: SessionStart
    action:
      type: prompt
      text: "hello"
`)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	engine := LoadFiles(path)
	rules := engine.Rules()
	if len(rules) != 1 || rules[0].Name != "good" {
		t.Fatalf("rules = %+v, want only good", rules)
	}
}

func TestDispatchPromptAndOnlyOnce(t *testing.T) {
	engine := NewEngine([]Rule{
		{
			Name:     "once",
			Event:    EventSessionStart,
			OnlyOnce: true,
			Action:   Action{Type: ActionPrompt, Prompt: &PromptAction{Text: "remember me"}},
			Timeout:  defaultTimeout,
		},
	}, nil)
	first := engine.Dispatch(context.Background(), EventSessionStart, Payload{})
	if got := strings.Join(first.InjectedPrompts, "\n"); got != "remember me" {
		t.Fatalf("first prompts = %q", got)
	}
	second := engine.Dispatch(context.Background(), EventSessionStart, Payload{})
	if len(second.InjectedPrompts) != 0 {
		t.Fatalf("only_once should skip second dispatch: %+v", second)
	}
	engine.ResetForNewSession()
	third := engine.Dispatch(context.Background(), EventSessionStart, Payload{})
	if len(third.InjectedPrompts) != 1 {
		t.Fatal("reset should allow only_once hook again")
	}
}

func TestShellExit2Blocks(t *testing.T) {
	command := "echo blocked >&2; exit 2"
	if runtime.GOOS == "windows" {
		command = "echo blocked 1>&2 & exit /B 2"
	}
	engine := NewEngine([]Rule{{
		Name:    "blocker",
		Event:   EventUserPromptSubmit,
		Action:  Action{Type: ActionShell, Shell: &ShellAction{Command: command}},
		Timeout: defaultTimeout,
	}}, nil)
	result := engine.Dispatch(context.Background(), EventUserPromptSubmit, Payload{"prompt": "x"})
	if !result.Blocked || result.BlockingHookName != "blocker" || !strings.Contains(result.Reason, "blocked") {
		t.Fatalf("dispatch result = %+v", result)
	}
}

func TestHTTPBlocks(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method = %s", r.Method)
		}
		_, _ = fmt.Fprint(w, `{"decision":"block","reason":"network policy"}`)
	}))
	defer server.Close()
	engine := NewEngine([]Rule{{
		Name:    "http-block",
		Event:   EventPreToolUse,
		Action:  Action{Type: ActionHTTP, HTTP: &HTTPAction{URL: server.URL, Method: http.MethodPost}},
		Timeout: defaultTimeout,
	}}, nil)
	result := engine.Dispatch(context.Background(), EventPreToolUse, Payload{"tool_name": "bash"})
	if !result.Blocked || result.Reason != "network policy" {
		t.Fatalf("dispatch result = %+v", result)
	}
}

func TestConditionDotPath(t *testing.T) {
	engine := LoadFiles(writeHookFile(t, `
hooks:
  - name: go-write
    event: PostToolUse
    if:
      all_of:
        - field: tool_input.path
          match: { type: glob, value: "**/*.go" }
        - field: is_error
          match: { type: exact, value: "false" }
    action:
      type: prompt
      text: "format go"
`))
	result := engine.Dispatch(context.Background(), EventPostToolUse, Payload{
		"tool_input": map[string]any{"path": "cmd/x/main.go"},
		"is_error":   false,
	})
	if len(result.InjectedPrompts) != 1 {
		t.Fatalf("expected condition match, got %+v", result)
	}
}

func writeHookFile(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "hooks.yaml")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}
