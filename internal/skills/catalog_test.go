package skills

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"tilcode/internal/tool"
)

func TestLoadCatalogBuiltinOnly(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	catalog := LoadCatalog(t.TempDir())
	want := []string{"commit", "review", "test"}
	if got := catalog.Names(); !reflect.DeepEqual(got, want) {
		t.Fatalf("names = %#v, want %#v", got, want)
	}
}

func TestLoadCatalogProjectOverride(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	work := t.TempDir()
	writeSkill(t, filepath.Join(home, ".tilcode", "skills"), "commit", "user desc", "")
	writeSkill(t, filepath.Join(work, ".tilcode", "skills"), "commit", "project desc", "")
	catalog := LoadCatalog(work)
	skill, ok := catalog.Get("commit")
	if !ok {
		t.Fatal("commit missing")
	}
	if skill.Meta.Description != "project desc" || skill.Source != SourceProject {
		t.Fatalf("override failed: %#v source=%s", skill.Meta, skill.Source)
	}
}

func TestValidateToolsMissing(t *testing.T) {
	catalog := NewCatalog()
	catalog.Register(&Skill{Meta: SkillMeta{Name: "bad", Description: "bad", AllowedTools: []string{"NotExist"}}})
	issues := catalog.ValidateTools(tool.NewDefaultRegistry())
	if len(issues) != 1 || issues[0].SkillName != "bad" || issues[0].ToolName != "NotExist" {
		t.Fatalf("issues = %#v", issues)
	}
}

func TestActiveSkills(t *testing.T) {
	active := NewActiveSkills()
	active.Activate("one", "a")
	active.Activate("one", "b")
	active.Activate("two", "c")
	got := active.Snapshot()
	if len(got) != 2 || got[0].Body != "b" || got[1].Name != "two" {
		t.Fatalf("snapshot = %#v", got)
	}
	active.Clear()
	if len(active.Names()) != 0 {
		t.Fatalf("names after clear = %#v", active.Names())
	}
}

func TestRenderBody(t *testing.T) {
	skill := &Skill{Meta: SkillMeta{AllowedTools: []string{"bash"}}, PromptBody: "Do $ARGUMENTS"}
	got := RenderBody(skill, "it")
	if want := "This skill is designed to use only these tools: bash."; !strings.Contains(got, want) {
		t.Fatalf("render missing allowed hint: %q", got)
	}
	if !strings.Contains(got, "Do it") {
		t.Fatalf("render missing args: %q", got)
	}
}
