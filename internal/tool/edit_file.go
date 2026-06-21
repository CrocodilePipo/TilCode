package tool

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type editFileTool struct{}

type editFileArgs struct {
	Path      string `json:"path"`
	OldString string `json:"old_string"`
	NewString string `json:"new_string"`
}

func (editFileTool) Name() string { return "edit_file" }

func (editFileTool) ReadOnly() bool { return false }

func (editFileTool) Description() string {
	return "Replace the unique old_string in a file with new_string. Before editing, first use read_file to inspect the target file and confirm old_string is unique; returns an error when the match count is not exactly 1."
}

func (editFileTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"path":       schemaString("file path to edit"),
			"old_string": schemaString("original text that must match exactly once in the file"),
			"new_string": schemaString("replacement text"),
		},
		"required": []string{"path", "old_string", "new_string"},
	}
}

func (editFileTool) Execute(ctx context.Context, args json.RawMessage) Result {
	if err := ctx.Err(); err != nil {
		return Result{Content: "edit_file cancelled: " + err.Error(), IsError: true}
	}

	var a editFileArgs
	if err := json.Unmarshal(normalizeArgs(args), &a); err != nil {
		return Result{Content: "edit_file argument parse failed: " + err.Error(), IsError: true}
	}
	if strings.TrimSpace(a.Path) == "" {
		return Result{Content: "edit_file missing required argument: path", IsError: true}
	}
	if a.OldString == "" {
		return Result{Content: "edit_file missing required argument: old_string", IsError: true}
	}

	path := ResolvePath(ctx, a.Path)
	data, err := os.ReadFile(path)
	if err != nil {
		return Result{Content: "read file failed: " + err.Error(), IsError: true}
	}
	content := string(data)
	count := strings.Count(content, a.OldString)
	switch {
	case count == 0:
		return Result{Content: "old_string was not found", IsError: true}
	case count > 1:
		return Result{Content: fmt.Sprintf("old_string matched %d places; provide longer context so it is unique", count), IsError: true}
	}

	updated := strings.Replace(content, a.OldString, a.NewString, 1)
	if err := os.WriteFile(path, []byte(updated), 0o644); err != nil {
		return Result{Content: "write file failed: " + err.Error(), IsError: true}
	}
	return Result{Content: fmt.Sprintf("edited %s (1 replacement)", path)}
}
