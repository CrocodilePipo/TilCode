package subagent

import (
	"os"
	"path/filepath"
	"testing"

	"tilcode/internal/permission"
)

func TestParseDefinition(t *testing.T) {
	data := []byte(`---
name: auto-bash
description: test agent
tools: [bash]
disallowedTools: [write_file]
model: sonnet
maxTurns: 5
permissionMode: dontAsk
background: true
isolation: worktree
---
Run commands.
`)
	def, err := ParseDefinition(data, "x.md", SourceProject)
	if err != nil {
		t.Fatal(err)
	}
	if def.Name != "auto-bash" || !def.DontAsk || def.PermissionMode != permission.ModeDefault || !def.Background {
		t.Fatalf("bad definition: %+v", def)
	}
	if def.Isolation != "worktree" {
		t.Fatalf("isolation = %q, want worktree", def.Isolation)
	}
	if def.SystemPrompt != "Run commands." || def.Tools[0] != "bash" || def.DisallowedTools[0] != "write_file" {
		t.Fatalf("bad body/tools: %+v", def)
	}
}

func TestBuiltinAndCatalogOverride(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, ".tilcode", "agents")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "explore.md"), []byte(`---
name: Explore
description: project explore
---
project prompt
`), 0o644); err != nil {
		t.Fatal(err)
	}
	cat := LoadCatalog(root)
	def, ok := cat.Resolve("Explore")
	if !ok {
		t.Fatal("Explore not found")
	}
	if def.Source != SourceProject || def.SystemPrompt != "project prompt" {
		t.Fatalf("override failed: %+v", def)
	}
	if fork := cat.ForkDefinition(); !fork.IsFork() {
		t.Fatal("fork definition should be fork")
	}
}
