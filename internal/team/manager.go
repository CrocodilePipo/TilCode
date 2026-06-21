package team

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"tilcode/internal/task"
	"tilcode/internal/team/registry"
	"tilcode/internal/worktree"
)

type Manager struct {
	mu          sync.Mutex
	teamsDir    string
	projectRoot string
	teams       map[string]*Team
	homeDir     string
	wtMgr       *worktree.Manager
	taskMgr     *task.Manager
	registry    *registry.AgentNameRegistry
}

func NewManager(homeDir, projectRoot string, wtMgr *worktree.Manager, taskMgr *task.Manager, reg *registry.AgentNameRegistry) (*Manager, error) {
	dir := filepath.Join(homeDir, ".tilcode", "teams")
	m := &Manager{
		teamsDir:    dir,
		projectRoot: projectRoot,
		teams:       map[string]*Team{},
		homeDir:     homeDir,
		wtMgr:       wtMgr,
		taskMgr:     taskMgr,
		registry:    reg,
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	for _, ent := range entries {
		if !ent.IsDir() {
			continue
		}
		var team Team
		team.SanitizedName = ent.Name()
		team.fillPaths(dir)
		if err := readJSON(team.ConfigPath, &team); err != nil {
			fmt.Fprintf(os.Stderr, "team: skip %s: %v\n", ent.Name(), err)
			continue
		}
		team.fillPaths(dir)
		m.teams[team.SanitizedName] = &team
		for _, mem := range team.Members {
			if mem != nil && mem.Name != "" && mem.AgentID != "" && reg != nil {
				reg.Register(mem.Name, mem.AgentID)
			}
		}
	}
	return m, nil
}

func (m *Manager) Create(ctx context.Context, name, description string) (*Team, error) {
	if m == nil {
		return nil, ErrTeamManagerNotInitialized
	}
	base := Sanitize(name)
	if base == "" {
		return nil, fmt.Errorf("team name is empty after sanitize")
	}
	sanitized := base
	m.muLock()
	defer m.muUnlock()
	for i := 2; m.teams[sanitized] != nil; i++ {
		sanitized = fmt.Sprintf("%s-%d", base, i)
	}
	team := &Team{
		Name:          name,
		SanitizedName: sanitized,
		LeadAgentID:   "lead",
		Backend:       DetectBackend(),
		Description:   description,
		CreatedAt:     time.Now(),
		Members: []*TeammateInfo{{
			Name:        "lead",
			AgentID:     "lead",
			BackendType: BackendInProcess,
		}},
	}
	team.fillPaths(m.teamsDir)
	if err := os.MkdirAll(team.MailboxDir, 0o755); err != nil {
		return nil, err
	}
	if err := atomicWriteJSON(team.ConfigPath, team); err != nil {
		return nil, err
	}
	m.teams[sanitized] = team
	if m.registry != nil {
		m.registry.Register("lead", "lead")
	}
	return cloneTeam(team), nil
}

func (m *Manager) Get(name string) (*Team, bool) {
	if m == nil {
		return nil, false
	}
	key := Sanitize(name)
	m.muLock()
	defer m.muUnlock()
	t, ok := m.teams[key]
	if !ok {
		return nil, false
	}
	return t, true
}

func (m *Manager) List() []*Team {
	if m == nil {
		return nil
	}
	m.muLock()
	defer m.muUnlock()
	out := make([]*Team, 0, len(m.teams))
	for _, team := range m.teams {
		out = append(out, cloneTeam(team))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out
}

func (m *Manager) Delete(ctx context.Context, name string, force bool) error {
	if m == nil {
		return ErrTeamManagerNotInitialized
	}
	key := Sanitize(name)
	m.muLock()
	team := m.teams[key]
	if team == nil {
		m.muUnlock()
		return ErrTeamNotFound
	}
	if !force {
		for _, mem := range team.Members {
			if mem == nil || mem.Name == "lead" {
				continue
			}
			if mem.IsActive == nil || *mem.IsActive {
				m.muUnlock()
				return ErrTeamHasActiveMembers
			}
		}
	}
	delete(m.teams, key)
	m.muUnlock()
	for _, mem := range team.Members {
		if mem == nil || mem.Name == "lead" {
			continue
		}
		if m.taskMgr != nil && mem.AgentID != "" {
			_ = m.taskMgr.Stop(mem.AgentID)
		}
		if m.wtMgr != nil && mem.WorktreePath != "" {
			_, _ = m.wtMgr.Remove(ctx, "team-"+team.SanitizedName+"/"+mem.Name, worktree.ExitOptions{DiscardChanges: true})
		}
		if mem.SessionDir != "" {
			_ = os.RemoveAll(mem.SessionDir)
		}
		if m.registry != nil {
			m.registry.Unregister(mem.Name)
		}
	}
	return os.RemoveAll(team.ConfigDir)
}

func (t *Team) AddMember(info *TeammateInfo) error {
	if t == nil || info == nil {
		return ErrMemberNotFound
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.reloadFromDiskLocked()
	for _, mem := range t.Members {
		if mem != nil && mem.Name == info.Name {
			return ErrMemberExists
		}
	}
	t.Members = append(t.Members, info)
	return t.saveLocked()
}

func (t *Team) SetMemberActive(name string, active bool) error {
	if t == nil {
		return ErrMemberNotFound
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.reloadFromDiskLocked()
	for _, mem := range t.Members {
		if mem != nil && mem.Name == name {
			mem.IsActive = &active
			return t.saveLocked()
		}
	}
	return ErrMemberNotFound
}

func (t *Team) RemoveMember(name string) error {
	if t == nil {
		return ErrMemberNotFound
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.reloadFromDiskLocked()
	for i, mem := range t.Members {
		if mem != nil && mem.Name == name {
			t.Members = append(t.Members[:i], t.Members[i+1:]...)
			return t.saveLocked()
		}
	}
	return ErrMemberNotFound
}

func (t *Team) MemberByName(name string) (*TeammateInfo, bool) {
	if t == nil {
		return nil, false
	}
	for _, mem := range t.Members {
		if mem != nil && mem.Name == name {
			cp := *mem
			return &cp, true
		}
	}
	return nil, false
}

func (t *Team) MemberByAgentID(id string) (*TeammateInfo, bool) {
	if t == nil {
		return nil, false
	}
	for _, mem := range t.Members {
		if mem != nil && mem.AgentID == id {
			cp := *mem
			return &cp, true
		}
	}
	return nil, false
}

func (m *Manager) TeamForAgent(agentID string) (*Team, *TeammateInfo, bool) {
	if m == nil {
		return nil, nil, false
	}
	m.muLock()
	defer m.muUnlock()
	for _, team := range m.teams {
		for _, mem := range team.Members {
			if mem != nil && mem.AgentID == agentID {
				return team, mem, true
			}
		}
	}
	return nil, nil, false
}

func (m *Manager) HomeDir() string  { return m.homeDir }
func (m *Manager) TeamsDir() string { return m.teamsDir }

func (m *Manager) muLock()   { m.mu.Lock() }
func (m *Manager) muUnlock() { m.mu.Unlock() }

func cloneTeam(t *Team) *Team {
	if t == nil {
		return nil
	}
	cp := &Team{
		Name:          t.Name,
		SanitizedName: t.SanitizedName,
		LeadAgentID:   t.LeadAgentID,
		Backend:       t.Backend,
		Description:   t.Description,
		CreatedAt:     t.CreatedAt,
		ConfigDir:     t.ConfigDir,
		ConfigPath:    t.ConfigPath,
		TasksPath:     t.TasksPath,
		MailboxDir:    t.MailboxDir,
		Members:       make([]*TeammateInfo, 0, len(t.Members)),
	}
	for _, mem := range t.Members {
		if mem == nil {
			continue
		}
		mc := *mem
		if mem.IsActive != nil {
			v := *mem.IsActive
			mc.IsActive = &v
		}
		cp.Members = append(cp.Members, &mc)
	}
	return cp
}

func activeBool() *bool {
	v := true
	return &v
}

func memberNameFallback(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "teammate"
	}
	return name
}
