package tool

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const grepMaxResults = 100

type grepTool struct{}

type grepArgs struct {
	Pattern string `json:"pattern"`
	Path    string `json:"path"`
	Glob    string `json:"glob"`
}

func (grepTool) Name() string { return "grep" }

func (grepTool) ReadOnly() bool { return true }

func (grepTool) Description() string {
	return "用 RE2 正则搜索文件内容，返回 file:line:content 命中列表。"
}

func (grepTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"pattern": schemaString("RE2 正则搜索模式"),
			"path":    schemaString("搜索根目录，默认当前目录"),
			"glob":    schemaString("可选文件名 glob 过滤，例如 **/*.go"),
		},
		"required": []string{"pattern"},
	}
}

func (grepTool) Execute(ctx context.Context, args json.RawMessage) Result {
	var a grepArgs
	if err := json.Unmarshal(normalizeArgs(args), &a); err != nil {
		return Result{Content: "grep 参数解析失败: " + err.Error(), IsError: true}
	}
	if strings.TrimSpace(a.Pattern) == "" {
		return Result{Content: "grep 缺少必填参数 pattern", IsError: true}
	}
	re, err := regexp.Compile(a.Pattern)
	if err != nil {
		return Result{Content: "grep 正则无效: " + err.Error(), IsError: true}
	}
	root := a.Path
	if strings.TrimSpace(root) == "" {
		root = "."
	}
	root = ResolvePath(ctx, root)

	var hits []string
	truncated := false
	scannerIssue := false
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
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
		if a.Glob != "" && !matchGlob(filepath.ToSlash(a.Glob), rel) {
			return nil
		}
		file, err := os.Open(path)
		if err != nil {
			return nil
		}
		defer file.Close()

		scanner := bufio.NewScanner(file)
		buf := make([]byte, 0, 64*1024)
		scanner.Buffer(buf, 1024*1024)
		lineNo := 0
		for scanner.Scan() {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return ctxErr
			}
			lineNo++
			line := scanner.Text()
			if re.MatchString(line) {
				hits = append(hits, fmt.Sprintf("%s:%d:%s", filepath.ToSlash(path), lineNo, line))
				if len(hits) >= grepMaxResults {
					truncated = true
					return filepath.SkipAll
				}
			}
		}
		if scanner.Err() != nil {
			scannerIssue = true
		}
		return nil
	})
	if err != nil {
		return Result{Content: "grep 搜索失败: " + err.Error(), IsError: true}
	}
	if len(hits) == 0 {
		if scannerIssue {
			return Result{Content: "无命中；部分文件存在超长行，可能未完整搜索"}
		}
		return Result{Content: "无命中"}
	}
	content := strings.Join(hits, "\n")
	if truncated {
		content += "\n[truncated]"
	}
	if scannerIssue {
		content += "\n[warning] 部分文件存在超长行，可能未完整搜索"
	}
	return Result{Content: content}
}
