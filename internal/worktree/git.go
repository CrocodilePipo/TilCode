package worktree

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

func gitCmd(ctx context.Context, dir string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	cmd.Stdin = nil
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "GIT_ASKPASS=")
	return cmd
}

func gitOutput(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := gitCmd(ctx, dir, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg != "" {
			return "", fmt.Errorf("%w: %s", err, msg)
		}
		return "", err
	}
	return strings.TrimSpace(stdout.String()), nil
}

func hasWorktreeChanges(ctx context.Context, wtPath, baseCommit string) bool {
	status, err := gitOutput(ctx, wtPath, "status", "--porcelain")
	if err != nil {
		return true
	}
	if strings.TrimSpace(status) != "" {
		return true
	}
	if strings.TrimSpace(baseCommit) == "" {
		return false
	}
	countText, err := gitOutput(ctx, wtPath, "rev-list", "--count", baseCommit+"..HEAD")
	if err != nil {
		return true
	}
	count, err := strconv.Atoi(strings.TrimSpace(countText))
	return err != nil || count > 0
}

func resolveHeadShaFromFS(wtPath string) (string, error) {
	gitPath := filepath.Join(wtPath, ".git")
	data, err := os.ReadFile(gitPath)
	if err != nil {
		return "", err
	}
	gitDir := strings.TrimSpace(string(data))
	if strings.HasPrefix(gitDir, "gitdir:") {
		gitDir = strings.TrimSpace(strings.TrimPrefix(gitDir, "gitdir:"))
		if !filepath.IsAbs(gitDir) {
			gitDir = filepath.Join(wtPath, gitDir)
		}
	} else {
		gitDir = gitPath
	}
	headData, err := os.ReadFile(filepath.Join(gitDir, "HEAD"))
	if err != nil {
		return "", err
	}
	head := strings.TrimSpace(string(headData))
	if strings.HasPrefix(head, "ref:") {
		ref := strings.TrimSpace(strings.TrimPrefix(head, "ref:"))
		refData, err := os.ReadFile(filepath.Join(gitDir, filepath.FromSlash(ref)))
		if err == nil {
			return strings.TrimSpace(string(refData)), nil
		}
		common := filepath.Clean(filepath.Join(gitDir, "..", ".."))
		refData, err = os.ReadFile(filepath.Join(common, filepath.FromSlash(ref)))
		if err == nil {
			return strings.TrimSpace(string(refData)), nil
		}
		packed, err := os.ReadFile(filepath.Join(common, "packed-refs"))
		if err != nil {
			return "", err
		}
		for _, line := range strings.Split(string(packed), "\n") {
			fields := strings.Fields(line)
			if len(fields) == 2 && fields[1] == ref {
				return fields[0], nil
			}
		}
		return "", fmt.Errorf("ref %s not found", ref)
	}
	return head, nil
}

func canSymlink() bool {
	if runtime.GOOS != "windows" {
		return true
	}
	return true
}
