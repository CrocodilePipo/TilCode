package command

import (
	"reflect"
	"testing"
)

func TestRegisterBuiltinsVisibleSorted(t *testing.T) {
	reg := New()
	RegisterBuiltins(reg)

	var got []string
	for _, cmd := range reg.Visible() {
		got = append(got, "/"+cmd.Name)
	}
	want := []string{
		"/clear",
		"/compact",
		"/do",
		"/exit",
		"/help",
		"/hooks",
		"/memory",
		"/permission",
		"/plan",
		"/resume",
		"/session",
		"/skill",
		"/status",
		"/team",
		"/worktree",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("visible commands = %#v, want %#v", got, want)
	}
}

func TestLookupAndParseAreCaseInsensitive(t *testing.T) {
	reg := New()
	RegisterBuiltins(reg)

	name, ok := Parse("  /HELP  ")
	if !ok || name != "help" {
		t.Fatalf("Parse = %q, %v; want help, true", name, ok)
	}
	if _, ok := reg.Lookup(name); !ok {
		t.Fatal("/HELP should resolve to help")
	}
	if name, ok := Parse("/help extra"); !ok || name != "" {
		t.Fatalf("Parse with args = %q, %v; want missable slash command", name, ok)
	}
}

func TestPrefixMatchUsesCommandNamesOnly(t *testing.T) {
	reg := New()
	RegisterBuiltins(reg)
	reg.Register(&Command{Name: "hidden", Aliases: []string{"h"}, Description: "resume alias text", Visible: false})

	RegisterSkillsAsCommands(reg, []SkillSummary{{Name: "review", Description: "review changes"}})
	got := reg.PrefixMatch("/re")
	var names []string
	for _, cmd := range got {
		names = append(names, cmd.Name)
	}
	want := []string{"resume", "review"}
	if !reflect.DeepEqual(names, want) {
		t.Fatalf("prefix matches = %#v, want %#v", names, want)
	}
}

func TestRegisterRejectsDuplicateNameOrAlias(t *testing.T) {
	reg := New()
	reg.Register(&Command{Name: "one", Aliases: []string{"uno"}})
	defer func() {
		if recover() == nil {
			t.Fatal("expected duplicate alias panic")
		}
	}()
	reg.Register(&Command{Name: "two", Aliases: []string{"/UNO"}})
}
