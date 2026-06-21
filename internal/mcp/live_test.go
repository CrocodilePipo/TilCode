package mcp

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestLiveConfiguredContext7(t *testing.T) {
	if os.Getenv("TILCODE_MCP_LIVE") != "1" {
		t.Skip("set TILCODE_MCP_LIVE=1 to connect configured MCP servers")
	}

	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadConfig(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := cfg.Servers["context7"]; !ok {
		t.Fatalf("context7 server not found in %s", filepath.Join(root, ".tilcode.yaml"))
	}

	mgr := NewManager(context.Background(), cfg, "test")
	defer mgr.Close()

	tools := mgr.Tools()
	if len(tools) == 0 {
		t.Fatal("no MCP tools registered")
	}
	for _, tool := range tools {
		t.Logf("registered MCP tool: %s", tool.Name())
	}
}
