package instructions

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const maxIncludeDepth = 5

type Loader struct {
	projectRoot string
	userHome    string
	maxDepth    int
}

func NewLoader(projectRoot string) *Loader {
	home, _ := os.UserHomeDir()
	return NewLoaderWithHome(projectRoot, home)
}

func NewLoaderWithHome(projectRoot, userHome string) *Loader {
	return &Loader{projectRoot: cleanAbs(projectRoot), userHome: cleanAbs(userHome), maxDepth: maxIncludeDepth}
}

func (l *Loader) Load() (string, error) {
	if l == nil {
		return "", nil
	}
	type layer struct {
		path     string
		boundary string
	}
	userBoundary := filepath.Join(l.userHome, ".tilcode")
	layers := []layer{
		{path: filepath.Join(l.projectRoot, "TILCODE.md"), boundary: l.projectRoot},
		{path: filepath.Join(l.projectRoot, ".tilcode", "TILCODE.md"), boundary: l.projectRoot},
		{path: filepath.Join(userBoundary, "TILCODE.md"), boundary: userBoundary},
	}

	var parts []string
	for _, item := range layers {
		text, err := l.loadFile(item.path, item.boundary, 1, map[string]struct{}{})
		if err != nil {
			continue
		}
		if strings.TrimSpace(text) != "" {
			parts = append(parts, strings.TrimSpace(text))
		}
	}
	return strings.Join(parts, "\n\n"), nil
}

func (l *Loader) loadFile(path, boundary string, depth int, visited map[string]struct{}) (string, error) {
	if l == nil {
		return "", nil
	}
	if depth > l.maxDepth {
		return includeWarning("include depth exceeded", path), nil
	}
	abs := cleanAbs(path)
	boundaryAbs := cleanAbs(boundary)
	if !withinBoundary(abs, boundaryAbs) {
		return includeWarning("include outside allowed boundary", path), nil
	}
	if _, ok := visited[abs]; ok {
		return includeWarning("include cycle detected", path), nil
	}

	data, err := os.ReadFile(abs)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}
	if isBinary(data) {
		return includeWarning("binary include skipped", path), nil
	}

	nextVisited := cloneVisited(visited)
	nextVisited[abs] = struct{}{}
	base := filepath.Dir(abs)
	lines := strings.Split(string(data), "\n")
	for i, line := range lines {
		raw := strings.TrimRight(line, "\r")
		if strings.HasPrefix(raw, "@include ") && strings.TrimSpace(raw) == raw {
			rel := strings.TrimSpace(strings.TrimPrefix(raw, "@include "))
			if rel == "" {
				continue
			}
			expanded, err := l.loadFile(filepath.Join(base, rel), boundaryAbs, depth+1, nextVisited)
			if err != nil {
				return "", err
			}
			lines[i] = expanded
		}
	}
	return strings.Join(lines, "\n"), nil
}

func isBinary(data []byte) bool {
	if len(data) > 512 {
		data = data[:512]
	}
	return bytes.Contains(data, []byte{0})
}

func includeWarning(reason, path string) string {
	return fmt.Sprintf("<!-- @include %s, skipped: %s -->", reason, path)
}

func cloneVisited(in map[string]struct{}) map[string]struct{} {
	out := make(map[string]struct{}, len(in)+1)
	for k, v := range in {
		out[k] = v
	}
	return out
}

func cleanAbs(path string) string {
	if path == "" {
		return ""
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return filepath.Clean(path)
	}
	return filepath.Clean(abs)
}

func withinBoundary(path, boundary string) bool {
	if path == "" || boundary == "" {
		return false
	}
	rel, err := filepath.Rel(boundary, path)
	if err != nil {
		return false
	}
	return rel == "." || (!strings.HasPrefix(rel, ".."+string(filepath.Separator)) && rel != ".." && !filepath.IsAbs(rel))
}
