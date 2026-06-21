package prompt

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

type Environment struct {
	WorkingDir string
	Platform   string
	Date       string
	GitStatus  string
	Version    string
	Model      string
}

func GatherEnvironment(version, model string) Environment {
	wd, _ := os.Getwd()
	return Environment{
		WorkingDir: wd,
		Platform:   runtime.GOOS,
		Date:       time.Now().Format("2006-01-02"),
		GitStatus:  gatherGitStatus(),
		Version:    version,
		Model:      model,
	}
}

func (e Environment) Render() string {
	lines := []string{"Environment:"}
	add := func(key, value string) {
		value = strings.TrimSpace(value)
		if value != "" {
			lines = append(lines, fmt.Sprintf("%s: %s", key, value))
		}
	}
	add("WorkingDir", e.WorkingDir)
	add("Platform", e.Platform)
	add("Date", e.Date)
	add("GitStatus", e.GitStatus)
	add("Version", e.Version)
	add("Model", e.Model)
	return strings.Join(lines, "\n")
}

func gatherGitStatus() string {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "git", "status", "--porcelain")
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	if err := cmd.Run(); err != nil {
		return ""
	}
	lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")
	if len(lines) == 1 && lines[0] == "" {
		return "clean"
	}
	if len(lines) > 5 {
		return fmt.Sprintf("%d changed files; first entries: %s", len(lines), strings.Join(lines[:5], "; "))
	}
	return strings.Join(lines, "; ")
}
