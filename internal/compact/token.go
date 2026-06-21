package compact

import (
	"math"

	"tilcode/internal/llm"
)

func UsageAnchor(u llm.Usage) int64 {
	return u.InputTokens + u.OutputTokens + u.CacheRead + u.CacheWrite
}

func EstimateTokens(anchor int64, allMsgs []llm.Message, anchorMsgLen int) int64 {
	if anchorMsgLen < 0 {
		anchorMsgLen = 0
	}
	if anchorMsgLen > len(allMsgs) {
		anchorMsgLen = len(allMsgs)
	}
	tail := allMsgs[anchorMsgLen:]
	return anchor + int64(math.Ceil(float64(messageChars(tail))/EstimateCharsPerToken))
}

func messageChars(msgs []llm.Message) int {
	total := 0
	for _, msg := range msgs {
		total += len(msg.Content)
		for _, call := range msg.ToolCalls {
			total += len(call.Input)
		}
		for _, result := range msg.ToolResults {
			total += len(result.Content)
		}
	}
	return total
}

func singleMessageTokens(msg llm.Message) int64 {
	return int64(math.Ceil(float64(messageChars([]llm.Message{msg})) / EstimateCharsPerToken))
}
