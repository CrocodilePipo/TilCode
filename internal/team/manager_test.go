package team

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestSanitize(t *testing.T) {
	if got := Sanitize("foo bar/baz"); got != "foo-bar-baz" {
		t.Fatalf("Sanitize = %q", got)
	}
}

func TestManagerCreateGetDelete(t *testing.T) {
	home := t.TempDir()
	root := t.TempDir()
	m, err := NewManager(home, root, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	first, err := m.Create(context.Background(), "foo bar/baz", "demo")
	if err != nil {
		t.Fatal(err)
	}
	if first.SanitizedName != "foo-bar-baz" {
		t.Fatalf("sanitized = %q", first.SanitizedName)
	}
	if _, err := os.Stat(filepath.Join(home, ".tilcode", "teams", "foo-bar-baz", "config.json")); err != nil {
		t.Fatal(err)
	}
	second, err := m.Create(context.Background(), "foo bar/baz", "")
	if err != nil {
		t.Fatal(err)
	}
	if second.SanitizedName != "foo-bar-baz-2" {
		t.Fatalf("second sanitized = %q", second.SanitizedName)
	}
	if _, ok := m.Get("foo bar/baz"); !ok {
		t.Fatal("Get should find team by raw name")
	}
	if err := m.Delete(context.Background(), first.SanitizedName, true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(first.ConfigDir); !os.IsNotExist(err) {
		t.Fatalf("team dir still exists or stat failed: %v", err)
	}
}

func TestTeamReloadBeforeSetActive(t *testing.T) {
	home := t.TempDir()
	m, err := NewManager(home, t.TempDir(), nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	tm, err := m.Create(context.Background(), "demo", "")
	if err != nil {
		t.Fatal(err)
	}
	disk := cloneTeam(tm)
	disk.Members = append(disk.Members, &TeammateInfo{Name: "alice", AgentID: "task_1", IsActive: activeBool()})
	if err := atomicWriteJSON(tm.ConfigPath, disk); err != nil {
		t.Fatal(err)
	}
	if err := tm.SetMemberActive("alice", false); err != nil {
		t.Fatal(err)
	}
	var loaded Team
	if err := readJSON(tm.ConfigPath, &loaded); err != nil {
		t.Fatal(err)
	}
	mem, ok := loaded.MemberByName("alice")
	if !ok || mem.IsActive == nil || *mem.IsActive {
		t.Fatalf("alice active state not persisted: %+v", loaded.Members)
	}
}
