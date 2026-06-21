package skills

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

//go:embed builtin/*/SKILL.md
var builtinFS embed.FS

func loadBuiltinInto(c *Catalog) {
	entries, err := builtinFS.ReadDir("builtin")
	if err != nil {
		fmt.Fprintf(os.Stderr, "skills: read builtin: %v\n", err)
		return
	}
	baseDir := builtinCacheDir()
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		target := filepath.Join(baseDir, name)
		if err := os.MkdirAll(target, 0o755); err != nil {
			fmt.Fprintf(os.Stderr, "skill %s: %v, skipped\n", name, err)
			continue
		}
		if err := copyBuiltinDir("builtin/"+name, target); err != nil {
			fmt.Fprintf(os.Stderr, "skill %s: %v, skipped\n", name, err)
			continue
		}
		skill, err := ParseSkillDir(target, SourceBuiltin)
		if err != nil {
			fmt.Fprintf(os.Stderr, "skill %s: %v, skipped\n", name, err)
			continue
		}
		c.Register(skill)
	}
}

func builtinCacheDir() string {
	candidates := []string{}
	if cacheRoot, err := os.UserCacheDir(); err == nil && cacheRoot != "" {
		candidates = append(candidates, filepath.Join(cacheRoot, "tilcode", "builtin-skills"))
	}
	candidates = append(candidates, filepath.Join(os.TempDir(), "tilcode", "builtin-skills"))
	for _, dir := range candidates {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			continue
		}
		probe := filepath.Join(dir, ".write-test")
		if err := os.WriteFile(probe, []byte("ok"), 0o644); err != nil {
			continue
		}
		_ = os.Remove(probe)
		return dir
	}
	return os.TempDir()
}

func copyBuiltinDir(src, dst string) error {
	return fs.WalkDir(builtinFS, src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel := strings.TrimPrefix(path, src)
		rel = strings.TrimPrefix(rel, "/")
		target := filepath.Join(dst, filepath.FromSlash(rel))
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := builtinFS.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
}
