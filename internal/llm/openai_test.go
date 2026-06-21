package llm

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestOpenAIMessagesOmitEmptyToolCalls(t *testing.T) {
	msgs := toOpenAIMessages(Request{
		System: System{Stable: "stable", Environment: "env"},
		Messages: []Message{
			{Role: RoleAssistant, Content: "plain reply"},
		},
	})

	data, err := json.Marshal(msgs)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), `"tool_calls":[]`) {
		t.Fatalf("plain assistant message must omit empty tool_calls: %s", data)
	}
}
