package subagent

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"tilcode/internal/permission"
)

type Catalog struct {
	mu       sync.Mutex
	defs     map[string]*Definition
	bySource map[Source][]*Definition
}

func LoadCatalog(root string) *Catalog {
	c := NewCatalog()
	c.addAll(builtinDefinitions())
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		c.addAll(loadFromDir(filepath.Join(home, ".tilcode", "agents"), SourceUser))
	}
	if strings.TrimSpace(root) != "" {
		c.addAll(loadFromDir(filepath.Join(root, ".tilcode", "agents"), SourceProject))
	}
	return c
}

func NewCatalog() *Catalog {
	return &Catalog{defs: map[string]*Definition{}, bySource: map[Source][]*Definition{}}
}

func (c *Catalog) Resolve(name string) (*Definition, bool) {
	if c == nil {
		return nil, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	def, ok := c.defs[strings.ToLower(strings.TrimSpace(name))]
	if !ok {
		return nil, false
	}
	cp := *def
	cp.Tools = append([]string(nil), def.Tools...)
	cp.DisallowedTools = append([]string(nil), def.DisallowedTools...)
	return &cp, true
}

func (c *Catalog) List() []*Definition {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]*Definition, 0, len(c.defs))
	for _, def := range c.defs {
		cp := *def
		cp.Tools = append([]string(nil), def.Tools...)
		cp.DisallowedTools = append([]string(nil), def.DisallowedTools...)
		out = append(out, &cp)
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out
}

func (c *Catalog) ListBySource(source Source) []*Definition {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	in := c.bySource[source]
	out := make([]*Definition, 0, len(in))
	for _, def := range in {
		cp := *def
		out = append(out, &cp)
	}
	return out
}

func (c *Catalog) ForkDefinition() *Definition {
	return &Definition{
		Name:           "__fork__",
		Description:    "Fork-based subagent",
		Model:          "inherit",
		MaxTurns:       25,
		PermissionMode: permission.ModeDefault,
		Source:         SourceBuiltin,
	}
}

func (c *Catalog) addAll(defs []*Definition) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, def := range defs {
		if def == nil {
			continue
		}
		cp := *def
		key := strings.ToLower(cp.Name)
		c.defs[key] = &cp
		c.bySource[cp.Source] = append(c.bySource[cp.Source], &cp)
	}
}

func loadFromDir(dir string, source Source) []*Definition {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if !os.IsNotExist(err) {
			fmt.Fprintf(os.Stderr, "subagent: read dir %q failed: %v\n", dir, err)
		}
		return nil
	}
	var defs []*Definition
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".md") {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		def, err := ParseFile(path, source)
		if err != nil {
			fmt.Fprintf(os.Stderr, "subagent: parse %q failed: %v\n", path, err)
			continue
		}
		defs = append(defs, def)
	}
	sort.Slice(defs, func(i, j int) bool { return defs[i].Name < defs[j].Name })
	return defs
}
