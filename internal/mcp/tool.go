package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	"tilcode/internal/tool"
)

type callerSession interface {
	CallTool(context.Context, *sdkmcp.CallToolParams) (*sdkmcp.CallToolResult, error)
}

type RemoteTool struct {
	session     callerSession
	fullName    string
	remoteName  string
	description string
	parameters  map[string]any
	readOnly    bool
	dropWarn    sync.Once
}

var (
	toolNamePattern = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
	callTimeout     = 30 * time.Second
)

func newRemoteTool(serverName string, remote *sdkmcp.Tool, session callerSession) (tool.Tool, bool) {
	if remote == nil {
		return nil, false
	}
	fullName := "mcp__" + serverName + "__" + remote.Name
	if !toolNamePattern.MatchString(fullName) {
		warnf("mcp: skipping tool %q from server %q: generated name %q is invalid", remote.Name, serverName, fullName)
		return nil, false
	}

	description := strings.TrimSpace(remote.Description)
	if description == "" {
		description = fmt.Sprintf("Remote MCP tool %s from server %s.", remote.Name, serverName)
	}

	readOnly := false
	if remote.Annotations != nil && remote.Annotations.ReadOnlyHint {
		readOnly = true
	}

	return &RemoteTool{
		session:     session,
		fullName:    fullName,
		remoteName:  remote.Name,
		description: description,
		parameters:  schemaMap(remote.InputSchema),
		readOnly:    readOnly,
	}, true
}

func (t *RemoteTool) Name() string {
	return t.fullName
}

func (t *RemoteTool) Description() string {
	return t.description
}

func (t *RemoteTool) Parameters() map[string]any {
	return t.parameters
}

func (t *RemoteTool) ReadOnly() bool {
	return t.readOnly
}

func (t *RemoteTool) Execute(ctx context.Context, args json.RawMessage) tool.Result {
	parsed, err := parseArgs(args)
	if err != nil {
		return tool.Result{Content: "invalid tool arguments: " + err.Error(), IsError: true}
	}

	callCtx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()

	result, err := t.session.CallTool(callCtx, &sdkmcp.CallToolParams{
		Name:      t.remoteName,
		Arguments: parsed,
	})
	if err != nil {
		return tool.Result{Content: "mcp tool call failed: " + err.Error(), IsError: true}
	}
	if result == nil {
		return tool.Result{Content: "mcp tool call returned no result", IsError: true}
	}

	return tool.Result{
		Content: t.textContent(result.Content),
		IsError: result.IsError,
	}
}

func (t *RemoteTool) textContent(blocks []sdkmcp.Content) string {
	text := make([]string, 0, len(blocks))
	for _, block := range blocks {
		if content, ok := block.(*sdkmcp.TextContent); ok {
			text = append(text, content.Text)
			continue
		}
		t.dropWarn.Do(func() {
			warnf("mcp: dropping non-text content from tool %q", t.fullName)
		})
	}
	return strings.Join(text, "\n")
}

func parseArgs(args json.RawMessage) (map[string]any, error) {
	if len(strings.TrimSpace(string(args))) == 0 {
		return nil, nil
	}
	var parsed map[string]any
	if err := json.Unmarshal(args, &parsed); err != nil {
		return nil, err
	}
	return parsed, nil
}

func schemaMap(schema any) map[string]any {
	if schema == nil {
		return map[string]any{"type": "object"}
	}
	if m, ok := schema.(map[string]any); ok && m != nil {
		return m
	}

	data, err := json.Marshal(schema)
	if err != nil {
		return map[string]any{"type": "object"}
	}
	var decoded map[string]any
	if err := json.Unmarshal(data, &decoded); err != nil || decoded == nil {
		return map[string]any{"type": "object"}
	}
	return decoded
}
