package agent

import "context"

import "tilcode/internal/conversation"

type TeamHook interface {
	SpawnTeammate(ctx context.Context, req TeamSpawnRequest) (string, error)
	IsTeammateContext(ctx context.Context) bool
}

type TeamSpawnRequest struct {
	TeamName         string
	MemberName       string
	Description      string
	Prompt           string
	SubagentType     string
	Model            string
	PlanModeRequired bool
	AgentType        string
	SubAgent         *Agent
	Conv             *conversation.Conversation
}

type IncomingMessage struct {
	From    string
	To      string
	Type    string
	Summary string
	Content string
	Payload map[string]any
}

type TeammateContext struct {
	TeamName   string
	MemberName string
	AgentID    string
	MailboxDir string
	ReadUnread func() ([]int, []IncomingMessage, error)
	MarkRead   func([]int) error
}

type teammateContextKey struct{}

func WithTeammateContext(ctx context.Context, tc *TeammateContext) context.Context {
	if tc == nil {
		return ctx
	}
	return context.WithValue(ctx, teammateContextKey{}, tc)
}

func TeammateContextFromCtx(ctx context.Context) (*TeammateContext, bool) {
	tc, ok := ctx.Value(teammateContextKey{}).(*TeammateContext)
	return tc, ok && tc != nil
}
