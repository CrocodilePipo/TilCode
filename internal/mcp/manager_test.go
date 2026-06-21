package mcp

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

type fakeSession struct {
	pages  []*sdkmcp.ListToolsResult
	closed bool
}

func (f *fakeSession) ListTools(_ context.Context, params *sdkmcp.ListToolsParams) (*sdkmcp.ListToolsResult, error) {
	if params.Cursor == "next" && len(f.pages) > 1 {
		return f.pages[1], nil
	}
	return f.pages[0], nil
}

func (f *fakeSession) CallTool(context.Context, *sdkmcp.CallToolParams) (*sdkmcp.CallToolResult, error) {
	return &sdkmcp.CallToolResult{}, nil
}

func (f *fakeSession) Close() error {
	f.closed = true
	return nil
}

func TestManagerConnectsServersAndReturnsSortedTools(t *testing.T) {
	oldConnect := connectServer
	defer func() { connectServer = oldConnect }()

	goodSession := &fakeSession{pages: []*sdkmcp.ListToolsResult{
		{
			NextCursor: "next",
			Tools: []*sdkmcp.Tool{
				{Name: "zeta", InputSchema: map[string]any{"type": "object"}},
			},
		},
		{
			Tools: []*sdkmcp.Tool{
				{Name: "alpha", InputSchema: map[string]any{"type": "object"}},
				{Name: "bad name", InputSchema: map[string]any{"type": "object"}},
			},
		},
	}}
	connectServer = func(_ context.Context, name string, _ ServerConfig, _ string) (managedSession, error) {
		if name == "bad" {
			return nil, errors.New("nope")
		}
		return goodSession, nil
	}

	cfg := Config{Servers: map[string]ServerConfig{
		"good": {Type: serverTypeStdio, Command: "server"},
		"bad":  {Type: serverTypeStdio, Command: "server"},
	}}
	mgr := NewManager(context.Background(), cfg, "test")
	defer mgr.Close()

	names := []string{}
	for _, t := range mgr.Tools() {
		names = append(names, t.Name())
	}
	want := []string{"mcp__good__alpha", "mcp__good__zeta"}
	if !reflect.DeepEqual(names, want) {
		t.Fatalf("tools = %#v, want %#v", names, want)
	}

	tools := mgr.Tools()
	tools[0] = nil
	if mgr.Tools()[0] == nil {
		t.Fatal("Tools returned internal slice")
	}
}

func TestManagerCloseTimesOut(t *testing.T) {
	oldTimeout := closeTimeout
	closeTimeout = time.Nanosecond
	defer func() { closeTimeout = oldTimeout }()

	mgr := &Manager{sessions: []managedSession{blockingSession{}}}
	mgr.Close()
}

func TestManagerCloseIgnoresBenignExitStatus(t *testing.T) {
	oldWarn := warnf
	var warnings []string
	warnf = func(format string, args ...any) {
		warnings = append(warnings, fmt.Sprintf(format, args...))
	}
	defer func() { warnf = oldWarn }()

	mgr := &Manager{sessions: []managedSession{closeErrSession{err: errors.New("exit status 1")}}}
	mgr.Close()

	if len(warnings) != 0 {
		t.Fatalf("warnings = %#v, want none", warnings)
	}
}

type blockingSession struct{}

func (blockingSession) ListTools(context.Context, *sdkmcp.ListToolsParams) (*sdkmcp.ListToolsResult, error) {
	return nil, nil
}

func (blockingSession) CallTool(context.Context, *sdkmcp.CallToolParams) (*sdkmcp.CallToolResult, error) {
	return nil, nil
}

func (blockingSession) Close() error {
	select {}
}

type closeErrSession struct {
	err error
}

func (c closeErrSession) ListTools(context.Context, *sdkmcp.ListToolsParams) (*sdkmcp.ListToolsResult, error) {
	return nil, nil
}

func (c closeErrSession) CallTool(context.Context, *sdkmcp.CallToolParams) (*sdkmcp.CallToolResult, error) {
	return nil, nil
}

func (c closeErrSession) Close() error {
	return c.err
}
