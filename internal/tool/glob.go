package tool

import (
	"context"
	"encoding/json"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
)

const globMaxResults = 100

type globTool struct{}

type globArgs struct {
	Pattern string `json:"pattern"`
	Path    string `json:"path"`
}

func (globTool) Name() string { return "glob" }

func (globTool) ReadOnly() bool { return true }

func (globTool) Description() string {
	return "按 glob 模式查找文件路径，支持 ** 跨目录匹配。"
}

func (globTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"pattern": schemaString("文件匹配模式，例如 **/*.go"),
			"path":    schemaString("搜索根目录，默认当前目录"),
		},
		"required": []string{"pattern"},
	}
}

func (globTool) Execute(ctx context.Context, args json.RawMessage) Result {
	var a globArgs
	if err := json.Unmarshal(normalizeArgs(args), &a); err != nil {
		return Result{Content: "glob 参数解析失败: " + err.Error(), IsError: true}
	}
	if strings.TrimSpace(a.Pattern) == "" {
		return Result{Content: "glob 缺少必填参数 pattern", IsError: true}
	}
	root := a.Path
	if strings.TrimSpace(root) == "" {
		root = "."
	}
	root = ResolvePath(ctx, root)

	var matches []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			rel = path
		}
		rel = filepath.ToSlash(rel)
		if matchGlob(filepath.ToSlash(a.Pattern), rel) {
			matches = append(matches, filepath.ToSlash(path))
		}
		return nil
	})
	if err != nil {
		return Result{Content: "glob 搜索失败: " + err.Error(), IsError: true}
	}
	sort.Strings(matches)
	if len(matches) == 0 {
		return Result{Content: "无匹配"}
	}
	truncated := false
	if len(matches) > globMaxResults {
		matches = matches[:globMaxResults]
		truncated = true
	}
	content := strings.Join(matches, "\n")
	if truncated {
		content += "\n[truncated]"
	}
	return Result{Content: content}
}

func matchGlob(pattern, path string) bool {
	pattern = strings.Trim(pattern, "/")
	path = strings.Trim(path, "/")
	return matchGlobParts(splitPath(pattern), splitPath(path))
}

func splitPath(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(s, "/")
}

func matchGlobParts(pattern, path []string) bool {
	if len(pattern) == 0 {
		return len(path) == 0
	}
	if pattern[0] == "**" {
		if matchGlobParts(pattern[1:], path) {
			return true
		}
		return len(path) > 0 && matchGlobParts(pattern, path[1:])
	}
	if len(path) == 0 {
		return false
	}
	ok, err := filepath.Match(pattern[0], path[0])
	if err != nil || !ok {
		return false
	}
	return matchGlobParts(pattern[1:], path[1:])
}
