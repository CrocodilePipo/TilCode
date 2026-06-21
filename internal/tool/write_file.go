package tool

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type writeFileTool struct{}

type writeFileArgs struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

func (writeFileTool) Name() string { return "write_file" }

func (writeFileTool) ReadOnly() bool { return false }

func (writeFileTool) Description() string {
	return "创建或覆盖写入文本文件；父目录不存在时会自动创建。"
}

func (writeFileTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"path":    schemaString("要写入的文件路径"),
			"content": schemaString("要写入文件的完整内容"),
		},
		"required": []string{"path", "content"},
	}
}

func (writeFileTool) Execute(ctx context.Context, args json.RawMessage) Result {
	if err := ctx.Err(); err != nil {
		return Result{Content: "写入文件已取消: " + err.Error(), IsError: true}
	}

	var a writeFileArgs
	if err := json.Unmarshal(normalizeArgs(args), &a); err != nil {
		return Result{Content: "write_file 参数解析失败: " + err.Error(), IsError: true}
	}
	if strings.TrimSpace(a.Path) == "" {
		return Result{Content: "write_file 缺少必填参数 path", IsError: true}
	}

	path := ResolvePath(ctx, a.Path)
	dir := filepath.Dir(path)
	if dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return Result{Content: "创建父目录失败: " + err.Error(), IsError: true}
		}
	}
	if err := os.WriteFile(path, []byte(a.Content), 0o644); err != nil {
		return Result{Content: "写入文件失败: " + err.Error(), IsError: true}
	}
	return Result{Content: fmt.Sprintf("已写入 %s（%d 字节）", a.Path, len([]byte(a.Content)))}
}
