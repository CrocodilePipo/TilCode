package permission

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"tilcode/internal/llm"
)

func TestParseMode(t *testing.T) {
	cases := map[string]Mode{
		"default":           ModeDefault,
		"acceptEdits":       ModeAcceptEdits,
		"PLAN":              ModePlan,
		"bypassPermissions": ModeBypass,
	}
	for input, want := range cases {
		got, ok := ParseMode(input)
		if !ok || got != want {
			t.Fatalf("ParseMode(%q) = %v,%v want %v,true", input, got, ok, want)
		}
	}
	if got, ok := ParseMode("nope"); ok || got != ModeDefault {
		t.Fatalf("ParseMode unknown = %v,%v want default,false", got, ok)
	}
}

func TestBlacklist(t *testing.T) {
	for _, command := range []string{"rm -rf /", "rm -fr ~", ":(){ :|:& };:", "dd if=/dev/zero of=/dev/sda"} {
		if !hitsBlacklist(command) {
			t.Fatalf("expected blacklist hit for %q", command)
		}
	}
	for _, command := range []string{"rm -rf ./build", "git status", "ls -la"} {
		if hitsBlacklist(command) {
			t.Fatalf("unexpected blacklist hit for %q", command)
		}
	}
}

func TestSandbox(t *testing.T) {
	root := tempDir(t)
	engine, err := NewEngine(root)
	if err != nil {
		t.Fatal(err)
	}
	if !engine.sandboxOK("src/new/deep/file.txt") {
		t.Fatal("new nested project file should be inside sandbox")
	}
	outsideDir := tempDir(t)
	outside := filepath.Join(outsideDir, "outside.txt")
	if engine.sandboxOK(outside) {
		t.Fatal("outside absolute path should be denied")
	}
	if engine.sandboxOK(filepath.Join("..", filepath.Base(outside))) {
		t.Fatal("../ outside path should be denied")
	}
	if runtime.GOOS != "windows" {
		link := filepath.Join(root, "link")
		if err := os.Symlink(filepath.Dir(outside), link); err != nil {
			t.Fatal(err)
		}
		if engine.sandboxOK(filepath.Join(link, "outside.txt")) {
			t.Fatal("symlink escaping project root should be denied")
		}
	}
}

func TestRuleMatching(t *testing.T) {
	rule, ok := parseRule("Bash(git *)")
	if !ok || rule.Tool != "Bash" || rule.Pattern != "git *" {
		t.Fatalf("bad parsed rule: %+v %v", rule, ok)
	}
	read, ok := parseRule("Read")
	if !ok || read.Tool != "Read" || read.Pattern != "" {
		t.Fatalf("bad read rule: %+v %v", read, ok)
	}
	if !matchPattern("git *", "git status") || matchPattern("git *", "npm i") {
		t.Fatal("command glob mismatch")
	}
	if !matchPattern("src/**", "src/a/b.go") || matchPattern("src/**", "docs/x") {
		t.Fatal("path glob mismatch")
	}
	rs := RuleSet{
		allow: []Rule{{Tool: "Bash", Pattern: "git *", Allow: true}},
		deny:  []Rule{{Tool: "Bash", Pattern: "git push", Allow: false}},
	}
	if d, hit := rs.match("Bash", "git push"); !hit || d != Deny {
		t.Fatalf("deny should win, got %v %v", d, hit)
	}
}

