package prompt

import (
	"strings"
	"testing"
)

func TestAssembleSystemOrdersModulesAndSkipsEmpty(t *testing.T) {
	got := AssembleSystem([]Module{
		{Name: "late", Priority: 30, Content: "late"},
		{Name: "empty", Priority: 20, Content: "   "},
		{Name: "early", Priority: 10, Content: "early"},
		{Name: "middle", Priority: 25, Content: "middle"},
	})
	want := "early\n\nmiddle\n\nlate"
	if got != want {
		t.Fatalf("assembled system = %q, want %q", got, want)
	}
	if strings.Contains(got, "\n\n\n") {
		t.Fatalf("assembled system contains extra blank lines: %q", got)
	}
}

func TestBuildSystemPromptDeterministicAndStable(t *testing.T) {
	first := BuildSystemPrompt("", "", "")
	second := BuildSystemPrompt("", "", "")
	if first != second {
		t.Fatal("BuildSystemPrompt should be deterministic")
	}
	for _, forbidden := range []string{"WorkingDir:", "GitStatus:", "Date:"} {
		if strings.Contains(first, forbidden) {
			t.Fatalf("stable prompt contains environment field %q: %q", forbidden, first)
		}
	}
}

func TestBuildSystemPromptIncludesToolReinforcement(t *testing.T) {
	got := BuildSystemPrompt("", "", "")
	for _, required := range []string{"Prefer", "read_file", "glob", "grep", "Before editing", "first read_file"} {
		if !strings.Contains(got, required) {
			t.Fatalf("stable prompt missing %q: %q", required, got)
		}
	}
	if strings.Index(got, "TilCode") > strings.Index(got, "Prefer the dedicated tools") {
		t.Fatalf("identity module should appear before tool-use module: %q", got)
	}
}

func TestBuildSystemPromptIncludesOptionalContext(t *testing.T) {
	got := BuildSystemPrompt("project rules", "memory index", "")
	for _, required := range []string{"project rules", "memory index"} {
		if !strings.Contains(got, required) {
			t.Fatalf("prompt missing optional context %q: %q", required, got)
		}
	}
}

func TestRenderSkillsCatalog(t *testing.T) {
	if RenderSkillsCatalog(nil) != "" {
		t.Fatal("empty catalog should render empty")
	}
	got := RenderSkillsCatalog([]SkillCatalogItem{{Name: "commit", Description: "make commit"}})
	for _, want := range []string{"## Available Skills", "- commit: make commit", "load_skill"} {
		if !strings.Contains(got, want) {
			t.Fatalf("catalog missing %q: %q", want, got)
		}
	}
}

func TestRenderActiveSkillsBlock(t *testing.T) {
	if RenderActiveSkillsBlock(nil) != "" {
		t.Fatal("empty active skills should render empty")
	}
	got := RenderActiveSkillsBlock([]ActiveSkillEntry{{Name: "review", Body: "Review body"}})
	for _, want := range []string{"## Active Skills", "### Skill: review", "Review body"} {
		if !strings.Contains(got, want) {
			t.Fatalf("active block missing %q: %q", want, got)
		}
	}
}

func TestEnvironmentRenderOmitsEmptyValues(t *testing.T) {
	env := Environment{
		WorkingDir: "D:/repo",
		Platform:   "windows",
		Date:       "2026-06-20",
		Version:    "0.1.0",
		Model:      "fake-model",
	}
	got := env.Render()
	for _, required := range []string{"Environment:", "WorkingDir: D:/repo", "Platform: windows", "Date: 2026-06-20", "Version: 0.1.0", "Model: fake-model"} {
		if !strings.Contains(got, required) {
			t.Fatalf("environment render missing %q: %q", required, got)
		}
	}
	if strings.Contains(got, "GitStatus:") {
		t.Fatalf("empty git status should be omitted: %q", got)
	}
}

func TestPlanReminderWrapsSystemReminder(t *testing.T) {
	full := PlanReminder(true)
	concise := PlanReminder(false)
	for _, got := range []string{full, concise} {
		if !strings.HasPrefix(got, "<system-reminder>\n") || !strings.HasSuffix(got, "\n</system-reminder>") {
			t.Fatalf("reminder is not wrapped: %q", got)
		}
	}
	if !strings.Contains(full, "Do not write files") {
		t.Fatalf("full reminder missing detailed constraint: %q", full)
	}
	if strings.Contains(concise, "Do not write files") {
		t.Fatalf("concise reminder should be shorter: %q", concise)
	}
}
