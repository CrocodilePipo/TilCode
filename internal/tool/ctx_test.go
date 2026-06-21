package tool

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestResolvePathWithCwd(t *testing.T) {
	tmp := t.TempDir()
	ctx := WithCwd(context.Background(), tmp)
	if got, ok := CwdFromCtx(ctx); !ok || got != tmp {
		t.Fatalf("CwdFromCtx = %q, %v; want %q, true", got, ok, tmp)
	}
	want := filepath.Join(tmp, "a.txt")
	if got := ResolvePath(ctx, "a.txt"); got != want {
		t.Fatalf("ResolvePath = %q, want %q", got, want)
	}
	abs := filepath.Join(tmp, "abs.txt")
	if got := ResolvePath(ctx, abs); got != abs {
		t.Fatalf("ResolvePath abs = %q, want %q", got, abs)
	}
}

func TestFileToolsUseCwd(t *testing.T) {
	tmp := t.TempDir()
	ctx := WithCwd(context.Background(), tmp)
	writeArgs, _ := json.Marshal(map[string]string{"path": "a.txt", "content": "hello world"})
	if res := (writeFileTool{}).Execute(ctx, writeArgs); res.IsError {
		t.Fatalf("write_file failed: %s", res.Content)
	}
	readArgs, _ := json.Marshal(map[string]string{"path": "a.txt"})
	if res := (readFileTool{}).Execute(ctx, readArgs); res.IsError || !strings.Contains(res.Content, "hello world") {
		t.Fatalf("read_file = %#v", res)
	}
	editArgs, _ := json.Marshal(map[string]string{"path": "a.txt", "old_string": "hello", "new_string": "goodbye"})
	if res := (editFileTool{}).Execute(ctx, editArgs); res.IsError {
		t.Fatalf("edit_file failed: %s", res.Content)
	}
	data, err := os.ReadFile(filepath.Join(tmp, "a.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "goodbye world" {
		t.Fatalf("edited content = %q", string(data))
	}
}

func TestSearchAndBashToolsUseCwd(t *testing.T) {
	tmp := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmp, "needle.txt"), []byte("abc\nneedle\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ctx := WithCwd(context.Background(), tmp)
	globArgs, _ := json.Marshal(map[string]string{"pattern": "*.txt"})
	if res := (globTool{}).Execute(ctx, globArgs); res.IsError || !strings.Contains(res.Content, "needle.txt") {
		t.Fatalf("glob = %#v", res)
	}
	grepArgs, _ := json.Marshal(map[string]string{"pattern": "needle", "glob": "*.txt"})
	if res := (grepTool{}).Execute(ctx, grepArgs); res.IsError || !strings.Contains(res.Content, "needle") {
		t.Fatalf("grep = %#v", res)
	}
	command := "pwd"
	if runtime.GOOS == "windows" {
		command = "cd"
	}
	bashArgs, _ := json.Marshal(map[string]string{"command": command})
	if res := (bashTool{}).Execute(ctx, bashArgs); res.IsError || !strings.Contains(strings.ToLower(res.Content), strings.ToLower(tmp)) {
		t.Fatalf("bash = %#v; want cwd %s", res, tmp)
	}
}
