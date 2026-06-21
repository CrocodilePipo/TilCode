package command

import (
	"fmt"
	"sort"
	"strings"
)

type Registry struct {
	byName map[string]*Command
	order  []*Command
}

func New() *Registry {
	return &Registry{byName: make(map[string]*Command)}
}

func (r *Registry) Register(c *Command) {
	if r == nil || c == nil {
		return
	}
	if r.byName == nil {
		r.byName = make(map[string]*Command)
	}
	name := normalizeName(c.Name)
	if name == "" {
		panic("command: empty name")
	}
	cp := *c
	cp.Name = name
	if cp.Handler == nil {
		cp.Handler = func(UI) {}
	}
	r.registerName(name, &cp)
	for _, alias := range cp.Aliases {
		r.registerName(normalizeName(alias), &cp)
	}
	r.order = append(r.order, &cp)
	sort.SliceStable(r.order, func(i, j int) bool {
		return r.order[i].Name < r.order[j].Name
	})
}

func (r *Registry) Lookup(name string) (*Command, bool) {
	if r == nil {
		return nil, false
	}
	c, ok := r.byName[normalizeName(name)]
	return c, ok
}

func (r *Registry) Visible() []*Command {
	if r == nil {
		return nil
	}
	out := make([]*Command, 0, len(r.order))
	for _, c := range r.order {
		if c.Visible {
			out = append(out, clone(c))
		}
	}
	return out
}

func (r *Registry) PrefixMatch(prefix string) []*Command {
	if r == nil {
		return nil
	}
	prefix = normalizePrefix(prefix)
	out := make([]*Command, 0, len(r.order))
	for _, c := range r.order {
		if c.Visible && strings.HasPrefix(c.Name, prefix) {
			out = append(out, clone(c))
		}
	}
	return out
}

func (r *Registry) RemoveIf(pred func(*Command) bool) {
	if r == nil || pred == nil {
		return
	}
	var kept []*Command
	r.byName = make(map[string]*Command)
	for _, c := range r.order {
		if pred(c) {
			continue
		}
		kept = append(kept, c)
		r.byName[c.Name] = c
		for _, alias := range c.Aliases {
			r.byName[normalizeName(alias)] = c
		}
	}
	r.order = kept
}

func (r *Registry) registerName(name string, c *Command) {
	if name == "" {
		return
	}
	if _, exists := r.byName[name]; exists {
		panic(fmt.Sprintf("command: duplicate name or alias %q", name))
	}
	r.byName[name] = c
}

func normalizeName(name string) string {
	name = strings.TrimSpace(strings.TrimPrefix(name, "/"))
	return strings.ToLower(name)
}

func normalizePrefix(prefix string) string {
	prefix = strings.TrimSpace(prefix)
	if !strings.HasPrefix(prefix, "/") {
		return ""
	}
	return normalizeName(prefix)
}

func clone(c *Command) *Command {
	if c == nil {
		return nil
	}
	cp := *c
	cp.Aliases = append([]string(nil), c.Aliases...)
	return &cp
}
