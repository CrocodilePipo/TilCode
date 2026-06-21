package compact

import (
	"strings"

	"tilcode/internal/llm"
)

const boundaryNotice = `需要文件原文、错误原文、用户原话时，请使用文件读取工具重读对应路径或请求用户补充。不要依据摘要内容猜测原文。`

func BuildRecoveryAttachment(snapshot []FileReadRecord, toolDefs []llm.ToolDefinition) string {
	var b strings.Builder
	b.WriteString("## 最近读过的文件\n")
	limit := len(snapshot)
	if limit > RecoveryFileLimit {
		limit = RecoveryFileLimit
	}
	if limit == 0 {
		b.WriteString("(无)\n")
	} else {
		for i := 0; i < limit; i++ {
			b.WriteString(renderFileBlock(snapshot[i]))
			if !strings.HasSuffix(b.String(), "\n") {
				b.WriteString("\n")
			}
		}
	}
	b.WriteString("\n## 当前可用工具\n")
	b.WriteString(renderToolsBlock(toolDefs))
	b.WriteString("\n## 边界提示\n")
	b.WriteString(boundaryNotice)
	return b.String()
}

func renderFileBlock(rec FileReadRecord) string {
	charLimit := int(float64(RecoveryTokensPerFile) * EstimateCharsPerToken)
	content := rec.Content
	truncated := false
	if len(content) > charLimit {
		content = truncateUTF8Bytes(content, charLimit)
		truncated = true
	}
	var b strings.Builder
	b.WriteString("### ")
	b.WriteString(rec.Path)
	b.WriteString("\n[read at] ")
	b.WriteString(rec.Timestamp.Format("2006-01-02T15:04:05Z07:00"))
	b.WriteString("\n")
	b.WriteString(content)
	if !strings.HasSuffix(content, "\n") {
		b.WriteString("\n")
	}
	if truncated {
		b.WriteString("(content truncated)\n")
	}
	return b.String()
}

func renderToolsBlock(defs []llm.ToolDefinition) string {
	if len(defs) == 0 {
		return "(无)\n"
	}
	var b strings.Builder
	for _, def := range defs {
		b.WriteString("- ")
		b.WriteString(def.Name)
		b.WriteString(": ")
		b.WriteString(def.Description)
		b.WriteString("\n  schema: ")
		b.WriteString(compactJSON(def.InputSchema))
		b.WriteString("\n")
	}
	return b.String()
}
