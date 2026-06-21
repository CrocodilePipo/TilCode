package tool

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
)

const bashMaxChars = 30000

type bashTool struct{}

type bashArgs struct {
	Command string `json:"command"`
}

func (bashTool) Name() string { return "bash" }

func (bashTool) ReadOnly() bool { return false }

func (bashTool) Description() string {
	return "Run a shell command in the current working directory and return stdout, stderr, and exit code. Prefer read_file, glob, and grep for reading files, finding paths, and searching content; do not use bash pipelines for those tasks."
}

func (bashTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"command": schemaString("shell command to run"),
		},
		"required": []string{"command"},
	}
}

func (bashTool) Execute(ctx context.Context, args json.RawMessage) Result {
	var a bashArgs
	if err := json.Unmarshal(normalizeArgs(args), &a); err != nil {
		return Result{Content: "bash argument parse failed: " + err.Error(), IsError: true}
	}
	if strings.TrimSpace(a.Command) == "" {
		return Result{Content: "bash missing required argument: command", IsError: true}
	}

	cmd := shellCommand(ctx, a.Command)
	cmd.Dir = ResolvePath(ctx, "")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		return Result{Content: "command timed out", IsError: true}
	}

	exitCode := 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else {
			return Result{Content: "command execution failed: " + err.Error(), IsError: true}
		}
	}

	content := fmt.Sprintf("stdout:\n%s\nstderr:\n%s\nexit_code: %d", stdout.String(), stderr.String(), exitCode)
	return Result{Content: truncate(content, 0, bashMaxChars)}
}

func shellCommand(ctx context.Context, command string) *exec.Cmd {
	if runtime.GOOS == "windows" {
		return exec.CommandContext(ctx, "cmd", "/C", command)
	}
	return exec.CommandContext(ctx, "sh", "-c", command)
}