func TestEngineChecksModesAndRules(t *testing.T) {
	root := tempDir(t)
	projectSettings := Settings{DefaultMode: "acceptEdits"}
	localSettings := Settings{DefaultMode: "plan"}
	localSettings.Permissions.Allow = []string{"Bash(git status)", "Write(src/**)"}
	localSettings.Permissions.Deny = []string{"Bash(git push)"}
	mustWriteSettings(t, filepath.Join(root, ".tilcode", "settings.yaml"), projectSettings)
	mustWriteSettings(t, filepath.Join(root, ".tilcode", "settings.local.yaml"), localSettings)
	engine, err := NewEngine(root)
	if err != nil {
		t.Fatal(err)
	}
	if engine.StartMode() != ModePlan {
		t.Fatalf("start mode = %v, want plan", engine.StartMode())
	}
	if d, _ := engine.Check(ModeDefault, bashCall("git status"), false); d != Allow {
		t.Fatalf("git status should be allowed, got %v", d)
	}
	if d, _ := engine.Check(ModeBypass, bashCall("git push"), false); d != Deny {
		t.Fatalf("deny rule should beat bypass, got %v", d)
	}
	if d, _ := engine.Check(ModeBypass, bashCall("rm -rf /"), false); d != Deny {
		t.Fatalf("blacklist should beat bypass, got %v", d)
	}
	if d, _ := engine.Check(ModeDefault, writeCall("src/a/b.go"), false); d != Allow {
		t.Fatalf("Write(src/**) should allow src/a/b.go, got %v", d)
	}
	if d, _ := engine.Check(ModeDefault, writeCall("docs/x"), false); d != Ask {
		t.Fatalf("default write without rule should ask, got %v", d)
	}
	if d, _ := engine.Check(ModeAcceptEdits, writeCall("docs/x"), false); d != Allow {
		t.Fatalf("acceptEdits write should allow, got %v", d)
	}
	if d, _ := engine.Check(ModeDefault, readCall(filepath.Join(root, "file.txt")), true); d != Allow {
		t.Fatalf("read should allow, got %v", d)
	}
	if d, reason := engine.Check(ModeBypass, readCall(filepath.Join(tempDir(t), "outside.txt")), true); d != Deny || !strings.Contains(reason, "outside") {
		t.Fatalf("outside read should deny, got %v %q", d, reason)
	}
}

func TestPersistLocalAllow(t *testing.T) {
	root := tempDir(t)
	engine, err := NewEngine(root)
	if err != nil {
		t.Fatal(err)
	}
	call := bashCall("go test ./...")
	if err := engine.PersistLocalAllow(call); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, ".tilcode", "settings.local.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "Bash(go test ./...)") {
		t.Fatalf("local settings missing rule: %s", data)
	}
	reloaded, err := NewEngine(root)
	if err != nil {
		t.Fatal(err)
	}
	if d, _ := reloaded.Check(ModeDefault, call, false); d != Allow {
		t.Fatalf("persisted rule should allow, got %v", d)
	}
}

func TestExtractTargetSafetyDefaults(t *testing.T) {
	if _, isFile, ok := extractTarget(llm.ToolCall{Name: "read_file", Input: json.RawMessage(`not-json`)}); ok || !isFile {
		t.Fatalf("invalid file args should fail as file target")
	}
	if target, isFile, ok := extractTarget(llm.ToolCall{Name: "bash", Input: json.RawMessage(`{}`)}); ok || isFile || target != "" {
		t.Fatalf("missing bash command should fail non-file target")
	}
	if categorize("missing_tool", false) != CategoryExec {
		t.Fatal("unknown side-effect tool should be treated as exec")
	}
}

func bashCall(command string) llm.ToolCall {
	return llm.ToolCall{ID: "bash", Name: "bash", Input: raw(map[string]any{"command": command})}
}

func readCall(path string) llm.ToolCall {
	return llm.ToolCall{ID: "read", Name: "read_file", Input: raw(map[string]any{"path": path})}
}

func writeCall(path string) llm.ToolCall {
	return llm.ToolCall{ID: "write", Name: "write_file", Input: raw(map[string]any{"path": path, "content": "x"})}
}

func raw(v map[string]any) json.RawMessage {
	data, _ := json.Marshal(v)
	return data
}

func mustWriteSettings(t *testing.T, path string, settings Settings) {
	t.Helper()
	data, err := yaml.Marshal(settings)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func tempDir(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp(".", "perm-test-")
	if err != nil {
		t.Fatal(err)
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(abs) })
	return abs
}
