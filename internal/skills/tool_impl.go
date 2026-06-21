package skills

import (
	"bytes"
	"context"
	"encoding/json"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"tilcode/internal/tool"
)

type skillTool struct {
	name        string
	description string
	schema      map[string]any
	command     []string
	baseDir     string
}

func NewSkillTool(spec ToolSpec) tool.Tool {
	schema := map[string]any{"type": "object"}
	if len(spec.InputSchema) > 0 {
		_ = json.Unmarshal(spec.InputSchema, &schema)
	}
	desc := strings.TrimSpace(spec.Description)
	if desc == "" {
		desc = "Skill-provided tool " + spec.Name
	}
	return &skillTool{
		name:        spec.Name,
		description: desc,
		schema:      schema,
		command:     append([]string(nil), spec.Command...),
		baseDir:     spec.BaseDir,
	}
}

func (t *skillTool) Name() string               { return t.name }
func (t *skillTool) Description() string        { return t.description }
func (t *skillTool) Parameters() map[string]any { return t.schema }
func (t *skillTool) ReadOnly() bool             { return false }

func (t *skillTool) Execute(ctx context.Context, args json.RawMessage) tool.Result {
	if len(t.command) == 0 {
		return tool.Result{Content: "skill tool missing command", IsError: true}
	}
	exe := t.command[0]
	if !filepath.IsAbs(exe) {
		exe = filepath.Join(t.baseDir, "references", exe)
	}
	callCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(callCtx, exe, t.command[1:]...)
	if runtime.GOOS == "windows" && strings.HasSuffix(strings.ToLower(exe), ".cmd") {
		cmd = exec.CommandContext(callCtx, "cmd", append([]string{"/C", exe}, t.command[1:]...)...)
	}
	cmd.Dir = t.baseDir
	cmd.Stdin = bytes.NewReader(args)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if callCtx.Err() == context.DeadlineExceeded {
		return tool.Result{Content: "skill tool timed out", IsError: true}
	}
	content := strings.TrimSpace(stdout.String())
	if err != nil {
		if stderr.Len() > 0 {
			content = strings.TrimSpace(stderr.String())
		}
		if content == "" {
			content = err.Error()
		}
		return tool.Result{Content: content, IsError: true}
	}
	return tool.Result{Content: content}
}
