package mcp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadConfigMergesLayersAndExpandsSelectedFields(t *testing.T) {
	tmp := t.TempDir()
	home := filepath.Join(tmp, "home")
	root := filepath.Join(tmp, "project")
	if err := os.MkdirAll(filepath.Join(home, ".tilcode"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}

	writeFile(t, filepath.Join(home, ".tilcode", "config.yaml"), `
mcp_servers:
  shared:
    type: stdio
    command: user-command
    args: ["${MCP_TOKEN}"]
    env:
      TOKEN: "${MCP_TOKEN}"
  user_only:
    type: http
    url: https://user.example/mcp
    headers:
      Authorization: "Bearer ${MCP_TOKEN}"
`)
	writeFile(t, filepath.Join(root, ".tilcode.yaml"), `
mcp_servers:
  shared:
    type: http
    url: https://project.example/mcp
    headers:
      Authorization: "Bearer ${MISSING_TOKEN}"
`)

	restore := stubConfigEnv(t, home, map[string]string{"MCP_TOKEN": "secret"})
	defer restore()

	var warnings []string
	oldWarn := warnf
	warnf = func(format string, args ...any) { warnings = append(warnings, format) }
	defer func() { warnf = oldWarn }()

	cfg, err := LoadConfig(root)
	if err != nil {
		t.Fatal(err)
	}

	if got := cfg.Servers["shared"].Type; got != serverTypeHTTP {
		t.Fatalf("shared type = %q, want project override http", got)
	}
	if got := cfg.Servers["shared"].Command; got != "" {
		t.Fatalf("shared command = %q, want full project override", got)
	}
	if got := cfg.Servers["shared"].Headers["Authorization"]; got != "Bearer " {
		t.Fatalf("undefined env expansion = %q, want empty replacement", got)
	}
	if got := cfg.Servers["user_only"].Headers["Authorization"]; got != "Bearer secret" {
		t.Fatalf("header expansion = %q", got)
	}
	if got := cfg.Servers["user_only"].URL; got != "https://user.example/mcp" {
		t.Fatalf("user_only url = %q", got)
	}
	if got := cfg.Servers["shared"].Args; len(got) != 0 {
		t.Fatalf("project shared args = %#v, want no args from user layer", got)
	}
	if len(warnings) == 0 {
		t.Fatal("expected undefined env warning")
	}
}

func TestLoadConfigSkipsInvalidLayerAndServers(t *testing.T) {
	tmp := t.TempDir()
	home := filepath.Join(tmp, "home")
	root := filepath.Join(tmp, "project")
	if err := os.MkdirAll(filepath.Join(home, ".tilcode"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}

	writeFile(t, filepath.Join(home, ".tilcode", "config.yaml"), `mcp_servers: [`)
	writeFile(t, filepath.Join(root, ".tilcode.yaml"), `
mcp_servers:
  missing_type:
    command: node
  missing_command:
    type: stdio
  missing_url:
    type: http
  ok:
    type: stdio
    command: node
`)

	restore := stubConfigEnv(t, home, nil)
	defer restore()

	var warnings []string
	oldWarn := warnf
	warnf = func(format string, args ...any) { warnings = append(warnings, format) }
	defer func() { warnf = oldWarn }()

	cfg, err := LoadConfig(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Servers) != 1 {
		t.Fatalf("server count = %d, want 1", len(cfg.Servers))
	}
	if _, ok := cfg.Servers["ok"]; !ok {
		t.Fatal("expected ok server")
	}
	if len(warnings) < 4 {
		t.Fatalf("warnings = %d, want invalid layer and invalid servers", len(warnings))
	}
}

func TestLoadConfigAcceptsNamedServerList(t *testing.T) {
	tmp := t.TempDir()
	home := filepath.Join(tmp, "home")
	root := filepath.Join(tmp, "project")
	if err := os.MkdirAll(filepath.Join(home, ".tilcode"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}

	writeFile(t, filepath.Join(root, ".tilcode.yaml"), `
mcp_servers:
  - name: context7
    command: npx
    args: ["-y", "@upstash/context7-mcp"]
  - name: docs
    url: https://example.com/mcp
`)

	restore := stubConfigEnv(t, home, nil)
	defer restore()

	cfg, err := LoadConfig(root)
	if err != nil {
		t.Fatal(err)
	}
	context7 := cfg.Servers["context7"]
	if context7.Type != serverTypeStdio {
		t.Fatalf("context7 type = %q, want inferred stdio", context7.Type)
	}
	if context7.Command != "npx" {
		t.Fatalf("context7 command = %q", context7.Command)
	}
	if len(context7.Args) != 2 || context7.Args[1] != "@upstash/context7-mcp" {
		t.Fatalf("context7 args = %#v", context7.Args)
	}
	if got := cfg.Servers["docs"].Type; got != serverTypeHTTP {
		t.Fatalf("docs type = %q, want inferred http", got)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(strings.TrimSpace(content)+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func stubConfigEnv(t *testing.T, home string, values map[string]string) func() {
	t.Helper()
	oldHome := homeDir
	oldLookup := lookupEnvVar
	homeDir = func() (string, error) { return home, nil }
	lookupEnvVar = func(key string) (string, bool) {
		value, ok := values[key]
		return value, ok
	}
	return func() {
		homeDir = oldHome
		lookupEnvVar = oldLookup
	}
}
