package skills

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseSkillDirMinimal(t *testing.T) {
	dir := writeSkill(t, t.TempDir(), "demo", "A demo skill", "")
	skill, err := ParseSkillDir(dir, SourceProject)
	if err != nil {
		t.Fatal(err)
	}
	if skill.Meta.Name != "demo" || skill.Meta.Mode != "inline" || skill.Meta.ForkContext != "none" {
		t.Fatalf("bad skill: %#v", skill.Meta)
	}
}

func TestParseSkillDirInvalidName(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "bad")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: Bad\ndescription: bad\n---\nbody\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ParseSkillDir(dir, SourceProject); err == nil {
		t.Fatal("expected invalid name error")
	}
}

func TestParseSkillDirWithToolJSON(t *testing.T) {
	dir := writeSkill(t, t.TempDir(), "demo", "A demo skill", "")
	data := []byte(`{"tools":[{"name":"parse-resume","description":"parse","input_schema":{"type":"object"},"command":["parse.sh"]}]}`)
	if err := os.WriteFile(filepath.Join(dir, "tool.json"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	skill, err := ParseSkillDir(dir, SourceProject)
	if err != nil {
		t.Fatal(err)
	}
	if len(skill.ToolSpecs) != 1 || skill.ToolSpecs[0].Name != "parse-resume" {
		t.Fatalf("tool specs = %#v", skill.ToolSpecs)
	}
}

func TestParseSkillDirNoSkillMD(t *testing.T) {
	if _, err := ParseSkillDir(t.TempDir(), SourceProject); err == nil {
		t.Fatal("expected missing SKILL.md error")
	}
}

func writeSkill(t *testing.T, root, name, desc, body string) string {
	t.Helper()
	dir := filepath.Join(root, name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if body == "" {
		body = "Body"
	}
	text := "---\nname: " + name + "\ndescription: " + desc + "\n---\n" + body + "\n"
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}
