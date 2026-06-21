package tool

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestRegistryDefinitions(t *testing.T) {
	r := NewDefaultRegistry()
	want := []string{"read_file", "write_file", "edit_file", "bash", "glob", "grep"}
	defs := r.Definitions()
	if len(defs) != len(want) {
		t.Fatalf("expected %d definitions, got %d", len(want), len(defs))
	}
	for i, name := range want {
		if defs[i].Name != name {
			t.Fatalf("definition %d name = %q, want %q", i, defs[i].Name, name)
		}
		if _, ok := r.Get(name); !ok {
			t.Fatalf("expected Get(%q) to hit", name)
		}
	}
	if _, ok := r.Get("missing"); ok {
		t.Fatal("expected Get(missing) to miss")
	}
}

type hiddenTestTool struct{}

func (hiddenTestTool) Name() string               { return "HiddenTool" }
func (hiddenTestTool) Description() string        { return "hidden" }
func (hiddenTestTool) Parameters() map[string]any { return map[string]any{"type": "object"} }
func (hiddenTestTool) ReadOnly() bool             { return true }
func (hiddenTestTool) Execute(context.Context, json.RawMessage) Result {
	return Result{Content: "ok"}
}
func (hiddenTestTool) IsHidden() bool { return true }

func TestHiddenToolOnlyAppearsWhenExplicitlyAllowed(t *testing.T) {
	r := NewDefaultRegistry()
	r.Register(hiddenTestTool{})
	for _, def := range r.Definitions() {
		if def.Name == "HiddenTool" {
			t.Fatal("hidden tool should not appear in default definitions")
		}
	}
	found := false
	for _, def := range r.DefinitionsFiltered([]string{"HiddenTool"}) {
		if def.Name == "HiddenTool" {
			found = true
		}
	}
	if !found {
		t.Fatal("hidden tool should appear when explicitly allowed")
	}
}

func TestReadFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(path, []byte("one\ntwo"), 0o644); err != nil {
		t.Fatal(err)
	}

	res := execute(readFileTool{}, map[string]any{"path": path})
	if res.IsError {
		t.Fatalf("read_file returned error: %s", res.Content)
	}
	if !strings.Contains(res.Content, "     1\tone") || !strings.Contains(res.Content, "     2\ttwo") {
		t.Fatalf("read_file did not include line numbers: %q", res.Content)
	}

	res = execute(readFileTool{}, map[string]any{"path": filepath.Join(dir, "missing.txt")})
	if !res.IsError {
		t.Fatalf("read_file missing file should be IsError: %+v", res)
	}
}

func TestWriteFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a", "b", "c.txt")
	res := execute(writeFileTool{}, map[string]any{"path": path, "content": "hello"})
	if res.IsError {
		t.Fatalf("write_file returned error: %s", res.Content)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "hello" {
		t.Fatalf("written content = %q", data)
	}
}

func TestEditFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(path, []byte("alpha\nbeta\ngamma\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	res := execute(editFileTool{}, map[string]any{"path": path, "old_string": "beta", "new_string": "BETA"})
	if res.IsError {
		t.Fatalf("edit_file returned error: %s", res.Content)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "BETA") {
		t.Fatalf("edit did not write replacement: %q", data)
	}

	res = execute(editFileTool{}, map[string]any{"path": path, "old_string": "missing", "new_string": "x"})
	if !res.IsError || !strings.Contains(res.Content, "not found") {
		t.Fatalf("expected not found error, got %+v", res)
	}

	if err := os.WriteFile(path, []byte("dup dup"), 0o644); err != nil {
		t.Fatal(err)
	}
	res = execute(editFileTool{}, map[string]any{"path": path, "old_string": "dup", "new_string": "x"})
	if !res.IsError || !strings.Contains(res.Content, "matched 2 places") {
		t.Fatalf("expected non-unique error, got %+v", res)
	}
}

func TestBash(t *testing.T) {
	res := execute(bashTool{}, map[string]any{"command": "echo hi"})
	if res.IsError {
		t.Fatalf("bash echo returned error: %s", res.Content)
	}
	if !strings.Contains(res.Content, "hi") || !strings.Contains(res.Content, "exit_code: 0") {
		t.Fatalf("unexpected bash output: %q", res.Content)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	command := "sleep 1"
	if runtime.GOOS == "windows" {
		command = "ping -n 2 127.0.0.1 > nul"
	}
	args, _ := json.Marshal(map[string]any{"command": command})
	res = bashTool{}.Execute(ctx, args)
	if !res.IsError || !strings.Contains(res.Content, "timed out") {
		t.Fatalf("expected timeout error, got %+v", res)
	}
}

func TestGlobAndGrep(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "a.go"), "package main\nfunc hello() {}\n")
	mustWrite(t, filepath.Join(dir, "nested", "b.go"), "package nested\nvar target = true\n")
	mustWrite(t, filepath.Join(dir, "nested", "note.txt"), "target text\n")

	res := execute(globTool{}, map[string]any{"path": dir, "pattern": "**/*.go"})
	if res.IsError {
		t.Fatalf("glob returned error: %s", res.Content)
	}
	if !strings.Contains(res.Content, "a.go") || !strings.Contains(res.Content, "nested/b.go") {
		t.Fatalf("glob did not match expected files: %q", res.Content)
	}

	res = execute(grepTool{}, map[string]any{"path": dir, "glob": "**/*.go", "pattern": "target"})
	if res.IsError {
		t.Fatalf("grep returned error: %s", res.Content)
	}
	if !strings.Contains(res.Content, "nested/b.go:2:var target = true") {
		t.Fatalf("grep did not include expected hit: %q", res.Content)
	}
}

func execute(t Tool, payload map[string]any) Result {
	args, _ := json.Marshal(payload)
	return t.Execute(context.Background(), args)
}

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
