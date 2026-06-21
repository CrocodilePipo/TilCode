package skills

import (
	"archive/zip"
	"context"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

const maxSkillZipBytes = 50 << 20

func InstallFromURL(ctx context.Context, source string, catalog *Catalog, workDir string) (string, error) {
	return InstallFromURLWithSkill(ctx, source, "", catalog, workDir)
}

func InstallFromURLWithSkill(ctx context.Context, source, requestedSkill string, catalog *Catalog, workDir string) (string, error) {
	source = strings.TrimSpace(source)
	requestedSkill = strings.ToLower(strings.TrimSpace(requestedSkill))
	if source == "" {
		return "", fmt.Errorf("missing skill source")
	}
	data, _, err := downloadSkillSource(ctx, source)
	if err != nil {
		return "", err
	}
	if isZip(data) {
		name, err := installZipBytes(data, requestedSkill)
		if err != nil {
			return "", err
		}
		if catalog != nil {
			catalog.Reload(workDir)
		}
		return name, nil
	}
	repoURL, skillName := parseInstallCommand(string(data))
	if requestedSkill != "" {
		skillName = requestedSkill
	}
	if repoURL == "" || skillName == "" {
		repoURL, skillName = deriveSkillsShSource(source)
	}
	if repoURL == "" || skillName == "" {
		return "", fmt.Errorf("source is not a zip and no Skill install command was found")
	}
	name, err := installRepoSkill(ctx, repoURL, skillName)
	if err != nil {
		return "", err
	}
	if catalog != nil {
		catalog.Reload(workDir)
	}
	return name, nil
}

func downloadSkillSource(ctx context.Context, source string) ([]byte, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, source, nil)
	if err != nil {
		return nil, "", err
	}
	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, "", fmt.Errorf("download %s failed: %s", source, resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxSkillZipBytes+1))
	if err != nil {
		return nil, "", err
	}
	if len(data) > maxSkillZipBytes {
		return nil, "", fmt.Errorf("skill source too large")
	}
	return data, resp.Request.URL.String(), nil
}

func installZipBytes(data []byte, requestedSkill string) (string, error) {
	if requestedSkill != "" {
		return installSkillSubdirZipBytes(data, requestedSkill)
	}
	tmp, err := os.CreateTemp("", "tilcode-skill-*.zip")
	if err != nil {
		return "", err
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	defer tmp.Close()
	if _, err := tmp.Write(data); err != nil {
		return "", err
	}
	if _, err := tmp.Seek(0, io.SeekStart); err != nil {
		return "", err
	}
	reader, err := zip.OpenReader(tmpPath)
	if err != nil {
		return "", err
	}
	defer reader.Close()
	top, err := validateZip(&reader.Reader)
	if err != nil {
		return "", err
	}
	if !zipHasFile(&reader.Reader, top+"/SKILL.md") {
		names := findSkillNames(&reader.Reader)
		if len(names) == 0 {
			return "", fmt.Errorf("zip top-level directory %q does not contain SKILL.md", top)
		}
		for _, name := range names {
			if _, err := installSkillSubdirZipBytes(data, name); err != nil {
				return "", err
			}
		}
		return strings.Join(names, ", "), nil
	}
	home, _ := os.UserHomeDir()
	destRoot := filepath.Join(home, ".tilcode", "skills")
	dest := filepath.Join(destRoot, top)
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return "", err
	}
	for _, file := range reader.File {
		if file.FileInfo().Mode().Type()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("unsafe path in zip: %s", file.Name)
		}
		target := filepath.Join(destRoot, filepath.FromSlash(file.Name))
		if !strings.HasPrefix(filepath.Clean(target), filepath.Clean(destRoot)+string(os.PathSeparator)) {
			return "", fmt.Errorf("unsafe path in zip: %s", file.Name)
		}
		if file.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return "", err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return "", err
		}
		rc, err := file.Open()
		if err != nil {
			return "", err
		}
		if err := writeFileFromZip(target, rc, file.FileInfo().Mode()); err != nil {
			_ = rc.Close()
			return "", err
		}
		_ = rc.Close()
	}
	return top, nil
}

