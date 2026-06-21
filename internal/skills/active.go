package skills

import "sync"

type ActiveSkills struct {
	mu      sync.Mutex
	entries []ActiveEntry
	index   map[string]int
}

func NewActiveSkills() *ActiveSkills {
	return &ActiveSkills{index: make(map[string]int)}
}

func (a *ActiveSkills) Activate(name, body string) {
	if a == nil {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.index == nil {
		a.index = make(map[string]int)
	}
	if idx, ok := a.index[name]; ok {
		a.entries[idx].Body = body
		return
	}
	a.index[name] = len(a.entries)
	a.entries = append(a.entries, ActiveEntry{Name: name, Body: body})
}

func (a *ActiveSkills) Clear() {
	if a == nil {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.entries = nil
	a.index = make(map[string]int)
}

func (a *ActiveSkills) Snapshot() []ActiveEntry {
	if a == nil {
		return nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	out := make([]ActiveEntry, len(a.entries))
	copy(out, a.entries)
	return out
}

func (a *ActiveSkills) Names() []string {
	entries := a.Snapshot()
	names := make([]string, len(entries))
	for i, entry := range entries {
		names[i] = entry.Name
	}
	return names
}
