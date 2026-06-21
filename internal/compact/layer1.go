package compact

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"

	"tilcode/internal/llm"
)

func OffloadAndSnip(msgs []llm.Message, state *ContentReplacementState, session *SessionContext) ([]llm.Message, error) {
	out := cloneMessages(msgs)
	if state == nil || session == nil {
		return out, nil
	}
	for mi := range out {
		if out[mi].Role != llm.RoleTool || len(out[mi].ToolResults) == 0 {
			continue
		}
		processToolResults(out[mi].ToolResults, state, session)
	}
	return out, nil
}

type resultCandidate struct {
	index int
	id    string
	size  int
}

func processToolResults(results []llm.ToolResult, state *ContentReplacementState, session *SessionContext) {
	candidates := make([]resultCandidate, 0, len(results))
	total := 0
	for i := range results {
		id := results[i].ToolCallID
		content := results[i].Content
		if id == "" {
			total += len(content)
			continue
		}
		if state.Seen(id) {
			results[i].Content = state.DecideOnce(id, content, nil)
			total += len(results[i].Content)
			continue
		}
		size := len(content)
		total += size
		candidates = append(candidates, resultCandidate{index: i, id: id, size: size})
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		return candidates[i].size > candidates[j].size
	})
	for _, candidate := range candidates {
		if state.Seen(candidate.id) {
			continue
		}
		content := results[candidate.index].Content
		shouldReplace := candidate.size > SingleResultLimit || total > MessageAggregateLimit
		if !shouldReplace {
			results[candidate.index].Content = state.DecideOnce(candidate.id, content, func() (Decision, string) {
				return DecisionKept, ""
			})
			continue
		}
		replacement := state.DecideOnce(candidate.id, content, func() (Decision, string) {
			if err := spillSingle(session, candidate.id, content); err != nil {
				return DecisionSkip, ""
			}
			path := filepath.Join(session.SpillDir, candidate.id)
			return DecisionReplaced, buildPreview(len(content), headPreview(content), path)
		})
		results[candidate.index].Content = replacement
		if replacement != content {
			total -= candidate.size
			total += len(replacement)
		}
	}
}

func spillSingle(session *SessionContext, toolUseID, content string) error {
	if session == nil {
		return nil
	}
	if err := os.MkdirAll(session.SpillDir, 0o755); err != nil {
		return err
	}
	path := filepath.Join(session.SpillDir, toolUseID)
	if _, err := os.Stat(path); err == nil {
		return nil
	} else if !os.IsNotExist(err) {
		return err
	}
	return os.WriteFile(path, []byte(content), 0o644)
}

func buildPreview(originalBytes int, head, spillPath string) string {
	var b strings.Builder
	b.WriteString("[content offloaded] original size: ")
	b.WriteString(intString(originalBytes))
	b.WriteString(" bytes\n")
	b.WriteString("[saved to] ")
	b.WriteString(spillPath)
	b.WriteString("\n")
	b.WriteString("[head preview]\n")
	if head != "" {
		b.WriteString(head)
		if !strings.HasSuffix(head, "\n") {
			b.WriteString("\n")
		}
	}
	b.WriteString("完整内容已保存到上述路径，如需查看请用文件读取工具读取该路径，不要凭头部预览猜测全文")
	return b.String()
}

func headPreview(content string) string {
	lines := strings.SplitAfter(content, "\n")
	if len(lines) > PreviewHeadLines {
		lines = lines[:PreviewHeadLines]
	}
	head := strings.Join(lines, "")
	return truncateUTF8Bytes(head, PreviewHeadBytes)
}

func intString(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

func truncateUTF8Bytes(s string, max int) string {
	if max <= 0 || len(s) <= max {
		return s
	}
	for max > 0 && !utf8.ValidString(s[:max]) {
		max--
	}
	return s[:max]
}

func cloneMessages(msgs []llm.Message) []llm.Message {
	out := make([]llm.Message, len(msgs))
	for i, msg := range msgs {
		out[i] = msg
		if msg.ToolCalls != nil {
			out[i].ToolCalls = append([]llm.ToolCall(nil), msg.ToolCalls...)
		}
		if msg.ToolResults != nil {
			out[i].ToolResults = append([]llm.ToolResult(nil), msg.ToolResults...)
		}
	}
	return out
}
