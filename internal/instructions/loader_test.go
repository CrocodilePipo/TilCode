package instructions

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoaderLoadsLayersAndIncludes(t *testing.T) {
	root := t.TempDir()
	home := t.TempDir()
	mustWrite(t, filepath.Join(root, "TILCODE.md"), "root\n@include rules/style.md\n")
	mustWrite(t, filepath.Join(root, "rules", "style.md"), "style")
	mustWrite(t, filepath.Join(root, ".tilcode", "TILCODE.md"), "project-config")
	mustWrite(t, filepath.Join(home, ".tilcode", "TILCODE.md"), "user")

	got, err := NewLoaderWithHome(root, home).Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"root", "style", "project-config", "user"} {
		if !strings.Contains(got, want) {
			t.Fatalf("load output missing %q: %q", want, got)
		}
	}
	if strings.Index(got, "root") > strings.Index(got, "user") {
		t.Fatalf("project instructions should come before user instructions: %q", got)
	}
}

func TestLoaderIncludeGuards(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "TILCODE.md"), "@include a.md\n@include ..\\outside.md\n")
	mustWrite(t, filepath.Join(root, "a.md"), "@include b.md")
	mustWrite(t, filepath.Join(root, "b.md"), "@include a.md")
	mustWrite(t, filepath.Join(root, "bin.md"), "a\x00b")

	got, err := NewLoaderWithHome(root, t.TempDir()).Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"cycle", "boundary"} {
		if !strings.Contains(got, want) {
			t.Fatalf("load output missing guard %q: %q", want, got)
		}
	}
}

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
