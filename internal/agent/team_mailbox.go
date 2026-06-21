package agent

import (
	"context"
	"fmt"
	"strings"
)

func (a *Agent) ingestTeamMailbox(ctx context.Context) {
	if a == nil || a.runtime == nil {
		return
	}
	tc, ok := TeammateContextFromCtx(ctx)
	if !ok || tc.ReadUnread == nil {
		return
	}
	indices, msgs, err := tc.ReadUnread()
	if err != nil || len(msgs) == 0 {
		return
	}
	var b strings.Builder
	b.WriteString("<incoming-messages>\n")
	for _, msg := range msgs {
		fmt.Fprintf(&b, "- from: %s\n  type: %s\n  summary: %s\n  message: %s\n", msg.From, msg.Type, msg.Summary, msg.Content)
	}
	b.WriteString("</incoming-messages>")
	a.runtime.AppendReminders(b.String())
	if tc.MarkRead != nil {
		_ = tc.MarkRead(indices)
	}
}
