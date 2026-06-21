package permission

import (
	"os"
	"path/filepath"
	"strings"
)

func resolveRoot(root string) (string, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return root, err
	}
	resolved, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return abs, err
	}
	return filepath.Clean(resolved), nil
}

func evalSymlinksOrAncestor(abs string) string {
	abs = filepath.Clean(abs)
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		return filepath.Clean(resolved)
	}

	var missing []string
	cur := abs
	for {
		if _, err := os.Stat(cur); err == nil {
			resolved, evalErr := filepath.EvalSymlinks(cur)
			if evalErr != nil {
				resolved = cur
			}
			for i := len(missing) - 1; i >= 0; i-- {
				resolved = filepath.Join(resolved, missing[i])
			}
			return filepath.Clean(resolved)
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return abs
		}
		missing = append(missing, filepath.Base(cur))
		cur = parent
	}
}

func (e *Engine) sandboxOK(path string) bool {
	if e == nil || e.root == "" {
		return false
	}
	if strings.TrimSpace(path) == "" {
		path = e.root
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(e.root, path)
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return false
	}
	resolved := evalSymlinksOrAncestor(abs)
	root := filepath.Clean(e.root)
	return resolved == root || strings.HasPrefix(resolved, root+string(os.PathSeparator))
}