func isZip(data []byte) bool {
	return len(data) >= 4 && string(data[:4]) == "PK\x03\x04"
}

func zipHasFile(r *zip.Reader, name string) bool {
	name = strings.TrimPrefix(path.Clean(name), "/")
	for _, file := range r.File {
		if path.Clean(file.Name) == name && !file.FileInfo().IsDir() {
			return true
		}
	}
	return false
}

func findSkillNames(r *zip.Reader) []string {
	seen := make(map[string]struct{})
	var names []string
	for _, file := range r.File {
		clean := path.Clean(file.Name)
		if unsafeZipRel(clean) || file.FileInfo().Mode().Type()&os.ModeSymlink != 0 {
			continue
		}
		parts := strings.Split(clean, "/")
		for i := 0; i+1 < len(parts); i++ {
			if parts[i+1] != "SKILL.md" || !skillNamePattern.MatchString(parts[i]) {
				continue
			}
			if _, ok := seen[parts[i]]; ok {
				continue
			}
			seen[parts[i]] = struct{}{}
			names = append(names, parts[i])
		}
	}
	sort.Strings(names)
	return names
}

var installCommandPattern = regexp.MustCompile(`(?i)npx\s+skills\s+add\s+([^\s<` + "`" + `]+)\s+--skill\s+([a-z][a-z0-9-]{0,31})`)

func parseInstallCommand(page string) (string, string) {
	page = html.UnescapeString(page)
	match := installCommandPattern.FindStringSubmatch(page)
	if len(match) != 3 {
		return "", ""
	}
	return strings.Trim(match[1], `"'`), match[2]
}

func deriveSkillsShSource(source string) (string, string) {
	u, err := url.Parse(source)
	if err != nil || !strings.EqualFold(u.Hostname(), "www.skills.sh") {
		return "", ""
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) == 3 && parts[1] == "skills" {
		owner, repo, skillName := parts[0], parts[1], parts[2]
		if !skillNamePattern.MatchString(skillName) {
			return "", ""
		}
		return "https://github.com/" + owner + "/" + repo, skillName
	}
	if len(parts) >= 4 && parts[len(parts)-2] == "skills" {
		owner, repo, skillName := parts[0], parts[1], parts[len(parts)-1]
		if !skillNamePattern.MatchString(skillName) {
			return "", ""
		}
		return "https://github.com/" + owner + "/" + repo, skillName
	}
	return "", ""
}

func installRepoSkill(ctx context.Context, repoURL, skillName string) (string, error) {
	if strings.HasSuffix(strings.ToLower(repoURL), ".zip") {
		data, _, err := downloadSkillSource(ctx, repoURL)
		if err != nil {
			return "", err
		}
		return installSkillSubdirZipBytes(data, skillName)
	}
	owner, repo, ok := parseGitHubRepo(repoURL)
	if !ok {
		return "", fmt.Errorf("unsupported Skill source: %s", repoURL)
	}
	var lastErr error
	for _, branch := range []string{"main", "master"} {
		zipURL := fmt.Sprintf("https://codeload.github.com/%s/%s/zip/refs/heads/%s", owner, repo, branch)
		data, _, err := downloadSkillSource(ctx, zipURL)
		if err != nil {
			lastErr = err
			continue
		}
		name, err := installSkillSubdirZipBytes(data, skillName)
		if err == nil {
			return name, nil
		}
		lastErr = err
	}
	return "", lastErr
}

func parseGitHubRepo(repoURL string) (string, string, bool) {
	u, err := url.Parse(repoURL)
	if err != nil || !strings.EqualFold(u.Hostname(), "github.com") {
		return "", "", false
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) < 2 {
		return "", "", false
	}
	repo := strings.TrimSuffix(parts[1], ".git")
	if parts[0] == "" || repo == "" {
		return "", "", false
	}
	return parts[0], repo, true
}

