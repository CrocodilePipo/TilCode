package memory

import "time"

type NoteType string

const (
	TypeUserPreference     NoteType = "user_preference"
	TypeCorrectionFeedback NoteType = "correction_feedback"
	TypeProjectKnowledge   NoteType = "project_knowledge"
	TypeReferenceMaterial  NoteType = "reference_material"
)

type Note struct {
	Type     NoteType
	Title    string
	Slug     string
	Content  string
	Filename string
	Created  time.Time
	Updated  time.Time
}

type UpdateAction struct {
	Action   string `json:"action"`
	Level    string `json:"level"`
	Type     string `json:"type"`
	Title    string `json:"title"`
	Slug     string `json:"slug"`
	Content  string `json:"content"`
	Filename string `json:"filename"`
}
