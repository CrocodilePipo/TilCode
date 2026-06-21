package worktree

import (
	"context"
	"crypto/rand"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

type Manager struct {
	repoRoot       string
	worktreeDir    string
	sessionFile    string
	mu             sync.Mutex
	active         map[string]*Worktree
	currentSession *WorktreeSession
}

func NewManager(repoRoot string) (*Manager, error) {
	abs, err := filepath.Abs(repoRoot)
	if err != nil {
		return nil, err
	}
	top, err := gitOutput(context.Background(), abs, "rev-parse", "--show-toplevel")
	if err != nil {
		return nil, fmt.Errorf("不是 git 仓库: %w", err)
	}
	topAbs, _ := filepath.Abs(top)
	if !samePath(abs, topAbs) {
		return nil, fmt.Errorf("当前目录不是 git 根目录: %s", topAbs)
	}
	m := &Manager{
		repoRoot:    abs,
		worktreeDir: filepath.Join(abs, ".tilcode", "worktrees"),
		sessionFile: filepath.Join(abs, ".tilcode", "worktree_session.json"),
		active:      map[string]*Worktree{},
	}
	if err := os.MkdirAll(m.worktreeDir, 0o755); err != nil {
		return nil, err
	}
	if s, err := loadSession(m.sessionFile); err == nil {
		if s != nil {
			if _, statErr := os.Stat(s.WorktreePath); statErr == nil {
				m.currentSession = s
			} else {
				fmt.Fprintln(os.Stderr, "worktree session 指向的目录不存在，已清空")
				_ = saveSession(m.sessionFile, nil)
			}
		}
	} else {
		fmt.Fprintf(os.Stderr, "worktree session 读取失败，已清空: %v\n", err)
		_ = saveSession(m.sessionFile, nil)
	}
	m.scanExisting()
	return m, nil
}

func (m *Manager) RepoRoot() string { return m.repoRoot }

func (m *Manager) WorktreeDir() string { return m.worktreeDir }

func (m *Manager) CurrentSession() *WorktreeSession {
	if m == nil {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.currentSession == nil {
		return nil
	}
	cp := *m.currentSession
	return &cp
}

func (m *Manager) List() []*Worktree {
	if m == nil {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]*Worktree, 0, len(m.active))
	for _, wt := range m.active {
		cp := *wt
		out = append(out, &cp)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func (m *Manager) Create(ctx context.Context, name, baseRef string, manual bool) (*Worktree, error) {
	if m == nil {
		return nil, fmt.Errorf("worktree 功能未启用")
	}
	if err := ValidateSlug(name); err != nil {
		return nil, err
	}
	if strings.TrimSpace(baseRef) == "" {
		baseRef = "HEAD"
	}
	flat := FlatSlug(name)
	wtPath := filepath.Join(m.worktreeDir, flat)
	branch := "worktree-" + flat

	m.mu.Lock()
	if _, exists := m.active[name]; exists {
		m.mu.Unlock()
		return nil, fmt.Errorf("worktree %q 已存在", name)
	}
	if _, err := os.Stat(wtPath); err == nil {
		head, err := resolveHeadShaFromFS(wtPath)
		if err != nil {
			m.mu.Unlock()
			return nil, err
		}
		wt := &Worktree{Name: name, Path: wtPath, Branch: branch, BasedOn: baseRef, HeadCommit: head, Created: time.Now(), Manual: manual}
		m.active[name] = wt
		m.mu.Unlock()
		return cloneWorktree(wt), nil
	}
	m.mu.Unlock()

	if err := gitCmd(ctx, m.repoRoot, "worktree", "add", "-B", branch, wtPath, baseRef).Run(); err != nil {
		_ = os.RemoveAll(wtPath)
		return nil, fmt.Errorf("创建 worktree 失败: %w", err)
	}
	m.performPostCreationSetup(ctx, wtPath)
	head, err := gitOutput(ctx, wtPath, "rev-parse", "HEAD")
	if err != nil {
		return nil, err
	}
	wt := &Worktree{Name: name, Path: wtPath, Branch: branch, BasedOn: baseRef, HeadCommit: head, Created: time.Now(), Manual: manual}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.active[name]; exists {
		return nil, fmt.Errorf("worktree %q 已存在", name)
	}
	m.active[name] = wt
	return cloneWorktree(wt), nil
}

func (m *Manager) Enter(ctx context.Context, name string) (*WorktreeSession, error) {
	if m == nil {
		return nil, fmt.Errorf("worktree 功能未启用")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	wt := m.active[name]
	if wt == nil {
		return nil, fmt.Errorf("worktree %q 不存在", name)
	}
	cwd, _ := os.Getwd()
	branch, _ := gitOutput(ctx, m.repoRoot, "branch", "--show-current")
	head, _ := gitOutput(ctx, m.repoRoot, "rev-parse", "HEAD")
	s := &WorktreeSession{
		OriginalCwd:        cwd,
		WorktreePath:       wt.Path,
		WorktreeName:       wt.Name,
		OriginalBranch:     branch,
		OriginalHeadCommit: head,
		SessionID:          newSessionID(),
	}
	m.currentSession = s
	if err := saveSession(m.sessionFile, s); err != nil {
		return nil, err
	}
	cp := *s
	return &cp, nil
}

func (m *Manager) Exit(ctx context.Context, name string, action ExitAction, opts ExitOptions) (*ExitReport, error) {
	if m == nil {
		return nil, fmt.Errorf("worktree 功能未启用")
	}
	m.mu.Lock()
	session := m.currentSession
	if session == nil || session.WorktreeName != name {
		m.mu.Unlock()
		return nil, fmt.Errorf("当前没有进入 worktree %q", name)
	}
	wt := m.active[name]
	m.mu.Unlock()
	if wt != nil && action == ExitRemove && !opts.DiscardChanges && hasWorktreeChanges(ctx, wt.Path, wt.HeadCommit) {
		return nil, ErrWorktreeHasChanges
	}
	m.mu.Lock()
	m.currentSession = nil
	_ = saveSession(m.sessionFile, nil)
	m.mu.Unlock()
	if session.OriginalCwd != "" {
		_ = os.Chdir(session.OriginalCwd)
	}
	if wt == nil {
		return &ExitReport{}, nil
	}
	if action == ExitRemove {
		if err := m.removeWorktree(ctx, wt); err != nil {
			return nil, err
		}
		return &ExitReport{Removed: true, Path: wt.Path, Branch: wt.Branch}, nil
	}
	return &ExitReport{Path: wt.Path, Branch: wt.Branch}, nil
}

func (m *Manager) Remove(ctx context.Context, name string, opts ExitOptions) (*ExitReport, error) {
	if m == nil {
		return nil, fmt.Errorf("worktree 功能未启用")
	}
	m.mu.Lock()
	wt := m.active[name]
	if wt == nil {
		m.mu.Unlock()
		return nil, fmt.Errorf("worktree %q 不存在", name)
	}
	m.mu.Unlock()
	if !opts.DiscardChanges && hasWorktreeChanges(ctx, wt.Path, wt.HeadCommit) {
		return nil, ErrWorktreeHasChanges
	}
	m.mu.Lock()
	if m.currentSession != nil && m.currentSession.WorktreeName == name {
		m.currentSession = nil
		_ = saveSession(m.sessionFile, nil)
	}
	m.mu.Unlock()
	if err := m.removeWorktree(ctx, wt); err != nil {
		return nil, err
	}
	return &ExitReport{Removed: true, Path: wt.Path, Branch: wt.Branch}, nil
}

func (m *Manager) AutoCleanup(ctx context.Context, name string) (*AutoCleanupReport, error) {
	if m == nil {
		return nil, fmt.Errorf("worktree 功能未启用")
	}
	m.mu.Lock()
	wt := m.active[name]
	m.mu.Unlock()
	if wt == nil {
		return nil, fmt.Errorf("worktree %q 不存在", name)
	}
	if wt.Manual || hasWorktreeChanges(ctx, wt.Path, wt.HeadCommit) {
		return &AutoCleanupReport{Kept: true, Path: wt.Path, Branch: wt.Branch}, nil
	}
	if _, err := m.Remove(ctx, name, ExitOptions{DiscardChanges: true}); err != nil {
		return nil, err
	}
	return &AutoCleanupReport{Kept: false}, nil
}

func (m *Manager) SweepStale(ctx context.Context, cutoff time.Time) []string {
	if m == nil {
		return nil
	}
	entries, err := os.ReadDir(m.worktreeDir)
	if err != nil {
		return nil
	}
	re := regexp.MustCompile(`^agent-a[0-9a-f]{7}$`)
	var removed []string
	for _, ent := range entries {
		if !ent.IsDir() || !re.MatchString(ent.Name()) {
			continue
		}
		path := filepath.Join(m.worktreeDir, ent.Name())
		info, err := ent.Info()
		if err != nil || info.ModTime().After(cutoff) {
			continue
		}
		if s := m.CurrentSession(); s != nil && samePath(s.WorktreePath, path) {
			continue
		}
		m.mu.Lock()
		wt := m.active[ent.Name()]
		m.mu.Unlock()
		if wt == nil {
			head, err := resolveHeadShaFromFS(path)
			if err != nil {
				continue
			}
			wt = &Worktree{Name: ent.Name(), Path: path, Branch: "worktree-" + ent.Name(), HeadCommit: head}
			m.mu.Lock()
			m.active[ent.Name()] = wt
			m.mu.Unlock()
		}
		if hasWorktreeChanges(ctx, path, wt.HeadCommit) {
			continue
		}
		unpushed, err := gitOutput(ctx, path, "rev-list", "--max-count=1", "HEAD", "--not", "--remotes")
		if err != nil || strings.TrimSpace(unpushed) != "" {
			continue
		}
		if _, err := m.Remove(ctx, ent.Name(), ExitOptions{DiscardChanges: true}); err == nil {
			removed = append(removed, ent.Name())
		}
	}
	return removed
}

func (m *Manager) removeWorktree(ctx context.Context, wt *Worktree) error {
	if wt == nil {
		return nil
	}
	if err := gitCmd(ctx, m.repoRoot, "worktree", "remove", "--force", wt.Path).Run(); err != nil {
		return fmt.Errorf("删除 worktree 失败: %w", err)
	}
	time.Sleep(100 * time.Millisecond)
	_ = gitCmd(ctx, m.repoRoot, "branch", "-D", wt.Branch).Run()
	m.mu.Lock()
	delete(m.active, wt.Name)
	m.mu.Unlock()
	return nil
}

func (m *Manager) scanExisting() {
	entries, err := os.ReadDir(m.worktreeDir)
	if err != nil {
		return
	}
	for _, ent := range entries {
		if !ent.IsDir() {
			continue
		}
		name := strings.ReplaceAll(ent.Name(), "+", "/")
		path := filepath.Join(m.worktreeDir, ent.Name())
		head, err := resolveHeadShaFromFS(path)
		if err != nil {
			continue
		}
		m.active[name] = &Worktree{Name: name, Path: path, Branch: "worktree-" + ent.Name(), BasedOn: "HEAD", HeadCommit: head, Created: time.Now()}
	}
}

func (m *Manager) performPostCreationSetup(ctx context.Context, wtPath string) {
	for _, rel := range []string{filepath.Join(".tilcode", "config.yaml"), filepath.Join(".tilcode", "settings.local.yaml")} {
		if err := copyFile(filepath.Join(m.repoRoot, rel), filepath.Join(wtPath, rel)); err != nil && !os.IsNotExist(err) {
			fmt.Fprintf(os.Stderr, "worktree setup: copy %s failed: %v\n", rel, err)
		}
	}
	hooksPath, _ := gitOutput(ctx, m.repoRoot, "config", "--get", "core.hooksPath")
	if hooksPath == "" {
		if _, err := os.Stat(filepath.Join(m.repoRoot, ".husky")); err == nil {
			hooksPath = filepath.Join(m.repoRoot, ".husky")
		}
	}
	if hooksPath != "" {
		if !filepath.IsAbs(hooksPath) {
			hooksPath = filepath.Join(m.repoRoot, hooksPath)
		}
		if err := gitCmd(ctx, wtPath, "config", "core.hooksPath", hooksPath).Run(); err != nil {
			fmt.Fprintf(os.Stderr, "worktree setup: hooksPath failed: %v\n", err)
		}
	}
	if canSymlink() {
		for _, name := range []string{"node_modules", ".venv", "vendor"} {
			src := filepath.Join(m.repoRoot, name)
			dst := filepath.Join(wtPath, name)
			if _, err := os.Stat(src); err == nil {
				if _, err := os.Lstat(dst); os.IsNotExist(err) {
					if err := os.Symlink(src, dst); err != nil {
						fmt.Fprintf(os.Stderr, "worktree setup: symlink %s failed: %v\n", name, err)
					}
				}
			}
		}
	}
	m.copyIncludedIgnored(ctx, wtPath)
}

func (m *Manager) copyIncludedIgnored(ctx context.Context, wtPath string) {
	includePath := filepath.Join(m.repoRoot, ".worktreeinclude")
	data, err := os.ReadFile(includePath)
	if err != nil {
		return
	}
	out, err := gitOutput(ctx, m.repoRoot, "ls-files", "--others", "--ignored", "--exclude-standard")
	if err != nil {
		fmt.Fprintf(os.Stderr, "worktree setup: list ignored failed: %v\n", err)
		return
	}
	patterns := strings.Fields(string(data))
	for _, rel := range strings.Fields(out) {
		slashRel := filepath.ToSlash(rel)
		for _, pat := range patterns {
			ok, _ := filepath.Match(filepath.ToSlash(pat), slashRel)
			if ok {
				if err := copyFile(filepath.Join(m.repoRoot, rel), filepath.Join(wtPath, rel)); err != nil {
					fmt.Fprintf(os.Stderr, "worktree setup: include %s failed: %v\n", rel, err)
				}
				break
			}
		}
	}
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}

func cloneWorktree(wt *Worktree) *Worktree {
	if wt == nil {
		return nil
	}
	cp := *wt
	return &cp
}

func samePath(a, b string) bool {
	aa, _ := filepath.Abs(a)
	bb, _ := filepath.Abs(b)
	return strings.EqualFold(filepath.Clean(aa), filepath.Clean(bb))
}

func newSessionID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
