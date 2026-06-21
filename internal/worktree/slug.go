package worktree

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"
)

var slugSegmentRE = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

func ValidateSlug(name string) error {
	if name == "" {
		return fmt.Errorf("worktree 名称不能为空")
	}
	if len(name) > 64 {
		return fmt.Errorf("worktree 名称过长: 最多 64 个字符")
	}
	if strings.Contains(name, `\`) {
		return fmt.Errorf("worktree 名称不能包含反斜杠")
	}
	if strings.HasPrefix(name, "/") || strings.HasSuffix(name, "/") || strings.Contains(name, "//") {
		return fmt.Errorf("worktree 名称不能以 / 开头或结尾，也不能包含连续 //")
	}
	for _, seg := range strings.Split(name, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return fmt.Errorf("worktree 名称包含非法路径段 %q", seg)
		}
		if strings.TrimSpace(seg) != seg {
			return fmt.Errorf("worktree 名称路径段不能包含首尾空白")
		}
		if !slugSegmentRE.MatchString(seg) {
			return fmt.Errorf("worktree 名称路径段 %q 只能包含字母、数字、点、下划线和短横线", seg)
		}
	}
	return nil
}

func FlatSlug(name string) string {
	return strings.ReplaceAll(name, "/", "+")
}

func RandomAgentName() string {
	var b [4]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "agent-a0000000"
	}
	return "agent-a" + hex.EncodeToString(b[:])[:7]
}
