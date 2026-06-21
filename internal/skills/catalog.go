package skills

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

type Catalog struct {
	mu     sync.RWMutex
	byName map[string]*Skill
	order  []string
}

type ValidationIssue struct {
	SkillName string
	ToolName  string
}

type ToolLookup interface {
	HasTool(name string) bool
}

func NewCatalog() *Catalog {
	return &Catalog{byName: make(map[string]*Skill)}
}

func LoadCatalog(workDir string) *Catalog {
	c := NewCatalog()
	loadBuiltinInto(c)
	home, _ := os.UserHomeDir()
	loadDirInto(c, filepath.Join(home, ".tilcode", "skills"), SourceUser)
	loadDirInto(c, filepath.Join(workDir, ".tilcode", "skills"), SourceProject)
	return c
}

func (c *Catalog) Reload(workDir string) {
	next := LoadCatalog(workDir)
	c.mu.Lock()
	defer c.mu.Unlock()
	c.byName = next.byName
	c.order = next.order
}

func (c *Catalog) Register(skill *Skill) {
	if c == nil || skill == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.byName == nil {
		c.byName = make(map[string]*Skill)
	}
	name := skill.Meta.Name
	if _, exists := c.byName[name]; !exists {
		c.order = append(c.order, name)
	}
	c.byName[name] = skill
	sort.Strings(c.order)
}

func (c *Catalog) Remove(name string) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.byName, name)
	c.order = c.order[:0]
	for name := range c.byName {
		c.order = append(c.order, name)
	}
	sort.Strings(c.order)
}

func (c *Catalog) Get(name string) (*Skill, bool) {
	if c == nil {
		return nil, false
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	skill, ok := c.byName[strings.ToLower(strings.TrimSpace(name))]
	return cloneSkill(skill), ok
}

func (c *Catalog) List() []*Skill {
	if c == nil {
		return nil
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]*Skill, 0, len(c.order))
	for _, name := range c.order {
		out = append(out, cloneSkill(c.byName[name]))
	}
	return out
}

func (c *Catalog) Names() []string {
	list := c.List()
	names := make([]string, 0, len(list))
	for _, skill := range list {
		names = append(names, skill.Meta.Name)
	}
	return names
}

func (c *Catalog) ValidateTools(lookup ToolLookup) []ValidationIssue {
	if c == nil || lookup == nil {
		return nil
	}
	var issues []ValidationIssue
	for _, skill := range c.List() {
		for _, name := range skill.Meta.AllowedTools {
			if lookup.HasTool(name) {
				continue
			}
			issues = append(issues, ValidationIssue{SkillName: skill.Meta.Name, ToolName: name})
		}
	}
	return issues
}

func loadDirInto(c *Catalog, baseDir string, source Source) {
	entries, err := os.ReadDir(baseDir)
	if err != nil {
		if !os.IsNotExist(err) {
			fmt.Fprintf(os.Stderr, "skills: read %s: %v\n", baseDir, err)
		}
		return
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		dir := filepath.Join(baseDir, entry.Name())
		skill, err := ParseSkillDir(dir, source)
		if err != nil {
			fmt.Fprintf(os.Stderr, "skill %s: %v, skipped\n", entry.Name(), err)
			continue
		}
		c.Register(skill)
	}
}

func cloneSkill(skill *Skill) *Skill {
	if skill == nil {
		return nil
	}
	cp := *skill
	cp.Meta.AllowedTools = append([]string(nil), skill.Meta.AllowedTools...)
	cp.ToolSpecs = append([]ToolSpec(nil), skill.ToolSpecs...)
	for i := range cp.ToolSpecs {
		cp.ToolSpecs[i].InputSchema = append([]byte(nil), skill.ToolSpecs[i].InputSchema...)
		cp.ToolSpecs[i].Command = append([]string(nil), skill.ToolSpecs[i].Command...)
	}
	return &cp
}
