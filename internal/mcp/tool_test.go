package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

type fakeCaller struct {
	result *sdkmcp.CallToolResult
	err    error
	seen   *sdkmcp.CallToolParams
}

func (f *fakeCaller) CallTool(_ context.Context, params *sdkmcp.CallToolParams) (*sdkmcp.CallToolResult, error) {
	f.seen = params
	return f.result, f.err
}

func TestRemoteToolAdaptsDefinitionAndCallResult(t *testing.T) {
	readonly := true
	session := &fakeCaller{result: &sdkmcp.CallToolResult{
		Content: []sdkmcp.Content{
			&sdkmcp.TextContent{Text: "one"},
			&sdkmcp.ImageContent{MIMEType: "image/png", Data: []byte("abc")},
			&sdkmcp.TextContent{Text: "two"},
		},
		IsError: true,
	}}
	remote := &sdkmcp.Tool{
		Name:        "search",
		Description: "Search docs",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"q": map[string]any{"type": "string"},
			},
		},
		Annotations: &sdkmcp.ToolAnnotations{ReadOnlyHint: readonly},
	}

	var warnings []string
	oldWarn := warnf
	warnf = func(format string, args ...any) { warnings = append(warnings, format) }
	defer func() { warnf = oldWarn }()

	adapted, ok := newRemoteTool("docs", remote, session)
	if !ok {
		t.Fatal("tool was not adapted")
	}
	if got := adapted.Name(); got != "mcp__docs__search" {
		t.Fatalf("name = %q", got)
	}
	if !adapted.ReadOnly() {
		t.Fatal("expected read-only hint to be preserved")
	}
	if got := adapted.Parameters()["type"]; got != "object" {
		t.Fatalf("schema type = %#v", got)
	}

	result := adapted.Execute(context.Background(), json.RawMessage(`{"q":"mcp"}`))
	if !result.IsError {
		t.Fatal("expected remote isError to be mapped")
	}
	if result.Content != "one\ntwo" {
		t.Fatalf("content = %q", result.Content)
	}
	if session.seen == nil || session.seen.Name != "search" {
		t.Fatalf("call params = %#v", session.seen)
	}
	args := session.seen.Arguments.(map[string]any)
	if args["q"] != "mcp" {
		t.Fatalf("args = %#v", args)
	}
	if len(warnings) != 1 {
		t.Fatalf("warnings = %d, want one non-text warning", len(warnings))
	}

	_ = adapted.Execute(context.Background(), json.RawMessage(`{"q":"again"}`))
	if len(warnings) != 1 {
		t.Fatalf("warnings after second call = %d, want warn once", len(warnings))
	}
}

func TestRemoteToolHandlesInvalidNameArgsAndCallErrors(t *testing.T) {
	if _, ok := newRemoteTool("bad server", &sdkmcp.Tool{Name: "ok"}, &fakeCaller{}); ok {
		t.Fatal("expected invalid generated name to be skipped")
	}

	adapted, ok := newRemoteTool("srv", &sdkmcp.Tool{Name: "tool"}, &fakeCaller{err: errors.New("boom")})
	if !ok {
		t.Fatal("tool was not adapted")
	}
	if result := adapted.Execute(context.Background(), json.RawMessage(`[]`)); !result.IsError || !strings.Contains(result.Content, "invalid tool arguments") {
		t.Fatalf("invalid args result = %#v", result)
	}
	if result := adapted.Execute(context.Background(), nil); !result.IsError || !strings.Contains(result.Content, "boom") {
		t.Fatalf("call error result = %#v", result)
	}
}

func TestRemoteToolTimeout(t *testing.T) {
	oldTimeout := callTimeout
	callTimeout = time.Nanosecond
	defer func() { callTimeout = oldTimeout }()

	adapted, ok := newRemoteTool("srv", &sdkmcp.Tool{Name: "tool"}, slowCaller{})
	if !ok {
		t.Fatal("tool was not adapted")
	}
	result := adapted.Execute(context.Background(), nil)
	if !result.IsError || !strings.Contains(result.Content, "deadline") {
		t.Fatalf("timeout result = %#v", result)
	}
}

type slowCaller struct{}

func (slowCaller) CallTool(ctx context.Context, _ *sdkmcp.CallToolParams) (*sdkmcp.CallToolResult, error) {
	<-ctx.Done()
	return nil, ctx.Err()
}
