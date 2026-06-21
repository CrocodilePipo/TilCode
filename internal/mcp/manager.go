package mcp

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"sort"
	"strings"
	"sync"
	"time"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	"tilcode/internal/tool"
)

type managedSession interface {
	callerSession
	ListTools(context.Context, *sdkmcp.ListToolsParams) (*sdkmcp.ListToolsResult, error)
	Close() error
}

type Manager struct {
	mu       sync.Mutex
	sessions []managedSession
	tools    []tool.Tool
}

var (
	connectTimeout = 30 * time.Second
	closeTimeout   = 5 * time.Second
	connectServer  = connectServerReal
)

func NewManager(ctx context.Context, cfg Config, version string) *Manager {
	m := &Manager{}
	if len(cfg.Servers) == 0 {
		return m
	}

	var wg sync.WaitGroup
	for name, server := range cfg.Servers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			m.connectOne(ctx, name, server, version)
		}()
	}
	wg.Wait()

	m.mu.Lock()
	defer m.mu.Unlock()
	sort.SliceStable(m.tools, func(i, j int) bool { return m.tools[i].Name() < m.tools[j].Name() })
	return m
}

func (m *Manager) Tools() []tool.Tool {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]tool.Tool, len(m.tools))
	copy(out, m.tools)
	return out
}

func (m *Manager) Close() {
	m.mu.Lock()
	sessions := make([]managedSession, len(m.sessions))
	copy(sessions, m.sessions)
	m.mu.Unlock()
	if len(sessions) == 0 {
		return
	}

	done := make(chan struct{})
	go func() {
		var wg sync.WaitGroup
		for _, session := range sessions {
			wg.Add(1)
			go func(s managedSession) {
				defer wg.Done()
				if err := s.Close(); err != nil {
					if !isBenignCloseError(err) {
						warnf("mcp: close failed: %v", err)
					}
				}
			}(session)
		}
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(closeTimeout):
		warnf("mcp: close timed out")
	}
}

func isBenignCloseError(err error) bool {
	if err == nil {
		return true
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, os.ErrClosed) {
		return true
	}
	text := strings.ToLower(err.Error())
	return strings.Contains(text, "exit status 1") ||
		strings.Contains(text, "use of closed network connection") ||
		strings.Contains(text, "file already closed") ||
		strings.Contains(text, "context canceled")
}

func (m *Manager) connectOne(parent context.Context, name string, server ServerConfig, version string) {
	ctx, cancel := context.WithTimeout(parent, connectTimeout)
	defer cancel()

	session, err := connectServer(ctx, name, server, version)
	if err != nil {
		warnf("mcp: skipping server %q: %v", name, err)
		return
	}

	remoteTools, err := listAllTools(ctx, session)
	if err != nil {
		_ = session.Close()
		warnf("mcp: skipping server %q: %v", name, err)
		return
	}

	tools := make([]tool.Tool, 0, len(remoteTools))
	for _, remote := range remoteTools {
		if t, ok := newRemoteTool(name, remote, session); ok {
			tools = append(tools, t)
		}
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	m.sessions = append(m.sessions, session)
	m.tools = append(m.tools, tools...)
}

func listAllTools(ctx context.Context, session managedSession) ([]*sdkmcp.Tool, error) {
	var tools []*sdkmcp.Tool
	var cursor string
	for {
		result, err := session.ListTools(ctx, &sdkmcp.ListToolsParams{Cursor: cursor})
		if err != nil {
			return nil, err
		}
		if result == nil {
			return nil, errors.New("tools/list returned no result")
		}
		tools = append(tools, result.Tools...)
		if result.NextCursor == "" {
			return tools, nil
		}
		cursor = result.NextCursor
	}
}

func connectServerReal(ctx context.Context, _ string, server ServerConfig, version string) (managedSession, error) {
	client := sdkmcp.NewClient(&sdkmcp.Implementation{
		Name:    "TilCode",
		Version: version,
	}, nil)

	switch server.Type {
	case serverTypeStdio:
		cmd := exec.CommandContext(ctx, server.Command, server.Args...)
		cmd.Env = mergeEnv(os.Environ(), server.Env)
		cmd.Stderr = os.Stderr
		return client.Connect(ctx, &sdkmcp.CommandTransport{Command: cmd}, nil)
	case serverTypeHTTP:
		return client.Connect(ctx, &sdkmcp.StreamableClientTransport{
			Endpoint:             server.URL,
			HTTPClient:           &http.Client{Transport: headerTransport{headers: server.Headers, base: http.DefaultTransport}},
			DisableStandaloneSSE: true,
		}, nil)
	default:
		return nil, errors.New("unsupported server type")
	}
}

func mergeEnv(base []string, overrides map[string]string) []string {
	if len(overrides) == 0 {
		return base
	}
	merged := make(map[string]string, len(base)+len(overrides))
	for _, entry := range base {
		for i, r := range entry {
			if r == '=' {
				merged[entry[:i]] = entry[i+1:]
				break
			}
		}
	}
	for key, value := range overrides {
		merged[key] = value
	}

	out := make([]string, 0, len(merged))
	for key, value := range merged {
		out = append(out, key+"="+value)
	}
	sort.Strings(out)
	return out
}

type headerTransport struct {
	headers map[string]string
	base    http.RoundTripper
}

func (t headerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if t.base == nil {
		t.base = http.DefaultTransport
	}
	next := req.Clone(req.Context())
	for key, value := range t.headers {
		next.Header.Set(key, value)
	}
	return t.base.RoundTrip(next)
}