func installSkillSubdirZipBytes(data []byte, skillName string) (string, error) {
	tmp, err := os.CreateTemp("", "tilcode-skill-repo-*.zip")
	if err != nil {
		return "", err
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	defer tmp.Close()
	if _, err := tmp.Write(data); err != nil {
		return "", err
	}
	reader, err := zip.OpenReader(tmpPath)
	if err != nil {
		return "", err
	}
	defer reader.Close()
	prefix, err := findSkillPrefix(&reader.Reader, skillName)
	if err != nil {
		return "", err
	}
	home, _ := os.UserHomeDir()
	destRoot := filepath.Join(home, ".tilcode", "skills")
	dest := filepath.Join(destRoot, skillName)
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return "", err
	}
	for _, file := range reader.File {
		if !strings.HasPrefix(file.Name, prefix) || file.Name == prefix {
			continue
		}
		rel := strings.TrimPrefix(file.Name, prefix)
		if unsafeZipRel(rel) || file.FileInfo().Mode().Type()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("unsafe path in zip: %s", file.Name)
		}
		target := filepath.Join(dest, filepath.FromSlash(rel))
		if !strings.HasPrefix(filepath.Clean(target), filepath.Clean(dest)+string(os.PathSeparator)) {
			return "", fmt.Errorf("unsafe path in zip: %s", file.Name)
		}
		if file.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return "", err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return "", err
		}
		rc, err := file.Open()
		if err != nil {
			return "", err
		}
		if err := writeFileFromZip(target, rc, file.FileInfo().Mode()); err != nil {
			_ = rc.Close()
			return "", err
		}
		_ = rc.Close()
	}
	if _, err := ParseSkillDir(dest, SourceUser); err != nil {
		return "", err
	}
	return skillName, nil
}

func findSkillPrefix(r *zip.Reader, skillName string) (string, error) {
	if !skillNamePattern.MatchString(skillName) {
		return "", fmt.Errorf("invalid skill name %q", skillName)
	}
	for _, file := range r.File {
		clean := path.Clean(file.Name)
		if unsafeZipRel(clean) || file.FileInfo().Mode().Type()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("unsafe path in zip: %s", file.Name)
		}
		parts := strings.Split(clean, "/")
		for i := 0; i+1 < len(parts); i++ {
			if parts[i] == skillName && parts[i+1] == "SKILL.md" {
				return strings.Join(parts[:i+1], "/") + "/", nil
			}
		}
	}
	return "", fmt.Errorf("skill %s not found in archive", skillName)
}

func unsafeZipRel(rel string) bool {
	clean := path.Clean(rel)
	return rel == "" || clean == "." || strings.HasPrefix(clean, "/") || strings.HasPrefix(clean, `\`) || strings.Contains(clean, "..")
}

func validateZip(r *zip.Reader) (string, error) {
	if len(r.File) == 0 {
		return "", fmt.Errorf("empty skill zip")
	}
	top := ""
	for _, file := range r.File {
		name := strings.TrimSpace(file.Name)
		clean := path.Clean(name)
		if name == "" || strings.HasPrefix(name, "/") || strings.HasPrefix(name, `\`) || strings.Contains(clean, "..") {
			return "", fmt.Errorf("unsafe path in zip: %s", file.Name)
		}
		parts := strings.Split(clean, "/")
		if len(parts) == 0 || parts[0] == "." {
			return "", fmt.Errorf("unsafe path in zip: %s", file.Name)
		}
		if top == "" {
			top = parts[0]
			if !skillNamePattern.MatchString(top) {
				return "", fmt.Errorf("invalid skill directory %q", top)
			}
		} else if parts[0] != top {
			return "", fmt.Errorf("zip must contain a single top-level skill directory")
		}
		if file.FileInfo().Mode().Type()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("unsafe path in zip: %s", file.Name)
		}
	}
	return top, nil
}

func writeFileFromZip(target string, src io.Reader, mode os.FileMode) error {
	dst, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode.Perm())
	if err != nil {
		return err
	}
	defer dst.Close()
	_, err = io.Copy(dst, src)
	return err
}
