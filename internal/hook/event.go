package hook

type Event string

const (
	EventSessionStart     Event = "SessionStart"
	EventSessionEnd       Event = "SessionEnd"
	EventSessionResume    Event = "SessionResume"
	EventUserPromptSubmit Event = "UserPromptSubmit"
	EventStop             Event = "Stop"
	EventPreUserMessage   Event = "PreUserMessage"
	EventPreToolUse       Event = "PreToolUse"
	EventPostToolUse      Event = "PostToolUse"
	EventPreCompact       Event = "PreCompact"
	EventPostCompact      Event = "PostCompact"
	EventNotification     Event = "Notification"
)

var validEvents = map[Event]bool{
	EventSessionStart:     true,
	EventSessionEnd:       true,
	EventSessionResume:    true,
	EventUserPromptSubmit: true,
	EventStop:             true,
	EventPreUserMessage:   true,
	EventPreToolUse:       true,
	EventPostToolUse:      true,
	EventPreCompact:       true,
	EventPostCompact:      true,
	EventNotification:     true,
}

func ParseEvent(s string) (Event, bool) {
	ev := Event(s)
	return ev, validEvents[ev]
}

func IsBlocking(ev Event) bool {
	return ev == EventPreToolUse || ev == EventUserPromptSubmit
}
