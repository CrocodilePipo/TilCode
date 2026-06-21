package permission

import "strings"

type Mode int

const (
	ModeDefault Mode = iota
	ModeAcceptEdits
	ModePlan
	ModeBypass
)

func (m Mode) String() string {
	switch m {
	case ModeAcceptEdits:
		return "acceptEdits"
	case ModePlan:
		return "plan"
	case ModeBypass:
		return "bypassPermissions"
	default:
		return "default"
	}
}

func ParseMode(s string) (Mode, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "default":
		return ModeDefault, true
	case "acceptedits", "accept-edits", "accept_edits":
		return ModeAcceptEdits, true
	case "plan":
		return ModePlan, true
	case "bypasspermissions", "bypass-permissions", "bypass_permissions", "bypass":
		return ModeBypass, true
	default:
		return ModeDefault, false
	}
}

type Decision int

const (
	Allow Decision = iota
	Deny
	Ask
)

type Category int

const (
	CategoryRead Category = iota
	CategoryWrite
	CategoryExec
)

func (c Category) String() string {
	switch c {
	case CategoryRead:
		return "read"
	case CategoryWrite:
		return "write"
	case CategoryExec:
		return "exec"
	default:
		return "unknown"
	}
}

type Outcome int

const (
	OutcomeDenyOnce Outcome = iota
	OutcomeAllowOnce
	OutcomeAllowForever
)
