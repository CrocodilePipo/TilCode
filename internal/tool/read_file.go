package tool

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

const (
	readFileMaxLines = 2000
	readFileMaxBytes = 256 * 1024
)

type readFileTool struct{}

type readFileArgs struct {
	Path string `json:"path"`
}

func (readFileTool) Name() string { return "read_file" }

func (readFileTool) ReadOnly() bool { return true }

func (readFileTool) Description() string {
	return "读取文本文件内容，并带行号返回，适合查看源码、文档和配置。"
}

func (readFileTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"path": schemaString("要读取的文件路径"),
		},
		"required": []string{"path"},
	}
}

func (readFileTool) Execute(ctx context.Context, args json.RawMessage) Result {
	if err := ctx.Err(); err != nil {
		return Result{Content: "读取文件已取消: " + err.Error(), IsError: true}
	}

	var a readFileArgs
	if err := json.Unmarshal(normalizeArgs(args), &a); err != nil {
		return Result{Content: "read_file 参数解析失败: " + err.Error(), IsError: true}
	}
	if strings.TrimSpace(a.Path) == "" {
		return Result{Content: "read_file 缺少必填参数 path", IsError: true}
	}

	path := ResolvePath(ctx, a.Path)
	info, err := os.Stat(path)
	if err != nil {
		return Result{Content: "无法读取文件 " + a.Path + ": " + err.Error(), IsError: true}
	}
	if info.IsDir() {
		return Result{Content: "无法读取文件 " + a.Path + ": 这是一个目录", IsError: true}
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return Result{Content: "无法读取文件 " + a.Path + ": " + err.Error(), IsError: true}
	}

	lines := strings.Split(string(data), "\n")
	numbered := make([]string, len(lines))
	for i, line := range lines {
		numbered[i] = fmt.Sprintf("%6d\t%s", i+1, line)
	}
	content := strings.Join(numbered, "\n")
	return Result{Content: truncate(content, readFileMaxLines, readFileMaxBytes)}
}
