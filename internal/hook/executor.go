package hook

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"text/template"
	"time"
)

type Executor struct {
	httpClient *http.Client
}

type ExecutionResult struct {
	Blocked bool
	Reason  string
	Prompt  string
	Err     error
}

func NewExecutor() *Executor {
	return &Executor{httpClient: http.DefaultClient}
}

func (x *Executor) Run(ctx context.Context, rule Rule, payload Payload, blocking bool) ExecutionResult {
	switch rule.Action.Type {
	case ActionShell:
		return x.runShell(ctx, rule, payload, blocking)
	case ActionPrompt:
		if rule.Action.Prompt == nil {
			return ExecutionResult{Err: fmt.Errorf("prompt action missing body")}
		}
		return ExecutionResult{Prompt: rule.Action.Prompt.Text}
	case ActionHTTP:
		return x.runHTTP(ctx, rule, payload, blocking)
	case ActionSubagent:
		if rule.Action.Subagent != nil {
			fmt.Fprintf(os.Stderr, "[hook subagent] not yet implemented, skipped: %s\n", rule.Name)
		}
		return ExecutionResult{}
	default:
		return ExecutionResult{Err: fmt.Errorf("unknown action type %q", rule.Action.Type)}
	}
}

func (x *Executor) runShell(ctx context.Context, rule Rule, payload Payload, blocking bool) ExecutionResult {
	if rule.Action.Shell == nil {
		return ExecutionResult{Err: fmt.Errorf("shell action missing command")}
	}
	tctx, cancel := context.WithTimeout(ctx, rule.timeout())
	defer cancel()
	name, args := shellCommand(rule.Action.Shell.Command)
	cmd := exec.CommandContext(tctx, name, args...)
	data, _ := json.Marshal(payload)
	cmd.Stdin = bytes.NewReader(append(data, '\n'))
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if tctx.Err() != nil {
		return ExecutionResult{Err: tctx.Err()}
	}
	if err == nil {
		return ExecutionResult{}
	}
	exitCode := -1
	if ee, ok := err.(*exec.ExitError); ok {
		exitCode = ee.ExitCode()
	}
	reason := strings.TrimSpace(stderr.String())
	if reason == "" {
		reason = strings.TrimSpace(stdout.String())
	}
	if blocking && exitCode == 2 {
		if reason == "" {
			reason = "blocked by hook"
		}
		return ExecutionResult{Blocked: true, Reason: reason}
	}
	if reason != "" {
		return ExecutionResult{Err: fmt.Errorf("%v: %s", err, reason)}
	}
	return ExecutionResult{Err: err}
}

func (x *Executor) runHTTP(ctx context.Context, rule Rule, payload Payload, blocking bool) ExecutionResult {
	if rule.Action.HTTP == nil {
		return ExecutionResult{Err: fmt.Errorf("http action missing body")}
	}
	action := rule.Action.HTTP
	body, err := renderHTTPBody(action.Body, payload)
	if err != nil {
		return ExecutionResult{Err: err}
	}
	tctx, cancel := context.WithTimeout(ctx, rule.timeout())
	defer cancel()
	req, err := http.NewRequestWithContext(tctx, action.Method, action.URL, strings.NewReader(body))
	if err != nil {
		return ExecutionResult{Err: err}
	}
	for k, v := range action.Headers {
		req.Header.Set(k, v)
	}
	if req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", "application/json")
	}
	client := x.httpClient
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return ExecutionResult{Err: err}
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return ExecutionResult{}
	}
	if blocking {
		var decision struct {
			Decision string `json:"decision"`
			Reason   string `json:"reason"`
		}
		if len(bytes.TrimSpace(respBody)) > 0 {
			if err := json.Unmarshal(respBody, &decision); err != nil {
				return ExecutionResult{Err: err}
			}
		}
		if decision.Decision == "block" {
			reason := strings.TrimSpace(decision.Reason)
			if reason == "" {
				reason = "blocked by hook"
			}
			return ExecutionResult{Blocked: true, Reason: reason}
		}
	}
	return ExecutionResult{}
}

func renderHTTPBody(body string, payload Payload) (string, error) {
	if strings.TrimSpace(body) == "" {
		data, err := json.Marshal(payload)
		return string(data), err
	}
	tpl, err := template.New("hook-body").Parse(body)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := tpl.Execute(&buf, payload); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func shellCommand(command string) (string, []string) {
	if runtime.GOOS == "windows" {
		return "cmd", []string{"/C", command}
	}
	return "sh", []string{"-c", command}
}

func (r Rule) timeout() time.Duration {
	if r.Timeout > 0 {
		return r.Timeout
	}
	return defaultTimeout
}
